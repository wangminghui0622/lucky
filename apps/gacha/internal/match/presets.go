package match

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	matchpb "lucky/apps/gacha/match"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

const systemFacePresetID int64 = 1

type presetAppearanceRow struct {
	ID           int64  `gorm:"column:id"`
	Name         string `gorm:"column:name"`
	ImageURL     string `gorm:"column:image_url"`
	BackImageURL string `gorm:"column:back_image_url"`
	Status       int64  `gorm:"column:status"`
	Free         int64  `gorm:"column:free"`
}

type userFacePresetRow struct {
	ID            int64     `gorm:"column:id"`
	TenantID      int64     `gorm:"column:tenant_id"`
	UserID        int64     `gorm:"column:user_id"`
	Name          string    `gorm:"column:name"`
	ImageURLsJSON string    `gorm:"column:image_urls_json"`
	CoverImageURL string    `gorm:"column:cover_image_url"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

type presetSelectionRow struct {
	FacePresetID int64 `gorm:"column:face_preset_id"`
	BackPresetID int64 `gorm:"column:back_preset_id"`
}

func (s *Server) loadAppearancePresets(ctx context.Context, tenant, appearanceType int64, onlyEnabled bool) ([]presetAppearanceRow, error) {
	query := s.db.WithContext(ctx).Table("match_appearance_presets").
		Select("id, name, image_url, back_image_url, status, free").
		Where("tenant_id = ? AND appearance_type = ?", tenant, appearanceType)
	if onlyEnabled {
		query = query.Where("status = ?", MatchConfigEnabled)
	}
	var rows []presetAppearanceRow
	if err := query.Order("id ASC").Limit(200).Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取外观预设失败")
	}
	return rows, nil
}

func (s *Server) loadPresetSelection(ctx context.Context, tenant, userID int64) (presetSelectionRow, error) {
	var row presetSelectionRow
	if userID <= 0 {
		return row, nil
	}
	res := s.db.WithContext(ctx).Table("match_user_preset_selections").
		Select("face_preset_id, back_preset_id").
		Where("tenant_id = ? AND user_id = ?", tenant, userID).Limit(1).Find(&row)
	if res.Error != nil && res.Error != gorm.ErrRecordNotFound {
		return row, status.Error(codes.Internal, "读取外观选择失败")
	}
	return row, nil
}

func (s *Server) loadUserFacePresets(ctx context.Context, tenant, userID int64) ([]userFacePresetRow, error) {
	if userID <= 0 {
		return nil, nil
	}
	var rows []userFacePresetRow
	if err := s.db.WithContext(ctx).Table("match_face_presets").
		Select("id, tenant_id, user_id, name, image_urls_json, cover_image_url, created_at, updated_at").
		Where("tenant_id = ? AND user_id = ?", tenant, userID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取自定义面预设失败")
	}
	return rows, nil
}

func decodePresetURLs(raw string) []string {
	var urls []string
	if err := json.Unmarshal([]byte(raw), &urls); err != nil {
		return nil
	}
	out := make([]string, 0, len(urls))
	for _, value := range urls {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func userPresetToGroup(row userFacePresetRow, selectedFaceID int64) *matchpb.MemoryMatchFaceGroup {
	urls := decodePresetURLs(row.ImageURLsJSON)
	if len(urls) == 0 {
		return nil
	}
	cover := strings.TrimSpace(row.CoverImageURL)
	if cover == "" {
		cover = urls[0]
	}
	group := &matchpb.MemoryMatchFaceGroup{
		Id: row.ID, Name: row.Name, CoverImageUrl: cover,
		IsSystem: false, IsSystemInuse: false, IsSelfInuse: selectedFaceID == row.ID,
		Faces: make([]*matchpb.MemoryMatchFaceGroupFace, 0, len(urls)),
	}
	for i, url := range urls {
		group.Faces = append(group.Faces, &matchpb.MemoryMatchFaceGroupFace{
			PatternId: int32(i + 1), Name: row.Name, ImageUrl: url,
		})
	}
	return group
}

func (s *Server) ListMemoryMatchFaceGallery(ctx context.Context, _ *matchpb.ListMemoryMatchFaceGalleryRequest) (*matchpb.ListMemoryMatchFaceGalleryResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.loadAppearancePresets(ctx, tenant, MatchAppearanceFace, true)
	if err != nil {
		return nil, err
	}
	out := &matchpb.ListMemoryMatchFaceGalleryResponse{Items: make([]*matchpb.MemoryMatchFaceGalleryItem, 0, len(rows))}
	for _, row := range rows {
		url := strings.TrimSpace(row.ImageURL)
		if url == "" {
			continue
		}
		out.Items = append(out.Items, &matchpb.MemoryMatchFaceGalleryItem{Id: row.ID, ImageUrl: url})
	}
	out.Total = int64(len(out.Items))
	return out, nil
}

func (s *Server) ListMemoryMatchFaceGroups(ctx context.Context, in *matchpb.ListMemoryMatchFaceGroupsRequest) (*matchpb.ListMemoryMatchFaceGroupsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	selection, err := s.loadPresetSelection(ctx, tenant, in.UserId)
	if err != nil {
		return nil, err
	}
	selectedFaceID := selection.FacePresetID
	if selectedFaceID == 0 {
		selectedFaceID = systemFacePresetID
	}
	out := &matchpb.ListMemoryMatchFaceGroupsResponse{Items: []*matchpb.MemoryMatchFaceGroup{}}
	if in.Id == 0 || in.Id == systemFacePresetID {
		rows, err := s.loadAppearancePresets(ctx, tenant, MatchAppearanceFace, true)
		if err != nil {
			return nil, err
		}
		group := &matchpb.MemoryMatchFaceGroup{
			Id: systemFacePresetID, Name: "默认", IsSystem: true,
			SystemFaceId: systemFacePresetID, IsSystemInuse: selectedFaceID == systemFacePresetID,
			Faces: []*matchpb.MemoryMatchFaceGroupFace{},
		}
		for _, row := range rows {
			if row.Free != 1 {
				continue
			}
			if len(group.Faces) >= 9 {
				break
			}
			url := strings.TrimSpace(row.ImageURL)
			if url == "" {
				continue
			}
			if group.CoverImageUrl == "" {
				group.CoverImageUrl = url
			}
			group.Faces = append(group.Faces, &matchpb.MemoryMatchFaceGroupFace{
				PatternId: int32(len(group.Faces) + 1), Name: row.Name, ImageUrl: url,
			})
		}
		if len(group.Faces) > 0 {
			out.Items = append(out.Items, group)
		}
	}
	if in.UserId > 0 {
		rows, err := s.loadUserFacePresets(ctx, tenant, in.UserId)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if in.Id > 0 && in.Id != row.ID {
				continue
			}
			if group := userPresetToGroup(row, selectedFaceID); group != nil {
				out.Items = append(out.Items, group)
			}
		}
	}
	out.Total = int64(len(out.Items))
	return out, nil
}

func (s *Server) CreateMemoryMatchFacePreset(ctx context.Context, in *matchpb.CreateMemoryMatchFacePresetRequest) (*matchpb.CreateMemoryMatchFacePresetResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, errInvalid
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "预设名称不能为空")
	}
	if runes := []rune(name); len(runes) > 128 {
		name = string(runes[:128])
	}
	urls := make([]string, 0, 9)
	for _, raw := range in.ImageUrls {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if len(trimmed) > 512 {
			return nil, status.Error(codes.InvalidArgument, "图片地址过长")
		}
		urls = append(urls, trimmed)
	}
	if len(urls) != 9 {
		return nil, status.Error(codes.InvalidArgument, "需要选择9张图案")
	}
	raw, err := json.Marshal(urls)
	if err != nil {
		return nil, status.Error(codes.Internal, "保存预设失败")
	}
	now := time.Now()
	row := userFacePresetRow{
		TenantID: tenant, UserID: in.UserId, Name: name, ImageURLsJSON: string(raw),
		CoverImageURL: urls[0], CreatedAt: now, UpdatedAt: now,
	}
	if err := s.db.WithContext(ctx).Table("match_face_presets").Create(map[string]any{
		"tenant_id": row.TenantID, "user_id": row.UserID, "name": row.Name,
		"image_urls_json": row.ImageURLsJSON, "cover_image_url": row.CoverImageURL,
		"created_at": now, "updated_at": now,
	}).Error; err != nil {
		return nil, status.Error(codes.Internal, "保存预设失败")
	}
	var id int64
	if err := s.db.WithContext(ctx).Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil || id <= 0 {
		return nil, status.Error(codes.Internal, "保存预设失败")
	}
	row.ID = id
	return &matchpb.CreateMemoryMatchFacePresetResponse{Group: userPresetToGroup(row, 0)}, nil
}

func (s *Server) UseMemoryMatchFacePreset(ctx context.Context, in *matchpb.UseMemoryMatchFacePresetRequest) (*matchpb.UseMemoryMatchFacePresetResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || in.PresetId <= 0 {
		return nil, errInvalid
	}
	if in.PresetId != systemFacePresetID {
		var count int64
		if err := s.db.WithContext(ctx).Table("match_face_presets").
			Where("tenant_id = ? AND user_id = ? AND id = ?", tenant, in.UserId, in.PresetId).
			Count(&count).Error; err != nil {
			return nil, status.Error(codes.Internal, "切换外观失败")
		}
		if count == 0 {
			return nil, status.Error(codes.NotFound, "预设不存在")
		}
	}
	if err := s.db.WithContext(ctx).Exec(`INSERT INTO match_user_preset_selections
		(tenant_id, user_id, face_preset_id, back_preset_id, updated_at)
		VALUES (?, ?, ?, 0, NOW())
		ON DUPLICATE KEY UPDATE face_preset_id=VALUES(face_preset_id), updated_at=NOW()`,
		tenant, in.UserId, in.PresetId).Error; err != nil {
		return nil, status.Error(codes.Internal, "切换外观失败")
	}
	return &matchpb.UseMemoryMatchFacePresetResponse{Updated: true}, nil
}

func (s *Server) DeleteMemoryMatchFacePreset(ctx context.Context, in *matchpb.DeleteMemoryMatchFacePresetRequest) (*matchpb.DeleteMemoryMatchFacePresetResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || in.PresetId <= 0 {
		return nil, errInvalid
	}
	if in.PresetId == systemFacePresetID {
		return nil, status.Error(codes.InvalidArgument, "系统预设不可删除")
	}
	selection, err := s.loadPresetSelection(ctx, tenant, in.UserId)
	if err != nil {
		return nil, err
	}
	if selection.FacePresetID == in.PresetId {
		return nil, status.Error(codes.FailedPrecondition, "使用中的预设不可删除")
	}
	res := s.db.WithContext(ctx).Exec(`DELETE FROM match_face_presets WHERE tenant_id = ? AND user_id = ? AND id = ?`,
		tenant, in.UserId, in.PresetId)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, "删除预设失败")
	}
	return &matchpb.DeleteMemoryMatchFacePresetResponse{Deleted: res.RowsAffected > 0}, nil
}

func (s *Server) ListMemoryMatchBackPresets(ctx context.Context, in *matchpb.ListMemoryMatchBackPresetsRequest) (*matchpb.ListMemoryMatchBackPresetsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.loadAppearancePresets(ctx, tenant, MatchAppearanceBack, true)
	if err != nil {
		return nil, err
	}
	selection, err := s.loadPresetSelection(ctx, tenant, in.UserId)
	if err != nil {
		return nil, err
	}
	selectedID := selection.BackPresetID
	if selectedID == 0 && len(rows) > 0 {
		selectedID = rows[0].ID
	}
	out := &matchpb.ListMemoryMatchBackPresetsResponse{Items: make([]*matchpb.MemoryMatchBackPresetItem, 0, len(rows))}
	for i, row := range rows {
		out.Items = append(out.Items, &matchpb.MemoryMatchBackPresetItem{
			Id: row.ID, Name: row.Name, ImageUrl: row.ImageURL, BackImageUrl: row.BackImageURL,
			IsDefault: i == 0, IsInuse: row.ID == selectedID,
		})
	}
	out.Total = int64(len(out.Items))
	return out, nil
}

func (s *Server) UseMemoryMatchBackPreset(ctx context.Context, in *matchpb.UseMemoryMatchBackPresetRequest) (*matchpb.UseMemoryMatchBackPresetResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 || in.BackId <= 0 {
		return nil, errInvalid
	}
	var count int64
	if err := s.db.WithContext(ctx).Table("match_appearance_presets").
		Where("tenant_id = ? AND id = ? AND appearance_type = ? AND status = ?",
			tenant, in.BackId, MatchAppearanceBack, MatchConfigEnabled).
		Count(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "切换背预设失败")
	}
	if count == 0 {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("背预设 %d 不存在", in.BackId))
	}
	if err := s.db.WithContext(ctx).Exec(`INSERT INTO match_user_preset_selections
		(tenant_id, user_id, face_preset_id, back_preset_id, updated_at)
		VALUES (?, ?, 0, ?, NOW())
		ON DUPLICATE KEY UPDATE back_preset_id=VALUES(back_preset_id), updated_at=NOW()`,
		tenant, in.UserId, in.BackId).Error; err != nil {
		return nil, status.Error(codes.Internal, "切换背预设失败")
	}
	return &matchpb.UseMemoryMatchBackPresetResponse{Updated: true}, nil
}
