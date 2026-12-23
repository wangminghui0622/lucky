package logic

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthorizeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAuthorizeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthorizeLogic {
	return &AuthorizeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func authorizeDecisionID(in *ops.AuthorizeRequest) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%d:%s:%s:%s",
		in.RequestId, in.ActorId, in.TenantId, in.Resource, in.Action, in.OperationId)))
	return fmt.Sprintf("authz_%x", sum[:8])
}

func (l *AuthorizeLogic) Authorize(in *ops.AuthorizeRequest) (*ops.AuthorizationDecision, error) {
	if in == nil || strings.TrimSpace(in.RequestId) == "" || in.ActorId == 0 ||
		strings.TrimSpace(in.Resource) == "" || strings.TrimSpace(in.Action) == "" {
		return nil, status.Error(codes.InvalidArgument, "invalid authorization request")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
		in = &ops.AuthorizeRequest{
			RequestId: in.RequestId, ActorId: in.ActorId, TenantId: tenant,
			RoleIds: in.RoleIds, Resource: in.Resource, Action: in.Action,
			Subject: in.Subject, ResourceAttributes: in.ResourceAttributes,
			Context: in.Context, PolicyCode: in.PolicyCode, OperationId: in.OperationId,
		}
	}
	roles := append([]string(nil), in.RoleIds...)
	if len(roles) == 0 {
		roles = accountRoleCodes(l.ctx, l.svcCtx, tenant, in.ActorId)
	}
	decision := &ops.AuthorizationDecision{
		DecisionId: authorizeDecisionID(in), ReasonCode: "DEFAULT_DENY",
		ApprovalMode: ops.ApprovalMode_APPROVAL_MODE_NONE,
	}
	rules, err := l.svcCtx.AuthzStore.LoadRulesForRoles(l.ctx, tenant, roles)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	allowed, matched, scope := authorizeFromRules(rules, roles, strings.TrimSpace(in.Resource), strings.TrimSpace(in.Action))
	decision.MatchedRuleIds = matched
	if allowed {
		decision.Allowed = true
		decision.ReasonCode = "ALLOW"
		decision.DataScope = scope
	}
	return decision, nil
}
