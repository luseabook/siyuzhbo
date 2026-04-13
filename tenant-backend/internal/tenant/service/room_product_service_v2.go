package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/middleware"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoomProductServiceV2 直播间商品服务（含正在讲解功能）
type RoomProductServiceV2 struct {
	db *gorm.DB
}

// NewRoomProductServiceV2 创建直播间商品服务
func NewRoomProductServiceV2(db *gorm.DB) *RoomProductServiceV2 {
	return &RoomProductServiceV2{db: db}
}

// RoomProduct 直播间商品关联
type RoomProduct struct {
	ID           string    `gorm:"primaryKey" json:"id"`
	RoomID       string    `json:"room_id"`
	ProductID    string    `json:"product_id"`
	SortOrder    int       `json:"sort_order"`
	IsFeatured   bool      `json:"is_featured"`
	ExplainCount int       `json:"explain_count"`
	ClickCount   int       `json:"click_count"`
	OrderCount   int       `json:"order_count"`
	CreatedAt    time.Time `json:"created_at"`
}

func (RoomProduct) TableName() string {
	return "room_products"
}

// ProductExplainLog 商品讲解记录
type ProductExplainLog struct {
	ID         string    `gorm:"primaryKey" json:"id"`
	RoomID     string    `json:"room_id"`
	ProductID  string    `json:"product_id"`
	StartTime  int       `json:"start_time"` // 相对直播开始的秒数
	EndTime    int       `json:"end_time"`
	Duration   int       `json:"duration"`
	ClickCount int       `json:"click_count"`
	OrderCount int       `json:"order_count"`
	CreatedAt  time.Time `json:"created_at"`
}

func (ProductExplainLog) TableName() string {
	return "product_explain_logs"
}

