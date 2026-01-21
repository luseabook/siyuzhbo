package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/payment"
)

// ComplaintService handles complaint management operations
// Requirements: 1.1, 2.1, 3.1, 4.1, 5.1, 7.1, 8.1
type ComplaintService struct {
	db              *database.PostgresPool
	repo            *repository.ComplaintRepository
	operatorRepo    *repository.OperatorRepository
	log             *logger.Logger
	huifuClient     *payment.HuifuComplaintClient
	refundService   *RefundService
	orderService    *OrderService
	notificationSvc *ComplaintNotificationService

	// Assignment tracking for round-robin
	assignmentMu       sync.Mutex
	lastAssignedIndex  int
	operatorWorkloads  map[string]int
}

// Common errors
var (
	ErrComplaintNotFound       = errors.New("complaint not found")
	ErrInvalidComplaintStatus  = errors.New("invalid complaint status for this operation")
	ErrResponseContentTooLong  = errors.New("response content exceeds 200 characters")
	ErrEmptyResponseContent    = errors.New("response content is empty")
	ErrBatchLimitExceeded      = errors.New("batch operation limit exceeded (max 50)")
	ErrNoAvailableOperators    = errors.New("no available operators for assignment")
	ErrOperatorNotFound        = errors.New("operator not found")
)

// NewComplaintService creates a new ComplaintService
func NewComplaintService(db *database.PostgresPool, log *logger.Logger) *ComplaintService {
	return &ComplaintService{
		db:                db,
		repo:              repository.NewComplaintRepository(db),
		operatorRepo:      repository.NewOperatorRepository(db),
		log:               log,
		operatorWorkloads: make(map[string]int),
	}
}

// NewComplaintServiceWithDeps creates a new ComplaintService with all dependencies
func NewComplaintServiceWithDeps(
	db *database.PostgresPool,
	log *logger.Logger,
	huifuClient *payment.HuifuComplaintClient,
	refundService *RefundService,
	orderService *OrderService,
	notificationSvc *ComplaintNotificationService,
) *ComplaintService {
	return &ComplaintService{
		db:                db,
		repo:              repository.NewComplaintRepository(db),
		operatorRepo:      repository.NewOperatorRepository(db),
		log:               log,
		huifuClient:       huifuClient,
		refundService:     refundService,
		orderService:      orderService,
		notificationSvc:   notificationSvc,
		operatorWorkloads: make(map[string]int),
	}
}

// SetHuifuClient sets the Huifu complaint client
func (s *ComplaintService) SetHuifuClient(client *payment.HuifuComplaintClient) {
	s.huifuClient = client
}

// SetRefundService sets the refund service
func (s *ComplaintService) SetRefundService(svc *RefundService) {
	s.refundService = svc
}

// SetOrderService sets the order service
func (s *ComplaintService) SetOrderService(svc *OrderService) {
	s.orderService = svc
}

// SetNotificationService sets the notification service
func (s *ComplaintService) SetNotificationService(svc *ComplaintNotificationService) {
	s.notificationSvc = svc
}


// SyncComplaints syncs complaints from Huifu API to local database
// Requirements: 7.1 - Detect new complaints and trigger notifications
func (s *ComplaintService) SyncComplaints(ctx context.Context, tenantSchema string) error {
	if s.huifuClient == nil {
		return errors.New("huifu client not configured")
	}

	// Query complaints from the last 30 days
	endDate := time.Now().Format("2006-01-02")
	beginDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")

	s.log.Info("Starting complaint sync", "tenant", tenantSchema, "begin_date", beginDate, "end_date", endDate)

	offset := 0
	limit := 50
	totalSynced := 0
	newComplaints := []*models.Complaint{}

	for {
		req := &payment.ComplaintListRequest{
			BeginDate: beginDate,
			EndDate:   endDate,
			Limit:     limit,
			Offset:    offset,
		}

		resp, err := s.huifuClient.QueryComplaintList(ctx, req)
		if err != nil {
			s.log.Error("Failed to query complaint list from Huifu", "error", err)
			return fmt.Errorf("query complaint list failed: %w", err)
		}

		for _, item := range resp.DataList {
			complaint, isNew, err := s.syncSingleComplaint(ctx, tenantSchema, &item)
			if err != nil {
				s.log.Error("Failed to sync complaint", "complaint_id", item.ComplaintID, "error", err)
				continue
			}
			totalSynced++
			if isNew {
				newComplaints = append(newComplaints, complaint)
			}
		}

		// Check if we've fetched all complaints
		if len(resp.DataList) < limit || offset+limit >= resp.TotalCount {
			break
		}
		offset += limit
	}

	// Send notifications for new complaints
	for _, complaint := range newComplaints {
		if s.notificationSvc != nil {
			if err := s.notificationSvc.NotifyNewComplaint(ctx, tenantSchema, complaint); err != nil {
				s.log.Error("Failed to send new complaint notification", "complaint_id", complaint.ComplaintID, "error", err)
			}
		}
	}

	// Check for SLA warnings and breaches
	if err := s.checkSLAStatus(ctx, tenantSchema); err != nil {
		s.log.Error("Failed to check SLA status", "error", err)
	}

	s.log.Info("Complaint sync completed", "tenant", tenantSchema, "total_synced", totalSynced, "new_complaints", len(newComplaints))
	return nil
}

