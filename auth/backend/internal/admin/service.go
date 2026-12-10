package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Computer-Hearing/auth-proxy/auth/internal/audit"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/session"
	"github.com/Computer-Hearing/auth-proxy/auth/internal/users"
	authv1 "github.com/Computer-Hearing/auth-proxy/contracts/gen/go/auth/v1"
	"github.com/Computer-Hearing/auth-proxy/shared/authz"
	"github.com/Computer-Hearing/auth-proxy/shared/connectutil"
	"github.com/Computer-Hearing/auth-proxy/shared/password"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	users    *users.Repository
	sessions *session.Store
	audit    *audit.Repository
	argon2   password.Params
	logger   *slog.Logger
}

func NewService(repo *users.Repository, sessions *session.Store, auditRepo *audit.Repository, argon2 password.Params, logger *slog.Logger) *Service {
	return &Service{users: repo, sessions: sessions, audit: auditRepo, argon2: argon2, logger: logger}
}

func (s *Service) ListUsers(ctx context.Context, req *connect.Request[authv1.ListUsersRequest]) (*connect.Response[authv1.ListUsersResponse], error) {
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
	list, total, err := s.users.List(ctx, strings.TrimSpace(req.Msg.GetQuery()), limit, offset)
	if err != nil {
		return nil, s.internal("list users", err)
	}
	out := make([]*authv1.User, 0, len(list))
	for _, u := range list {
		out = append(out, toProto(u))
	}
	return connect.NewResponse(&authv1.ListUsersResponse{Users: out, Total: total}), nil
}

func (s *Service) GetUser(ctx context.Context, req *connect.Request[authv1.GetUserRequest]) (*connect.Response[authv1.GetUserResponse], error) {
	if req.Msg.GetId() <= 0 {
		return nil, invalid("id is required")
	}
	user, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user", err)
	}
	return connect.NewResponse(&authv1.GetUserResponse{User: toProto(*user)}), nil
}

func (s *Service) CreateUser(ctx context.Context, req *connect.Request[authv1.CreateUserRequest]) (*connect.Response[authv1.CreateUserResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}

	login := strings.TrimSpace(req.Msg.GetLogin())
	role := strings.ToLower(strings.TrimSpace(req.Msg.GetRole()))
	if !validLogin(login) {
		return nil, invalid("login must be 3-64 chars: letters, digits, dot, underscore or dash")
	}
	if _, ok := authz.RankOf(role); !ok {
		return nil, invalid("unknown role")
	}
	if !canManageRole(actor, role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot create a user with this role"))
	}

	rawPassword := req.Msg.GetPassword()
	generated := false
	if rawPassword == "" {
		var err error
		rawPassword, err = password.Random(24)
		if err != nil {
			return nil, s.internal("generate password", err)
		}
		generated = true
	} else if utf8.RuneCountInString(rawPassword) < 12 {
		return nil, invalid("password must be at least 12 characters")
	}

	hash, err := password.Hash(rawPassword, s.argon2)
	if err != nil {
		return nil, s.internal("hash password", err)
	}
	user, err := s.users.Create(ctx, login, strings.TrimSpace(req.Msg.GetEmail()), strings.TrimSpace(req.Msg.GetFullName()), hash, role)
	if err != nil {
		return nil, s.mappedError("create user", err)
	}

	s.writeAudit(ctx, req.Header(), actor, "user.create", "user", fmt.Sprintf("%d", user.ID), nil, user)
	initial := ""
	if generated {
		initial = rawPassword
	}
	return connect.NewResponse(&authv1.CreateUserResponse{User: toProto(*user), InitialPassword: initial}), nil
}

func (s *Service) UpdateUser(ctx context.Context, req *connect.Request[authv1.UpdateUserRequest]) (*connect.Response[authv1.UpdateUserResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}
	current, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user before update", err)
	}
	if !canManageRole(actor, current.Role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot manage this user"))
	}

	email := current.Email
	fullName := current.FullName
	role := current.Role
	if req.Msg.Email != nil {
		email = strings.TrimSpace(req.Msg.GetEmail())
	}
	if req.Msg.FullName != nil {
		fullName = strings.TrimSpace(req.Msg.GetFullName())
	}
	if req.Msg.Role != nil {
		role = strings.ToLower(strings.TrimSpace(req.Msg.GetRole()))
		if _, ok := authz.RankOf(role); !ok {
			return nil, invalid("unknown role")
		}
		if !canManageRole(actor, role) {
			return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot assign this role"))
		}
	}

	roleChanged := role != current.Role
	if roleChanged && current.Role == string(authz.RoleSuperadmin) && !current.Disabled {
		last, err := s.isLastActiveSuperadmin(ctx)
		if err != nil {
			return nil, s.internal("count superadmins", err)
		}
		if last {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot change the last active superadmin"))
		}
	}

	updated, err := s.users.Update(ctx, current.ID, email, fullName, role)
	if err != nil {
		return nil, s.mappedError("update user", err)
	}
	if roleChanged {
		if err := s.sessions.DeleteUserSessions(ctx, current.ID); err != nil {
			s.logger.Error("revoke sessions after role change", "user_id", current.ID, "error", err)
		}
	}
	s.writeAudit(ctx, req.Header(), actor, "user.update", "user", fmt.Sprintf("%d", current.ID), current, updated)
	return connect.NewResponse(&authv1.UpdateUserResponse{User: toProto(*updated)}), nil
}

