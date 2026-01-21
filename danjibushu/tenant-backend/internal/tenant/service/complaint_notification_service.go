package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// NotificationType represents the type of complaint notification
type NotificationType string

const (
	NotificationTypeNewComplaint NotificationType = "new_complaint" // 新投诉
	NotificationTypeSLAWarning   NotificationType = "sla_warning"   // SLA预警
	NotificationTypeSLABreach    NotificationType = "sla_breach"    // SLA超时
	NotificationTypeAssigned     NotificationType = "assigned"      // 分配通知
)

// ComplaintNotification represents a notification record
type ComplaintNotification struct {
	ID               string           `json:"id"`
	ComplaintID      string           `json:"complaint_id"`
	ComplaintNo      string           `json:"complaint_no"`      // Same as ComplaintID, for frontend compatibility
	NotificationType NotificationType `json:"type"`              // Changed from notification_type to type for frontend
	TargetOperatorID string           `json:"target_operator_id"` // Empty means all operators
	Title            string           `json:"title"`
	Content          string           `json:"content"`
	IsRead           bool             `json:"is_read"`
	ReadAt           *time.Time       `json:"read_at"`
	CreatedAt        time.Time        `json:"created_at"`
}

// ComplaintNotificationService handles complaint notifications
// Requirements: 7.1, 7.2, 7.3, 7.4
type ComplaintNotificationService struct {
	db         *database.PostgresPool
	log        *logger.Logger
	messageSvc *MessageService
}

// NewComplaintNotificationService creates a new ComplaintNotificationService
func NewComplaintNotificationService(db *database.PostgresPool, log *logger.Logger) *ComplaintNotificationService {
	return &ComplaintNotificationService{
		db:  db,
		log: log,
	}
}

// SetMessageService sets the message service for sending notifications
func (s *ComplaintNotificationService) SetMessageService(svc *MessageService) {
	s.messageSvc = svc
}

// NotifyNewComplaint sends notification for a new complaint
// Requirements: 7.1 - Send notification to assigned operator or all operators
// Property 15: Notification Trigger on New Complaint
func (s *ComplaintNotificationService) NotifyNewComplaint(ctx context.Context, tenantSchema string, complaint *models.Complaint) error {
	title := "新投诉提醒"
	content := fmt.Sprintf("收到新的客户投诉，投诉单号: %s，投诉类型: %s，请及时处理。",
		complaint.ComplaintID, complaint.ProblemDescription)

	// Create notification record
	notification := &ComplaintNotification{
		ID:               uuid.New().String(),
		ComplaintID:      complaint.ComplaintID,
		ComplaintNo:      complaint.ComplaintID,
		NotificationType: NotificationTypeNewComplaint,
		TargetOperatorID: complaint.AssignedOperatorID, // Empty if unassigned
		Title:            title,
		Content:          content,
		IsRead:           false,
		CreatedAt:        time.Now(),
	}

	// Persist notification
	if err := s.createNotification(ctx, tenantSchema, notification); err != nil {
		s.log.Error("Failed to persist notification", "error", err)
		// Continue to send notification even if persistence fails
	}

	// If assigned to specific operator, notify them
	if complaint.AssignedOperatorID != "" {
		return s.sendNotification(ctx, tenantSchema, complaint.AssignedOperatorID, title, content, "new_complaint", complaint.ComplaintID)
	}

	// Otherwise, notify all operators
	return s.notifyAllOperators(ctx, tenantSchema, title, content, "new_complaint", complaint.ComplaintID)
}

