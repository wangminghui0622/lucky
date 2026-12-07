package store

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// AssignLuckyUser 为指定 LUCKY 奖品设置或清除指派用户。
func (s *Store) AssignLuckyUser(ctx context.Context, poolID int64, prizeIndex int32, userID int64) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	if poolID <= 0 || prizeIndex <= 0 {
		return fmt.Errorf("%w: pool_id and prize_index are required", ErrInvalid)
	}
	var prize struct {
		SpecialKind int32 `gorm:"column:special_kind"`
	}
	res := s.db.WithContext(ctx).Raw(`SELECT special_kind FROM gashapon_prizes
		WHERE tenant_id=? AND pool_id=? AND prize_index=?`, tenant, poolID, prizeIndex).Scan(&prize)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if prize.SpecialKind != specialLucky {
		return fmt.Errorf("%w: prize is not LUCKY", ErrInvalid)
	}
	if userID == 0 {
		return s.db.WithContext(ctx).Exec(`DELETE FROM gashapon_lucky_assignments
			WHERE tenant_id=? AND pool_id=? AND prize_index=?`, tenant, poolID, prizeIndex).Error
	}
	return s.db.WithContext(ctx).Exec(`INSERT INTO gashapon_lucky_assignments
		(tenant_id, pool_id, prize_index, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE user_id=VALUES(user_id), updated_at=NOW()`,
		tenant, poolID, prizeIndex, userID).Error
}

// loadLuckyAssignments 读取赏池内全部 LUCKY 指派用户。
func (s *Store) loadLuckyAssignments(ctx context.Context, tx *gorm.DB, tenant, poolID int64) (map[int32]int64, error) {
	var rows []struct {
		PrizeIndex int32 `gorm:"column:prize_index"`
		UserID     int64 `gorm:"column:user_id"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT prize_index, user_id FROM gashapon_lucky_assignments
		WHERE tenant_id=? AND pool_id=?`, tenant, poolID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[int32]int64, len(rows))
	for _, row := range rows {
		out[row.PrizeIndex] = row.UserID
	}
	return out, nil
}
