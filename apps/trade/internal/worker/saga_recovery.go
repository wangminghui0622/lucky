package worker

import (
	"context"

	"lucky/apps/trade/internal/logic"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/pkg/utils/saga"

	"github.com/zeromicro/go-zero/core/logx"
)

const sagaTypeExternalExpiry = logic.SagaTypeExternalExpire

// newExpirySagaRunner 注册 trade 全部补偿 SAGA，供回收扫描统一推进。
func newExpirySagaRunner(svcCtx *svc.ServiceContext) *saga.Runner {
	return logic.NewTradeSagaRunner(svcCtx)
}

// expireExternalOrder 将外部支付失败/关闭后的释放与关单收敛为一个可恢复 SAGA。
func expireExternalOrder(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, runner *saga.Runner) {
	if _, err := logic.ExpireExternalOrderSaga(ctx, svcCtx, runner, order, "external payment expired"); err != nil {
		logx.WithContext(ctx).Errorf("trade recovery expiry saga request_id=%s: %v", order.RequestID, err)
	}
}
