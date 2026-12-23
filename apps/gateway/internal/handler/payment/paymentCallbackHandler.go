// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package payment

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"lucky/apps/gateway/internal/logic/payment"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

// 支付回调
//
// 支持两种请求：
//  1. 业务/Mock 重放：JSON 且带 requestId；
//  2. 渠道原始回调：表单（支付宝）或 JSON（微信支付），原始 body 交给 assets-rpc 验签解析。
func PaymentCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider := strings.ToLower(strings.TrimSpace(pathvar.Vars(r)["provider"]))
		if provider == "" {
			provider = "alipay"
		}
		if provider != "alipay" && provider != "wechat" && provider != "bank" {
			httpx.ErrorCtx(r.Context(), w, errors.New("invalid payment provider"))
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		req := types.PaymentCallbackReq{Provider: provider}
		rawCallback := !isJSONWithRequestID(body)
		if !rawCallback {
			if err := json.Unmarshal(body, &req); err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
			req.Provider = provider
		} else {
			req.Payload = string(body)
			req.Headers = callbackHeaders(r.Header)
		}

		l := payment.NewPaymentCallbackLogic(r.Context(), svcCtx)
		resp, err := l.PaymentCallback(&req)
		if err != nil {
			if rawCallback {
				writeChannelNack(w, provider)
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if rawCallback {
			writeChannelAck(w, provider)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

// writeChannelAck 返回渠道要求的成功应答，避免验签成功后被持续重试。
func writeChannelAck(w http.ResponseWriter, provider string) {
	switch provider {
	case "alipay":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("success"))
	case "wechat":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"成功"}`))
	default:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}
}

func writeChannelNack(w http.ResponseWriter, provider string) {
	switch provider {
	case "alipay":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("fail"))
	case "wechat":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"code":"FAIL","message":"retry"}`))
	default:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"fail"}`))
	}
}

func isJSONWithRequestID(body []byte) bool {
	trimmed := strings.TrimSpace(string(body))
	if !strings.HasPrefix(trimmed, "{") {
		return false
	}
	var probe struct {
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return false
	}
	return probe.RequestID != ""
}

func callbackHeaders(header http.Header) map[string]string {
	out := make(map[string]string)
	for key, values := range header {
		lower := strings.ToLower(key)
		if (strings.HasPrefix(lower, "wechatpay-") || strings.HasPrefix(lower, "wechatpay_")) && len(values) > 0 {
			out[key] = values[0]
		}
	}
	return out
}
