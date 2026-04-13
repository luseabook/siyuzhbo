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

// StockService 库存服务
type StockService struct {
	db *gorm.DB
}

// NewStockService 创建库存服务
func NewStockService(db *gorm.DB) *StockService {
	return &StockService{db: db}
}

// StockLock 库存锁定记录
type StockLock struct {
	ID          string     `gorm:"primaryKey" json:"id"`
	ProductID   string     `json:"product_id"`
	SkuID       string     `json:"sku_id"`
	OrderID     string     `json:"order_id"`
	MemberID    string     `json:"member_id"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"status"` // locked, confirmed, released, expired
	LockReason  string     `json:"lock_reason"`
	ExpireAt    time.Time  `json:"expire_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	ReleasedAt  *time.Time `json:"released_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (StockLock) TableName() string {
	return "stock_locks"
}

// StockLog 库存变动日志
type StockLog struct {
	ID             string    `gorm:"primaryKey" json:"id"`
	ProductID      string    `json:"product_id"`
	SkuID          string    `json:"sku_id"`
	Type           string    `json:"type"` // in, out, lock, unlock, sale
	Quantity       int       `json:"quantity"`
	BeforeStock    int       `json:"before_stock"`
	AfterStock     int       `json:"after_stock"`
	RelatedOrderID string    `json:"related_order_id"`
	Remark         string    `json:"remark"`
	OperatorID     string    `json:"operator_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (StockLog) TableName() string {
	return "stock_logs"
}

type stockTableNames struct {
	products    string
	productSKUs string
	stockLocks  string
	stockLogs   string
}

func (s *StockService) tableNames(ctx context.Context) (stockTableNames, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == "" {
		return stockTableNames{
			products:    "products",
			productSKUs: "product_skus",
			stockLocks:  (StockLock{}).TableName(),
			stockLogs:   (StockLog{}).TableName(),
		}, nil
	}

	products, err := database.TenantGormTableName(tenantID, "products")
	if err != nil {
		return stockTableNames{}, err
	}
	productSKUs, err := database.TenantGormTableName(tenantID, "product_skus")
	if err != nil {
		return stockTableNames{}, err
	}
	stockLocks, err := database.TenantGormTableName(tenantID, (StockLock{}).TableName())
	if err != nil {
		return stockTableNames{}, err
	}
	stockLogs, err := database.TenantGormTableName(tenantID, (StockLog{}).TableName())
	if err != nil {
		return stockTableNames{}, err
	}

	return stockTableNames{
		products:    products,
		productSKUs: productSKUs,
		stockLocks:  stockLocks,
		stockLogs:   stockLogs,
	}, nil
}

// LockStock 锁定库存（下单时调用）
func (s *StockService) LockStock(ctx context.Context, productID, skuID, memberID, orderID string, quantity int, expireMinutes int) error {
	if expireMinutes <= 0 {
		expireMinutes = 15 // 默认15分钟
	}

	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 查询当前库存
		var availableStock int
		var lockedStock int

		if skuID != "" {
			var sku struct {
				Stock       int `gorm:"column:stock"`
				LockedStock int `gorm:"column:locked_stock"`
			}
			if err := tx.Table(tables.productSKUs).Where("id = ?", skuID).First(&sku).Error; err != nil {
				return fmt.Errorf("SKU not found: %w", err)
			}
			availableStock = sku.Stock - sku.LockedStock
			lockedStock = sku.LockedStock
		} else {
			var product struct {
				Stock       int `gorm:"column:stock"`
				LockedStock int `gorm:"column:locked_stock"`
			}
			if err := tx.Table(tables.products).Where("id = ?", productID).First(&product).Error; err != nil {
				return fmt.Errorf("product not found: %w", err)
			}
			availableStock = product.Stock - product.LockedStock
			lockedStock = product.LockedStock
		}

		// 2. 检查可用库存
		if availableStock < quantity {
			return errors.New("insufficient stock")
		}

		// 3. 创建锁定记录
		lock := &StockLock{
			ID:         uuid.New().String(),
			ProductID:  productID,
			SkuID:      skuID,
			OrderID:    orderID,
			MemberID:   memberID,
			Quantity:   quantity,
			Status:     "locked",
			LockReason: "order",
			ExpireAt:   time.Now().Add(time.Duration(expireMinutes) * time.Minute),
			CreatedAt:  time.Now(),
		}
		if err := tx.Table(tables.stockLocks).Create(lock).Error; err != nil {
			return fmt.Errorf("failed to create stock lock: %w", err)
		}

		// 4. 更新锁定库存数量
		newLockedStock := lockedStock + quantity
		if skuID != "" {
			if err := tx.Table(tables.productSKUs).Where("id = ?", skuID).
				Update("locked_stock", newLockedStock).Error; err != nil {
				return fmt.Errorf("failed to update sku locked stock: %w", err)
			}
		} else {
			if err := tx.Table(tables.products).Where("id = ?", productID).
				Update("locked_stock", newLockedStock).Error; err != nil {
				return fmt.Errorf("failed to update product locked stock: %w", err)
			}
		}

		// 5. 记录日志
		log := &StockLog{
			ID:             uuid.New().String(),
			ProductID:      productID,
			SkuID:          skuID,
			Type:           "lock",
			Quantity:       quantity,
			BeforeStock:    availableStock + lockedStock,
			AfterStock:     availableStock + lockedStock, // 总库存不变，只是锁定
			RelatedOrderID: orderID,
			Remark:         "订单锁定库存",
			CreatedAt:      time.Now(),
		}
		if err := tx.Table(tables.stockLogs).Create(log).Error; err != nil {
			return fmt.Errorf("failed to create stock log: %w", err)
		}

		return nil
	})
}

// ConfirmStock 确认扣减库存（支付成功后调用）
func (s *StockService) ConfirmStock(ctx context.Context, orderID string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 查询锁定记录
		var locks []StockLock
		if err := tx.Table(tables.stockLocks).Where("order_id = ? AND status = ?", orderID, "locked").Find(&locks).Error; err != nil {
			return fmt.Errorf("failed to find stock locks: %w", err)
		}

		if len(locks) == 0 {
			return errors.New("no locked stock found for this order")
		}

		now := time.Now()
		for _, lock := range locks {
			// 2. 更新锁定记录状态
			if err := tx.Table(tables.stockLocks).Where("id = ?", lock.ID).
				Updates(map[string]interface{}{
					"status":       "confirmed",
					"confirmed_at": now,
				}).Error; err != nil {
				return fmt.Errorf("failed to update stock lock: %w", err)
			}

			// 3. 扣减实际库存和锁定库存
			if lock.SkuID != "" {
				if err := tx.Table(tables.productSKUs).Where("id = ?", lock.SkuID).
					Updates(map[string]interface{}{
						"stock":        gorm.Expr("stock - ?", lock.Quantity),
						"locked_stock": gorm.Expr("locked_stock - ?", lock.Quantity),
					}).Error; err != nil {
					return fmt.Errorf("failed to deduct sku stock: %w", err)
				}
			} else {
				if err := tx.Table(tables.products).Where("id = ?", lock.ProductID).
					Updates(map[string]interface{}{
						"stock":        gorm.Expr("stock - ?", lock.Quantity),
						"locked_stock": gorm.Expr("locked_stock - ?", lock.Quantity),
					}).Error; err != nil {
					return fmt.Errorf("failed to deduct product stock: %w", err)
				}
			}

			// 4. 更新销量
			if err := tx.Table(tables.products).Where("id = ?", lock.ProductID).
				Update("sales", gorm.Expr("sales + ?", lock.Quantity)).Error; err != nil {
				return fmt.Errorf("failed to update sales: %w", err)
			}

			// 5. 记录日志
			log := &StockLog{
				ID:             uuid.New().String(),
				ProductID:      lock.ProductID,
				SkuID:          lock.SkuID,
				Type:           "sale",
				Quantity:       -lock.Quantity,
				RelatedOrderID: orderID,
				Remark:         "订单支付成功，扣减库存",
				CreatedAt:      now,
			}
			if err := tx.Table(tables.stockLogs).Create(log).Error; err != nil {
				return fmt.Errorf("failed to create stock log: %w", err)
			}
		}

		return nil
	})
}

// ReleaseStock 释放库存（超时/取消/退款时调用）
func (s *StockService) ReleaseStock(ctx context.Context, orderID, reason string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 查询锁定记录
		var locks []StockLock
		if err := tx.Table(tables.stockLocks).Where("order_id = ? AND status = ?", orderID, "locked").Find(&locks).Error; err != nil {
			return fmt.Errorf("failed to find stock locks: %w", err)
		}

		if len(locks) == 0 {
			return nil // 没有需要释放的库存
		}

		now := time.Now()
		for _, lock := range locks {
			// 2. 更新锁定记录状态
			status := "released"
			if reason == "timeout" {
				status = "expired"
			}
			if err := tx.Table(tables.stockLocks).Where("id = ?", lock.ID).
				Updates(map[string]interface{}{
					"status":      status,
					"released_at": now,
				}).Error; err != nil {
				return fmt.Errorf("failed to update stock lock: %w", err)
			}

			// 3. 释放锁定库存
			if lock.SkuID != "" {
				if err := tx.Table(tables.productSKUs).Where("id = ?", lock.SkuID).
					Update("locked_stock", gorm.Expr("locked_stock - ?", lock.Quantity)).Error; err != nil {
					return fmt.Errorf("failed to release sku locked stock: %w", err)
				}
			} else {
				if err := tx.Table(tables.products).Where("id = ?", lock.ProductID).
					Update("locked_stock", gorm.Expr("locked_stock - ?", lock.Quantity)).Error; err != nil {
					return fmt.Errorf("failed to release product locked stock: %w", err)
				}
			}

			// 4. 记录日志
			log := &StockLog{
				ID:             uuid.New().String(),
				ProductID:      lock.ProductID,
				SkuID:          lock.SkuID,
				Type:           "unlock",
				Quantity:       lock.Quantity,
				RelatedOrderID: orderID,
				Remark:         fmt.Sprintf("库存释放，原因：%s", reason),
				CreatedAt:      now,
			}
			if err := tx.Table(tables.stockLogs).Create(log).Error; err != nil {
				return fmt.Errorf("failed to create stock log: %w", err)
			}
		}

		return nil
	})
}

// ReleaseExpiredLocks 释放过期的库存锁定（定时任务调用）
func (s *StockService) ReleaseExpiredLocks(ctx context.Context) (int, error) {
	var count int64
	tables, err := s.tableNames(ctx)
	if err != nil {
		return 0, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查询过期的锁定记录
		var locks []StockLock
		if err := tx.Table(tables.stockLocks).Where("status = ? AND expire_at < ?", "locked", time.Now()).Find(&locks).Error; err != nil {
			return err
		}

		count = int64(len(locks))
		for _, lock := range locks {
			if err := s.ReleaseStock(ctx, lock.OrderID, "timeout"); err != nil {
				return err
			}
		}

		return nil
	})

	return int(count), err
}
