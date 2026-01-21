package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/scheduler"
)

// ScheduledTaskService 定时任务服务
type ScheduledTaskService struct {
	db                *gorm.DB
	pgPool            *database.PostgresPool
	stockService      *StockService
	commissionService *CommissionServiceV2
	complaintService  *ComplaintService
	scheduler         *scheduler.Scheduler
	log               *logger.Logger
}

// NewScheduledTaskService 创建定时任务服务
func NewScheduledTaskService(db *gorm.DB) *ScheduledTaskService {
	return &ScheduledTaskService{
		db:                db,
		stockService:      NewStockService(db),
		commissionService: NewCommissionServiceV2(db),
		scheduler:         scheduler.NewScheduler(),
	}
}

// NewScheduledTaskServiceWithDeps 创建带有完整依赖的定时任务服务
func NewScheduledTaskServiceWithDeps(db *gorm.DB, pgPool *database.PostgresPool, log *logger.Logger) *ScheduledTaskService {
	return &ScheduledTaskService{
		db:                db,
		pgPool:            pgPool,
		stockService:      NewStockService(db),
		commissionService: NewCommissionServiceV2(db),
		scheduler:         scheduler.NewScheduler(),
		log:               log,
	}
}

// SetComplaintService sets the complaint service for scheduled sync
func (s *ScheduledTaskService) SetComplaintService(svc *ComplaintService) {
	s.complaintService = svc
}

// SetPostgresPool sets the PostgreSQL pool for complaint sync
func (s *ScheduledTaskService) SetPostgresPool(pool *database.PostgresPool) {
	s.pgPool = pool
}

// SetLogger sets the logger
func (s *ScheduledTaskService) SetLogger(log *logger.Logger) {
	s.log = log
}

// Start 启动定时任务
func (s *ScheduledTaskService) Start() {
	// 1. 释放过期库存锁定 - 每分钟执行
	s.scheduler.AddTask("release_expired_stock_locks", 1*time.Minute, s.releaseExpiredStockLocks)

	// 2. 结算冻结期已过的佣金 - 每小时执行
	s.scheduler.AddTask("settle_frozen_commissions", 1*time.Hour, s.settleFrozenCommissions)

	// 3. 清理过期的拼团 - 每5分钟执行
	s.scheduler.AddTask("expire_groupon_groups", 5*time.Minute, s.expireGrouponGroups)

	// 4. 更新秒杀活动状态 - 每分钟执行
	s.scheduler.AddTask("update_seckill_status", 1*time.Minute, s.updateSeckillStatus)

	// 5. 清理过期订单（未支付超时） - 每5分钟执行
	s.scheduler.AddTask("cancel_expired_orders", 5*time.Minute, s.cancelExpiredOrders)

	// 6. 发放定时红包 - 每10秒执行
	s.scheduler.AddTask("send_scheduled_red_packets", 10*time.Second, s.sendScheduledRedPackets)

	// 7. 同步微信客诉数据 - 每5分钟执行
	// Requirements: 7.1, 7.2, 7.3, 9.2 - Sync complaints, detect SLA warnings and breaches
	s.scheduler.AddTask("sync_wechat_complaints", 5*time.Minute, s.syncWechatComplaints)

	s.scheduler.Start()
}

// Stop 停止定时任务
func (s *ScheduledTaskService) Stop() {
	s.scheduler.Stop()
}

// releaseExpiredStockLocks 释放过期库存锁定
func (s *ScheduledTaskService) releaseExpiredStockLocks(ctx context.Context) error {
	count, err := s.stockService.ReleaseExpiredLocks(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		log.Printf("[Task] Released %d expired stock locks", count)
	}
	return nil
}

// settleFrozenCommissions 结算冻结期已过的佣金
func (s *ScheduledTaskService) settleFrozenCommissions(ctx context.Context) error {
	count, err := s.commissionService.SettleFrozenCommissions(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		log.Printf("[Task] Settled %d frozen commissions", count)
	}
	return nil
}