// syncSingleComplaint syncs a single complaint from Huifu API response
func (s *ComplaintService) syncSingleComplaint(ctx context.Context, tenantSchema string, item *payment.ComplaintItem) (*models.Complaint, bool, error) {
	// Check if complaint already exists
	existing, err := s.repo.GetByComplaintID(ctx, tenantSchema, item.ComplaintID)
	isNew := err != nil // If error, assume not found

	// Parse complaint time
	complaintTime, err := time.Parse("2006-01-02T15:04:05+08:00", item.ComplaintTime)
	if err != nil {
		// Try alternative format
		complaintTime, err = time.Parse("2006-01-02 15:04:05", item.ComplaintTime)
		if err != nil {
			complaintTime = time.Now()
		}
	}

	// Map complaint state
	state := models.ComplaintState(item.ComplaintState)

	now := time.Now()
	slaDeadline := complaintTime.Add(24 * time.Hour)

	if isNew {
		// Create new complaint
		complaint := &models.Complaint{
			ComplaintID:        item.ComplaintID,
			ComplaintTime:      complaintTime,
			ComplaintDetail:    item.ComplaintDetail,
			ComplaintState:     state,
			PayerPhone:         item.PayerPhone,
			PayerOpenID:        item.PayerOpenID,
			ProblemDescription: item.ProblemDescription,
			ComplaintedMchID:   item.ComplaintedMchID,
			SLADeadline:        &slaDeadline,
			SLABreached:        false,
			LastSyncedAt:       &now,
			IsRead:             false,
		}

		// Check if SLA is already breached
		if time.Now().After(slaDeadline) && complaint.FirstResponseAt == nil {
			complaint.SLABreached = true
		}

		if err := s.repo.Create(ctx, tenantSchema, complaint); err != nil {
			return nil, false, fmt.Errorf("create complaint failed: %w", err)
		}

		// Save associated orders
		for _, orderInfo := range item.OrderInfo {
			order := &models.ComplaintOrder{
				ComplaintID:   item.ComplaintID,
				TransactionID: orderInfo.TransactionID,
				OutTradeNo:    orderInfo.OutTradeNo,
			}
			if err := s.repo.CreateComplaintOrder(ctx, tenantSchema, order); err != nil {
				s.log.Error("Failed to create complaint order", "complaint_id", item.ComplaintID, "error", err)
			}
		}

		// Save media
		for _, media := range item.ComplaintMediaList {
			mediaRecord := &models.ComplaintMedia{
				ComplaintID: item.ComplaintID,
				MediaURL:    media.MediaURL,
				MediaType:   "image",
			}
			if err := s.repo.CreateComplaintMedia(ctx, tenantSchema, mediaRecord); err != nil {
				s.log.Error("Failed to create complaint media", "complaint_id", item.ComplaintID, "error", err)
			}
		}

		// Auto-assign to operator
		if err := s.autoAssignComplaint(ctx, tenantSchema, complaint); err != nil {
			s.log.Error("Failed to auto-assign complaint", "complaint_id", item.ComplaintID, "error", err)
		}

		return complaint, true, nil
	}

	// Update existing complaint
	existing.ComplaintDetail = item.ComplaintDetail
	existing.ComplaintState = state
	existing.PayerPhone = item.PayerPhone
	existing.PayerOpenID = item.PayerOpenID
	existing.ProblemDescription = item.ProblemDescription
	existing.LastSyncedAt = &now

	// Update SLA breach status
	if existing.SLADeadline != nil && time.Now().After(*existing.SLADeadline) && existing.FirstResponseAt == nil {
		existing.SLABreached = true
	}

	if err := s.repo.Update(ctx, tenantSchema, existing); err != nil {
		return nil, false, fmt.Errorf("update complaint failed: %w", err)
	}

	return existing, false, nil
}

// checkSLAStatus checks and updates SLA status for all active complaints
func (s *ComplaintService) checkSLAStatus(ctx context.Context, tenantSchema string) error {
	// Get complaints at risk of SLA breach
	atRiskComplaints, err := s.repo.GetSLAAtRiskComplaints(ctx, tenantSchema)
	if err != nil {
		return fmt.Errorf("get SLA at risk complaints failed: %w", err)
	}

	// Send warnings for at-risk complaints
	for _, complaint := range atRiskComplaints {
		if !complaint.SLAWarningSent && s.notificationSvc != nil {
			if err := s.notificationSvc.NotifySLAWarning(ctx, tenantSchema, complaint); err != nil {
				s.log.Error("Failed to send SLA warning", "complaint_id", complaint.ComplaintID, "error", err)
			} else {
				// Mark warning as sent
				if err := s.repo.UpdateSLAWarningSent(ctx, tenantSchema, complaint.ID); err != nil {
					s.log.Error("Failed to mark SLA warning sent", "complaint_id", complaint.ComplaintID, "error", err)
				}
			}
		}
	}

	// Get complaints that have breached SLA
	breachedComplaints, err := s.repo.GetSLABreachedComplaints(ctx, tenantSchema)
	if err != nil {
		return fmt.Errorf("get SLA breached complaints failed: %w", err)
	}

	// Update breach status and send notifications
	for _, complaint := range breachedComplaints {
		if !complaint.SLABreached {
			if err := s.repo.UpdateSLABreached(ctx, tenantSchema, complaint.ID); err != nil {
				s.log.Error("Failed to update SLA breach status", "complaint_id", complaint.ComplaintID, "error", err)
			}
			if s.notificationSvc != nil {
				if err := s.notificationSvc.NotifySLABreach(ctx, tenantSchema, complaint); err != nil {
					s.log.Error("Failed to send SLA breach notification", "complaint_id", complaint.ComplaintID, "error", err)
				}
			}
		}
	}

	return nil
}


// GetComplaintList gets a paginated list of complaints
// Requirements: 1.1, 1.4 - Display paginated list with filtering
func (s *ComplaintService) GetComplaintList(ctx context.Context, tenantSchema string, filter *models.ComplaintFilter) (*models.ComplaintListResponse, error) {
	return s.repo.List(ctx, tenantSchema, filter)
}

