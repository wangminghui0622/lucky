// Package httperr 把业务错误和 gRPC 状态码统一映射为 HTTP 响应。
package httperr

import (
	"context"
	"net/http"

	"lucky/pkg/utils/errorx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handle 将 CodeError 或 gRPC 状态码映射为合适的 HTTP 状态，避免所有错误都返回 400。
func Handle(_ context.Context, err error) (int, any) {
	if ce, ok := errorx.AsCodeError(err); ok {
		code := ce.Code
		if code < http.StatusBadRequest || code > http.StatusInternalServerError {
			code = http.StatusInternalServerError
		}
		return code, map[string]string{"error": ce.Msg}
	}

	st, ok := status.FromError(err)
	if !ok {
		return http.StatusBadRequest, map[string]string{"error": err.Error()}
	}
	switch st.Code() {
	case codes.InvalidArgument, codes.OutOfRange:
		return http.StatusBadRequest, map[string]string{"error": st.Message()}
	case codes.Unauthenticated:
		return http.StatusUnauthorized, map[string]string{"error": st.Message()}
	case codes.PermissionDenied:
		return http.StatusForbidden, map[string]string{"error": st.Message()}
	case codes.NotFound:
		return http.StatusNotFound, map[string]string{"error": st.Message()}
	case codes.AlreadyExists, codes.FailedPrecondition, codes.Aborted:
		return http.StatusConflict, map[string]string{"error": st.Message()}
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests, map[string]string{"error": st.Message()}
	case codes.Unimplemented:
		return http.StatusNotImplemented, map[string]string{"error": st.Message()}
	case codes.Unavailable:
		return http.StatusServiceUnavailable, map[string]string{"error": st.Message()}
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout, map[string]string{"error": st.Message()}
	default:
		return http.StatusInternalServerError, map[string]string{"error": "internal error"}
	}
}
