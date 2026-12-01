package logic

import (
	"context"
	"errors"

	"lucky/apps/identity/internal/store"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	logx.WithContext(ctx).Errorf("identity: %v", err)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.Unauthenticated, "invalid credentials")
	case errors.Is(err, store.ErrDuplicate):
		return status.Error(codes.AlreadyExists, "username already exists")
	case errors.Is(err, store.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "tenant_id missing")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
