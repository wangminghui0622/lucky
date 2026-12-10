package match

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	matchpb "lucky/apps/gacha/match"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type globalRuleRow struct {
	ID                   int64     `gorm:"column:id;primaryKey"`
	TenantID             int64     `gorm:"column:tenant_id"`
	Name                 string    `gorm:"column:name"`
	PairProbabilityMode  int64     `gorm:"column:pair_probability_mode"`
	InitialHandCount     int64     `gorm:"column:initial_hand_count"`
	PairSize             int64     `gorm:"column:pair_size"`
	ReplenishCount       int64     `gorm:"column:replenish_count"`
	SecondDestinyEnabled int64     `gorm:"column:second_destiny_enabled"`
	DestinyDoubleEnabled int64     `gorm:"column:destiny_double_enabled"`
	DestinyIncome        int64     `gorm:"column:destiny_income"`
	DoubleDestinyBuff    int64     `gorm:"column:double_destiny_buff"`
	DestinyReplenishCost int64     `gorm:"column:destiny_replenish_cost"`
	ResumeEnabled        int64     `gorm:"column:resume_enabled"`
	HostModeEnabled      int64     `gorm:"column:host_mode_enabled"`
	HostMinPairs         int64     `gorm:"column:host_min_pairs"` // 历史字段：旧冠军模型，吉王不再使用
	HostShareBps         int64     `gorm:"column:host_share_bps"` // 历史字段：旧冠军模型，吉王不再使用
	RevenueBase          int64     `gorm:"column:revenue_base"`
	LedgerType           int64     `gorm:"column:ledger_type"`
	Status               int64     `gorm:"column:status"`
	CreatedAt            time.Time `gorm:"column:created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at"`
}

func (globalRuleRow) TableName() string { return "match_global_rules" }

type deckTemplateRow struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	Name       string    `gorm:"column:name"`
	Status     int64     `gorm:"column:status"`
	TotalCards int64     `gorm:"column:total_cards"`
	Weight     int64     `gorm:"column:weight"`
	ConfigJSON string    `gorm:"column:config_json"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (deckTemplateRow) TableName() string { return "match_deck_templates" }

type appearanceItemRow struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	TenantID       int64     `gorm:"column:tenant_id"`
	AppearanceType int64     `gorm:"column:appearance_type"`
	Name           string    `gorm:"column:name"`
	ImageURL       string    `gorm:"column:image_url"`
	BackImageURL   string    `gorm:"column:back_image_url"`
	Status         int64     `gorm:"column:status"`
	Free           int64     `gorm:"column:free"`
	ExchangePoints string    `gorm:"column:exchange_points"`
	FunctionType   string    `gorm:"column:function_type"`
	FunctionConfig string    `gorm:"column:function_config"`
	Weight         int64     `gorm:"column:weight"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (appearanceItemRow) TableName() string { return "match_appearance_presets" }

func adminTenant(ctx context.Context) (int64, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return tenant, nil
}

func timeString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func defaultGlobalRule(tenant int64) *globalRuleRow {
	now := time.Now()
	return &globalRuleRow{
		TenantID: tenant, Name: "默认全局规则", PairProbabilityMode: 0,
		InitialHandCount: 9, PairSize: 2, ReplenishCount: 1,
		SecondDestinyEnabled: 1, DestinyDoubleEnabled: 1, DestinyIncome: 1,
		DoubleDestinyBuff: 1, DestinyReplenishCost: 1, ResumeEnabled: 1,
		// HostMinPairs/HostShareBps 仅为兼容旧后台表单保留，不参与吉王结算。
		HostModeEnabled: 1, HostMinPairs: 6, HostShareBps: 50,
		RevenueBase: 1, LedgerType: 0, Status: MatchConfigEnabled, CreatedAt: now, UpdatedAt: now,
	}
}

