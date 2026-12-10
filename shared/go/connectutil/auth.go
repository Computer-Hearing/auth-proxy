package connectutil

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"connectrpc.com/connect"

	"github.com/Computer-Hearing/auth-proxy/shared/authz"
)

type Actor struct {
	ID   int64
	Role string
}

type actorKey struct{}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorKey{}).(Actor)
	return actor, ok
}

func ActorFromHeader(header http.Header) (Actor, error) {
	rawID := strings.TrimSpace(header.Get("X-Auth-User-Id"))
	role := strings.TrimSpace(header.Get("X-Auth-User-Role"))
	if rawID == "" || role == "" {
		return Actor{}, errors.New("missing trusted identity headers")
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return Actor{}, errors.New("invalid user id")
	}
	if _, ok := authz.RankOf(role); !ok {
		return Actor{}, errors.New("invalid role")
	}
	return Actor{ID: id, Role: role}, nil
}

// UnaryInterceptor validates trusted identity headers forwarded by proxy. If
// requiredRole is non-empty, the actor must have at least that rank.
func UnaryInterceptor(requiredRole string) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			actor, err := ActorFromHeader(req.Header())
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}
			if requiredRole != "" && !authz.AtLeast(actor.Role, requiredRole) {
				return nil, connect.NewError(connect.CodePermissionDenied, errors.New("insufficient role"))
			}
			return next(context.WithValue(ctx, actorKey{}, actor), req)
		}
	}
}