// RoomRealtimeStats 直播间实时统计
type RoomRealtimeStats struct {
	ID           string    `gorm:"primaryKey" json:"id"`
	RoomID       string    `json:"room_id"`
	OnlineCount  int       `json:"online_count"`
	TotalViewers int       `json:"total_viewers"`
	LikeCount    int       `json:"like_count"`
	CommentCount int       `json:"comment_count"`
	ShareCount   int       `json:"share_count"`
	OrderCount   int       `json:"order_count"`
	OrderAmount  float64   `json:"order_amount"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (RoomRealtimeStats) TableName() string {
	return "room_realtime_stats"
}

// LiveRoom 直播间（部分字段）
type LiveRoom struct {
	ID                    string     `gorm:"primaryKey" json:"id"`
	Title                 string     `json:"title"`
	Status                string     `json:"status"`
	StartTime             *time.Time `json:"start_time"`
	CurrentProductID      string     `json:"current_product_id"`
	CurrentProductStartAt *time.Time `json:"current_product_start_at"`
}

func (LiveRoom) TableName() string {
	return "live_rooms"
}

type roomProductTableNames struct {
	roomProducts       string
	productExplainLogs string
	roomRealtimeStats  string
	liveRooms          string
	products           string
}

func (s *RoomProductServiceV2) tableNames(ctx context.Context) (roomProductTableNames, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == "" {
		return roomProductTableNames{
			roomProducts:       (RoomProduct{}).TableName(),
			productExplainLogs: (ProductExplainLog{}).TableName(),
			roomRealtimeStats:  (RoomRealtimeStats{}).TableName(),
			liveRooms:          (LiveRoom{}).TableName(),
			products:           "products",
		}, nil
	}

	roomProducts, err := database.TenantGormTableName(tenantID, (RoomProduct{}).TableName())
	if err != nil {
		return roomProductTableNames{}, err
	}
	productExplainLogs, err := database.TenantGormTableName(tenantID, (ProductExplainLog{}).TableName())
	if err != nil {
		return roomProductTableNames{}, err
	}
	roomRealtimeStats, err := database.TenantGormTableName(tenantID, (RoomRealtimeStats{}).TableName())
	if err != nil {
		return roomProductTableNames{}, err
	}
	liveRooms, err := database.TenantGormTableName(tenantID, (LiveRoom{}).TableName())
	if err != nil {
		return roomProductTableNames{}, err
	}
	products, err := database.TenantGormTableName(tenantID, "products")
	if err != nil {
		return roomProductTableNames{}, err
	}

	return roomProductTableNames{
		roomProducts:       roomProducts,
		productExplainLogs: productExplainLogs,
		roomRealtimeStats:  roomRealtimeStats,
		liveRooms:          liveRooms,
		products:           products,
	}, nil
}

// AddProductToRoom 添加商品到直播间
func (s *RoomProductServiceV2) AddProductToRoom(ctx context.Context, roomID, productID string, sortOrder int, isFeatured bool) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	rp := &RoomProduct{
		ID:         uuid.New().String(),
		RoomID:     roomID,
		ProductID:  productID,
		SortOrder:  sortOrder,
		IsFeatured: isFeatured,
		CreatedAt:  time.Now(),
	}

	return s.db.WithContext(ctx).Table(tables.roomProducts).Create(rp).Error
}

// RemoveProductFromRoom 从直播间移除商品
func (s *RoomProductServiceV2) RemoveProductFromRoom(ctx context.Context, roomID, productID string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).
		Table(tables.roomProducts).
		Where("room_id = ? AND product_id = ?", roomID, productID).
		Delete(&RoomProduct{}).Error
}

// GetRoomProducts 获取直播间商品列表
func (s *RoomProductServiceV2) GetRoomProducts(ctx context.Context, roomID string) ([]map[string]interface{}, error) {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}

	err = s.db.WithContext(ctx).
		Table(fmt.Sprintf("%s rp", tables.roomProducts)).
		Select(`
			rp.id, rp.room_id, rp.product_id, rp.sort_order, rp.is_featured,
			rp.explain_count, rp.click_count, rp.order_count,
			p.name as product_name, p.price, p.main_image, p.stock,
			CASE WHEN lr.current_product_id = rp.product_id THEN true ELSE false END as is_explaining
		`).
		Joins(fmt.Sprintf("LEFT JOIN %s p ON p.id = rp.product_id", tables.products)).
		Joins(fmt.Sprintf("LEFT JOIN %s lr ON lr.id = rp.room_id", tables.liveRooms)).
		Where("rp.room_id = ?", roomID).
		Order("rp.sort_order ASC").
		Scan(&results).Error

	return results, err
}

// StartExplaining 开始讲解商品
func (s *RoomProductServiceV2) StartExplaining(ctx context.Context, roomID, productID string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 检查商品是否在直播间中
		var count int64
		if err := tx.Table(tables.roomProducts).
			Where("room_id = ? AND product_id = ?", roomID, productID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return errors.New("product not in this room")
		}

		// 2. 获取直播间信息
		var room LiveRoom
		if err := tx.Table(tables.liveRooms).Where("id = ?", roomID).First(&room).Error; err != nil {
			return fmt.Errorf("room not found: %w", err)
		}

		// 3. 如果有正在讲解的商品，先结束它
		if room.CurrentProductID != "" && room.CurrentProductStartAt != nil {
			if err := s.endExplainingInternal(tx, tables, &room); err != nil {
				return err
			}
		}

		// 4. 设置新的讲解商品
		now := time.Now()
		if err := tx.Table(tables.liveRooms).Where("id = ?", roomID).
			Updates(map[string]interface{}{
				"current_product_id":       productID,
				"current_product_start_at": now,
			}).Error; err != nil {
			return fmt.Errorf("failed to update room: %w", err)
		}

		// 5. 更新商品讲解次数
		if err := tx.Table(tables.roomProducts).
			Where("room_id = ? AND product_id = ?", roomID, productID).
			Update("explain_count", gorm.Expr("explain_count + 1")).Error; err != nil {
			return fmt.Errorf("failed to update explain count: %w", err)
		}

		return nil
	})
}

// StopExplaining 停止讲解商品
func (s *RoomProductServiceV2) StopExplaining(ctx context.Context, roomID string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var room LiveRoom
		if err := tx.Table(tables.liveRooms).Where("id = ?", roomID).First(&room).Error; err != nil {
			return fmt.Errorf("room not found: %w", err)
		}

		if room.CurrentProductID == "" {
			return nil // 没有正在讲解的商品
		}

		return s.endExplainingInternal(tx, tables, &room)
	})
}

// endExplainingInternal 内部方法：结束讲解
func (s *RoomProductServiceV2) endExplainingInternal(tx *gorm.DB, tables roomProductTableNames, room *LiveRoom) error {
	if room.CurrentProductID == "" || room.CurrentProductStartAt == nil {
		return nil
	}

	now := time.Now()
	duration := int(now.Sub(*room.CurrentProductStartAt).Seconds())

	// 计算相对直播开始的时间偏移
	var startOffset int
	if room.StartTime != nil {
		startOffset = int(room.CurrentProductStartAt.Sub(*room.StartTime).Seconds())
	}

	// 创建讲解记录
	log := &ProductExplainLog{
		ID:        uuid.New().String(),
		RoomID:    room.ID,
		ProductID: room.CurrentProductID,
		StartTime: startOffset,
		EndTime:   startOffset + duration,
		Duration:  duration,
		CreatedAt: now,
	}
	if err := tx.Table(tables.productExplainLogs).Create(log).Error; err != nil {
		return fmt.Errorf("failed to create explain log: %w", err)
	}

	// 清除当前讲解商品
	if err := tx.Table(tables.liveRooms).Where("id = ?", room.ID).
		Updates(map[string]interface{}{
			"current_product_id":       nil,
			"current_product_start_at": nil,
		}).Error; err != nil {
		return fmt.Errorf("failed to clear current product: %w", err)
	}

	return nil
}

// GetCurrentExplaining 获取当前正在讲解的商品
func (s *RoomProductServiceV2) GetCurrentExplaining(ctx context.Context, roomID string) (map[string]interface{}, error) {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}

	err = s.db.WithContext(ctx).
		Table(fmt.Sprintf("%s lr", tables.liveRooms)).
		Select(`
			lr.current_product_id as product_id,
			lr.current_product_start_at as start_at,
			p.name as product_name,
			p.price,
			p.main_image,
			p.stock
		`).
		Joins(fmt.Sprintf("LEFT JOIN %s p ON p.id = lr.current_product_id", tables.products)).
		Where("lr.id = ? AND lr.current_product_id IS NOT NULL", roomID).
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetExplainLogs 获取商品讲解记录（用于回放跳转）
func (s *RoomProductServiceV2) GetExplainLogs(ctx context.Context, roomID string) ([]map[string]interface{}, error) {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}

	err = s.db.WithContext(ctx).
		Table(fmt.Sprintf("%s pel", tables.productExplainLogs)).
		Select(`
			pel.id, pel.product_id, pel.start_time, pel.end_time, pel.duration,
			pel.click_count, pel.order_count,
			p.name as product_name, p.price, p.main_image
		`).
		Joins(fmt.Sprintf("LEFT JOIN %s p ON p.id = pel.product_id", tables.products)).
		Where("pel.room_id = ?", roomID).
		Order("pel.start_time ASC").
		Scan(&results).Error

	return results, err
}

// RecordProductClick 记录商品点击
func (s *RoomProductServiceV2) RecordProductClick(ctx context.Context, roomID, productID string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Table(tables.roomProducts).
		Where("room_id = ? AND product_id = ?", roomID, productID).
		Update("click_count", gorm.Expr("click_count + 1")).Error
}

// RecordProductOrder 记录商品下单
func (s *RoomProductServiceV2) RecordProductOrder(ctx context.Context, roomID, productID string, orderAmount float64) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 更新直播间商品统计
		if err := tx.Table(tables.roomProducts).
			Where("room_id = ? AND product_id = ?", roomID, productID).
			Update("order_count", gorm.Expr("order_count + 1")).Error; err != nil {
			return err
		}

		// 更新直播间实时统计
		if err := tx.Table(tables.roomRealtimeStats).
			Where("room_id = ?", roomID).
			Updates(map[string]interface{}{
				"order_count":  gorm.Expr("order_count + 1"),
				"order_amount": gorm.Expr("order_amount + ?", orderAmount),
				"updated_at":   time.Now(),
			}).Error; err != nil {
			// 如果记录不存在，创建一条
			if errors.Is(err, gorm.ErrRecordNotFound) {
				stats := &RoomRealtimeStats{
					ID:          uuid.New().String(),
					RoomID:      roomID,
					OrderCount:  1,
					OrderAmount: orderAmount,
					UpdatedAt:   time.Now(),
				}
				return tx.Table(tables.roomRealtimeStats).Create(stats).Error
			}
			return err
		}

		return nil
	})
}