func (s *Server) ensureGlobalRule(ctx context.Context, tenant int64) (*globalRuleRow, error) {
	var row globalRuleRow
	err := s.db.WithContext(ctx).Where("tenant_id = ?", tenant).Order("id ASC").First(&row).Error
	if err == nil {
		return &row, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	row = *defaultGlobalRule(tenant)
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Server) GetMemoryMatchGlobalRules(ctx context.Context, _ *matchpb.GetMemoryMatchGlobalRulesRequest) (*matchpb.GetMemoryMatchGlobalRulesResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.ensureGlobalRule(ctx, tenant)
	if err != nil {
		return nil, status.Error(codes.Internal, "读取对对碰全局规则失败")
	}
	return &matchpb.GetMemoryMatchGlobalRulesResponse{Rules: globalRuleProto(row)}, nil
}

func (s *Server) SaveMemoryMatchGlobalRules(ctx context.Context, in *matchpb.SaveMemoryMatchGlobalRulesRequest) (*matchpb.SaveMemoryMatchGlobalRulesResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	rules := in.GetRules()
	if err := validateGlobalRules(rules); err != nil {
		return nil, err
	}
	row, err := s.ensureGlobalRule(ctx, tenant)
	if err != nil {
		return nil, status.Error(codes.Internal, "读取对对碰全局规则失败")
	}
	row.Name = strings.TrimSpace(rules.Name)
	row.PairProbabilityMode = rules.PairProbabilityMode
	row.InitialHandCount = rules.InitialHandCount
	row.PairSize = rules.PairSize
	row.ReplenishCount = rules.ReplenishCount
	row.SecondDestinyEnabled = rules.SecondDestinyEnabled
	row.DestinyDoubleEnabled = rules.DestinyDoubleEnabled
	row.DestinyIncome = rules.DestinyIncome
	row.DoubleDestinyBuff = rules.DoubleDestinyBuff
	row.DestinyReplenishCost = rules.DestinyReplenishCost
	row.ResumeEnabled = rules.ResumeEnabled
	row.HostModeEnabled = rules.HostModeEnabled
	row.HostMinPairs = rules.HostMinPairs
	row.HostShareBps = rules.HostShareBps
	row.RevenueBase = rules.RevenueBase
	row.LedgerType = rules.LedgerType
	row.Status = rules.Status
	row.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return nil, status.Error(codes.Internal, "保存对对碰全局规则失败")
	}
	return &matchpb.SaveMemoryMatchGlobalRulesResponse{Rules: globalRuleProto(row)}, nil
}

func (s *Server) ListMemoryMatchDeckTemplates(ctx context.Context, in *matchpb.ListMemoryMatchDeckTemplatesRequest) (*matchpb.ListMemoryMatchDeckTemplatesResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize := adminPage(in.Page, in.PageSize)
	query := s.db.WithContext(ctx).Model(&deckTemplateRow{}).Where("tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if in.Status >= 0 {
		query = query.Where("status = ?", in.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取牌堆模板失败")
	}
	var rows []deckTemplateRow
	if err := query.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取牌堆模板失败")
	}
	out := &matchpb.ListMemoryMatchDeckTemplatesResponse{Total: total, Items: make([]*matchpb.MemoryMatchDeckTemplate, 0, len(rows))}
	for i := range rows {
		out.Items = append(out.Items, deckTemplateProto(&rows[i]))
	}
	return out, nil
}

func (s *Server) SaveMemoryMatchDeckTemplate(ctx context.Context, in *matchpb.SaveMemoryMatchDeckTemplateRequest) (*matchpb.SaveMemoryMatchDeckTemplateResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	item := in.GetTemplate()
	if err := validateDeckTemplate(item); err != nil {
		return nil, err
	}
	row := &deckTemplateRow{
		ID: item.Id, TenantID: tenant, Name: strings.TrimSpace(item.Name), Status: item.Status,
		TotalCards: item.TotalCards, Weight: item.Weight, ConfigJSON: item.ConfigJson,
	}
	if row.ConfigJSON == "" {
		row.ConfigJSON = "{}"
	}
	now := time.Now()
	if row.ID == 0 {
		row.CreatedAt, row.UpdatedAt = now, now
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, status.Error(codes.Internal, "保存牌堆模板失败")
		}
	} else {
		var old deckTemplateRow
		if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, row.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, status.Error(codes.NotFound, "牌堆模板不存在")
			}
			return nil, status.Error(codes.Internal, "读取牌堆模板失败")
		}
		row.CreatedAt = old.CreatedAt
		row.UpdatedAt = now
		if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
			return nil, status.Error(codes.Internal, "保存牌堆模板失败")
		}
	}
	return &matchpb.SaveMemoryMatchDeckTemplateResponse{Template: deckTemplateProto(row)}, nil
}

func (s *Server) DeleteMemoryMatchDeckTemplate(ctx context.Context, in *matchpb.DeleteMemoryMatchDeckTemplateRequest) (*matchpb.DeleteMemoryMatchDeckTemplateResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, in.Id).Delete(&deckTemplateRow{})
	if res.Error != nil {
		return nil, status.Error(codes.Internal, "删除牌堆模板失败")
	}
	return &matchpb.DeleteMemoryMatchDeckTemplateResponse{Deleted: res.RowsAffected > 0}, nil
}