func (s *Service) SetUserDisabled(ctx context.Context, req *connect.Request[authv1.SetUserDisabledRequest]) (*connect.Response[authv1.SetUserDisabledResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}
	current, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user before disable", err)
	}
	if !canManageRole(actor, current.Role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot manage this user"))
	}
	if req.Msg.GetDisabled() && actor.ID == current.ID {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot disable yourself"))
	}
	if req.Msg.GetDisabled() && !current.Disabled && current.Role == string(authz.RoleSuperadmin) {
		last, err := s.isLastActiveSuperadmin(ctx)
		if err != nil {
			return nil, s.internal("count superadmins", err)
		}
		if last {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot disable the last active superadmin"))
		}
	}

	updated, err := s.users.SetDisabled(ctx, current.ID, req.Msg.GetDisabled())
	if err != nil {
		return nil, s.mappedError("disable user", err)
	}
	if req.Msg.GetDisabled() {
		if err := s.sessions.DeleteUserSessions(ctx, current.ID); err != nil {
			s.logger.Error("revoke sessions after disable", "user_id", current.ID, "error", err)
		}
	}
	s.writeAudit(ctx, req.Header(), actor, "user.set_disabled", "user", fmt.Sprintf("%d", current.ID), current, updated)
	return connect.NewResponse(&authv1.SetUserDisabledResponse{User: toProto(*updated)}), nil
}

func (s *Service) DeleteUser(ctx context.Context, req *connect.Request[authv1.DeleteUserRequest]) (*connect.Response[authv1.DeleteUserResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}
	current, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user before delete", err)
	}
	if !canManageRole(actor, current.Role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot manage this user"))
	}
	if actor.ID == current.ID {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot delete yourself"))
	}
	if !current.Disabled && current.Role == string(authz.RoleSuperadmin) {
		last, err := s.isLastActiveSuperadmin(ctx)
		if err != nil {
			return nil, s.internal("count superadmins", err)
		}
		if last {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot delete the last active superadmin"))
		}
	}

	if err := s.users.Delete(ctx, current.ID); err != nil {
		return nil, s.mappedError("delete user", err)
	}
	if err := s.sessions.DeleteUserSessions(ctx, current.ID); err != nil {
		s.logger.Error("revoke sessions after delete", "user_id", current.ID, "error", err)
	}
	s.writeAudit(ctx, req.Header(), actor, "user.delete", "user", fmt.Sprintf("%d", current.ID), current, nil)
	return connect.NewResponse(&authv1.DeleteUserResponse{}), nil
}

func (s *Service) ResetUserPassword(ctx context.Context, req *connect.Request[authv1.ResetUserPasswordRequest]) (*connect.Response[authv1.ResetUserPasswordResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}
	current, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user before password reset", err)
	}
	if !canManageRole(actor, current.Role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot manage this user"))
	}

	rawPassword := req.Msg.GetPassword()
	generated := false
	if rawPassword == "" {
		rawPassword, err = password.Random(24)
		if err != nil {
			return nil, s.internal("generate password", err)
		}
		generated = true
	} else if utf8.RuneCountInString(rawPassword) < 12 {
		return nil, invalid("password must be at least 12 characters")
	}

	hash, err := password.Hash(rawPassword, s.argon2)
	if err != nil {
		return nil, s.internal("hash password", err)
	}
	if err := s.users.UpdatePassword(ctx, current.ID, hash); err != nil {
		return nil, s.mappedError("reset password", err)
	}
	if err := s.sessions.DeleteUserSessions(ctx, current.ID); err != nil {
		s.logger.Error("revoke sessions after password reset", "user_id", current.ID, "error", err)
	}
	updated, err := s.users.GetByID(ctx, current.ID)
	if err != nil {
		return nil, s.internal("get user after password reset", err)
	}

	s.writeAudit(ctx, req.Header(), actor, "user.reset_password", "user", fmt.Sprintf("%d", current.ID), current, updated)
	initial := ""
	if generated {
		initial = rawPassword
	}
	return connect.NewResponse(&authv1.ResetUserPasswordResponse{InitialPassword: initial, User: toProto(*updated)}), nil
}