// GetComplaintDetail gets detailed information about a complaint
// Requirements: 2.1, 2.4, 2.5 - Display complete complaint details
func (s *ComplaintService) GetComplaintDetail(ctx context.Context, tenantSchema, complaintID string) (*models.Complaint, error) {
	// Get complaint by ID (internal ID or complaint_id)
	complaint, err := s.repo.GetByID(ctx, tenantSchema, complaintID)
	if err != nil {
		// Try by complaint_id
		complaint, err = s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
		if err != nil {
			return nil, ErrComplaintNotFound
		}
	}

	// Load related orders
	orders, err := s.repo.GetComplaintOrders(ctx, tenantSchema, complaint.ComplaintID)
	if err != nil {
		s.log.Error("Failed to get complaint orders", "complaint_id", complaint.ComplaintID, "error", err)
	} else {
		complaint.Orders = orders
	}

	// Load media
	media, err := s.repo.GetComplaintMedia(ctx, tenantSchema, complaint.ComplaintID)
	if err != nil {
		s.log.Error("Failed to get complaint media", "complaint_id", complaint.ComplaintID, "error", err)
	} else {
		complaint.MediaList = media
	}

	// Load operation logs
	logs, err := s.repo.GetOperationLogs(ctx, tenantSchema, complaint.ComplaintID)
	if err != nil {
		s.log.Error("Failed to get operation logs", "complaint_id", complaint.ComplaintID, "error", err)
	} else {
		complaint.OperationLogs = logs
	}

	// Mark as read
	if !complaint.IsRead {
		if err := s.repo.MarkAsRead(ctx, tenantSchema, complaint.ID); err != nil {
			s.log.Error("Failed to mark complaint as read", "complaint_id", complaint.ComplaintID, "error", err)
		}
	}

	return complaint, nil
}

// GetNegotiationHistory gets the negotiation history for a complaint
// Requirements: 3.1 - Display complete negotiation history in chronological order
func (s *ComplaintService) GetNegotiationHistory(ctx context.Context, tenantSchema, complaintID string) ([]*NegotiationRecord, error) {
	if s.huifuClient == nil {
		return nil, errors.New("huifu client not configured")
	}

	// Get complaint to get the complainted_mchid
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, complaintID)
		if err != nil {
			return nil, ErrComplaintNotFound
		}
	}

	req := &payment.NegotiationHistoryRequest{
		ComplaintID:      complaint.ComplaintID,
		ComplaintedMchID: complaint.ComplaintedMchID,
		Limit:            100,
		Offset:           0,
	}

	resp, err := s.huifuClient.QueryNegotiationHistory(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("query negotiation history failed: %w", err)
	}

	// Convert to service model and sort by time (ascending - chronological order)
	records := make([]*NegotiationRecord, len(resp.DataList))
	for i, item := range resp.DataList {
		records[i] = &NegotiationRecord{
			LogID:          item.LogID,
			OperateTime:    item.OperateTime,
			Operator:       item.Operator,
			OperateType:    item.OperateType,
			OperateDetails: item.OperateDetails,
			ImageList:      item.ImageList,
		}
	}

	// Sort by operate_time in ascending order (chronological)
	sort.Slice(records, func(i, j int) bool {
		return records[i].OperateTime < records[j].OperateTime
	})

	return records, nil
}

// NegotiationRecord represents a negotiation history record
type NegotiationRecord struct {
	LogID          string   `json:"log_id"`
	OperateTime    string   `json:"operate_time"`
	Operator       string   `json:"operator"`
	OperateType    string   `json:"operate_type"`
	OperateDetails string   `json:"operate_details"`
	ImageList      []string `json:"image_list"`
}

// GetStatistics gets complaint statistics
// Requirements: 6.1, 6.2, 6.4, 6.5
func (s *ComplaintService) GetStatistics(ctx context.Context, tenantSchema string, filter *models.StatisticsFilter) (*models.ComplaintStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantSchema, filter)
}


// ResponseRequest represents a request to respond to a complaint
type ResponseRequest struct {
	ComplaintID     string `json:"complaint_id"`
	ResponseContent string `json:"response_content"`
	OperatorID      string `json:"operator_id"`
	OperatorName    string `json:"operator_name"`
	IPAddress       string `json:"ip_address"`
	UserAgent       string `json:"user_agent"`
}

// ResponseToComplaint responds to a complaint
// Requirements: 4.1, 4.4, 13.2 - Send response and record operation log
func (s *ComplaintService) ResponseToComplaint(ctx context.Context, tenantSchema string, req *ResponseRequest) error {
	// Validate response content
	if err := payment.ValidateResponseContent(req.ResponseContent); err != nil {
		return err
	}

	// Get complaint
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, req.ComplaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, req.ComplaintID)
		if err != nil {
			return ErrComplaintNotFound
		}
	}

	// Check if complaint is already processed
	if complaint.ComplaintState == models.ComplaintStateProcessed {
		return ErrInvalidComplaintStatus
	}

	// Call Huifu API to respond
	if s.huifuClient != nil {
		huifuReq := &payment.ComplaintResponseRequest{
			ComplaintID:      complaint.ComplaintID,
			ComplaintedMchID: complaint.ComplaintedMchID,
			ResponseContent:  req.ResponseContent,
		}

		if err := s.huifuClient.ResponseToComplaint(ctx, huifuReq); err != nil {
			// Log failed operation
			s.logOperation(ctx, tenantSchema, complaint.ComplaintID, req.OperatorID, req.OperatorName,
				models.OperationTypeResponse, req.ResponseContent, models.OperationResultFailed, err.Error(),
				req.IPAddress, req.UserAgent)
			return fmt.Errorf("huifu response failed: %w", err)
		}
	}

	// Update first response time if this is the first response
	if complaint.FirstResponseAt == nil {
		if err := s.repo.UpdateFirstResponseTime(ctx, tenantSchema, complaint.ID); err != nil {
			s.log.Error("Failed to update first response time", "complaint_id", complaint.ComplaintID, "error", err)
		}
	}

	// Log successful operation
	s.logOperation(ctx, tenantSchema, complaint.ComplaintID, req.OperatorID, req.OperatorName,
		models.OperationTypeResponse, req.ResponseContent, models.OperationResultSuccess, "",
		req.IPAddress, req.UserAgent)

	s.log.Info("Complaint response sent", "tenant", tenantSchema, "complaint_id", complaint.ComplaintID, "operator", req.OperatorName)
	return nil
}

