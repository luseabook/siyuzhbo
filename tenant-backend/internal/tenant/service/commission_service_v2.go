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

// CommissionServiceV2 佣金服务（含冻结期）
type CommissionServiceV2 struct {
	db *gorm.DB
}

// NewCommissionServiceV2 创建佣金服务
func NewCommissionServiceV2(db *gorm.DB) *CommissionServiceV2 {
	return &CommissionServiceV2{db: db}
}

// CommissionV2 佣金记录（GORM版本）
type CommissionV2 struct {
	ID               string     `gorm:"primaryKey" json:"id"`
	OrderID          string     `json:"order_id"`
	PromoterID       string     `json:"promoter_id"`
	Level            int        `json:"level"` // 1: 一级佣金, 2: 二级佣金
	OrderAmount      float64    `json:"order_amount"`
	CommissionRate   float64    `json:"commission_rate"`
	CommissionAmount float64    `json:"commission_amount"`
	Status           string     `json:"status"` // pending, frozen, settled, withdrawn, rollback
	FreezeUntil      *time.Time `json:"freeze_until"`
	FrozenAt         *time.Time `json:"frozen_at"`
	SettledAt        *time.Time `json:"settled_at"`
	CreatedAt        time.Time  `json:"created_at"`
}

func (CommissionV2) TableName() string {
	return "commissions"
}