func (s *Service) RevokeUserSessions(ctx context.Context, req *connect.Request[authv1.RevokeUserSessionsRequest]) (*connect.Response[authv1.RevokeUserSessionsResponse], error) {
	actor, ok := connectutil.ActorFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing actor"))
	}
	current, err := s.users.GetByID(ctx, req.Msg.GetId())
	if errors.Is(err, users.ErrNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("user not found"))
	}
	if err != nil {
		return nil, s.internal("get user before revoke", err)
	}
	if !canManageRole(actor, current.Role) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("cannot manage this user"))
	}
	if err := s.sessions.DeleteUserSessions(ctx, current.ID); err != nil {
		return nil, s.internal("revoke sessions", err)
	}
	s.writeAudit(ctx, req.Header(), actor, "user.revoke_sessions", "user", fmt.Sprintf("%d", current.ID), nil, nil)
	return connect.NewResponse(&authv1.RevokeUserSessionsResponse{}), nil
}

func (s *Service) ListAuditLog(ctx context.Context, req *connect.Request[authv1.ListAuditLogRequest]) (*connect.Response[authv1.ListAuditLogResponse], error) {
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
	list, total, err := s.audit.List(ctx, limit, offset, req.Msg.GetEntity(), req.Msg.GetEntityId())
	if err != nil {
		return nil, s.internal("list audit log", err)
	}
	out := make([]*authv1.AuditEntry, 0, len(list))
	for _, e := range list {
		out = append(out, &authv1.AuditEntry{
			Id:        e.ID,
			ActorId:   e.ActorID,
			Action:    e.Action,
			Entity:    e.Entity,
			EntityId:  e.EntityID,
			Ip:        e.IP,
			UserAgent: e.UserAgent,
			CreatedAt: timestamppb.New(e.CreatedAt),
		})
	}
	return connect.NewResponse(&authv1.ListAuditLogResponse{Entries: out, Total: total}), nil
}

func (s *Service) isLastActiveSuperadmin(ctx context.Context) (bool, error) {
	n, err := s.users.CountByRole(ctx, string(authz.RoleSuperadmin), true)
	if err != nil {
		return false, err
	}
	return n <= 1, nil
}

func canManageRole(actor connectutil.Actor, targetRole string) bool {
	actorRank, ok := authz.RankOf(actor.Role)
	if !ok {
		return false
	}
	targetRank, ok := authz.RankOf(targetRole)
	if !ok {
		return false
	}
	if actor.Role == string(authz.RoleSuperadmin) {
		return true
	}
	return actorRank > targetRank
}

func validLogin(login string) bool {
	if len(login) < 3 || len(login) > 64 {
		return false
	}
	for _, r := range login {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func (s *Service) writeAudit(ctx context.Context, header http.Header, actor connectutil.Actor, action, entity, entityID string, before, after any) {
	ip, ua := auditMeta(header)
	if err := s.audit.Write(ctx, actor.ID, action, entity, entityID, before, after, ip, ua); err != nil {
		s.logger.Error("write audit log", "action", action, "entity_id", entityID, "error", err)
	}
}

func auditMeta(header http.Header) (string, string) {
	ip := ""
	if xff := header.Get("X-Forwarded-For"); xff != "" {
		ip, _, _ = strings.Cut(xff, ",")
		ip = strings.TrimSpace(ip)
	}
	return ip, header.Get("User-Agent")
}

func (s *Service) internal(action string, err error) *connect.Error {
	s.logger.Error(action, "error", err)
	return connect.NewError(connect.CodeInternal, fmt.Errorf("failed to %s", action))
}

func (s *Service) mappedError(action string, err error) *connect.Error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return connect.NewError(connect.CodeAlreadyExists, errors.New("login already exists"))
	}
	return s.internal(action, err)
}

func invalid(message string) *connect.Error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(message))
}

func toProto(u users.User) *authv1.User {
	out := &authv1.User{
		Id:       u.ID,
		Login:    u.Login,
		Email:    u.Email,
		FullName: u.FullName,
		Role:     u.Role,
		RoleRank: int32(u.RoleRank),
		Disabled: u.Disabled,
	}
	if !u.CreatedAt.IsZero() {
		out.CreatedAt = timestamppb.New(u.CreatedAt)
	}
	if !u.UpdatedAt.IsZero() {
		out.UpdatedAt = timestamppb.New(u.UpdatedAt)
	}
	if u.LastLoginAt != nil {
		out.LastLoginAt = timestamppb.New(*u.LastLoginAt)
	}
	return out
}
