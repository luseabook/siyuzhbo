package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// OperationLog represents an admin operation log entry
type OperationLog struct {
	ID           int64                  `json:"id" gorm:"primaryKey;autoIncrement"`
	OperatorID   string                 `json:"operator_id" gorm:"column:operator_id;not null"`
	OperatorName string                 `json:"operator_name" gorm:"column:operator_name"`
	Action       string                 `json:"action" gorm:"column:action;not null"`
	Module       string                 `json:"module" gorm:"column:module;not null"`
	TargetID     string                 `json:"target_id" gorm:"column:target_id"`
	TargetType   string                 `json:"target_type" gorm:"column:target_type"`
	Summary      string                 `json:"summary" gorm:"column:summary"`
	Detail       map[string]interface{} `json:"detail" gorm:"column:detail;type:jsonb;serializer:json"`
	IP           string                 `json:"ip" gorm:"column:ip"`
	UserAgent    string                 `json:"user_agent" gorm:"column:user_agent"`
	CreatedAt    time.Time              `json:"created_at" gorm:"column:created_at"`
}

func (OperationLog) TableName() string {
	return "admin_operation_logs"
}

// OperationLogFilter for querying logs
type OperationLogFilter struct {
	Module       string `json:"module" query:"module"`
	Action       string `json:"action" query:"action"`
	OperatorName string `json:"operator_name" query:"operator_name"`
	Keyword      string `json:"keyword" query:"keyword"`
	StartDate    string `json:"start_date" query:"start_date"`
	EndDate      string `json:"end_date" query:"end_date"`
	Page         int    `json:"page" query:"page"`
	PerPage      int    `json:"per_page" query:"per_page"`
}

// OperationLogListResult paginated result
type OperationLogListResult struct {
	Data    []OperationLog `json:"data"`
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
}

// OperationLogService handles operation log business logic
type OperationLogService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewOperationLogService creates a new OperationLogService
func NewOperationLogService(db *database.PostgresPool, log *logger.Logger) *OperationLogService {
	return &OperationLogService{db: db, log: log}
}

func operationLogTableName(tenantID string) (string, error) {
	return database.TenantGormTableName(tenantID, (OperationLog{}).TableName())
}

// Log records an operation log entry (async-safe, does not return error to caller)
func (s *OperationLogService) Log(ctx context.Context, tenantID string, entry *OperationLog) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("Panic in operation log goroutine", "recover", r, "module", entry.Module)
			}
		}()
		if err := s.logSync(tenantID, entry); err != nil {
			s.log.Error("Failed to write operation log", "error", err, "module", entry.Module, "action", entry.Action)
		}
	}()
}

// logSync synchronously writes the log entry
func (s *OperationLogService) logSync(tenantID string, entry *OperationLog) error {
	db := s.db.GetGormDB()
	logTable, err := operationLogTableName(tenantID)
	if err != nil {
		return err
	}

	detailJSON := "{}"
	if entry.Detail != nil {
		if b, err := json.Marshal(entry.Detail); err == nil {
			detailJSON = string(b)
		}
	}

	sql := fmt.Sprintf(`INSERT INTO %s 
		(operator_id, operator_name, action, module, target_id, target_type, summary, detail, ip, user_agent) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, logTable)

	return db.Exec(sql,
		entry.OperatorID, entry.OperatorName, entry.Action, entry.Module,
		entry.TargetID, entry.TargetType, entry.Summary, detailJSON,
		entry.IP, entry.UserAgent,
	).Error
}

// List retrieves operation logs with pagination and filtering
func (s *OperationLogService) List(ctx context.Context, tenantID string, filter *OperationLogFilter) (*OperationLogListResult, error) {
	logTable, err := operationLogTableName(tenantID)
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB().Table(logTable)

	if filter.Module != "" {
		db = db.Where("module = ?", filter.Module)
	}
	if filter.Action != "" {
		db = db.Where("action = ?", filter.Action)
	}
	if filter.OperatorName != "" {
		db = db.Where("operator_name ILIKE ?", "%"+filter.OperatorName+"%")
	}
	if filter.Keyword != "" {
		db = db.Where("summary ILIKE ? OR target_id ILIKE ?", "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}
	if filter.StartDate != "" {
		db = db.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != "" {
		db = db.Where("created_at <= ?", filter.EndDate+" 23:59:59")
	}

	var total int64
	db.Count(&total)

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}

	var logs []OperationLog
	offset := (filter.Page - 1) * filter.PerPage
	err = db.Order("created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&logs).Error
	if err != nil {
		return nil, err
	}

	return &OperationLogListResult{
		Data:    logs,
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
	}, nil
}

// GetModules returns available module names
func (s *OperationLogService) GetModules() []map[string]string {
	return []map[string]string{
		{"value": "product", "label": "商品管理"},
		{"value": "order", "label": "订单管理"},
		{"value": "user", "label": "用户管理"},
		{"value": "marketing", "label": "营销活动"},
		{"value": "live", "label": "直播管理"},
		{"value": "distribution", "label": "分销管理"},
		{"value": "finance", "label": "财务管理"},
		{"value": "content", "label": "内容管理"},
		{"value": "setting", "label": "系统设置"},
		{"value": "diy", "label": "店铺装修"},
		{"value": "export", "label": "数据导出"},
		{"value": "auth", "label": "登录认证"},
	}
}
