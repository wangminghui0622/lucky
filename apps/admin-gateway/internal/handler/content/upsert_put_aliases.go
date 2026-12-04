package content

import (
	"net/http"

	"lucky/apps/admin-gateway/internal/svc"
)

// 同一业务 handler 同时服务 POST/PUT 时，goctl 要求 @handler 名称唯一。
// 这里保留原 handler，并为 PUT 路由提供别名。
func UpsertActivityPutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return UpsertActivityHandler(svcCtx)
}

func UpsertAnnouncementPutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return UpsertAnnouncementHandler(svcCtx)
}

func UpsertBannerPutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return UpsertBannerHandler(svcCtx)
}

func UpsertPopupPutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return UpsertPopupHandler(svcCtx)
}
