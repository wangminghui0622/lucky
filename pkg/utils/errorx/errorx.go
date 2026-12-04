// Package errorx 提供网关层统一的可映射错误类型。
//
// 业务错误使用 CodeError 携带 HTTP 语义码和中文提示；gateway/admin-gateway
// 的错误处理会优先识别 CodeError，再回退到 gRPC status 映射。
package errorx

import (
	"errors"
	"fmt"
)

// 标准错误码：与 HTTP 状态码保持一致，便于网关直接输出。
const (
	CodeSuccess      = 0   // 成功
	CodeParamError   = 400 // 参数错误（请求校验失败统一使用）
	CodeUnauthorized = 401 // 未认证/令牌无效
	CodeForbidden    = 403 // 无权限
	CodeNotFound     = 404 // 资源不存在
	CodeTimeout      = 408 // 请求超时
	CodeRateLimit    = 429 // 请求过于频繁
	CodeServerError  = 500 // 服务端未知错误
)

// CodeError 是携带错误码和中文提示的业务错误。
type CodeError struct {
	Code int    // HTTP 语义错误码
	Msg  string // 对外展示的中文提示
}

// Error 只返回提示文本，避免把内部错误码拼进用户提示。
func (e *CodeError) Error() string {
	return e.Msg
}

// NewCodeError 创建业务错误。
func NewCodeError(code int, msg string) error {
	return &CodeError{Code: code, Msg: msg}
}

// NewCodeErrorf 创建带格式化提示的业务错误。
func NewCodeErrorf(code int, format string, args ...any) error {
	return &CodeError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// IsCodeError 判断错误链中是否包含 CodeError。
func IsCodeError(err error) bool {
	var ce *CodeError
	return errors.As(err, &ce)
}

// AsCodeError 取出错误链中的 CodeError。
func AsCodeError(err error) (*CodeError, bool) {
	var ce *CodeError
	if errors.As(err, &ce) {
		return ce, true
	}
	return nil, false
}

// FromError 把未知错误归一化为 CodeError，保留原始错误文本。
func FromError(err error) error {
	if err == nil {
		return nil
	}
	if ce, ok := AsCodeError(err); ok {
		return ce
	}
	return &CodeError{Code: CodeServerError, Msg: err.Error()}
}
