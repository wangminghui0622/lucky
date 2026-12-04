// Package httperr 保留给 goctl 生成的 main 使用，实际映射委托给公共包。
package httperr

import (
	"context"

	shared "lucky/pkg/utils/httperr"
)

// Handle 将 CodeError 或 gRPC 状态码映射为 HTTP 响应。
func Handle(ctx context.Context, err error) (int, any) {
	return shared.Handle(ctx, err)
}
