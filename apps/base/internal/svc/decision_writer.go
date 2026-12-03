package svc

import (
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// DecisionLog 是一条资格决策审计记录。
type DecisionLog struct {
	DecisionNo string
	Scene      string
	PolicyNo   string
	UserID     int64
	BoxID      int64
	Result     int32
	Reason     string
	TenantID   int64
}

// DecisionWriter 把资格决策日志合并成批量 INSERT，避免每笔购买都在
// 关键路径上等待一次独立事务提交。
type DecisionWriter struct {
	db *gorm.DB
	ch chan DecisionLog
}

func NewDecisionWriter(db *gorm.DB) *DecisionWriter {
	w := &DecisionWriter{db: db, ch: make(chan DecisionLog, 8192)}
	go w.run()
	return w
}

func (w *DecisionWriter) Enqueue(entry DecisionLog) {
	select {
	case w.ch <- entry:
	default:
		// 队列满时退化为同步写，保证审计记录不丢。
		w.writeBatch([]DecisionLog{entry})
	}
}

func (w *DecisionWriter) run() {
	for {
		first, ok := <-w.ch
		if !ok {
			return
		}
		batch := make([]DecisionLog, 0, 512)
		batch = append(batch, first)
	fill:
		for len(batch) < 512 {
			select {
			case entry := <-w.ch:
				batch = append(batch, entry)
			default:
				break fill
			}
		}
		w.writeBatch(batch)
	}
}

func (w *DecisionWriter) writeBatch(batch []DecisionLog) {
	if len(batch) == 0 {
		return
	}
	values := make([]string, 0, len(batch))
	args := make([]any, 0, len(batch)*8)
	for _, entry := range batch {
		values = append(values, "(?, ?, ?, ?, ?, ?, 0, ?, NOW(), ?)")
		args = append(args, entry.DecisionNo, entry.Scene, entry.PolicyNo, entry.UserID,
			entry.BoxID, entry.Result, entry.Reason, entry.TenantID)
	}
	query := `INSERT INTO eligibility_decision_logs
		(decision_no, scene, policy_no, user_id, box_id, result, matched_rule_id, reason, created_at, tenant_id)
		VALUES ` + strings.Join(values, ",") + `
		ON DUPLICATE KEY UPDATE id=id`
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if err = w.db.Exec(query, args...).Error; err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	logx.Errorf("write eligibility decision batch failed: entries=%d err=%v", len(batch), err)
}
