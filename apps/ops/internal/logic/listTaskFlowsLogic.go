package logic

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListTaskFlowsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListTaskFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTaskFlowsLogic {
	return &ListTaskFlowsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type taskFlowRow struct {
	UserID       uint64    `gorm:"column:user_id"`
	TaskID       uint64    `gorm:"column:task_id"`
	PeriodKey    string    `gorm:"column:period_key"`
	Amount       int64     `gorm:"column:amount"`
	ClaimedCount uint32    `gorm:"column:claimed_count"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
	Nickname     string    `gorm:"column:nickname"`
}

func (l *ListTaskFlowsLogic) ListTaskFlows(in *ops.ListTaskFlowsRequest) (*ops.ListTaskFlowsReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	plan, err := loadCurrentTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	definitions := make(map[uint64]*taskPlanTask, len(plan.Tasks))
	for _, item := range plan.Tasks {
		if item != nil {
			definitions[item.TaskID] = item
		}
	}

	where := []string{"p.tenant_id=?"}
	args := []any{tenant}
	if in.StartAtUnixMillis > 0 {
		where = append(where, "p.updated_at>=?")
		args = append(args, time.UnixMilli(in.StartAtUnixMillis))
	}
	if in.EndAtUnixMillis > 0 {
		where = append(where, "p.updated_at<=?")
		args = append(args, time.UnixMilli(in.EndAtUnixMillis))
	}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where = append(where, "p.user_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "u.public_id=?")
			args = append(args, userID)
		}
	}
	if in.PhoneUserId > 0 {
		where = append(where, "p.user_id=?")
		args = append(args, in.PhoneUserId)
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+nickname+"%")
	}

	taskIDs := make([]uint64, 0)
	if in.TaskId > 0 {
		taskIDs = append(taskIDs, in.TaskId)
	} else if in.Period > 0 || strings.TrimSpace(in.TaskName) != "" {
		keyword := strings.ToLower(strings.TrimSpace(in.TaskName))
		for _, item := range plan.Tasks {
			if item == nil {
				continue
			}
			if in.Period > 0 && item.Period != in.Period {
				continue
			}
			if keyword != "" && !strings.Contains(strings.ToLower(item.Name), keyword) {
				continue
			}
			taskIDs = append(taskIDs, item.TaskID)
		}
		if len(taskIDs) == 0 {
			return &ops.ListTaskFlowsReply{Items: []*ops.TaskFlowItem{}, Total: 0}, nil
		}
	}
	if len(taskIDs) > 0 {
		placeholders := make([]string, 0, len(taskIDs))
		for _, id := range taskIDs {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
		where = append(where, "p.task_id IN ("+strings.Join(placeholders, ",")+")")
	}

	base := l.svcCtx.DB.WithContext(l.ctx).Table("gacha_task.task_progress AS p").
		Joins("LEFT JOIN gacha_identity.user_users AS u ON u.tenant_id = p.tenant_id AND u.id = p.user_id").
		Where(strings.Join(where, " AND "), args...)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 500 {
		pageSize = 500
	}
	var rows []taskFlowRow
	if err := base.Select("p.user_id, p.task_id, p.period_key, p.amount, p.claimed_count, p.updated_at, COALESCE(u.nickname,'') AS nickname").
		Order("p.updated_at DESC, p.user_id DESC, p.task_id DESC").
		Limit(pageSize).Offset((page - 1) * pageSize).
		Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	out := &ops.ListTaskFlowsReply{Items: make([]*ops.TaskFlowItem, 0, len(rows)), Total: uint64(total)}
	for _, row := range rows {
		def := definitions[row.TaskID]
		item := &ops.TaskFlowItem{
			UserId: row.UserID, Nickname: row.Nickname, UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
			TaskId: row.TaskID, TaskKey: strconv.FormatUint(row.TaskID, 10), PeriodKey: row.PeriodKey,
			Amount: row.Amount, ClaimedCount: row.ClaimedCount, Status: "IN_PROGRESS",
		}
		if def != nil {
			item.Period = def.Period
			item.TaskName = def.Name
			item.Target = def.Target
			item.RewardTemplateId = def.RewardTemplateID
			item.RewardCount = def.RewardCount
			if def.CycleLimit > 0 && row.ClaimedCount >= def.CycleLimit {
				item.Status = "FINISHED"
			} else if row.Amount >= def.Target {
				item.Status = "CLAIMABLE"
			}
			if row.Amount >= def.Target {
				item.CompletedAtUnixMillis = row.UpdatedAt.UnixMilli()
			}
		} else {
			item.TaskName = fmt.Sprintf("任务#%d", row.TaskID)
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func loadCurrentTaskPlan(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64) (*taskPlanPayload, error) {
	var currentVersion uint64
	res := svcCtx.DB.WithContext(ctx).Table("task_plan_head").
		Select("current_version").
		Where("singleton_id = 1 AND tenant_id = ?", tenant).
		Limit(1).
		Scan(&currentVersion)
	if res.Error != nil {
		return nil, res.Error
	}
	if currentVersion == 0 {
		return &taskPlanPayload{}, nil
	}
	row, err := loadTaskPlanRow(ctx, svcCtx, tenant, currentVersion)
	if err != nil {
		return nil, err
	}
	return row.payload(), nil
}