func (s *Server) ListMemoryMatchAppearances(ctx context.Context, in *matchpb.ListMemoryMatchAppearancesRequest) (*matchpb.ListMemoryMatchAppearancesResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize := adminPage(in.Page, in.PageSize)
	query := s.db.WithContext(ctx).Model(&appearanceItemRow{}).Where("tenant_id = ?", tenant)
	if in.Type >= 0 {
		query = query.Where("appearance_type = ?", in.Type)
	}
	if in.Status >= 0 {
		query = query.Where("status = ?", in.Status)
	}
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取外观池失败")
	}
	var rows []appearanceItemRow
	if err := query.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取外观池失败")
	}
	out := &matchpb.ListMemoryMatchAppearancesResponse{Total: total, Items: make([]*matchpb.MemoryMatchAppearanceItem, 0, len(rows))}
	for i := range rows {
		out.Items = append(out.Items, appearanceItemProto(&rows[i]))
	}
	return out, nil
}

func (s *Server) SaveMemoryMatchAppearance(ctx context.Context, in *matchpb.SaveMemoryMatchAppearanceRequest) (*matchpb.SaveMemoryMatchAppearanceResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	item := in.GetItem()
	if err := validateAppearance(item); err != nil {
		return nil, err
	}
	points := strings.TrimSpace(item.ExchangePoints)
	if points == "" {
		points = "0.00"
	}
	row := &appearanceItemRow{
		ID: item.Id, TenantID: tenant, AppearanceType: item.Type, Name: strings.TrimSpace(item.Name),
		ImageURL: item.ImageUrl, BackImageURL: item.BackImageUrl, Status: item.Status, Free: item.Free,
		ExchangePoints: points, FunctionType: item.FunctionType, FunctionConfig: item.FunctionConfig,
		Weight: item.Weight,
	}
	now := time.Now()
	if row.ID == 0 {
		row.CreatedAt, row.UpdatedAt = now, now
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, status.Error(codes.Internal, "保存外观失败")
		}
	} else {
		var old appearanceItemRow
		if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, row.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, status.Error(codes.NotFound, "外观不存在")
			}
			return nil, status.Error(codes.Internal, "读取外观失败")
		}
		row.CreatedAt = old.CreatedAt
		row.UpdatedAt = now
		if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
			return nil, status.Error(codes.Internal, "保存外观失败")
		}
	}
	return &matchpb.SaveMemoryMatchAppearanceResponse{Item: appearanceItemProto(row)}, nil
}

func (s *Server) DeleteMemoryMatchAppearance(ctx context.Context, in *matchpb.DeleteMemoryMatchAppearanceRequest) (*matchpb.DeleteMemoryMatchAppearanceResponse, error) {
	tenant, err := adminTenant(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, in.Id).Delete(&appearanceItemRow{})
	if res.Error != nil {
		return nil, status.Error(codes.Internal, "删除外观失败")
	}
	return &matchpb.DeleteMemoryMatchAppearanceResponse{Deleted: res.RowsAffected > 0}, nil
}

func adminPage(page, pageSize int64) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return int(page), int(pageSize)
}

func globalRuleProto(row *globalRuleRow) *matchpb.MemoryMatchGlobalRules {
	if row == nil {
		return nil
	}
	return &matchpb.MemoryMatchGlobalRules{
		Id: row.ID, Name: row.Name, PairProbabilityMode: row.PairProbabilityMode,
		InitialHandCount: row.InitialHandCount, PairSize: row.PairSize, ReplenishCount: row.ReplenishCount,
		SecondDestinyEnabled: row.SecondDestinyEnabled, DestinyDoubleEnabled: row.DestinyDoubleEnabled,
		DestinyIncome: row.DestinyIncome, DoubleDestinyBuff: row.DoubleDestinyBuff,
		DestinyReplenishCost: row.DestinyReplenishCost, ResumeEnabled: row.ResumeEnabled,
		HostModeEnabled: row.HostModeEnabled, HostMinPairs: row.HostMinPairs, HostShareBps: row.HostShareBps,
		RevenueBase: row.RevenueBase, LedgerType: row.LedgerType, Status: row.Status,
		CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
	}
}

func deckTemplateProto(row *deckTemplateRow) *matchpb.MemoryMatchDeckTemplate {
	if row == nil {
		return nil
	}
	return &matchpb.MemoryMatchDeckTemplate{
		Id: row.ID, Name: row.Name, Status: row.Status, TotalCards: row.TotalCards,
		Weight: row.Weight, ConfigJson: row.ConfigJSON,
		CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
	}
}

