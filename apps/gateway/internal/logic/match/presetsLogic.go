package match

import (
	matchpb "lucky/apps/gacha/match"
	"lucky/apps/gateway/internal/types"
)

func toMatchFaceGroup(item *matchpb.MemoryMatchFaceGroup) types.MatchFaceGroup {
	if item == nil {
		return types.MatchFaceGroup{}
	}
	out := types.MatchFaceGroup{
		Id: item.Id, Name: item.Name, CoverImageUrl: item.CoverImageUrl,
		SystemFaceId: item.SystemFaceId, IsSystem: item.IsSystem,
		IsSystemInuse: item.IsSystemInuse, IsSelfInuse: item.IsSelfInuse,
		Faces: make([]types.MatchFaceGroupFace, 0, len(item.Faces)),
	}
	for _, face := range item.Faces {
		if face == nil {
			continue
		}
		out.Faces = append(out.Faces, types.MatchFaceGroupFace{
			PatternId: face.PatternId, Name: face.Name, ImageUrl: face.ImageUrl,
		})
	}
	return out
}

func (l *MatchLogic) FaceGallery() (*types.MatchFaceGalleryResp, error) {
	reply, err := l.svcCtx.MatchRpc.ListMemoryMatchFaceGallery(l.ctx, &matchpb.ListMemoryMatchFaceGalleryRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.MatchFaceGalleryResp{
		Items: make([]types.MatchFaceGalleryItem, 0, len(reply.Items)),
		Total: reply.Total,
	}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, types.MatchFaceGalleryItem{Id: item.Id, ImageUrl: item.ImageUrl})
	}
	return out, nil
}

func (l *MatchLogic) FaceGroups(req *types.MatchFaceGroupQueryReq) (*types.MatchFaceGroupsResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.ListMemoryMatchFaceGroups(l.ctx, &matchpb.ListMemoryMatchFaceGroupsRequest{
		Id: req.Id, UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	out := &types.MatchFaceGroupsResp{
		Items: make([]types.MatchFaceGroup, 0, len(reply.Items)),
		Total: reply.Total,
	}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, toMatchFaceGroup(item))
	}
	return out, nil
}

func (l *MatchLogic) CreateFacePreset(req *types.MatchCreateFacePresetReq) (*types.MatchFaceGroup, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.CreateMemoryMatchFacePreset(l.ctx, &matchpb.CreateMemoryMatchFacePresetRequest{
		UserId: userID, Name: req.Name, ImageUrls: req.ImageUrls,
	})
	if err != nil {
		return nil, err
	}
	out := toMatchFaceGroup(reply.Group)
	return &out, nil
}

func (l *MatchLogic) UseFacePreset(presetID int64) (*types.MatchUpdatedResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.UseMemoryMatchFacePreset(l.ctx, &matchpb.UseMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: presetID,
	})
	if err != nil {
		return nil, err
	}
	return &types.MatchUpdatedResp{Updated: reply.Updated}, nil
}

func (l *MatchLogic) DeleteFacePreset(presetID int64) (*types.MatchDeletedResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.DeleteMemoryMatchFacePreset(l.ctx, &matchpb.DeleteMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: presetID,
	})
	if err != nil {
		return nil, err
	}
	return &types.MatchDeletedResp{Deleted: reply.Deleted}, nil
}

func (l *MatchLogic) BackPresets() (*types.MatchBackPresetsResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.ListMemoryMatchBackPresets(l.ctx, &matchpb.ListMemoryMatchBackPresetsRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.MatchBackPresetsResp{
		Items: make([]types.MatchBackPresetItem, 0, len(reply.Items)),
		Total: reply.Total,
	}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, types.MatchBackPresetItem{
			Id: item.Id, Name: item.Name, ImageUrl: item.ImageUrl, BackImageUrl: item.BackImageUrl,
			IsDefault: item.IsDefault, IsInuse: item.IsInuse,
		})
	}
	return out, nil
}

func (l *MatchLogic) UseBackPreset(backID int64) (*types.MatchUpdatedResp, error) {
	userID, err := matchUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.MatchRpc.UseMemoryMatchBackPreset(l.ctx, &matchpb.UseMemoryMatchBackPresetRequest{
		UserId: userID, BackId: backID,
	})
	if err != nil {
		return nil, err
	}
	return &types.MatchUpdatedResp{Updated: reply.Updated}, nil
}
