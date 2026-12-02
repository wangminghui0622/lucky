package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GetRetentionReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRetentionReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRetentionReportLogic {
	return &GetRetentionReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type retentionRow struct {
	CohortDate    string `gorm:"column:cohort_date"`
	DayNo         int32  `gorm:"column:day_no"`
	TotalUsers    int64  `gorm:"column:total_users"`
	RetainedUsers int64  `gorm:"column:retained_users"`
}

func (l *GetRetentionReportLogic) GetRetentionReport(in *ops.RetentionReportRequest) (*ops.RetentionReportReply, error) {
	reportType := in.ReportType
	if reportType == "" {
		reportType = "new"
	}
	table, ok := retentionTables[reportType]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "unknown reportType")
	}
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	rows, total, err := loadRetentionRows(l.ctx, l.svcCtx.DB, authzTenant(l.ctx), table, start, end)
	if err != nil {
		return nil, err
	}
	dayNos := make([]int32, 0, len(retentionDayNos))
	for _, day := range retentionDayNos {
		dayNos = append(dayNos, int32(day))
	}
	return &ops.RetentionReportReply{
		ReportType: reportType,
		DayNos:     dayNos,
		Rows:       rows,
		Total:      total,
	}, nil
}

func loadRetentionRows(ctx context.Context, db *gorm.DB, tenant uint64, table string, start, end time.Time) ([]*ops.RetentionRow, *ops.RetentionRow, error) {
	var dbRows []retentionRow
	query := fmt.Sprintf(`
SELECT DATE_FORMAT(cohort_date, '%%Y-%%m-%%d') AS cohort_date, day_no, total_users, retained_users
FROM gacha_report.%s
WHERE tenant_id = ? AND cohort_date >= ? AND cohort_date <= ?
ORDER BY cohort_date, day_no`, table)
	if err := db.WithContext(ctx).Raw(query, tenant, reportDayKey(start), reportDayKey(end)).Scan(&dbRows).Error; err != nil {
		return nil, nil, err
	}
	type cohortData struct {
		total int64
		cells map[int32]retentionRow
	}
	byDate := make(map[string]*cohortData)
	for _, row := range dbRows {
		data := byDate[row.CohortDate]
		if data == nil {
			data = &cohortData{cells: make(map[int32]retentionRow)}
			byDate[row.CohortDate] = data
		}
		if row.DayNo == 0 {
			data.total = row.TotalUsers
			continue
		}
		data.cells[row.DayNo] = row
	}
	out := make([]*ops.RetentionRow, 0)
	for _, day := range reportDaysDesc(start, end) {
		key := reportDayKey(day)
		data := byDate[key]
		item := &ops.RetentionRow{
			CohortDate: key,
			Cells:      make([]*ops.RetentionCell, 0, len(retentionDayNos)),
		}
		if data != nil {
			item.TotalUsers = data.total
		}
		for _, dayNo := range retentionDayNos {
			cell := &ops.RetentionCell{DayNo: int32(dayNo), TotalUsers: item.TotalUsers}
			if data != nil {
				if rec, ok := data.cells[int32(dayNo)]; ok && item.TotalUsers > 0 {
					cell.Available = true
					cell.RetainedUsers = rec.RetainedUsers
					cell.RateBps = reportRateBps(rec.RetainedUsers, item.TotalUsers)
				}
			}
			item.Cells = append(item.Cells, cell)
		}
		out = append(out, item)
	}
	total := &ops.RetentionRow{CohortDate: "TOTAL", Cells: make([]*ops.RetentionCell, 0, len(retentionDayNos))}
	for _, row := range out {
		total.TotalUsers += row.TotalUsers
	}
	for index, dayNo := range retentionDayNos {
		var retained int64
		available := false
		for _, row := range out {
			cell := row.Cells[index]
			if !cell.Available {
				continue
			}
			available = true
			retained += cell.RetainedUsers
		}
		total.Cells = append(total.Cells, &ops.RetentionCell{
			DayNo:         int32(dayNo),
			TotalUsers:    total.TotalUsers,
			RetainedUsers: retained,
			RateBps:       reportRateBps(retained, total.TotalUsers),
			Available:     available,
		})
	}
	return out, total, nil
}