// CommissionConfigV2 佣金配置
type CommissionConfigV2 struct {
	ID                string    `gorm:"primaryKey" json:"id"`
	FreezeDays        int       `json:"freeze_days"`
	MinWithdrawAmount float64   `json:"min_withdraw_amount"`
	WithdrawFeeRate   float64   `json:"withdraw_fee_rate"`
	AutoSettleEnabled bool      `json:"auto_settle_enabled"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (CommissionConfigV2) TableName() string {
	return "commission_configs"
}

// CommissionRollbackV2 佣金回滚记录
type CommissionRollbackV2 struct {
	ID             string    `gorm:"primaryKey" json:"id"`
	CommissionID   string    `json:"commission_id"`
	OrderID        string    `json:"order_id"`
	RefundID       string    `json:"refund_id"`
	RollbackAmount float64   `json:"rollback_amount"`
	Reason         string    `json:"reason"`
	CreatedAt      time.Time `json:"created_at"`
}

func (CommissionRollbackV2) TableName() string {
	return "commission_rollbacks"
}

// PromoterV2 推广员
type PromoterV2 struct {
	ID               string    `gorm:"primaryKey" json:"id"`
	MemberID         string    `json:"member_id"`
	Name             string    `json:"name"`
	Phone            string    `json:"phone"`
	LevelID          string    `json:"level_id"`
	ParentID         string    `json:"parent_id"`
	TotalSales       float64   `json:"total_sales"`
	TotalCommission  float64   `json:"total_commission"`
	WithdrawnAmount  float64   `json:"withdrawn_amount"`
	PendingAmount    float64   `json:"pending_amount"`
	CustomerCount    int       `json:"customer_count"`
	SubPromoterCount int       `json:"sub_promoter_count"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (PromoterV2) TableName() string {
	return "promoters"
}

// PromoterLevelV2 推广员等级
type PromoterLevelV2 struct {
	ID              string  `gorm:"primaryKey" json:"id"`
	Name            string  `json:"name"`
	CommissionRate1 float64 `json:"commission_rate_1"` // 一级佣金比例
	CommissionRate2 float64 `json:"commission_rate_2"` // 二级佣金比例
}

func (PromoterLevelV2) TableName() string {
	return "promoter_levels"
}

type commissionTableNames struct {
	commissions         string
	commissionConfigs   string
	commissionRollbacks string
	promoters           string
	promoterLevels      string
}

func (s *CommissionServiceV2) tableNames(ctx context.Context) (commissionTableNames, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID == "" {
		return commissionTableNames{
			commissions:         (CommissionV2{}).TableName(),
			commissionConfigs:   (CommissionConfigV2{}).TableName(),
			commissionRollbacks: (CommissionRollbackV2{}).TableName(),
			promoters:           (PromoterV2{}).TableName(),
			promoterLevels:      (PromoterLevelV2{}).TableName(),
		}, nil
	}

	commissions, err := database.TenantGormTableName(tenantID, (CommissionV2{}).TableName())
	if err != nil {
		return commissionTableNames{}, err
	}
	commissionConfigs, err := database.TenantGormTableName(tenantID, (CommissionConfigV2{}).TableName())
	if err != nil {
		return commissionTableNames{}, err
	}
	commissionRollbacks, err := database.TenantGormTableName(tenantID, (CommissionRollbackV2{}).TableName())
	if err != nil {
		return commissionTableNames{}, err
	}
	promoters, err := database.TenantGormTableName(tenantID, (PromoterV2{}).TableName())
	if err != nil {
		return commissionTableNames{}, err
	}
	promoterLevels, err := database.TenantGormTableName(tenantID, (PromoterLevelV2{}).TableName())
	if err != nil {
		return commissionTableNames{}, err
	}

	return commissionTableNames{
		commissions:         commissions,
		commissionConfigs:   commissionConfigs,
		commissionRollbacks: commissionRollbacks,
		promoters:           promoters,
		promoterLevels:      promoterLevels,
	}, nil
}

// CalculateCommission 计算并创建佣金记录（订单支付成功后调用）
func (s *CommissionServiceV2) CalculateCommission(ctx context.Context, orderID, memberID string, orderAmount float64) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 查找会员对应的推广员（上级）
		var promoter PromoterV2
		err := tx.Table(tables.promoters).Where("member_id = ?", memberID).First(&promoter).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 该会员没有推广员，不计算佣金
				return nil
			}
			return err
		}

		// 如果会员本身是推广员，找他的上级
		if promoter.ParentID == "" {
			return nil // 没有上级，不计算佣金
		}

		// 2. 获取佣金配置
		var config CommissionConfigV2
		if err := tx.Table(tables.commissionConfigs).Where("id = ?", "default").First(&config).Error; err != nil {
			config = CommissionConfigV2{FreezeDays: 7} // 默认7天冻结期
		}

		freezeUntil := time.Now().AddDate(0, 0, config.FreezeDays)
		now := time.Now()

		// 3. 计算一级佣金（直接上级）
		var parentPromoter PromoterV2
		if err := tx.Table(tables.promoters).Where("id = ?", promoter.ParentID).First(&parentPromoter).Error; err == nil {
			var level PromoterLevelV2
			if err := tx.Table(tables.promoterLevels).Where("id = ?", parentPromoter.LevelID).First(&level).Error; err == nil {
				commission1 := orderAmount * level.CommissionRate1
				if commission1 > 0 {
					comm := &CommissionV2{
						ID:               uuid.New().String(),
						OrderID:          orderID,
						PromoterID:       parentPromoter.ID,
						Level:            1,
						OrderAmount:      orderAmount,
						CommissionRate:   level.CommissionRate1,
						CommissionAmount: commission1,
						Status:           "frozen",
						FreezeUntil:      &freezeUntil,
						FrozenAt:         &now,
						CreatedAt:        now,
					}
					if err := tx.Table(tables.commissions).Create(comm).Error; err != nil {
						return fmt.Errorf("failed to create level 1 commission: %w", err)
					}

					// 更新推广员待结算金额
					if err := tx.Table(tables.promoters).Where("id = ?", parentPromoter.ID).
						Updates(map[string]interface{}{
							"total_sales":      gorm.Expr("total_sales + ?", orderAmount),
							"total_commission": gorm.Expr("total_commission + ?", commission1),
							"pending_amount":   gorm.Expr("pending_amount + ?", commission1),
							"updated_at":       now,
						}).Error; err != nil {
						return fmt.Errorf("failed to update promoter: %w", err)
					}
				}

				// 4. 计算二级佣金（上上级）
				if parentPromoter.ParentID != "" {
					var grandParentPromoter PromoterV2
					if err := tx.Table(tables.promoters).Where("id = ?", parentPromoter.ParentID).First(&grandParentPromoter).Error; err == nil {
						var grandLevel PromoterLevelV2
						if err := tx.Table(tables.promoterLevels).Where("id = ?", grandParentPromoter.LevelID).First(&grandLevel).Error; err == nil {
							commission2 := orderAmount * grandLevel.CommissionRate2
							if commission2 > 0 {
								comm := &CommissionV2{
									ID:               uuid.New().String(),
									OrderID:          orderID,
									PromoterID:       grandParentPromoter.ID,
									Level:            2,
									OrderAmount:      orderAmount,
									CommissionRate:   grandLevel.CommissionRate2,
									CommissionAmount: commission2,
									Status:           "frozen",
									FreezeUntil:      &freezeUntil,
									FrozenAt:         &now,
									CreatedAt:        now,
								}
								if err := tx.Table(tables.commissions).Create(comm).Error; err != nil {
									return fmt.Errorf("failed to create level 2 commission: %w", err)
								}

								// 更新推广员待结算金额
								if err := tx.Table(tables.promoters).Where("id = ?", grandParentPromoter.ID).
									Updates(map[string]interface{}{
										"total_commission": gorm.Expr("total_commission + ?", commission2),
										"pending_amount":   gorm.Expr("pending_amount + ?", commission2),
										"updated_at":       now,
									}).Error; err != nil {
									return fmt.Errorf("failed to update grand parent promoter: %w", err)
								}
							}
						}
					}
				}
			}
		}

		return nil
	})
}

