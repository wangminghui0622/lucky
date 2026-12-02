package logic

import (
	"fmt"
	"time"
)

var reportCST = time.FixedZone("CST", 8*3600)

var retentionDayNos = []int{1, 2, 3, 4, 5, 6, 7, 14, 30, 60, 90, 180}

var retentionTables = map[string]string{
	"new":     "retention_new",
	"active":  "retention_active",
	"new_pay": "retention_new_pay",
	"join":    "retention_join",
	"pay":     "retention_pay",
}

func parseReportRange(startDate, endDate string) (time.Time, time.Time, error) {
	now := time.Now().In(reportCST)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, reportCST).AddDate(0, 0, -29)
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, reportCST)
	if startDate != "" {
		parsed, err := time.ParseInLocation("2006-01-02", startDate, reportCST)
		if err != nil {
			return start, end, fmt.Errorf("invalid startDate")
		}
		start = parsed
	}
	if endDate != "" {
		parsed, err := time.ParseInLocation("2006-01-02", endDate, reportCST)
		if err != nil {
			return start, end, fmt.Errorf("invalid endDate")
		}
		end = parsed
	}
	if end.Before(start) {
		return start, end, fmt.Errorf("endDate before startDate")
	}
	return start, end, nil
}

func reportRateBps(part, total int64) int64 {
	if total <= 0 {
		return 0
	}
	return part * 10000 / total
}

func reportDayKey(value time.Time) string {
	return value.Format("2006-01-02")
}

func reportDaysDesc(start, end time.Time) []time.Time {
	days := make([]time.Time, 0)
	for day := end; !day.Before(start); day = day.AddDate(0, 0, -1) {
		days = append(days, day)
	}
	return days
}

func reportDaysAsc(start, end time.Time) []time.Time {
	days := make([]time.Time, 0)
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		days = append(days, day)
	}
	return days
}

func zeroIfNegative(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}