// NotifySLAWarning sends SLA warning notification
// Requirements: 7.2 - Send urgent reminder when approaching SLA breach
// Property 16: SLA Warning Trigger
func (s *ComplaintNotificationService) NotifySLAWarning(ctx context.Context, tenantSchema string, complaint *models.Complaint) error {
	title := "SLA预警提醒"
	content := fmt.Sprintf("投诉单号 %s 即将超时，剩余时间不足4小时，请尽快处理！",
		complaint.ComplaintID)

	// Create notification record
	notification := &ComplaintNotification{
		ID:               uuid.New().String(),
		ComplaintID:      complaint.ComplaintID,
		ComplaintNo:      complaint.ComplaintID,
		NotificationType: NotificationTypeSLAWarning,
		TargetOperatorID: complaint.AssignedOperatorID,
		Title:            title,
		Content:          content,
		IsRead:           false,
		CreatedAt:        time.Now(),
	}

	// Persist notification
	if err := s.createNotification(ctx, tenantSchema, notification); err != nil {
		s.log.Error("Failed to persist SLA warning notification", "error", err)
	}

	// Notify assigned operator
	if complaint.AssignedOperatorID != "" {
		return s.sendNotification(ctx, tenantSchema, complaint.AssignedOperatorID, title, content, "sla_warning", complaint.ComplaintID)
	}

	// Notify all operators if unassigned
	return s.notifyAllOperators(ctx, tenantSchema, title, content, "sla_warning", complaint.ComplaintID)
}

// NotifySLABreach sends SLA breach notification
// Requirements: 7.3 - Send escalation notification to supervisor
func (s *ComplaintNotificationService) NotifySLABreach(ctx context.Context, tenantSchema string, complaint *models.Complaint) error {
	title := "SLA超时警告"
	content := fmt.Sprintf("投诉单号 %s 已超过24小时未响应，已违反SLA要求，请立即处理！",
		complaint.ComplaintID)

	// Create notification record for breach
	notification := &ComplaintNotification{
		ID:               uuid.New().String(),
		ComplaintID:      complaint.ComplaintID,
		ComplaintNo:      complaint.ComplaintID,
		NotificationType: NotificationTypeSLABreach,
		TargetOperatorID: complaint.AssignedOperatorID,
		Title:            title,
		Content:          content,
		IsRead:           false,
		CreatedAt:        time.Now(),
	}

	// Persist notification
	if err := s.createNotification(ctx, tenantSchema, notification); err != nil {
		s.log.Error("Failed to persist SLA breach notification", "error", err)
	}

	// Notify assigned operator and supervisors
	if complaint.AssignedOperatorID != "" {
		if err := s.sendNotification(ctx, tenantSchema, complaint.AssignedOperatorID, title, content, "sla_breach", complaint.ComplaintID); err != nil {
			s.log.Error("Failed to notify assigned operator of SLA breach", "error", err)
		}
	}

	// Also notify supervisors (operators with admin role)
	return s.notifySupervisors(ctx, tenantSchema, title, content, "sla_breach", complaint.ComplaintID)
}

// NotifyAssignment sends notification when a complaint is assigned
func (s *ComplaintNotificationService) NotifyAssignment(ctx context.Context, tenantSchema string, complaint *models.Complaint, operatorID string) error {
	title := "投诉分配通知"
	content := fmt.Sprintf("您有新的投诉需要处理，投诉单号: %s，投诉类型: %s",
		complaint.ComplaintID, complaint.ProblemDescription)

	// Create notification record
	notification := &ComplaintNotification{
		ID:               uuid.New().String(),
		ComplaintID:      complaint.ComplaintID,
		ComplaintNo:      complaint.ComplaintID,
		NotificationType: NotificationTypeAssigned,
		TargetOperatorID: operatorID,
		Title:            title,
		Content:          content,
		IsRead:           false,
		CreatedAt:        time.Now(),
	}

	// Persist notification
	if err := s.createNotification(ctx, tenantSchema, notification); err != nil {
		s.log.Error("Failed to persist assignment notification", "error", err)
	}

	return s.sendNotification(ctx, tenantSchema, operatorID, title, content, "assignment", complaint.ComplaintID)
}