func appearanceItemProto(row *appearanceItemRow) *matchpb.MemoryMatchAppearanceItem {
	if row == nil {
		return nil
	}
	return &matchpb.MemoryMatchAppearanceItem{
		Id: row.ID, Type: row.AppearanceType, Name: row.Name, ImageUrl: row.ImageURL,
		BackImageUrl: row.BackImageURL, Status: row.Status, Free: row.Free,
		ExchangePoints: row.ExchangePoints, FunctionType: row.FunctionType,
		FunctionConfig: row.FunctionConfig, Weight: row.Weight,
		CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
	}
}

func validateGlobalRules(in *matchpb.MemoryMatchGlobalRules) error {
	if in == nil {
		return status.Error(codes.InvalidArgument, "规则不能为空")
	}
	if strings.TrimSpace(in.Name) == "" {
		return status.Error(codes.InvalidArgument, "规则名称不能为空")
	}
	switch {
	case in.PairProbabilityMode != 0 && in.PairProbabilityMode != 1:
		return status.Error(codes.InvalidArgument, "碰数概率模式只能是 0 或 1")
	case in.InitialHandCount < 1 || in.InitialHandCount > 9:
		return status.Error(codes.InvalidArgument, "初始手牌数必须在 1-9 之间")
	case in.PairSize < 2 || in.PairSize > 6:
		return status.Error(codes.InvalidArgument, "几张成碰必须在 2-6 之间")
	case in.ReplenishCount < 0 || in.ReplenishCount > 54:
		return status.Error(codes.InvalidArgument, "碰后补牌数必须在 0-54 之间")
	case in.HostShareBps < 0 || in.HostShareBps > 10000:
		return status.Error(codes.InvalidArgument, "播主收益万分比必须在 0-10000 之间")
	case in.Status != MatchConfigDisabled && in.Status != MatchConfigEnabled:
		return status.Error(codes.InvalidArgument, "状态只能是 0 或 1")
	case in.DestinyIncome < 0 || in.DoubleDestinyBuff < 0 || in.DestinyReplenishCost < 0:
		return status.Error(codes.InvalidArgument, "天命收益/消耗不能为负")
	}
	for _, value := range []int64{in.SecondDestinyEnabled, in.DestinyDoubleEnabled, in.ResumeEnabled, in.HostModeEnabled} {
		if value != 0 && value != 1 {
			return status.Error(codes.InvalidArgument, "开关字段只能是 0 或 1")
		}
	}
	return nil
}

func validateDeckTemplate(in *matchpb.MemoryMatchDeckTemplate) error {
	if in == nil {
		return status.Error(codes.InvalidArgument, "牌堆不能为空")
	}
	if strings.TrimSpace(in.Name) == "" {
		return status.Error(codes.InvalidArgument, "牌堆名称不能为空")
	}
	if in.Status != MatchConfigDisabled && in.Status != MatchConfigEnabled {
		return status.Error(codes.InvalidArgument, "状态只能是 0 或 1")
	}
	if in.TotalCards < 1 || in.TotalCards > 54 {
		return status.Error(codes.InvalidArgument, "总牌数必须在 1-54 之间")
	}
	if in.Weight < 0 {
		return status.Error(codes.InvalidArgument, "权重不能为负")
	}
	if config := strings.TrimSpace(in.ConfigJson); config != "" && !json.Valid([]byte(config)) {
		return status.Error(codes.InvalidArgument, "牌堆扩展配置不是合法 JSON")
	}
	return nil
}

func validateAppearance(in *matchpb.MemoryMatchAppearanceItem) error {
	if in == nil {
		return status.Error(codes.InvalidArgument, "外观不能为空")
	}
	if in.Type != MatchAppearanceFace && in.Type != MatchAppearanceBack {
		return status.Error(codes.InvalidArgument, "外观类型只能是 1（卡面）或 2（卡背）")
	}
	if strings.TrimSpace(in.Name) == "" {
		return status.Error(codes.InvalidArgument, "外观名称不能为空")
	}
	if in.Status != MatchConfigDisabled && in.Status != MatchConfigEnabled {
		return status.Error(codes.InvalidArgument, "状态只能是 0 或 1")
	}
	if in.Free != 0 && in.Free != 1 {
		return status.Error(codes.InvalidArgument, "免费标记只能是 0 或 1")
	}
	if in.Weight < 0 {
		return status.Error(codes.InvalidArgument, "权重不能为负")
	}
	if points := strings.TrimSpace(in.ExchangePoints); points != "" {
		value, err := strconv.ParseFloat(points, 64)
		if err != nil || value < 0 {
			return status.Error(codes.InvalidArgument, "兑换积分必须是非负数字")
		}
	}
	return nil
}
