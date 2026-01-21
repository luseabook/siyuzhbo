package models

import "time"

// ComplaintState represents the status of a complaint
type ComplaintState string

const (
	ComplaintStatePending    ComplaintState = "PENDING"    // 待处理
	ComplaintStateProcessing ComplaintState = "PROCESSING" // 处理中
	ComplaintStateProcessed  ComplaintState = "PROCESSED"  // 已处理
)

// OperationType represents the type of operation on a complaint
type OperationType string

const (
	OperationTypeResponse OperationType = "response" // 回复
	OperationTypeComplete OperationType = "complete" // 完成
	OperationTypeAssign   OperationType = "assign"   // 分配
	OperationTypeRefund   OperationType = "refund"   // 退款
	OperationTypeSync     OperationType = "sync"     // 同步
	OperationTypeRead     OperationType = "read"     // 已读
)

// OperationResult represents the result of an operation
type OperationResult string

const (
	OperationResultSuccess OperationResult = "success"
	OperationResultFailed  OperationResult = "failed"
)

// Complaint represents a WeChat complaint record
// Requirements: 1.1, 2.1 (投诉单列表查询, 投诉详情查看)
type Complaint struct {
	ID                   string         `json:"id"`
	ComplaintID          string         `json:"complaint_id"`           // 微信投诉单号
	ComplaintTime        time.Time      `json:"complaint_time"`         // 投诉时间
	ComplaintDetail      string         `json:"complaint_detail"`       // 投诉内容
	ComplaintState       ComplaintState `json:"complaint_state"`        // 状态
	PayerPhone           string         `json:"payer_phone"`            // 用户电话(掩码)
	PayerOpenID          string         `json:"payer_openid"`           // 用户OpenID
	ProblemDescription   string         `json:"problem_description"`    // 投诉类型描述
	ComplaintedMchID     string         `json:"complainted_mchid"`      // 被诉商户号
	AssignedOperatorID   string         `json:"assigned_operator_id"`   // 分配的操作员ID
	AssignedOperatorName string         `json:"assigned_operator_name"` // 分配的操作员名称
	AssignedAt           *time.Time     `json:"assigned_at"`            // 分配时间
	FirstResponseAt      *time.Time     `json:"first_response_at"`      // 首次响应时间
	SLADeadline          *time.Time     `json:"sla_deadline"`           // SLA截止时间
	SLABreached          bool           `json:"sla_breached"`           // 是否超时
	SLAWarningSent       bool           `json:"sla_warning_sent"`       // 是否已发送预警通知
	CompletedAt          *time.Time     `json:"completed_at"`           // 完成时间
	CompletedBy          string         `json:"completed_by"`           // 完成操作员ID
	CompletedByName      string         `json:"completed_by_name"`      // 完成操作员名称
	LastSyncedAt         *time.Time     `json:"last_synced_at"`         // 最后同步时间
	IsRead               bool           `json:"is_read"`                // 是否已读
	ReadAt               *time.Time     `json:"read_at"`                // 已读时间
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`

	// Related data (populated on detail queries)
	Orders         []*ComplaintOrder        `json:"orders,omitempty"`
	MediaList      []*ComplaintMedia        `json:"media_list,omitempty"`
	OperationLogs  []*ComplaintOperationLog `json:"operation_logs,omitempty"`
	SLARemainingMs int64                    `json:"sla_remaining_ms,omitempty"` // SLA剩余时间(毫秒)
}

// ComplaintOrder represents an order associated with a complaint
type ComplaintOrder struct {
	ID            string     `json:"id"`
	ComplaintID   string     `json:"complaint_id"`
	TransactionID string     `json:"transaction_id"` // 微信支付单号
	OutTradeNo    string     `json:"out_trade_no"`   // 商户订单号
	OrderID       string     `json:"order_id"`       // 本地订单ID
	OrderAmount   float64    `json:"order_amount"`   // 订单金额
	OrderStatus   string     `json:"order_status"`   // 订单状态
	RefundStatus  string     `json:"refund_status"`  // 退款状态
	RefundID      string     `json:"refund_id"`      // 退款单ID
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ComplaintMedia represents media (images/videos) attached to a complaint
type ComplaintMedia struct {
	ID            string     `json:"id"`
	ComplaintID   string     `json:"complaint_id"`
	MediaURL      string     `json:"media_url"`      // 原始媒体URL
	MediaType     string     `json:"media_type"`     // 媒体类型: image/video
	LocalPath     string     `json:"local_path"`     // 本地存储路径
	DownloadedAt  *time.Time `json:"downloaded_at"`  // 下载时间
	DownloadError string     `json:"download_error"` // 下载错误信息
	CreatedAt     time.Time  `json:"created_at"`
}

// ComplaintOperationLog represents an operation log entry for a complaint
// Requirements: 13.2, 13.3, 13.4 (操作日志审计)
type ComplaintOperationLog struct {
	ID               string          `json:"id"`
	ComplaintID      string          `json:"complaint_id"`
	OperatorID       string          `json:"operator_id"`
	OperatorName     string          `json:"operator_name"`
	OperationType    OperationType   `json:"operation_type"`
	OperationContent string          `json:"operation_content"`
	OperationResult  OperationResult `json:"operation_result"`
	ErrorMessage     string          `json:"error_message"`
	RequestData      string          `json:"request_data"`  // JSON string
	ResponseData     string          `json:"response_data"` // JSON string
	IPAddress        string          `json:"ip_address"`
	UserAgent        string          `json:"user_agent"`
	CreatedAt        time.Time       `json:"created_at"`
}


// ComplaintFilter represents filter options for listing complaints
// Requirements: 1.1, 1.2, 1.3, 1.6 (投诉单列表查询)
type ComplaintFilter struct {
	BeginDate          string         `json:"begin_date"`           // 开始日期 (YYYY-MM-DD)
	EndDate            string         `json:"end_date"`             // 结束日期 (YYYY-MM-DD)
	Status             ComplaintState `json:"status"`               // 状态筛选
	AssignedOperatorID string         `json:"assigned_operator_id"` // 操作员筛选
	Keyword            string         `json:"keyword"`              // 投诉单号或订单号搜索
	Page               int            `json:"page"`
	PerPage            int            `json:"per_page"`
}

// ComplaintListResponse represents paginated complaint list
type ComplaintListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*Complaint `json:"data"`
}

// ComplaintStatistics represents complaint statistics
// Requirements: 6.1, 6.2, 6.4, 6.5 (投诉统计仪表盘)
type ComplaintStatistics struct {
	TotalCount        int64              `json:"total_count"`
	PendingCount      int64              `json:"pending_count"`
	ProcessingCount   int64              `json:"processing_count"`
	ProcessedCount    int64              `json:"processed_count"`
	SLAAtRiskCount    int64              `json:"sla_at_risk_count"`    // SLA预警数量 (剩余<4小时)
	SLABreachedCount  int64              `json:"sla_breached_count"`   // SLA超时数量
	AvgResponseTimeH  float64            `json:"avg_response_time_h"`  // 平均响应时间(小时)
	SLAComplianceRate float64            `json:"sla_compliance_rate"`  // SLA合规率
	TrendData         []*TrendDataPoint  `json:"trend_data"`           // 趋势数据
	TypeDistribution  []*TypeDistribution `json:"type_distribution"`   // 类型分布
}

// TrendDataPoint represents a data point in trend chart
type TrendDataPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// TypeDistribution represents complaint type distribution
type TypeDistribution struct {
	Type       string  `json:"type"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// StatisticsFilter represents filter options for statistics query
type StatisticsFilter struct {
	BeginDate string `json:"begin_date"`
	EndDate   string `json:"end_date"`
	Days      int    `json:"days"` // 最近N天
}

// QuickReply represents a quick reply template
type QuickReply struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Category  string    `json:"category"`
	SortOrder int       `json:"sort_order"`
	IsActive  bool      `json:"is_active"`
	UseCount  int       `json:"use_count"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetStateDisplayName returns the display name for a complaint state
func (s ComplaintState) GetStateDisplayName() string {
	switch s {
	case ComplaintStatePending:
		return "待处理"
	case ComplaintStateProcessing:
		return "处理中"
	case ComplaintStateProcessed:
		return "已处理"
	default:
		return string(s)
	}
}

// GetOperationTypeDisplayName returns the display name for an operation type
func (t OperationType) GetOperationTypeDisplayName() string {
	switch t {
	case OperationTypeResponse:
		return "回复投诉"
	case OperationTypeComplete:
		return "标记完成"
	case OperationTypeAssign:
		return "分配投诉"
	case OperationTypeRefund:
		return "发起退款"
	case OperationTypeSync:
		return "同步数据"
	case OperationTypeRead:
		return "标记已读"
	default:
		return string(t)
	}
}