// createNotification persists a notification to the database
func (s *ComplaintNotificationService) createNotification(ctx context.Context, tenantSchema string, notification *ComplaintNotification) error {
	query := fmt.Sprintf(`
		INSERT INTO %s.complaint_notifications 
		(id, complaint_id, notification_type, target_operator_id, title, content, is_read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query,
		notification.ID,
		notification.ComplaintID,
		string(notification.NotificationType),
		notification.TargetOperatorID,
		notification.Title,
		notification.Content,
		notification.IsRead,
		notification.CreatedAt,
	)

	return err
}

// sendNotification sends a notification to a specific operator
func (s *ComplaintNotificationService) sendNotification(ctx context.Context, tenantSchema, operatorID, title, content, notificationType, complaintID string) error {
	s.log.Info("Sending complaint notification",
		"tenant", tenantSchema,
		"operator_id", operatorID,
		"type", notificationType,
		"complaint_id", complaintID,
		"title", title,
	)

	// TODO: Implement actual notification sending via WebSocket, push notification, etc.
	// For now, just log the notification

	return nil
}

// notifyAllOperators sends notification to all active operators
func (s *ComplaintNotificationService) notifyAllOperators(ctx context.Context, tenantSchema, title, content, notificationType, complaintID string) error {
	// Query all active operators
	query := fmt.Sprintf(`
		SELECT id FROM %s.operators WHERE status = 'active'
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return fmt.Errorf("query operators failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var operatorID string
		if err := rows.Scan(&operatorID); err != nil {
			continue
		}
		if err := s.sendNotification(ctx, tenantSchema, operatorID, title, content, notificationType, complaintID); err != nil {
			s.log.Error("Failed to send notification to operator", "operator_id", operatorID, "error", err)
		}
	}

	return nil
}

// notifySupervisors sends notification to supervisors (admin role operators)
func (s *ComplaintNotificationService) notifySupervisors(ctx context.Context, tenantSchema, title, content, notificationType, complaintID string) error {
	// Query supervisors (operators with admin role)
	query := fmt.Sprintf(`
		SELECT id FROM %s.operators WHERE status = 'active' AND role = 'admin'
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return fmt.Errorf("query supervisors failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var operatorID string
		if err := rows.Scan(&operatorID); err != nil {
			continue
		}
		if err := s.sendNotification(ctx, tenantSchema, operatorID, title, content, notificationType, complaintID); err != nil {
			s.log.Error("Failed to send notification to supervisor", "operator_id", operatorID, "error", err)
		}
	}

	return nil
}

// GetUnreadCount gets the count of unread notifications for an operator
// Requirements: 7.4 - Show badge with unread count
func (s *ComplaintNotificationService) GetUnreadCount(ctx context.Context, tenantSchema, operatorID string) (int64, error) {
	// Count unread notifications from complaint_notifications table
	// Include notifications targeted to this operator OR to all operators (empty target)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaint_notifications 
		WHERE is_read = FALSE 
		  AND (target_operator_id = $1 OR target_operator_id IS NULL OR target_operator_id = '')
	`, tenantSchema)

	var count int64
	err := s.db.Pool().QueryRow(ctx, query, operatorID).Scan(&count)
	if err != nil {
		// If table doesn't exist, fall back to counting unread complaints
		return s.getUnreadComplaintCount(ctx, tenantSchema, operatorID)
	}
	return count, nil
}

// getUnreadComplaintCount is a fallback method to count unread complaints
func (s *ComplaintNotificationService) getUnreadComplaintCount(ctx context.Context, tenantSchema, operatorID string) (int64, error) {
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaints 
		WHERE is_read = FALSE 
		  AND (assigned_operator_id = $1 OR assigned_operator_id IS NULL OR assigned_operator_id = '')
	`, tenantSchema)

	var count int64
	err := s.db.Pool().QueryRow(ctx, query, operatorID).Scan(&count)
	return count, err
}

// MarkAsRead marks notifications as read for an operator
// Requirements: 7.4 - Mark notifications as read
func (s *ComplaintNotificationService) MarkAsRead(ctx context.Context, tenantSchema, operatorID string, complaintIDs []string) error {
	if len(complaintIDs) == 0 {
		return nil
	}

	now := time.Now()

	// Mark notifications as read in complaint_notifications table
	notificationQuery := fmt.Sprintf(`
		UPDATE %s.complaint_notifications 
		SET is_read = TRUE, read_at = $1
		WHERE complaint_id = ANY($2)
		  AND (target_operator_id = $3 OR target_operator_id IS NULL OR target_operator_id = '')
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, notificationQuery, now, complaintIDs, operatorID)
	if err != nil {
		s.log.Error("Failed to mark notifications as read", "error", err)
	}

	// Also mark complaints as read
	complaintQuery := fmt.Sprintf(`
		UPDATE %s.complaints 
		SET is_read = TRUE, read_at = $1, updated_at = NOW()
		WHERE complaint_id = ANY($2)
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, complaintQuery, now, complaintIDs)
	return err
}

// MarkNotificationAsRead marks a specific notification as read by notification ID
func (s *ComplaintNotificationService) MarkNotificationAsRead(ctx context.Context, tenantSchema, notificationID string) error {
	query := fmt.Sprintf(`
		UPDATE %s.complaint_notifications 
		SET is_read = TRUE, read_at = NOW()
		WHERE id = $1
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query, notificationID)
	return err
}