// expireGrouponGroups 处理过期的拼团
func (s *ScheduledTaskService) expireGrouponGroups(ctx context.Context) error {
	now := time.Now()

	// 查找过期的拼团
	var expiredGroups []struct {
		ID      string
		OrderID string
	}
	err := s.db.WithContext(ctx).
		Table("groupon_groups").
		Select("id, order_id").
		Where("status = ? AND expire_at < ?", "pending", now).
		Find(&expiredGroups).Error

	if err != nil {
		return err
	}

	if len(expiredGroups) == 0 {
		return nil
	}

	// 更新拼团状态为失败
	result := s.db.WithContext(ctx).
		Table("groupon_groups").
		Where("status = ? AND expire_at < ?", "pending", now).
		Update("status", "failed")

	if result.Error != nil {
		return result.Error
	}

	log.Printf("[Task] Expired %d groupon groups", result.RowsAffected)

	// 触发退款流程
	for _, group := range expiredGroups {
		if group.OrderID == "" {
			continue
		}
		
		// 创建退款申请
		if err := s.createGrouponRefund(ctx, group.OrderID); err != nil {
			log.Printf("[Task] Failed to create refund for groupon order %s: %v", group.OrderID, err)
			continue
		}
		log.Printf("[Task] Created refund for expired groupon order %s", group.OrderID)
	}

	return nil
}

// createGrouponRefund 为过期拼团创建退款
func (s *ScheduledTaskService) createGrouponRefund(ctx context.Context, orderID string) error {
	// 获取订单信息
	var order struct {
		ID         string
		MemberID   string
		PaidAmount float64
		Status     string
	}
	err := s.db.WithContext(ctx).
		Table("orders").
		Where("id = ?", orderID).
		First(&order).Error
	if err != nil {
		return err
	}

	// 只处理已支付的订单
	if order.Status != "paid" {
		return nil
	}

	// 创建退款记录
	refundID := generateRefundID()
	now := time.Now()
	err = s.db.WithContext(ctx).
		Table("refunds").
		Create(map[string]interface{}{
			"id":          refundID,
			"order_id":    orderID,
			"member_id":   order.MemberID,
			"type":        "refund_only",
			"status":      "pending",
			"amount":      order.PaidAmount,
			"reason":      "拼团失败自动退款",
			"description": "拼团超时未成团，系统自动发起退款",
			"created_at":  now,
			"updated_at":  now,
		}).Error
	if err != nil {
		return err
	}

	// 更新订单状态为退款中
	return s.db.WithContext(ctx).
		Table("orders").
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":     "refunding",
			"updated_at": now,
		}).Error
}

// generateRefundID 生成退款ID
func generateRefundID() string {
	return time.Now().Format("20060102150405") + randomString(6)
}

// randomString 生成随机字符串
func randomString(n int) string {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}

// updateSeckillStatus 更新秒杀活动状态
func (s *ScheduledTaskService) updateSeckillStatus(ctx context.Context) error {
	now := time.Now()

	// 开始活动
	s.db.WithContext(ctx).
		Table("seckill_activities").
		Where("status = ? AND start_time <= ?", "pending", now).
		Update("status", "active")

	// 结束活动
	s.db.WithContext(ctx).
		Table("seckill_activities").
		Where("status = ? AND end_time <= ?", "active", now).
		Update("status", "ended")

	return nil
}

// cancelExpiredOrders 取消过期未支付订单
func (s *ScheduledTaskService) cancelExpiredOrders(ctx context.Context) error {
	// 订单超时时间：30分钟
	expireTime := time.Now().Add(-30 * time.Minute)

	// 查找过期订单
	var orderIDs []string
	err := s.db.WithContext(ctx).
		Table("orders").
		Where("pay_status = ? AND created_at < ?", "unpaid", expireTime).
		Pluck("id", &orderIDs).Error

	if err != nil {
		return err
	}

	for _, orderID := range orderIDs {
		// 释放库存
		if err := s.stockService.ReleaseStock(ctx, orderID, "timeout"); err != nil {
			log.Printf("[Task] Failed to release stock for order %s: %v", orderID, err)
			continue
		}

		// 更新订单状态
		s.db.WithContext(ctx).
			Table("orders").
			Where("id = ?", orderID).
			Updates(map[string]interface{}{
				"status":     "cancelled",
				"updated_at": time.Now(),
			})
	}

	if len(orderIDs) > 0 {
		log.Printf("[Task] Cancelled %d expired orders", len(orderIDs))
	}

	return nil
}