// SettleFrozenCommissions 结算冻结期已过的佣金（定时任务调用）
func (s *CommissionServiceV2) SettleFrozenCommissions(ctx context.Context) (int, error) {
	var count int64
	now := time.Now()
	tables, err := s.tableNames(ctx)
	if err != nil {
		return 0, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查询冻结期已过的佣金
		result := tx.Table(tables.commissions).
			Where("status = ? AND freeze_until < ?", "frozen", now).
			Updates(map[string]interface{}{
				"status":     "settled",
				"settled_at": now,
			})

		if result.Error != nil {
			return result.Error
		}

		count = result.RowsAffected
		return nil
	})

	return int(count), err
}

// RollbackCommission 回滚佣金（退款时调用）
func (s *CommissionServiceV2) RollbackCommission(ctx context.Context, orderID, refundID, reason string) error {
	tables, err := s.tableNames(ctx)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查询该订单的所有佣金记录
		var commissions []CommissionV2
		if err := tx.Table(tables.commissions).Where("order_id = ? AND status IN ?", orderID, []string{"frozen", "settled"}).
			Find(&commissions).Error; err != nil {
			return err
		}

		now := time.Now()
		for _, comm := range commissions {
			// 创建回滚记录
			rollback := &CommissionRollbackV2{
				ID:             uuid.New().String(),
				CommissionID:   comm.ID,
				OrderID:        orderID,
				RefundID:       refundID,
				RollbackAmount: comm.CommissionAmount,
				Reason:         reason,
				CreatedAt:      now,
			}
			if err := tx.Table(tables.commissionRollbacks).Create(rollback).Error; err != nil {
				return fmt.Errorf("failed to create rollback record: %w", err)
			}

			// 更新佣金状态
			if err := tx.Table(tables.commissions).Where("id = ?", comm.ID).
				Update("status", "rollback").Error; err != nil {
				return fmt.Errorf("failed to update commission status: %w", err)
			}

			// 更新推广员金额
			updates := map[string]interface{}{
				"total_commission": gorm.Expr("total_commission - ?", comm.CommissionAmount),
				"updated_at":       now,
			}
			if comm.Status == "frozen" {
				updates["pending_amount"] = gorm.Expr("pending_amount - ?", comm.CommissionAmount)
			}
			if err := tx.Table(tables.promoters).Where("id = ?", comm.PromoterID).
				Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update promoter: %w", err)
			}
		}

		return nil
	})
}

// GetPromoterCommissionStats 获取推广员佣金统计
func (s *CommissionServiceV2) GetPromoterCommissionStats(ctx context.Context, promoterID string) (map[string]interface{}, error) {
	var stats struct {
		TotalAmount   float64 `gorm:"column:total_amount"`
		FrozenAmount  float64 `gorm:"column:frozen_amount"`
		SettledAmount float64 `gorm:"column:settled_amount"`
	}
	tables, err := s.tableNames(ctx)
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Table(tables.commissions).
		Select(`
			COALESCE(SUM(commission_amount), 0) as total_amount,
			COALESCE(SUM(CASE WHEN status = 'frozen' THEN commission_amount ELSE 0 END), 0) as frozen_amount,
			COALESCE(SUM(CASE WHEN status = 'settled' THEN commission_amount ELSE 0 END), 0) as settled_amount
		`).
		Where("promoter_id = ? AND status IN ?", promoterID, []string{"frozen", "settled"}).
		Scan(&stats).Error

	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_amount":   stats.TotalAmount,
		"frozen_amount":  stats.FrozenAmount,
		"settled_amount": stats.SettledAmount,
	}, nil
}
