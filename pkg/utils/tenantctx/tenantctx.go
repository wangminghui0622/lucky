package tenantctx

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ctxKey struct{}

var ErrMissing = errors.New("tenant_id missing")

func WithTenant(ctx context.Context, tenantID int64) context.Context {
	return context.WithValue(ctx, ctxKey{}, tenantID)
}

func Outgoing(ctx context.Context, tenantID int64) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "x-tenant-id", strconv.FormatInt(tenantID, 10))
}

func FromContext(ctx context.Context) (int64, error) {
	v := ctx.Value(ctxKey{})
	id, ok := v.(int64)
	if !ok || id <= 0 {
		return 0, ErrMissing
	}
	return id, nil
}

func FromIncoming(ctx context.Context) (int64, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		for _, key := range []string{"x-tenant-id", "tenant-id"} {
			values := md.Get(key)
			if len(values) == 0 {
				continue
			}
			id, err := strconv.ParseInt(strings.TrimSpace(values[0]), 10, 64)
			if err == nil && id > 0 {
				return id, nil
			}
		}
	}
	return FromContext(ctx)
}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		tenantID, err := FromIncoming(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
		}
		return handler(WithTenant(ctx, tenantID), req)
	}
}

// UnaryClientInterceptor 把上下文中的租户 ID 注入出站 metadata。
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if tenantID, err := FromContext(ctx); err == nil {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-tenant-id", strconv.FormatInt(tenantID, 10))
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