// GetStatus 获取定时任务状态
func (s *ScheduledTaskService) GetStatus() []map[string]interface{} {
	return s.scheduler.GetTaskStatus()
}

// sendScheduledRedPackets 发放定时红包
func (s *ScheduledTaskService) sendScheduledRedPackets(ctx context.Context) error {
	now := time.Now()

	// 查找所有到期的定时红包
	var packets []struct {
		ID     string
		RoomID string
	}

	err := s.db.WithContext(ctx).
		Table("red_packets").
		Select("id, room_id").
		Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?", "pending", now).
		Find(&packets).Error

	if err != nil {
		return err
	}

	for _, packet := range packets {
		// 更新红包状态为已发送
		err := s.db.WithContext(ctx).
			Table("red_packets").
			Where("id = ? AND status = ?", packet.ID, "pending").
			Updates(map[string]interface{}{
				"status":     "sent",
				"sent_at":    now,
				"updated_at": now,
			}).Error

		if err != nil {
			log.Printf("[Task] Failed to send scheduled red packet %s: %v", packet.ID, err)
			continue
		}

		log.Printf("[Task] Sent scheduled red packet %s to room %s", packet.ID, packet.RoomID)
	}

	if len(packets) > 0 {
		log.Printf("[Task] Sent %d scheduled red packets", len(packets))
	}

	return nil
}


// syncWechatComplaints 同步微信客诉数据
// Requirements: 7.1, 7.2, 7.3, 9.2 - Sync complaints from Huifu API, detect SLA warnings and breaches
func (s *ScheduledTaskService) syncWechatComplaints(ctx context.Context) error {
	// Check if complaint service is configured
	if s.complaintService == nil {
		// Complaint service not configured, skip sync
		return nil
	}

	// Check if PostgreSQL pool is available
	if s.pgPool == nil {
		log.Printf("[Task] PostgreSQL pool not configured, skipping complaint sync")
		return nil
	}

	// Get all tenant schemas
	schemaManager := database.NewSchemaManager(s.pgPool)
	schemas, err := schemaManager.ListTenantSchemas(ctx)
	if err != nil {
		log.Printf("[Task] Failed to list tenant schemas: %v", err)
		return err
	}

	if len(schemas) == 0 {
		return nil
	}

	var syncedCount, errorCount int

	// Sync complaints for each tenant
	for _, schema := range schemas {
		// Check if tenant has complaint tables (skip if not)
		if !s.hasComplaintTables(ctx, schema) {
			continue
		}

		// Sync complaints for this tenant
		if err := s.complaintService.SyncComplaints(ctx, schema); err != nil {
			if s.log != nil {
				s.log.Error("Failed to sync complaints for tenant", "schema", schema, "error", err)
			} else {
				log.Printf("[Task] Failed to sync complaints for tenant %s: %v", schema, err)
			}
			errorCount++
			continue
		}
		syncedCount++
	}

	if syncedCount > 0 || errorCount > 0 {
		log.Printf("[Task] Complaint sync completed: %d tenants synced, %d errors", syncedCount, errorCount)
	}

	return nil
}

// hasComplaintTables checks if a tenant schema has complaint tables
func (s *ScheduledTaskService) hasComplaintTables(ctx context.Context, schema string) bool {
	if s.pgPool == nil {
		return false
	}

	query := `
		SELECT EXISTS(
			SELECT 1 FROM information_schema.tables 
			WHERE table_schema = $1 AND table_name = 'complaints'
		)
	`

	var exists bool
	err := s.pgPool.Pool().QueryRow(ctx, query, schema).Scan(&exists)
	if err != nil {
		return false
	}

	return exists
}
