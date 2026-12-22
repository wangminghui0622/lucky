package match

import (
	"fmt"
	"testing"
	"time"

	matchpb "lucky/apps/gacha/match"
)

func TestMemoryMatchFacePresetsAndBackSelection(t *testing.T) {
	s := testMatchServer(t)
	ctx := matchCtx()
	now := time.Now().UnixNano()
	userID := int64(920001)
	namePrefix := fmt.Sprintf("preset-test-%d", now)

	var faceIDs, backIDs []int64
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM match_face_presets WHERE tenant_id=1 AND user_id=?`, userID).Error
		_ = s.db.Exec(`DELETE FROM match_user_preset_selections WHERE tenant_id=1 AND user_id=?`, userID).Error
		for _, id := range append(append([]int64{}, faceIDs...), backIDs...) {
			_ = s.db.Exec(`DELETE FROM match_appearance_presets WHERE tenant_id=1 AND id=?`, id).Error
		}
	})

	urls := make([]string, 0, 9)
	for i := 1; i <= 9; i++ {
		var id int64
		if err := s.db.Exec(`INSERT INTO match_appearance_presets
			(tenant_id, appearance_type, name, image_url, back_image_url, status, free)
			VALUES (1, ?, ?, ?, '', 1, 1)`,
			MatchAppearanceFace, fmt.Sprintf("%s-face-%d", namePrefix, i),
			fmt.Sprintf("https://example.com/face-%d.png", i)).Error; err != nil {
			t.Fatalf("seed face preset: %v", err)
		}
		if err := s.db.Raw(`SELECT MAX(id) FROM match_appearance_presets WHERE tenant_id=1`).Scan(&id).Error; err != nil {
			t.Fatalf("load face preset id: %v", err)
		}
		faceIDs = append(faceIDs, id)
		urls = append(urls, fmt.Sprintf("https://example.com/face-%d.png", i))
	}
	for i := 1; i <= 2; i++ {
		if err := s.db.Exec(`INSERT INTO match_appearance_presets
			(tenant_id, appearance_type, name, image_url, back_image_url, status, free)
			VALUES (1, ?, ?, ?, ?, 1, 1)`,
			MatchAppearanceBack, fmt.Sprintf("%s-back-%d", namePrefix, i),
			fmt.Sprintf("https://example.com/back-%d.png", i), fmt.Sprintf("https://example.com/bg-%d.png", i)).Error; err != nil {
			t.Fatalf("seed back preset: %v", err)
		}
		var id int64
		if err := s.db.Raw(`SELECT MAX(id) FROM match_appearance_presets WHERE tenant_id=1`).Scan(&id).Error; err != nil {
			t.Fatalf("load back preset id: %v", err)
		}
		backIDs = append(backIDs, id)
	}

	gallery, err := s.ListMemoryMatchFaceGallery(ctx, &matchpb.ListMemoryMatchFaceGalleryRequest{})
	if err != nil || len(gallery.Items) < 9 {
		t.Fatalf("face gallery: err=%v items=%d", err, len(gallery.Items))
	}

	created, err := s.CreateMemoryMatchFacePreset(ctx, &matchpb.CreateMemoryMatchFacePresetRequest{
		UserId: userID, Name: namePrefix, ImageUrls: urls,
	})
	if err != nil {
		t.Fatalf("create face preset: %v", err)
	}
	if created.Group == nil || created.Group.Id < 100000001 || len(created.Group.Faces) != 9 {
		t.Fatalf("unexpected created group: %+v", created.Group)
	}
	presetID := created.Group.Id

	groups, err := s.ListMemoryMatchFaceGroups(ctx, &matchpb.ListMemoryMatchFaceGroupsRequest{UserId: userID})
	if err != nil {
		t.Fatalf("list face groups: %v", err)
	}
	var systemGroup, userGroup *matchpb.MemoryMatchFaceGroup
	for _, group := range groups.Items {
		if group.IsSystem {
			systemGroup = group
		} else if group.Id == presetID {
			userGroup = group
		}
	}
	if systemGroup == nil || userGroup == nil || !systemGroup.IsSystemInuse || len(userGroup.Faces) != 9 {
		t.Fatalf("unexpected face groups: %+v", groups.Items)
	}

	if _, err := s.UseMemoryMatchFacePreset(ctx, &matchpb.UseMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: presetID,
	}); err != nil {
		t.Fatalf("use face preset: %v", err)
	}
	appearance, err := s.GetAppearance(ctx, &matchpb.GetAppearanceRequest{UserId: userID, PoolId: 999999})
	if err != nil {
		t.Fatalf("get appearance: %v", err)
	}
	if appearance.Appearance == nil || appearance.Appearance.FacePresetId != presetID {
		t.Fatalf("appearance should fallback to selection: %+v", appearance.Appearance)
	}
	if _, err := s.DeleteMemoryMatchFacePreset(ctx, &matchpb.DeleteMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: presetID,
	}); err == nil {
		t.Fatalf("deleting in-use preset should fail")
	}
	if _, err := s.UseMemoryMatchFacePreset(ctx, &matchpb.UseMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: systemFacePresetID,
	}); err != nil {
		t.Fatalf("switch to system preset: %v", err)
	}
	deleted, err := s.DeleteMemoryMatchFacePreset(ctx, &matchpb.DeleteMemoryMatchFacePresetRequest{
		UserId: userID, PresetId: presetID,
	})
	if err != nil || !deleted.Deleted {
		t.Fatalf("delete preset: err=%v deleted=%+v", err, deleted)
	}

	backs, err := s.ListMemoryMatchBackPresets(ctx, &matchpb.ListMemoryMatchBackPresetsRequest{UserId: userID})
	if err != nil || len(backs.Items) < 2 {
		t.Fatalf("list back presets: err=%v items=%d", err, len(backs.Items))
	}
	var firstBack, secondBack *matchpb.MemoryMatchBackPresetItem
	for _, item := range backs.Items {
		if item.Id == backIDs[0] {
			firstBack = item
		}
		if item.Id == backIDs[1] {
			secondBack = item
		}
	}
	if firstBack == nil || secondBack == nil || !firstBack.IsDefault || !firstBack.IsInuse {
		t.Fatalf("unexpected back presets: %+v", backs.Items)
	}
	if _, err := s.UseMemoryMatchBackPreset(ctx, &matchpb.UseMemoryMatchBackPresetRequest{
		UserId: userID, BackId: secondBack.Id,
	}); err != nil {
		t.Fatalf("use back preset: %v", err)
	}
	backs, err = s.ListMemoryMatchBackPresets(ctx, &matchpb.ListMemoryMatchBackPresetsRequest{UserId: userID})
	if err != nil {
		t.Fatalf("reload back presets: %v", err)
	}
	for _, item := range backs.Items {
		if item.Id == secondBack.Id && !item.IsInuse {
			t.Fatalf("expected second back preset in use: %+v", item)
		}
	}
	appearance, err = s.GetAppearance(ctx, &matchpb.GetAppearanceRequest{UserId: userID, PoolId: 999999})
	if err != nil || appearance.Appearance == nil || appearance.Appearance.BackPresetId != secondBack.Id {
		t.Fatalf("appearance back selection mismatch: err=%v appearance=%+v", err, appearance.GetAppearance())
	}
}