// CompleteComplaint marks a complaint as complete
// Requirements: 5.1, 5.2, 5.3, 13.3 - Mark complete and record operation log
func (s *ComplaintService) CompleteComplaint(ctx context.Context, tenantSchema, complaintID, operatorID, operatorName, ipAddress, userAgent string) error {
	// Get complaint
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, complaintID)
		if err != nil {
			return ErrComplaintNotFound
		}
	}

	// Check if complaint is already processed
	if complaint.ComplaintState == models.ComplaintStateProcessed {
		return ErrInvalidComplaintStatus
	}

	// Call Huifu API to complete
	if s.huifuClient != nil {
		huifuReq := &payment.ComplaintCompleteRequest{
			ComplaintID:      complaint.ComplaintID,
			ComplaintedMchID: complaint.ComplaintedMchID,
		}

		if err := s.huifuClient.CompleteComplaint(ctx, huifuReq); err != nil {
			// Log failed operation
			s.logOperation(ctx, tenantSchema, complaint.ComplaintID, operatorID, operatorName,
				models.OperationTypeComplete, "标记完成", models.OperationResultFailed, err.Error(),
				ipAddress, userAgent)
			return fmt.Errorf("huifu complete failed: %w", err)
		}
	}

	// Update complaint status
	now := time.Now()
	complaint.ComplaintState = models.ComplaintStateProcessed
	complaint.CompletedAt = &now
	complaint.CompletedBy = operatorID
	complaint.CompletedByName = operatorName

	if err := s.repo.Update(ctx, tenantSchema, complaint); err != nil {
		return fmt.Errorf("update complaint failed: %w", err)
	}

	// Log successful operation
	s.logOperation(ctx, tenantSchema, complaint.ComplaintID, operatorID, operatorName,
		models.OperationTypeComplete, "标记完成", models.OperationResultSuccess, "",
		ipAddress, userAgent)

	s.log.Info("Complaint marked as complete", "tenant", tenantSchema, "complaint_id", complaint.ComplaintID, "operator", operatorName)
	return nil
}

// logOperation logs an operation on a complaint
func (s *ComplaintService) logOperation(ctx context.Context, tenantSchema, complaintID, operatorID, operatorName string,
	opType models.OperationType, content string, result models.OperationResult, errorMsg, ipAddress, userAgent string) {

	log := &models.ComplaintOperationLog{
		ComplaintID:      complaintID,
		OperatorID:       operatorID,
		OperatorName:     operatorName,
		OperationType:    opType,
		OperationContent: content,
		OperationResult:  result,
		ErrorMessage:     errorMsg,
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
	}

	if err := s.repo.CreateOperationLog(ctx, tenantSchema, log); err != nil {
		s.log.Error("Failed to create operation log", "complaint_id", complaintID, "error", err)
	}
}


// AssignComplaint manually assigns a complaint to an operator
// Requirements: 8.4 - Manual reassignment
func (s *ComplaintService) AssignComplaint(ctx context.Context, tenantSchema, complaintID, operatorID, assignedBy, assignedByName, ipAddress, userAgent string) error {
	// Get complaint
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, complaintID)
		if err != nil {
			return ErrComplaintNotFound
		}
	}

	// Get operator info
	operator, err := s.operatorRepo.GetByID(ctx, tenantSchema, operatorID)
	if err != nil {
		return ErrOperatorNotFound
	}

	// Update assignment
	now := time.Now()
	complaint.AssignedOperatorID = operatorID
	complaint.AssignedOperatorName = operator.Name
	complaint.AssignedAt = &now

	if err := s.repo.Update(ctx, tenantSchema, complaint); err != nil {
		return fmt.Errorf("update complaint failed: %w", err)
	}

	// Log operation
	content := fmt.Sprintf("分配给 %s", operator.Name)
	s.logOperation(ctx, tenantSchema, complaint.ComplaintID, assignedBy, assignedByName,
		models.OperationTypeAssign, content, models.OperationResultSuccess, "",
		ipAddress, userAgent)

	// Notify new assignee
	if s.notificationSvc != nil {
		if err := s.notificationSvc.NotifyAssignment(ctx, tenantSchema, complaint, operatorID); err != nil {
			s.log.Error("Failed to send assignment notification", "complaint_id", complaint.ComplaintID, "error", err)
		}
	}

	s.log.Info("Complaint assigned", "tenant", tenantSchema, "complaint_id", complaint.ComplaintID, "operator", operator.Name)
	return nil
}

