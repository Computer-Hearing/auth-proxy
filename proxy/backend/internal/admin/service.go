package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgconn"

	proxyv1 "github.com/Computer-Hearing/auth-proxy/contracts/gen/go/proxy/v1"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/routes"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	repo    *routes.Repository
	manager *routes.Manager
	logger  *slog.Logger
}

func NewService(repo *routes.Repository, manager *routes.Manager, logger *slog.Logger) *Service {
	return &Service{repo: repo, manager: manager, logger: logger}
}

func (s *Service) ListRoutes(ctx context.Context, req *connect.Request[proxyv1.ListRoutesRequest]) (*connect.Response[proxyv1.ListRoutesResponse], error) {
	limit := int(req.Msg.GetLimit())
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := int(req.Msg.GetOffset())
	if offset < 0 {
		offset = 0
	}

	list, total, err := s.repo.List(ctx, strings.TrimSpace(req.Msg.GetQuery()), limit, offset)
	if err != nil {
		s.logger.Error("list routes", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to list routes"))
	}
	out := make([]*proxyv1.Route, 0, len(list))
	for _, route := range list {
		out = append(out, toProto(route))
	}
	return connect.NewResponse(&proxyv1.ListRoutesResponse{Routes: out, Total: total}), nil
}

func (s *Service) GetRoute(ctx context.Context, req *connect.Request[proxyv1.GetRouteRequest]) (*connect.Response[proxyv1.GetRouteResponse], error) {
	route, err := s.repo.Get(ctx, req.Msg.GetId())
	if errors.Is(err, routes.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("route not found"))
	}
	if err != nil {
		s.logger.Error("get route", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to get route"))
	}
	return connect.NewResponse(&proxyv1.GetRouteResponse{Route: toProto(*route)}), nil
}

func (s *Service) CreateRoute(ctx context.Context, req *connect.Request[proxyv1.CreateRouteRequest]) (*connect.Response[proxyv1.CreateRouteResponse], error) {
	enabled := true
	if req.Msg.Enabled != nil {
		enabled = req.Msg.GetEnabled()
	}
	route := routes.Route{
		Host:             req.Msg.GetHost(),
		Prefix:           req.Msg.GetPrefix(),
		Target:           req.Msg.GetTarget(),
		Redirect:         req.Msg.GetRedirect(),
		StripFirstPrefix: req.Msg.GetStripFirstPrefix(),
		AuthMethod:       routes.AuthMethod(req.Msg.GetAuthMethod()),
		RequiredRoles:    req.Msg.GetRequiredRoles(),
		Enabled:          enabled,
		Priority:         int(req.Msg.GetPriority()),
	}.Normalize()
	if err := route.Validate(); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	created, err := s.repo.Create(ctx, route)
	if err != nil {
		return nil, s.writeError("create route", err)
	}
	if err := s.manager.Reload(ctx); err != nil {
		s.logger.Error("reload routes after create", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("route saved but route table reload failed"))
	}
	return connect.NewResponse(&proxyv1.CreateRouteResponse{Route: toProto(*created)}), nil
}

func (s *Service) UpdateRoute(ctx context.Context, req *connect.Request[proxyv1.UpdateRouteRequest]) (*connect.Response[proxyv1.UpdateRouteResponse], error) {
	current, err := s.repo.Get(ctx, req.Msg.GetId())
	if errors.Is(err, routes.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("route not found"))
	}
	if err != nil {
		s.logger.Error("get route before update", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to get route"))
	}

	route := *current
	if req.Msg.Host != nil {
		route.Host = req.Msg.GetHost()
	}
	if req.Msg.Prefix != nil {
		route.Prefix = req.Msg.GetPrefix()
	}
	if req.Msg.Target != nil {
		route.Target = req.Msg.GetTarget()
	}
	if req.Msg.Redirect != nil {
		route.Redirect = req.Msg.GetRedirect()
	}
	if req.Msg.StripFirstPrefix != nil {
		route.StripFirstPrefix = req.Msg.GetStripFirstPrefix()
	}
	if req.Msg.AuthMethod != nil {
		route.AuthMethod = routes.AuthMethod(req.Msg.GetAuthMethod())
	}
	if req.Msg.GetReplaceRequiredRoles() || req.Msg.RequiredRoles != nil {
		route.RequiredRoles = req.Msg.GetRequiredRoles()
	}
	if req.Msg.Enabled != nil {
		route.Enabled = req.Msg.GetEnabled()
	}
	if req.Msg.Priority != nil {
		route.Priority = int(req.Msg.GetPriority())
	}
	route = route.Normalize()
	if err := route.Validate(); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	updated, err := s.repo.Update(ctx, route)
	if err != nil {
		return nil, s.writeError("update route", err)
	}
	if err := s.manager.Reload(ctx); err != nil {
		s.logger.Error("reload routes after update", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("route saved but route table reload failed"))
	}
	return connect.NewResponse(&proxyv1.UpdateRouteResponse{Route: toProto(*updated)}), nil
}

func (s *Service) DeleteRoute(ctx context.Context, req *connect.Request[proxyv1.DeleteRouteRequest]) (*connect.Response[proxyv1.DeleteRouteResponse], error) {
	if req.Msg.GetId() <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("id is required"))
	}
	if err := s.repo.Delete(ctx, req.Msg.GetId()); err != nil {
		if errors.Is(err, routes.ErrNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("route not found"))
		}
		s.logger.Error("delete route", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to delete route"))
	}
	if err := s.manager.Reload(ctx); err != nil {
		s.logger.Error("reload routes after delete", "error", err)
		return nil, connect.NewError(connect.CodeInternal, errors.New("route deleted but route table reload failed"))
	}
	return connect.NewResponse(&proxyv1.DeleteRouteResponse{}), nil
}

func (s *Service) writeError(action string, err error) *connect.Error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return connect.NewError(connect.CodeAlreadyExists, errors.New("a route with this host and prefix already exists"))
	}
	s.logger.Error(action, "error", err)
	return connect.NewError(connect.CodeInternal, fmt.Errorf("failed to %s", action))
}

func toProto(route routes.Route) *proxyv1.Route {
	out := &proxyv1.Route{
		Id:               route.ID,
		Host:             route.Host,
		Prefix:           route.Prefix,
		Target:           route.Target,
		Redirect:         route.Redirect,
		StripFirstPrefix: route.StripFirstPrefix,
		AuthMethod:       string(route.AuthMethod),
		RequiredRoles:    append([]string(nil), route.RequiredRoles...),
		Enabled:          route.Enabled,
		Priority:         int32(route.Priority),
	}
	if !route.CreatedAt.IsZero() {
		out.CreatedAt = timestamppb.New(route.CreatedAt)
	}
	if !route.UpdatedAt.IsZero() {
		out.UpdatedAt = timestamppb.New(route.UpdatedAt)
	}
	return out
}
