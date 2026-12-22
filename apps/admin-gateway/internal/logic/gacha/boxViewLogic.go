package gacha

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"
	"lucky/pkg/utils/pagination"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BoxViewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBoxViewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BoxViewLogic {
	return &BoxViewLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func prizeProbability(weight, total int32) string {
	if total <= 0 || weight <= 0 {
		return "0.00%"
	}
	return strconv.FormatFloat(float64(weight)*100/float64(total), 'f', 2, 64) + "%"
}

func (l *BoxViewLogic) GetBoxView(boxID int64) (*types.BoxDetail, error) {
	if boxID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "boxId required")
	}
	resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gachapb.GetPoolRequest{PoolId: boxID})
	if err != nil {
		return nil, err
	}
	pool := resp.Pool
	if pool == nil {
		return nil, status.Error(codes.NotFound, "box not found")
	}
	var cfg struct {
		Description string `json:"description"`
		CoverImage  string `json:"coverImage"`
	}
	if raw := strings.TrimSpace(pool.ConfigJson); raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	var totalWeight int32
	for _, prize := range pool.Prizes {
		if prize != nil && prize.Weight > 0 {
			totalWeight += prize.Weight
		}
	}
	out := &types.BoxDetail{
		BoxId:       strconv.FormatInt(pool.Id, 10),
		BoxName:     pool.Name,
		Price:       strconv.FormatFloat(float64(pool.PriceFen)/100, 'f', 2, 64),
		Description: cfg.Description,
		SoldOut:     pool.RemainingTickets <= 0 || poolStatusName(pool.Status) == "SOLD_OUT",
		Entries:     make([]types.BoxDetailEntry, 0, len(pool.Prizes)),
	}
	for _, prize := range pool.Prizes {
		if prize == nil {
			continue
		}
		out.Entries = append(out.Entries, types.BoxDetailEntry{
			EntryId:     strconv.FormatInt(int64(prize.PrizeIndex), 10),
			Name:        prize.Name,
			Weight:      prize.Weight,
			Quantity:    prize.Quantity,
			Remaining:   prize.Remaining,
			IsPrize:     prizeKindName(prize.PrizeKind) != "NONE",
			Probability: prizeProbability(prize.Weight, totalWeight),
		})
	}
	return out, nil
}

func (l *BoxViewLogic) GetPoolVersion(poolID int64, version string) (*types.PoolVersionView, error) {
	detail, err := l.GetBoxView(poolID)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gachapb.GetPoolRequest{PoolId: poolID})
	if err != nil {
		return nil, err
	}
	pool := resp.Pool
	if pool == nil {
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	if strings.TrimSpace(version) == "" {
		version = strconv.FormatInt(int64(pool.Version), 10)
	}
	return &types.PoolVersionView{
		PoolId: detail.BoxId, Version: version, Status: poolStatusName(pool.Status),
		BoxName: pool.Name, Price: detail.Price, Description: detail.Description,
		Entries: detail.Entries, PublishedAtUnixMillis: strconv.FormatInt(pool.PublishedAt*1000, 10),
	}, nil
}

type BoxListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBoxListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BoxListLogic {
	return &BoxListLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

type boxPoolSummary struct {
	PoolId                string `json:"poolId"`
	Version               string `json:"version"`
	Status                string `json:"status"`
	BoxName               string `json:"boxName"`
	Price                 string `json:"price"`
	ConfigHash            string `json:"configHash"`
	PublishedAtUnixMillis string `json:"publishedAtUnixMillis"`
	UpdatedAtUnixMillis   string `json:"updatedAtUnixMillis"`
}

type boxPoolListResp struct {
	Items []boxPoolSummary `json:"items"`
	Total string           `json:"total"`
}

func (l *BoxListLogic) ListBoxPools(page, pageSize int, keyword string) (*boxPoolListResp, error) {
	page, pageSize = pagination.NormalizeInt(page, pageSize, 20)
	resp, err := l.svcCtx.GachaRpc.ListAdminPools(l.ctx, &gachapb.ListAdminPoolsRequest{
		PageSize: 100, PageToken: pageToken(page, pageSize),
	})
	if err != nil {
		return nil, err
	}
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	items := make([]boxPoolSummary, 0, len(resp.Pools))
	for _, pool := range resp.Pools {
		if pool == nil {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(pool.Name), keyword) {
			continue
		}
		items = append(items, boxPoolSummary{
			PoolId: strconv.FormatInt(pool.Id, 10), Version: strconv.FormatInt(int64(pool.Version), 10),
			Status: poolStatusName(pool.Status), BoxName: pool.Name,
			Price:                 strconv.FormatFloat(float64(pool.PriceFen)/100, 'f', 2, 64),
			PublishedAtUnixMillis: strconv.FormatInt(pool.PublishedAt*1000, 10),
			UpdatedAtUnixMillis:   strconv.FormatInt(pool.UpdatedAt*1000, 10),
		})
	}
	return &boxPoolListResp{Items: items, Total: strconv.Itoa(len(items))}, nil
}

type AssignLuckyGashaponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAssignLuckyGashaponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssignLuckyGashaponLogic {
	return &AssignLuckyGashaponLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AssignLuckyGashaponLogic) Assign(req *types.BoxLuckyAssignReq) (*types.BoxLuckyAssignResp, error) {
	if req.ConfigId <= 0 || req.PrizeIndex <= 0 {
		return nil, status.Error(codes.InvalidArgument, "configId and prizeIndex are required")
	}
	userID, err := strconv.ParseInt(strings.TrimSpace(req.UserId), 10, 64)
	if err != nil || userID < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid userId")
	}
	if _, err := l.svcCtx.GachaRpc.AssignLuckyUser(l.ctx, &gachapb.AssignLuckyUserRequest{
		PoolId: req.ConfigId, PrizeIndex: req.PrizeIndex, UserId: userID,
	}); err != nil {
		return nil, err
	}
	return &types.BoxLuckyAssignResp{Status: "ok"}, nil
}