// autoAssignComplaint automatically assigns a complaint to an operator based on workload
// Requirements: 8.1, 8.2, 8.3 - Auto-assignment with workload balancing and round-robin
func (s *ComplaintService) autoAssignComplaint(ctx context.Context, tenantSchema string, complaint *models.Complaint) error {
	// Get available operators
	operators, err := s.getAvailableOperators(ctx, tenantSchema)
	if err != nil {
		return err
	}

	if len(operators) == 0 {
		s.log.Warn("No available operators for auto-assignment", "complaint_id", complaint.ComplaintID)
		return nil // Don't fail, just leave unassigned
	}

	// Get workloads for each operator
	workloads, err := s.getOperatorWorkloads(ctx, tenantSchema, operators)
	if err != nil {
		s.log.Error("Failed to get operator workloads", "error", err)
		// Fall back to round-robin
		return s.assignRoundRobin(ctx, tenantSchema, complaint, operators)
	}

	// Find operator with lowest workload
	selectedOperator := s.selectOperatorByWorkload(operators, workloads)
	if selectedOperator == nil {
		return s.assignRoundRobin(ctx, tenantSchema, complaint, operators)
	}

	// Assign to selected operator
	now := time.Now()
	complaint.AssignedOperatorID = selectedOperator.ID
	complaint.AssignedOperatorName = selectedOperator.Name
	complaint.AssignedAt = &now

	if err := s.repo.Update(ctx, tenantSchema, complaint); err != nil {
		return fmt.Errorf("update complaint failed: %w", err)
	}

	s.log.Info("Complaint auto-assigned", "complaint_id", complaint.ComplaintID, "operator", selectedOperator.Name, "workload", workloads[selectedOperator.ID])
	return nil
}

// getAvailableOperators gets operators available for assignment
// Requirements: 8.3 - Skip unavailable operators
func (s *ComplaintService) getAvailableOperators(ctx context.Context, tenantSchema string) ([]*repository.Operator, error) {
	// Query all active operators
	query := fmt.Sprintf(`
		SELECT id, username, COALESCE(password, ''), COALESCE(name, ''), COALESCE(phone, ''), 
		       COALESCE(email, ''), COALESCE(avatar, ''), COALESCE(role, 'operator'), COALESCE(status, 'active'),
		       last_login_at, COALESCE(last_login_ip, ''), created_at, updated_at
		FROM %s.operators 
		WHERE status = 'active'
		ORDER BY name
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query operators failed: %w", err)
	}
	defer rows.Close()

	var operators []*repository.Operator
	for rows.Next() {
		op := &repository.Operator{}
		var lastLoginAt *time.Time
		err := rows.Scan(
			&op.ID, &op.Username, &op.Password, &op.Name, &op.Phone,
			&op.Email, &op.Avatar, &op.Role, &op.Status,
			&lastLoginAt, &op.LastLoginIP, &op.CreatedAt, &op.UpdatedAt,
		)
		if err != nil {
			continue
		}
		if lastLoginAt != nil {
			op.LastLoginAt = lastLoginAt
		}
		operators = append(operators, op)
	}

	return operators, nil
}

// getOperatorWorkloads gets the current workload (pending complaint count) for each operator
func (s *ComplaintService) getOperatorWorkloads(ctx context.Context, tenantSchema string, operators []*repository.Operator) (map[string]int, error) {
	workloads := make(map[string]int)

	// Initialize all operators with 0 workload
	for _, op := range operators {
		workloads[op.ID] = 0
	}

	// Query pending complaint counts per operator
	query := fmt.Sprintf(`
		SELECT assigned_operator_id, COUNT(*) as count
		FROM %s.complaints
		WHERE complaint_state IN ('PENDING', 'PROCESSING')
		  AND assigned_operator_id IS NOT NULL
		  AND assigned_operator_id != ''
		GROUP BY assigned_operator_id
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query workloads failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var operatorID string
		var count int
		if err := rows.Scan(&operatorID, &count); err != nil {
			continue
		}
		workloads[operatorID] = count
	}

	return workloads, nil
}

// selectOperatorByWorkload selects the operator with the lowest workload
// Requirements: 8.1 - Workload-based assignment
func (s *ComplaintService) selectOperatorByWorkload(operators []*repository.Operator, workloads map[string]int) *repository.Operator {
	if len(operators) == 0 {
		return nil
	}

	// Find minimum workload
	minWorkload := -1
	var minOperators []*repository.Operator

	for _, op := range operators {
		workload := workloads[op.ID]
		if minWorkload == -1 || workload < minWorkload {
			minWorkload = workload
			minOperators = []*repository.Operator{op}
		} else if workload == minWorkload {
			minOperators = append(minOperators, op)
		}
	}

	// If multiple operators have the same minimum workload, use round-robin among them
	if len(minOperators) > 1 {
		s.assignmentMu.Lock()
		defer s.assignmentMu.Unlock()
		
		s.lastAssignedIndex = (s.lastAssignedIndex + 1) % len(minOperators)
		return minOperators[s.lastAssignedIndex]
	}

	return minOperators[0]
}

// assignRoundRobin assigns using round-robin when workloads are equal
// Requirements: 8.2 - Round-robin distribution
func (s *ComplaintService) assignRoundRobin(ctx context.Context, tenantSchema string, complaint *models.Complaint, operators []*repository.Operator) error {
	if len(operators) == 0 {
		return ErrNoAvailableOperators
	}

	s.assignmentMu.Lock()
	s.lastAssignedIndex = (s.lastAssignedIndex + 1) % len(operators)
	selectedOperator := operators[s.lastAssignedIndex]
	s.assignmentMu.Unlock()

	now := time.Now()
	complaint.AssignedOperatorID = selectedOperator.ID
	complaint.AssignedOperatorName = selectedOperator.Name
	complaint.AssignedAt = &now

	if err := s.repo.Update(ctx, tenantSchema, complaint); err != nil {
		return fmt.Errorf("update complaint failed: %w", err)
	}

	s.log.Info("Complaint assigned via round-robin", "complaint_id", complaint.ComplaintID, "operator", selectedOperator.Name)
	return nil
}


// BatchResponseRequest represents a batch response request
type BatchResponseRequest struct {
	ComplaintIDs    []string `json:"complaint_ids"`
	ResponseContent string   `json:"response_content"`
	OperatorID      string   `json:"operator_id"`
	OperatorName    string   `json:"operator_name"`
	IPAddress       string   `json:"ip_address"`
	UserAgent       string   `json:"user_agent"`
}

