package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPrizeGradesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPrizeGradesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPrizeGradesLogic {
	return &ListPrizeGradesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// 赏别目录为固定的 51 档展示顺序，按截图从 51 到 1 返回。
var defaultPrizeGrades = []types.PrizeGrade{
	{Sort: 51, Code: "Pity", Category: ""},
	{Sort: 50, Code: "PairCard", Category: "碰碰赏"},
	{Sort: 49, Code: "BoxAward", Category: "普通赏"},
	{Sort: 48, Code: "QianQian", Category: "钱钱赏"},
	{Sort: 47, Code: "KOF", Category: "拳皇赏"},
	{Sort: 46, Code: "Empty", Category: "空车赏"},
	{Sort: 45, Code: "Chuan", Category: "串串赏"},
	{Sort: 44, Code: "Battle", Category: "擂台赏"},
	{Sort: 43, Code: "Mvp", Category: "MVP赏"},
	{Sort: 42, Code: "Lucky", Category: "Lucky赏"},
	{Sort: 41, Code: "Global", Category: "全局赏"},
	{Sort: 40, Code: "SSR", Category: "普通赏"},
	{Sort: 39, Code: "SS", Category: "普通赏"},
	{Sort: 38, Code: "S", Category: "普通赏"},
	{Sort: 37, Code: "SP9", Category: "普通赏"},
	{Sort: 36, Code: "SP8", Category: "普通赏"},
	{Sort: 35, Code: "SP7", Category: "普通赏"},
	{Sort: 34, Code: "SP6", Category: "普通赏"},
	{Sort: 33, Code: "SP5", Category: "普通赏"},
	{Sort: 32, Code: "SP4", Category: "普通赏"},
	{Sort: 31, Code: "SP3", Category: "普通赏"},
	{Sort: 30, Code: "SP2", Category: "普通赏"},
	{Sort: 29, Code: "SP1", Category: "普通赏"},
	{Sort: 28, Code: "SP", Category: "普通赏"},
	{Sort: 27, Code: "Last", Category: "Last赏"},
	{Sort: 26, Code: "A", Category: "普通赏"},
	{Sort: 25, Code: "B", Category: "普通赏"},
	{Sort: 24, Code: "C", Category: "普通赏"},
	{Sort: 23, Code: "D", Category: "普通赏"},
	{Sort: 22, Code: "E", Category: "普通赏"},
	{Sort: 21, Code: "F", Category: "普通赏"},
	{Sort: 20, Code: "G", Category: "普通赏"},
	{Sort: 19, Code: "H", Category: "普通赏"},
	{Sort: 18, Code: "I", Category: "普通赏"},
	{Sort: 17, Code: "J", Category: "普通赏"},
	{Sort: 16, Code: "K", Category: "普通赏"},
	{Sort: 15, Code: "L", Category: "普通赏"},
	{Sort: 14, Code: "M", Category: "普通赏"},
	{Sort: 13, Code: "N", Category: "普通赏"},
	{Sort: 12, Code: "O", Category: "普通赏"},
	{Sort: 11, Code: "P", Category: "普通赏"},
	{Sort: 10, Code: "Q", Category: "普通赏"},
	{Sort: 9, Code: "R", Category: "普通赏"},
	{Sort: 8, Code: "S", Category: "普通赏"},
	{Sort: 7, Code: "T", Category: "普通赏"},
	{Sort: 6, Code: "U", Category: "普通赏"},
	{Sort: 5, Code: "V", Category: "普通赏"},
	{Sort: 4, Code: "W", Category: "普通赏"},
	{Sort: 3, Code: "X", Category: "普通赏"},
	{Sort: 2, Code: "Y", Category: "普通赏"},
	{Sort: 1, Code: "Z", Category: "普通赏"},
}

func (l *ListPrizeGradesLogic) ListPrizeGrades() *types.PrizeGradeListResp {
	items := make([]types.PrizeGrade, len(defaultPrizeGrades))
	copy(items, defaultPrizeGrades)
	return &types.PrizeGradeListResp{Items: items}
}
