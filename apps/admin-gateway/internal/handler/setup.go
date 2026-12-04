package handler

import (
	"lucky/pkg/utils/httperr"
	"lucky/pkg/utils/validator"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// init 注册管理网关统一请求校验器和错误映射。
// 放在 handler 包而不是 main，避免 goctl 重新生成 main 时丢失。
func init() {
	httpx.SetValidator(validator.New())
	httpx.SetErrorHandlerCtx(httperr.Handle)
}