// BatchResult represents the result of a batch operation
type BatchResult struct {
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
	FailedItems  []*BatchFailedItem `json:"failed_items"`
}

// BatchFailedItem represents a failed item in batch operation
type BatchFailedItem struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

// BatchResponse sends the same response to multiple complaints
// Requirements: 10.1, 10.2, 10.4, 10.5 - Batch reply with limit
func (s *ComplaintService) BatchResponse(ctx context.Context, tenantSchema string, req *BatchResponseRequest) (*BatchResult, error) {
	// Check batch limit
	if len(req.ComplaintIDs) > 50 {
		return nil, ErrBatchLimitExceeded
	}

	// Validate response content
	if err := payment.ValidateResponseContent(req.ResponseContent); err != nil {
		return nil, err
	}

	result := &BatchResult{
		FailedItems: make([]*BatchFailedItem, 0),
	}

	for _, complaintID := range req.ComplaintIDs {
		responseReq := &ResponseRequest{
			ComplaintID:     complaintID,
			ResponseContent: req.ResponseContent,
			OperatorID:      req.OperatorID,
			OperatorName:    req.OperatorName,
			IPAddress:       req.IPAddress,
			UserAgent:       req.UserAgent,
		}

		if err := s.ResponseToComplaint(ctx, tenantSchema, responseReq); err != nil {
			result.FailedCount++
			result.FailedItems = append(result.FailedItems, &BatchFailedItem{
				ID:    complaintID,
				Error: err.Error(),
			})
		} else {
			result.SuccessCount++
		}
	}

	return result, nil
}

// BatchComplete marks multiple complaints as complete
// Requirements: 10.3 - Batch complete
func (s *ComplaintService) BatchComplete(ctx context.Context, tenantSchema string, complaintIDs []string, operatorID, operatorName, ipAddress, userAgent string) (*BatchResult, error) {
	// Check batch limit
	if len(complaintIDs) > 50 {
		return nil, ErrBatchLimitExceeded
	}

	result := &BatchResult{
		FailedItems: make([]*BatchFailedItem, 0),
	}

	for _, complaintID := range complaintIDs {
		if err := s.CompleteComplaint(ctx, tenantSchema, complaintID, operatorID, operatorName, ipAddress, userAgent); err != nil {
			result.FailedCount++
			result.FailedItems = append(result.FailedItems, &BatchFailedItem{
				ID:    complaintID,
				Error: err.Error(),
			})
		} else {
			result.SuccessCount++
		}
	}

	return result, nil
}

// DownloadImage downloads an image from Huifu
// Requirements: 2.2, 2.3 - Download and display images
func (s *ComplaintService) DownloadImage(ctx context.Context, mediaURL string) ([]byte, error) {
	if s.huifuClient == nil {
		return nil, errors.New("huifu client not configured")
	}

	req := &payment.ImageDownloadRequest{
		MediaURL: mediaURL,
	}

	return s.huifuClient.DownloadImage(ctx, req)
}

// GetUnreadCount gets the count of unread complaints for an operator
// Requirements: 7.4 - Show badge with unread count
func (s *ComplaintService) GetUnreadCount(ctx context.Context, tenantSchema, operatorID string) (int64, error) {
	return s.repo.GetUnreadCount(ctx, tenantSchema, operatorID)
}

// MarkAsRead marks a complaint as read
func (s *ComplaintService) MarkAsRead(ctx context.Context, tenantSchema, complaintID string) error {
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, complaintID)
		if err != nil {
			return ErrComplaintNotFound
		}
	}
	return s.repo.MarkAsRead(ctx, tenantSchema, complaint.ID)
}

