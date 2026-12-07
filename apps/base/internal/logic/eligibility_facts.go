package logic

import (
	"context"
	"time"

	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

// loadEligibilityFacts 从现有业务库补齐资格策略需要的事实。
// 查询失败时只缺对应事实，由策略评估按“缺事实跳过策略”处理，不影响交易。
func loadEligibilityFacts(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID, boxID int64, scene string, needed map[string]bool) map[string]any {
	facts := map[string]any{
		"user_id": userID,
		"box_id":  boxID,
		"scene":   scene,
	}
	db := svcCtx.DB.WithContext(ctx)
	need := func(key string) bool { return needed[key] }

	if need(riskFactAllowedKey) || need(riskFactDeviceTrustKey) {
		var riskFacts []struct {
			FactKey     string `gorm:"column:fact_key"`
			ValueType   uint8  `gorm:"column:value_type"`
			IntValue    int64  `gorm:"column:int_value"`
			StringValue string `gorm:"column:string_value"`
			BoolValue   int8   `gorm:"column:bool_value"`
		}
		res := db.Table("eligibility_user_facts").
			Select("fact_key, value_type, int_value, string_value, bool_value").
			Where("tenant_id = ? AND user_id = ? AND expires_at > ? AND fact_key IN (?, ?)",
				tenant, userID, time.Now().UTC(), riskFactAllowedKey, riskFactDeviceTrustKey).
			Scan(&riskFacts)
		if res.Error != nil {
			logx.WithContext(ctx).Errorf("load eligibility facts risk snapshot: %v", res.Error)
		} else {
			for _, fact := range riskFacts {
				if !need(fact.FactKey) {
					continue
				}
				switch fact.ValueType {
				case eligibilityFactInt:
					facts[fact.FactKey] = fact.IntValue
				case eligibilityFactString:
					facts[fact.FactKey] = fact.StringValue
				case eligibilityFactBool:
					facts[fact.FactKey] = fact.BoolValue != 0
				}
			}
		}
	}

	if need("user_level") || need("user_tags") {
		var member struct {
			Level uint32 `gorm:"column:level"`
		}
		res := db.Table("gacha_task.task_member").
			Select("level").
			Where("tenant_id = ? AND user_id = ?", tenant, userID).
			Limit(1).
			Scan(&member)
		if res.Error != nil {
			logx.WithContext(ctx).Errorf("load eligibility fact task_member: %v", res.Error)
		} else if res.RowsAffected > 0 {
			facts["user_level"] = int64(member.Level)
			if need("user_tags") {
				tags := make([]string, 0, 2)
				if member.Level >= 1 {
					tags = append(tags, "member")
				}
				if member.Level >= 3 {
					tags = append(tags, "vip")
				}
				facts["user_tags"] = tags
			}
		}
	}

	if need("register_days") {
		var register struct {
			Days int64 `gorm:"column:days"`
		}
		res := db.Table("gacha_identity.user_users").
			Select("GREATEST(DATEDIFF(NOW(), created_at), 0) AS days").
			Where("tenant_id = ? AND id = ?", tenant, userID).
			Limit(1).
			Scan(&register)
		if res.Error != nil {
			logx.WithContext(ctx).Errorf("load eligibility fact register_days: %v", res.Error)
		} else if res.RowsAffected > 0 {
			facts["register_days"] = register.Days
		}
	}

	if need("risk_score") {
		var risk struct {
			RiskScore int32 `gorm:"column:risk_score"`
		}
		res := db.Table("gacha_base.risk_cases").
			Select("COALESCE(MAX(risk_score), 0) AS risk_score").
			Where("tenant_id = ? AND user_id = ? AND status IN (?, ?)",
				tenant, userID, riskCaseStatusOpen, riskCaseStatusInReview).
			Scan(&risk)
		if res.Error != nil {
			logx.WithContext(ctx).Errorf("load eligibility fact risk_score: %v", res.Error)
		} else {
			facts["risk_score"] = int64(risk.RiskScore)
		}
	}

	if need("wallet_balance_fen") {
		var wallet struct {
			Available int64 `gorm:"column:available"`
		}
		res := db.Table("gacha_assets.wallet_accounts").
			Select("available").
			Where("tenant_id = ? AND user_id = ? AND wallet_kind = 1", tenant, userID).
			Limit(1).
			Scan(&wallet)
		if res.Error != nil {
			logx.WithContext(ctx).Errorf("load eligibility fact wallet_balance_fen: %v", res.Error)
		} else if res.RowsAffected > 0 {
			facts["wallet_balance_fen"] = wallet.Available
		}
	}

	return facts
}