// MarkAllNotificationsAsRead marks all notifications as read for an operator
func (s *ComplaintNotificationService) MarkAllNotificationsAsRead(ctx context.Context, tenantSchema, operatorID string) error {
	query := fmt.Sprintf(`
		UPDATE %s.complaint_notifications 
		SET is_read = TRUE, read_at = NOW()
		WHERE is_read = FALSE
		  AND (target_operator_id = $1 OR target_operator_id IS NULL OR target_operator_id = '')
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query, operatorID)
	return err
}

// NotificationListResponse represents the response for notification list
type NotificationListResponse struct {
	Total       int64                    `json:"total"`
	UnreadCount int64                    `json:"unread_count"`
	Data        []*ComplaintNotification `json:"data"`
}

// GetNotifications gets notifications for an operator with pagination
func (s *ComplaintNotificationService) GetNotifications(ctx context.Context, tenantSchema, operatorID string, limit int) ([]*ComplaintNotification, error) {
	if limit <= 0 {
		limit = 20
	}

	query := fmt.Sprintf(`
		SELECT id, complaint_id, notification_type, COALESCE(target_operator_id, ''), 
		       title, content, is_read, read_at, created_at
		FROM %s.complaint_notifications 
		WHERE (target_operator_id = $1 OR target_operator_id IS NULL OR target_operator_id = '')
		ORDER BY created_at DESC
		LIMIT $2
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query, operatorID, limit)
	if err != nil {
		return nil, fmt.Errorf("query notifications failed: %w", err)
	}
	defer rows.Close()

	var notifications []*ComplaintNotification
	for rows.Next() {
		n := &ComplaintNotification{}
		var notificationType string
		err := rows.Scan(
			&n.ID, &n.ComplaintID, &notificationType, &n.TargetOperatorID,
			&n.Title, &n.Content, &n.IsRead, &n.ReadAt, &n.CreatedAt,
		)
		if err != nil {
			continue
		}
		n.NotificationType = NotificationType(notificationType)
		n.ComplaintNo = n.ComplaintID // Set complaint_no for frontend compatibility
		notifications = append(notifications, n)
	}

	return notifications, nil
}