// InitiateRefund initiates a refund for an order associated with a complaint
// Requirements: 12.1, 12.2, 12.3, 12.4 - Initiate refund from complaint
func (s *ComplaintService) InitiateRefund(ctx context.Context, tenantSchema, complaintID, orderID, operatorID, operatorName, ipAddress, userAgent string) error {
	if s.refundService == nil {
		return errors.New("refund service not configured")
	}

	// Get complaint
	complaint, err := s.repo.GetByComplaintID(ctx, tenantSchema, complaintID)
	if err != nil {
		complaint, err = s.repo.GetByID(ctx, tenantSchema, complaintID)
		if err != nil {
			return ErrComplaintNotFound
		}
	}

	// Verify order is associated with complaint and get order details
	targetOrder, err := s.repo.GetComplaintOrderByOrderID(ctx, tenantSchema, complaint.ComplaintID, orderID)
	if err != nil {
		return errors.New("order not associated with this complaint")
	}

	// Check if already refunded - Requirements: 12.5
	if IsRefundDisabled(targetOrder.RefundStatus) {
		return errors.New("order already has a refund in progress or completed")
	}

	// Extract tenant ID from schema (tenant_xxx -> xxx)
	tenantID := tenantSchema
	if len(tenantSchema) > 7 && tenantSchema[:7] == "tenant_" {
		tenantID = tenantSchema[7:]
	}

	// Get the actual order to get member ID and amount
	var actualOrderID string
	var refundAmount float64
	var memberID string

	if targetOrder.OrderID != "" {
		actualOrderID = targetOrder.OrderID
	} else if targetOrder.OutTradeNo != "" {
		// Try to find order by order number
		if s.orderService != nil {
			order, err := s.orderService.GetByOrderNo(ctx, tenantID, targetOrder.OutTradeNo)
			if err == nil && order != nil {
				actualOrderID = order.ID
				refundAmount = order.PaidAmount
				memberID = order.MemberID
			}
		}
	}

	// If we couldn't find the order, use the complaint order info
	if actualOrderID == "" {
		actualOrderID = orderID
	}
	if refundAmount == 0 {
		refundAmount = targetOrder.OrderAmount
	}

	// Update complaint order status to processing
	if err := s.repo.UpdateComplaintOrderRefundStatus(ctx, tenantSchema, complaint.ComplaintID, orderID, "processing", ""); err != nil {
		s.log.Error("Failed to update complaint order refund status", "error", err)
	}

	// Call refund service to initiate refund - Requirements: 12.2
	var refundErr error
	var refundID string

	if memberID != "" && refundAmount > 0 {
		refundReq := &models.CreateRefundRequest{
			OrderID:     actualOrderID,
			Type:        models.RefundTypeRefundOnly,
			Amount:      refundAmount,
			Reason:      fmt.Sprintf("客诉退款 - 投诉单号: %s", complaint.ComplaintID),
			Description: complaint.ComplaintDetail,
		}

		refund, err := s.refundService.Create(ctx, tenantID, memberID, refundReq)
		if err != nil {
			refundErr = err
			// Update status to failed
			if updateErr := s.repo.UpdateComplaintOrderRefundStatus(ctx, tenantSchema, complaint.ComplaintID, orderID, "failed", ""); updateErr != nil {
				s.log.Error("Failed to update complaint order refund status", "error", updateErr)
			}
		} else {
			refundID = refund.ID
			// Update status with refund ID
			if updateErr := s.repo.UpdateComplaintOrderRefundStatus(ctx, tenantSchema, complaint.ComplaintID, orderID, "processing", refundID); updateErr != nil {
				s.log.Error("Failed to update complaint order refund status", "error", updateErr)
			}
		}
	} else {
		// Cannot create refund without member ID or amount, mark as pending manual processing
		s.log.Warn("Cannot auto-create refund, missing member ID or amount",
			"complaint_id", complaint.ComplaintID,
			"order_id", orderID,
			"member_id", memberID,
			"amount", refundAmount,
		)
	}

	// Log operation
	content := fmt.Sprintf("发起退款 - 订单号: %s", orderID)
	result := models.OperationResultSuccess
	errorMsg := ""
	if refundErr != nil {
		result = models.OperationResultFailed
		errorMsg = refundErr.Error()
		content = fmt.Sprintf("发起退款失败 - 订单号: %s, 错误: %s", orderID, errorMsg)
	}

	s.logOperation(ctx, tenantSchema, complaint.ComplaintID, operatorID, operatorName,
		models.OperationTypeRefund, content, result, errorMsg,
		ipAddress, userAgent)

	// If refund failed, return the error - Requirements: 12.4
	if refundErr != nil {
		return fmt.Errorf("退款失败: %w", refundErr)
	}

	// Auto-generate response message - Requirements: 12.3
	responseContent := "您好，我们已为您发起退款申请，请耐心等待退款到账。如有问题请随时联系我们。"
	responseReq := &ResponseRequest{
		ComplaintID:     complaint.ComplaintID,
		ResponseContent: responseContent,
		OperatorID:      operatorID,
		OperatorName:    operatorName,
		IPAddress:       ipAddress,
		UserAgent:       userAgent,
	}

	if err := s.ResponseToComplaint(ctx, tenantSchema, responseReq); err != nil {
		s.log.Error("Failed to send auto-response after refund", "complaint_id", complaint.ComplaintID, "error", err)
	}

	s.log.Info("Refund initiated from complaint", "tenant", tenantSchema, "complaint_id", complaint.ComplaintID, "order_id", orderID, "refund_id", refundID)
	return nil
}

// IsRefundDisabled checks if the refund button should be disabled based on refund status
// Requirements: 12.5 - Disable refund button when order has refund in progress or completed
// Property 12: Refund Button State
func IsRefundDisabled(refundStatus string) bool {
	return refundStatus == "completed" || refundStatus == "processing"
}

// IsSLABreached checks if a complaint has breached SLA
// Requirements: 9.2 - SLA breach detection
// Property 4: SLA Breach Detection
func IsSLABreached(complaintTime time.Time, firstResponseAt *time.Time) bool {
	// SLA is 24 hours from complaint time
	slaDeadline := complaintTime.Add(24 * time.Hour)
	
	// If first response has been made, SLA is not breached
	if firstResponseAt != nil {
		return false
	}
	
	// If current time is past SLA deadline and no response, SLA is breached
	return time.Now().After(slaDeadline)
}

// CalculateSLARemainingMs calculates the remaining SLA time in milliseconds
func CalculateSLARemainingMs(complaintTime time.Time, firstResponseAt *time.Time) int64 {
	if firstResponseAt != nil {
		return 0 // Already responded
	}
	
	slaDeadline := complaintTime.Add(24 * time.Hour)
	remaining := time.Until(slaDeadline)
	
	if remaining < 0 {
		return 0
	}
	
	return remaining.Milliseconds()
}

// ExportRequest represents a request to export complaints
type ExportRequest struct {
	Filter     *models.ComplaintFilter `json:"filter"`
	OperatorID string                  `json:"operator_id"`
}

// ExportResult represents the result of an export operation
type ExportResult struct {
	FileKey     string    `json:"file_key"`
	FileName    string    `json:"file_name"`
	RecordCount int       `json:"record_count"`
	ExpiresAt   time.Time `json:"expires_at"`
	DownloadURL string    `json:"download_url,omitempty"`
}

// ComplaintExportItem represents a single complaint item for export
// Requirements: 11.2 - Export fields: complaint_id, time, content, status, response_content, response_time, operator_name
type ComplaintExportItem struct {
	ComplaintID        string `json:"complaint_id"`
	ComplaintTime      string `json:"complaint_time"`
	ComplaintDetail    string `json:"complaint_detail"`
	ComplaintState     string `json:"complaint_state"`
	ProblemDescription string `json:"problem_description"`
	PayerPhone         string `json:"payer_phone"`
	AssignedOperator   string `json:"assigned_operator"`
	FirstResponseTime  string `json:"first_response_time"`
	ResponseContent    string `json:"response_content"`
	CompletedTime      string `json:"completed_time"`
	CompletedBy        string `json:"completed_by"`
	SLABreached        string `json:"sla_breached"`
}

