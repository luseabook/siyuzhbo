package service

import (
	"context"
	"fmt"
	"log"

	"gorm.io/gorm"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/middleware"
	"live-commerce-tenant/pkg/mq"
)

// MQHandlerService 消息队列处理服务
type MQHandlerService struct {
	db                 *gorm.DB
	stockService       *StockService
	commissionService  *CommissionServiceV2
	roomProductService *RoomProductServiceV2
}

// NewMQHandlerService 创建消息处理服务
func NewMQHandlerService(db *gorm.DB) *MQHandlerService {
	return &MQHandlerService{
		db:                 db,
		stockService:       NewStockService(db),
		commissionService:  NewCommissionServiceV2(db),
		roomProductService: NewRoomProductServiceV2(db),
	}
}

func mqTenantContext(tenantID string) (context.Context, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant id is required for mq processing")
	}
	ctx := context.WithValue(context.Background(), middleware.TenantIDKey, tenantID)
	return ctx, nil
}

func mqTenantTableName(tenantID, tableName string) (string, error) {
	if tenantID == "" {
		return "", fmt.Errorf("tenant id is required for mq processing")
	}
	return database.TenantGormTableName(tenantID, tableName)
}

// RegisterHandlers 注册消息处理器
func (s *MQHandlerService) RegisterHandlers(manager *mq.ConsumerManager) {
	manager.SetOrderPaidHandler(s.handleOrderPaid)
	manager.SetOrderRefundHandler(s.handleOrderRefund)
	manager.SetStockDeductHandler(s.handleStockDeduct)
	manager.SetStockReleaseHandler(s.handleStockRelease)
	manager.SetCommissionCalcHandler(s.handleCommissionCalc)
	manager.SetLiveTrafficHandler(s.handleLiveTraffic)
}

// handleOrderPaid 处理订单支付成功
func (s *MQHandlerService) handleOrderPaid(msg *mq.OrderPaidMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing order paid: %s", msg.OrderNo)

	// 1. 确认库存扣减
	if err := s.stockService.ConfirmStock(ctx, msg.OrderID); err != nil {
		log.Printf("[MQ] Failed to confirm stock for order %s: %v", msg.OrderID, err)
		return err
	}

	// 2. 计算佣金（如果有推广员）
	if msg.PromoterID != "" {
		if err := s.commissionService.CalculateCommission(ctx, msg.OrderID, msg.MemberID, msg.PayAmount); err != nil {
			log.Printf("[MQ] Failed to calculate commission for order %s: %v", msg.OrderID, err)
			// 佣金计算失败不影响订单
		}
	}

	// 3. 更新直播间统计（如果来自直播间）
	if msg.RoomID != "" {
		orderItemsTable, err := mqTenantTableName(msg.TenantID, "order_items")
		if err != nil {
			return err
		}
		// 获取订单商品信息并更新统计
		var items []struct {
			ProductID string  `gorm:"column:product_id"`
			Total     float64 `gorm:"column:total_amount"`
		}
		s.db.WithContext(ctx).Table(orderItemsTable).
			Where("order_id = ?", msg.OrderID).
			Select("product_id, total_amount").
			Scan(&items)

		for _, item := range items {
			s.roomProductService.RecordProductOrder(ctx, msg.RoomID, item.ProductID, item.Total)
		}
	}

	log.Printf("[MQ] Order paid processed successfully: %s", msg.OrderNo)
	return nil
}

// handleOrderRefund 处理订单退款
func (s *MQHandlerService) handleOrderRefund(msg *mq.OrderRefundMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing order refund: %s", msg.OrderNo)

	// 1. 回滚佣金
	if err := s.commissionService.RollbackCommission(ctx, msg.OrderID, msg.RefundID, msg.Reason); err != nil {
		log.Printf("[MQ] Failed to rollback commission for order %s: %v", msg.OrderID, err)
		// 继续处理，不中断
	}

	// 2. 恢复库存（如果需要）
	// 根据业务需求决定是否恢复库存

	log.Printf("[MQ] Order refund processed successfully: %s", msg.OrderNo)
	return nil
}

// handleStockDeduct 处理库存扣减
func (s *MQHandlerService) handleStockDeduct(msg *mq.StockDeductMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing stock deduct: product=%s, quantity=%d", msg.ProductID, msg.Quantity)

	switch msg.Type {
	case "lock":
		// 锁定库存（下单时）
		// 这里假设 memberID 从其他地方获取，实际应该在消息中传递
		return s.stockService.LockStock(ctx, msg.ProductID, msg.SkuID, "", msg.OrderID, msg.Quantity, 15)
	case "confirm":
		// 确认扣减（支付成功后）
		return s.stockService.ConfirmStock(ctx, msg.OrderID)
	}

	return nil
}

// handleStockRelease 处理库存释放
func (s *MQHandlerService) handleStockRelease(msg *mq.StockReleaseMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing stock release: product=%s, quantity=%d, reason=%s",
		msg.ProductID, msg.Quantity, msg.Reason)

	return s.stockService.ReleaseStock(ctx, msg.OrderID, msg.Reason)
}

// handleCommissionCalc 处理佣金计算
func (s *MQHandlerService) handleCommissionCalc(msg *mq.CommissionCalcMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing commission calc: order=%s, promoter=%s", msg.OrderNo, msg.PromoterID)

	return s.commissionService.CalculateCommission(ctx, msg.OrderID, msg.MemberID, msg.OrderAmount)
}

// handleLiveTraffic 处理直播流量统计
func (s *MQHandlerService) handleLiveTraffic(msg *mq.LiveTrafficMessage) error {
	ctx, err := mqTenantContext(msg.TenantID)
	if err != nil {
		return err
	}
	log.Printf("[MQ] Processing live traffic: room=%s, traffic=%d bytes", msg.RoomID, msg.TrafficBytes)

	pushDataTable, err := mqTenantTableName(msg.TenantID, "room_live_push_data")
	if err != nil {
		return err
	}

	// 更新直播间流量统计
	return s.db.WithContext(ctx).
		Table(pushDataTable).
		Where("room_id = ? AND group_id = ?", msg.RoomID, msg.GroupID).
		Updates(map[string]interface{}{
			"traffic_used":  gorm.Expr("traffic_used + ?", msg.TrafficBytes),
			"duration":      gorm.Expr("duration + ?", msg.Duration),
			"total_viewers": msg.ViewerCount,
			"updated_at":    msg.RecordedAt,
		}).Error
}