// GetNotificationsWithCount gets notifications for an operator with pagination and count
func (s *ComplaintNotificationService) GetNotificationsWithCount(ctx context.Context, tenantSchema, operatorID string, page, perPage int) (*NotificationListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaint_notifications 
		WHERE (target_operator_id = $1 OR target_operator_id IS NULL OR target_operator_id = '')
	`, tenantSchema)

	var total int64
	if err := s.db.Pool().QueryRow(ctx, countQuery, operatorID).Scan(&total); err != nil {
		return nil, fmt.Errorf("count notifications failed: %w", err)
	}

	// Get unread count
	unreadCount, err := s.GetUnreadCount(ctx, tenantSchema, operatorID)
	if err != nil {
		s.log.Error("Failed to get unread count", "error", err)
		unreadCount = 0
	}

	// Get notifications with pagination
	query := fmt.Sprintf(`
		SELECT id, complaint_id, notification_type, COALESCE(target_operator_id, ''), 
		       title, content, is_read, read_at, created_at
		FROM %s.complaint_notifications 
		WHERE (target_operator_id = $1 OR target_operator_id IS NULL OR target_operator_id = '')
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query, operatorID, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("query notifications failed: %w", err)
	}
	defer rows.Close()

	var notifications []*ComplaintNotification
	for rows.Next() {
		n := &ComplaintNotification{}
		var notificationType string
		err := rows.Scan(
			&n.ID, &n.ComplaintID, &notificationType, &n.TargetOperatorID,
			&n.Title, &n.Content, &n.IsRead, &n.ReadAt, &n.CreatedAt,
		)
		if err != nil {
			continue
		}
		n.NotificationType = NotificationType(notificationType)
		n.ComplaintNo = n.ComplaintID // Set complaint_no for frontend compatibility
		notifications = append(notifications, n)
	}

	return &NotificationListResponse{
		Total:       total,
		UnreadCount: unreadCount,
		Data:        notifications,
	}, nil
}

// GetPendingSummary gets a summary of pending complaints for an operator
// Requirements: 7.5 - Display summary of pending complaints on login
func (s *ComplaintNotificationService) GetPendingSummary(ctx context.Context, tenantSchema, operatorID string) (*PendingSummary, error) {
	summary := &PendingSummary{}

	// Count pending complaints assigned to this operator
	pendingQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaints 
		WHERE complaint_state = 'PENDING'
		  AND (assigned_operator_id = $1 OR assigned_operator_id IS NULL OR assigned_operator_id = '')
	`, tenantSchema)

	if err := s.db.Pool().QueryRow(ctx, pendingQuery, operatorID).Scan(&summary.PendingCount); err != nil {
		s.log.Error("Failed to count pending complaints", "error", err)
	}

	// Count SLA at risk complaints
	atRiskQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaints 
		WHERE complaint_state IN ('PENDING', 'PROCESSING')
		  AND sla_deadline IS NOT NULL
		  AND sla_deadline > NOW()
		  AND sla_deadline <= NOW() + INTERVAL '4 hours'
		  AND first_response_at IS NULL
		  AND (assigned_operator_id = $1 OR assigned_operator_id IS NULL OR assigned_operator_id = '')
	`, tenantSchema)

	if err := s.db.Pool().QueryRow(ctx, atRiskQuery, operatorID).Scan(&summary.SLAAtRiskCount); err != nil {
		s.log.Error("Failed to count SLA at risk complaints", "error", err)
	}

	// Count SLA breached complaints
	breachedQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.complaints 
		WHERE complaint_state IN ('PENDING', 'PROCESSING')
		  AND sla_breached = TRUE
		  AND (assigned_operator_id = $1 OR assigned_operator_id IS NULL OR assigned_operator_id = '')
	`, tenantSchema)

	if err := s.db.Pool().QueryRow(ctx, breachedQuery, operatorID).Scan(&summary.SLABreachedCount); err != nil {
		s.log.Error("Failed to count SLA breached complaints", "error", err)
	}

	// Count unread notifications
	unreadCount, err := s.GetUnreadCount(ctx, tenantSchema, operatorID)
	if err != nil {
		s.log.Error("Failed to count unread notifications", "error", err)
	}
	summary.UnreadCount = unreadCount

	return summary, nil
}

// PendingSummary represents a summary of pending complaints
type PendingSummary struct {
	PendingCount     int64 `json:"pending_count"`
	SLAAtRiskCount   int64 `json:"sla_at_risk_count"`
	SLABreachedCount int64 `json:"sla_breached_count"`
	UnreadCount      int64 `json:"unread_count"`
}