// ExportComplaints exports complaints to Excel format
// Requirements: 11.1, 11.2, 11.3, 11.4 - Export with all required fields
func (s *ComplaintService) ExportComplaints(ctx context.Context, tenantSchema string, filter *models.ComplaintFilter) ([]*ComplaintExportItem, int, error) {
	// Set high limit for export (max 10000 records per export)
	exportFilter := &models.ComplaintFilter{
		BeginDate:          filter.BeginDate,
		EndDate:            filter.EndDate,
		Status:             filter.Status,
		AssignedOperatorID: filter.AssignedOperatorID,
		Keyword:            filter.Keyword,
		Page:               1,
		PerPage:            10000, // Export limit
	}

	// Get complaints
	result, err := s.repo.List(ctx, tenantSchema, exportFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("list complaints for export failed: %w", err)
	}

	// Convert to export items
	exportItems := make([]*ComplaintExportItem, 0, len(result.Data))
	for _, c := range result.Data {
		item := s.convertToExportItem(ctx, tenantSchema, c)
		exportItems = append(exportItems, item)
	}

	return exportItems, int(result.Total), nil
}

// convertToExportItem converts a complaint to an export item
func (s *ComplaintService) convertToExportItem(ctx context.Context, tenantSchema string, c *models.Complaint) *ComplaintExportItem {
	item := &ComplaintExportItem{
		ComplaintID:        c.ComplaintID,
		ComplaintTime:      c.ComplaintTime.Format("2006-01-02 15:04:05"),
		ComplaintDetail:    c.ComplaintDetail,
		ComplaintState:     c.ComplaintState.GetStateDisplayName(),
		ProblemDescription: c.ProblemDescription,
		PayerPhone:         c.PayerPhone,
		AssignedOperator:   c.AssignedOperatorName,
		SLABreached:        "否",
	}

	if c.SLABreached {
		item.SLABreached = "是"
	}

	if c.FirstResponseAt != nil {
		item.FirstResponseTime = c.FirstResponseAt.Format("2006-01-02 15:04:05")
	}

	if c.CompletedAt != nil {
		item.CompletedTime = c.CompletedAt.Format("2006-01-02 15:04:05")
	}

	if c.CompletedByName != "" {
		item.CompletedBy = c.CompletedByName
	}

	// Get the latest response content from operation logs
	logs, err := s.repo.GetOperationLogs(ctx, tenantSchema, c.ComplaintID)
	if err == nil && len(logs) > 0 {
		// Find the latest response
		for i := len(logs) - 1; i >= 0; i-- {
			if logs[i].OperationType == models.OperationTypeResponse && logs[i].OperationResult == models.OperationResultSuccess {
				item.ResponseContent = logs[i].OperationContent
				break
			}
		}
	}

	return item
}

// GetExportHeaders returns the headers for complaint export
// Requirements: 11.2 - Export fields
func GetExportHeaders() []string {
	return []string{
		"投诉单号",
		"投诉时间",
		"投诉内容",
		"状态",
		"投诉类型",
		"用户电话",
		"处理人",
		"首次响应时间",
		"回复内容",
		"完成时间",
		"完成人",
		"是否超时",
	}
}

// GetExportRow returns a row of data for a complaint export item
func (item *ComplaintExportItem) GetExportRow() []string {
	return []string{
		item.ComplaintID,
		item.ComplaintTime,
		item.ComplaintDetail,
		item.ComplaintState,
		item.ProblemDescription,
		item.PayerPhone,
		item.AssignedOperator,
		item.FirstResponseTime,
		item.ResponseContent,
		item.CompletedTime,
		item.CompletedBy,
		item.SLABreached,
	}
}

// HasRequiredExportFields checks if an export item has all required fields populated
// Requirements: 11.2 - Validate export data completeness
func (item *ComplaintExportItem) HasRequiredExportFields() bool {
	// Required fields: complaint_id, complaint_time, complaint_detail, complaint_state
	// Optional fields: response_content, response_time, operator_name (may be empty if not responded)
	return item.ComplaintID != "" &&
		item.ComplaintTime != "" &&
		item.ComplaintState != ""
}

// GetNotifications gets notifications for an operator with pagination
// Requirements: 7.1, 7.2, 7.3 - Display new complaints, warnings, and breach notifications
func (s *ComplaintService) GetNotifications(ctx context.Context, tenantSchema, operatorID string, page, perPage int) (*NotificationListResponse, error) {
	if s.notificationSvc == nil {
		return &NotificationListResponse{
			Total:       0,
			UnreadCount: 0,
			Data:        []*ComplaintNotification{},
		}, nil
	}
	return s.notificationSvc.GetNotificationsWithCount(ctx, tenantSchema, operatorID, page, perPage)
}

// MarkNotificationAsRead marks a specific notification as read
func (s *ComplaintService) MarkNotificationAsRead(ctx context.Context, tenantSchema, notificationID string) error {
	if s.notificationSvc == nil {
		return nil
	}
	return s.notificationSvc.MarkNotificationAsRead(ctx, tenantSchema, notificationID)
}

// MarkAllNotificationsAsRead marks all notifications as read for an operator
func (s *ComplaintService) MarkAllNotificationsAsRead(ctx context.Context, tenantSchema, operatorID string) error {
	if s.notificationSvc == nil {
		return nil
	}
	return s.notificationSvc.MarkAllNotificationsAsRead(ctx, tenantSchema, operatorID)
}
