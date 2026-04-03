package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// DistributionService 分销服务 - 参考CRMEB PRO重构
type DistributionService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewDistributionService creates a new distribution service
func NewDistributionService(db *database.PostgresPool, log *logger.Logger) *DistributionService {
	return &DistributionService{db: db, log: log}
}

// QRCodePosition 二维码位置
type QRCodePosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// DistributionSettings 分销配置
type DistributionSettings struct {
	Enabled              bool            `json:"enabled"`                // 分销功能开关
	BrokerageLevel       int             `json:"brokerage_level"`        // 分销层级 1一级 2二级
	OneBrokerageRate     float64         `json:"one_brokerage_rate"`     // 一级佣金比例(%)
	TwoBrokerageRate     float64         `json:"two_brokerage_rate"`     // 二级佣金比例(%)
	SelfBrokerage        bool            `json:"self_brokerage"`         // 自购返佣
	BindingType          int             `json:"binding_type"`           // 绑定类型 1永久 2时间段 3下单绑定
	BindingDays          int             `json:"binding_days"`           // 绑定时间(天)
	FrozenDays           int             `json:"frozen_days"`            // 佣金冻结时间(天)
	ExtractMinPrice      float64         `json:"extract_min_price"`      // 最低提现金额
	ExtractMaxPrice      float64         `json:"extract_max_price"`      // 最高提现金额
	DivisionEnabled      bool            `json:"division_enabled"`       // 代理商功能开关
	NeedAudit            bool            `json:"need_audit"`             // 成为推广员是否需要审核
	BecomeCondition      int             `json:"become_condition"`       // 成为推广员条件 0无条件 1消费金额 2消费次数
	BecomeConditionValue float64         `json:"become_condition_value"` // 条件值
	PosterImage          string          `json:"poster_image"`           // 推广海报背景图
	QrcodePosition       *QRCodePosition `json:"qrcode_position"`        // 二维码位置
}

// BrokerageType 佣金类型
type BrokerageType string

const (
	BrokerageSelf     BrokerageType = "self_brokerage"     // 自购佣金
	BrokerageOne      BrokerageType = "one_brokerage"      // 一级佣金
	BrokerageTwo      BrokerageType = "two_brokerage"      // 二级佣金
	BrokerageStaff    BrokerageType = "staff_brokerage"    // 员工佣金
	BrokerageAgent    BrokerageType = "agent_brokerage"    // 代理商佣金
	BrokerageDivision BrokerageType = "division_brokerage" // 区域代理佣金
	BrokerageExtract  BrokerageType = "extract"            // 提现
	BrokerageRefund   BrokerageType = "refund"             // 退款扣除
)

// UserBrokerage 用户佣金记录
type UserBrokerage struct {
	ID         string          `json:"id"`
	UID        string          `json:"uid"`
	LinkID     string          `json:"link_id"`
	OrderUID   string          `json:"order_uid"`
	OrderPrice decimal.Decimal `json:"order_price"`
	Type       BrokerageType   `json:"type"`
	Title      string          `json:"title"`
	Number     decimal.Decimal `json:"number"`
	Balance    decimal.Decimal `json:"balance"`
	Mark       string          `json:"mark"`
	Status     int             `json:"status"`
	FrozenTime int             `json:"frozen_time"`
	PM         int             `json:"pm"` // 1收入 0支出
	CreatedAt  time.Time       `json:"created_at"`
}

func distributionOrderAmountExpr(alias string) string {
	column := "paid_amount"
	if alias != "" {
		column = alias + ".paid_amount"
	}
	fallback := "pay_amount"
	if alias != "" {
		fallback = alias + ".pay_amount"
	}
	return fmt.Sprintf("COALESCE(NULLIF(%s, 0), %s, 0)", column, fallback)
}

// GetSettings 获取分销配置
func (s *DistributionService) GetSettings(ctx context.Context, tenantID string) (*DistributionSettings, error) {
	schema, err := database.GetSafeSchemaName(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant ID: %w", err)
	}

	settings := &DistributionSettings{
		Enabled:          true,
		BrokerageLevel:   2,
		OneBrokerageRate: 10,
		TwoBrokerageRate: 5,
		SelfBrokerage:    false,
		BindingType:      1,
		BindingDays:      30,
		FrozenDays:       7,
		ExtractMinPrice:  10,
		ExtractMaxPrice:  10000,
		DivisionEnabled:  false,
		NeedAudit:        false,
	}

	query := fmt.Sprintf(`SELECT value FROM %s.system_configs WHERE key = 'distribution_settings'`, schema)
	var configJSON string
	err = s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)
	if err == nil && configJSON != "" {
		json.Unmarshal([]byte(configJSON), settings)
	}
	return settings, nil
}

// SaveSettings 保存分销配置
func (s *DistributionService) SaveSettings(ctx context.Context, tenantID string, settings *DistributionSettings, present map[string]bool) error {
	schema, err := database.GetSafeSchemaName(tenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant ID: %w", err)
	}

	existing, err := s.GetSettings(ctx, tenantID)
	if err != nil {
		return err
	}

	merged := *existing
	if present["enabled"] {
		merged.Enabled = settings.Enabled
	}
	if present["brokerage_level"] || present["mode"] {
		merged.BrokerageLevel = settings.BrokerageLevel
	}
	if present["one_brokerage_rate"] || present["personal_commission_rate"] {
		merged.OneBrokerageRate = settings.OneBrokerageRate
	}
	if present["two_brokerage_rate"] || present["team_commission_rate"] {
		merged.TwoBrokerageRate = settings.TwoBrokerageRate
	}
	if present["self_brokerage"] || present["self_purchase"] {
		merged.SelfBrokerage = settings.SelfBrokerage
	}
	if present["binding_type"] {
		merged.BindingType = settings.BindingType
	} else if present["binding_rule"] {
		if settings.BindingType == 1 && existing.BindingType == 2 {
			merged.BindingType = 2
		} else {
			merged.BindingType = settings.BindingType
		}
	}
	if present["binding_days"] {
		merged.BindingDays = settings.BindingDays
	}
	if present["frozen_days"] {
		merged.FrozenDays = settings.FrozenDays
	}
	if present["extract_min_price"] {
		merged.ExtractMinPrice = settings.ExtractMinPrice
	}
	if present["extract_max_price"] {
		merged.ExtractMaxPrice = settings.ExtractMaxPrice
	}
	if present["division_enabled"] {
		merged.DivisionEnabled = settings.DivisionEnabled
	}
	if present["need_audit"] {
		merged.NeedAudit = settings.NeedAudit
	}
	if present["become_condition"] {
		merged.BecomeCondition = settings.BecomeCondition
	}
	if present["become_condition_value"] {
		merged.BecomeConditionValue = settings.BecomeConditionValue
	}
	if present["poster_image"] {
		merged.PosterImage = settings.PosterImage
	}
	if present["qrcode_position"] {
		merged.QrcodePosition = settings.QrcodePosition
	}

	configJSON, _ := json.Marshal(&merged)
	now := time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.system_configs (key, value, created_at, updated_at)
		VALUES ('distribution_settings', $1, $2, $3)
		ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = $3
	`, schema)
	_, err = s.db.Pool().Exec(ctx, query, string(configJSON), now, now)
	return err
}

// GetSpreadUID 获取用户的推广人ID
func (s *DistributionService) GetSpreadUID(ctx context.Context, tenantID, uid string) (string, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COALESCE(spread_uid, '') FROM %s.members WHERE id = $1`, schema)
	var spreadUID string
	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(&spreadUID)
	return spreadUID, err
}

// BindSpread 绑定推广关系
func (s *DistributionService) BindSpread(ctx context.Context, tenantID, uid, spreadUID string) error {
	if uid == spreadUID {
		return fmt.Errorf("不能绑定自己为推广人")
	}

	settings, _ := s.GetSettings(ctx, tenantID)
	if !settings.Enabled {
		return nil
	}

	schema := database.GetSchemaName(tenantID)

	// 检查是否已绑定
	existingSpread, _ := s.GetSpreadUID(ctx, tenantID, uid)
	if existingSpread != "" {
		// 已绑定，检查绑定类型
		if settings.BindingType == 1 {
			return nil // 永久绑定，不更换
		}
	}

	// 检查推广人是否是有效推广员
	isPromoter, _ := s.IsPromoter(ctx, tenantID, spreadUID)
	if !isPromoter {
		return fmt.Errorf("推广人不是有效推广员")
	}

	// 防止循环绑定
	if s.checkCircularBinding(ctx, tenantID, uid, spreadUID) {
		return fmt.Errorf("不能形成循环推广关系")
	}

	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.members SET spread_uid = $1, spread_time = $2, updated_at = $3 WHERE id = $4
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, spreadUID, now, now, uid)
	return err
}

// checkCircularBinding 检查是否形成循环绑定
func (s *DistributionService) checkCircularBinding(ctx context.Context, tenantID, uid, spreadUID string) bool {
	current := spreadUID
	visited := make(map[string]bool)
	visited[uid] = true

	for i := 0; i < 10; i++ { // 最多检查10层
		if current == "" {
			return false
		}
		if visited[current] {
			return true
		}
		visited[current] = true
		nextSpread, _ := s.GetSpreadUID(ctx, tenantID, current)
		current = nextSpread
	}
	return false
}

// IsPromoter 检查用户是否是推广员
func (s *DistributionService) IsPromoter(ctx context.Context, tenantID, uid string) (bool, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COALESCE(is_promoter, 0) FROM %s.members WHERE id = $1`, schema)
	var isPromoter int
	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(&isPromoter)
	return isPromoter == 1, err
}

// BecomePromoter 成为推广员
func (s *DistributionService) BecomePromoter(ctx context.Context, tenantID, uid string) error {
	settings, _ := s.GetSettings(ctx, tenantID)
	if !settings.Enabled {
		return fmt.Errorf("分销功能未开启")
	}

	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	status := 1 // 直接通过
	if settings.NeedAudit {
		status = 0 // 待审核
	}

	query := fmt.Sprintf(`
		UPDATE %s.members SET is_promoter = $1, promoter_time = $2, updated_at = $3 WHERE id = $4
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, status, now, now, uid)
	return err
}

// GetSpreadInfo 获取推广关系信息（一级和二级推广人）
func (s *DistributionService) GetSpreadInfo(ctx context.Context, tenantID, uid string) (spreadUID, spreadTwoUID string, err error) {
	settings, _ := s.GetSettings(ctx, tenantID)

	// 获取一级推广人
	spreadUID, err = s.GetSpreadUID(ctx, tenantID, uid)
	if err != nil || spreadUID == "" {
		return "", "", nil
	}

	// 检查一级推广人是否是有效推广员
	isPromoter, _ := s.IsPromoter(ctx, tenantID, spreadUID)
	if !isPromoter {
		spreadUID = ""
	}

	// 如果是二级分销，获取二级推广人
	if settings.BrokerageLevel == 2 && spreadUID != "" {
		spreadTwoUID, _ = s.GetSpreadUID(ctx, tenantID, spreadUID)
		if spreadTwoUID != "" {
			isPromoter, _ := s.IsPromoter(ctx, tenantID, spreadTwoUID)
			if !isPromoter {
				spreadTwoUID = ""
			}
		}
	}

	return spreadUID, spreadTwoUID, nil
}

// CalculateOrderBrokerage 计算订单佣金
// 在订单支付成功时调用，计算各级佣金金额并保存到订单
func (s *DistributionService) CalculateOrderBrokerage(ctx context.Context, tenantID, orderID string, orderAmount float64, buyerUID string) (*OrderBrokerageResult, error) {
	settings, err := s.GetSettings(ctx, tenantID)
	if err != nil || !settings.Enabled {
		return nil, nil
	}

	schema := database.GetSchemaName(tenantID)
	result := &OrderBrokerageResult{}
	orderAmountDec := decimal.NewFromFloat(orderAmount)

	// 获取推广关系
	spreadUID, spreadTwoUID, _ := s.GetSpreadInfo(ctx, tenantID, buyerUID)

	// 自购返佣
	if settings.SelfBrokerage {
		isPromoter, _ := s.IsPromoter(ctx, tenantID, buyerUID)
		if isPromoter {
			selfRate := decimal.NewFromFloat(settings.OneBrokerageRate / 100)
			result.SelfBrokerage = orderAmountDec.Mul(selfRate).Round(2)
			result.SelfUID = buyerUID
		}
	}

	// 一级佣金
	if spreadUID != "" {
		oneRate := decimal.NewFromFloat(settings.OneBrokerageRate / 100)
		// 获取推广员等级上浮比例
		levelUp := s.getAgentLevelBrokerageUp(ctx, tenantID, spreadUID, 1)
		if levelUp.GreaterThan(decimal.Zero) {
			oneRate = oneRate.Mul(decimal.NewFromInt(1).Add(levelUp))
		}
		result.OneBrokerage = orderAmountDec.Mul(oneRate).Round(2)
		result.SpreadUID = spreadUID
	}

	// 二级佣金
	if spreadTwoUID != "" && settings.BrokerageLevel == 2 {
		twoRate := decimal.NewFromFloat(settings.TwoBrokerageRate / 100)
		// 获取推广员等级上浮比例
		levelUp := s.getAgentLevelBrokerageUp(ctx, tenantID, spreadTwoUID, 2)
		if levelUp.GreaterThan(decimal.Zero) {
			twoRate = twoRate.Mul(decimal.NewFromInt(1).Add(levelUp))
		}
		result.TwoBrokerage = orderAmountDec.Mul(twoRate).Round(2)
		result.SpreadTwoUID = spreadTwoUID
	}

	// 代理商体系佣金（员工-代理商-区域代理）
	if settings.DivisionEnabled {
		s.calculateDivisionBrokerage(ctx, tenantID, buyerUID, orderAmountDec, result)
	}

	// 保存佣金信息到订单
	if result.HasBrokerage() {
		s.saveOrderBrokerage(ctx, schema, orderID, result)
	}

	s.log.Info("Order brokerage calculated",
		"order_id", orderID,
		"one_brokerage", result.OneBrokerage.String(),
		"two_brokerage", result.TwoBrokerage.String(),
	)

	return result, nil
}

// OrderBrokerageResult 订单佣金计算结果
type OrderBrokerageResult struct {
	SelfUID           string          `json:"self_uid"`
	SelfBrokerage     decimal.Decimal `json:"self_brokerage"`
	SpreadUID         string          `json:"spread_uid"`
	OneBrokerage      decimal.Decimal `json:"one_brokerage"`
	SpreadTwoUID      string          `json:"spread_two_uid"`
	TwoBrokerage      decimal.Decimal `json:"two_brokerage"`
	StaffUID          string          `json:"staff_uid"`
	StaffBrokerage    decimal.Decimal `json:"staff_brokerage"`
	AgentUID          string          `json:"agent_uid"`
	AgentBrokerage    decimal.Decimal `json:"agent_brokerage"`
	DivisionUID       string          `json:"division_uid"`
	DivisionBrokerage decimal.Decimal `json:"division_brokerage"`
}

func (r *OrderBrokerageResult) HasBrokerage() bool {
	return r.SelfBrokerage.GreaterThan(decimal.Zero) ||
		r.OneBrokerage.GreaterThan(decimal.Zero) ||
		r.TwoBrokerage.GreaterThan(decimal.Zero) ||
		r.StaffBrokerage.GreaterThan(decimal.Zero) ||
		r.AgentBrokerage.GreaterThan(decimal.Zero) ||
		r.DivisionBrokerage.GreaterThan(decimal.Zero)
}

// getAgentLevelBrokerageUp 获取分销员等级佣金上浮比例
func (s *DistributionService) getAgentLevelBrokerageUp(ctx context.Context, tenantID, uid string, level int) decimal.Decimal {
	schema := database.GetSchemaName(tenantID)

	// 获取用户的分销员等级
	query := fmt.Sprintf(`
		SELECT COALESCE(al.one_brokerage, 0), COALESCE(al.two_brokerage, 0)
		FROM %s.members m
		LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
		WHERE m.id = $1
	`, schema, schema)

	var oneUp, twoUp float64
	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(&oneUp, &twoUp)
	if err != nil {
		return decimal.Zero
	}

	if level == 1 {
		return decimal.NewFromFloat(oneUp / 100)
	}
	return decimal.NewFromFloat(twoUp / 100)
}

// calculateDivisionBrokerage 计算代理商体系佣金
func (s *DistributionService) calculateDivisionBrokerage(ctx context.Context, tenantID, buyerUID string, orderAmount decimal.Decimal, result *OrderBrokerageResult) {
	schema := database.GetSchemaName(tenantID)

	// 获取买家的代理商关系
	query := fmt.Sprintf(`
		SELECT COALESCE(staff_id, ''), COALESCE(agent_id, ''), COALESCE(division_id, '')
		FROM %s.members WHERE id = $1
	`, schema)

	var staffID, agentID, divisionID string
	err := s.db.Pool().QueryRow(ctx, query, buyerUID).Scan(&staffID, &agentID, &divisionID)
	if err != nil {
		return
	}

	// 获取各级代理的佣金比例
	if staffID != "" {
		staffPercent := s.getDivisionPercent(ctx, schema, staffID)
		if staffPercent.GreaterThan(decimal.Zero) {
			result.StaffUID = staffID
			result.StaffBrokerage = orderAmount.Mul(staffPercent.Div(decimal.NewFromInt(100))).Round(2)
		}
	}

	if agentID != "" {
		agentPercent := s.getDivisionPercent(ctx, schema, agentID)
		// 代理商佣金 = 代理商比例 - 员工比例
		if agentPercent.GreaterThan(decimal.Zero) {
			effectivePercent := agentPercent.Sub(result.StaffBrokerage.Div(orderAmount).Mul(decimal.NewFromInt(100)))
			if effectivePercent.GreaterThan(decimal.Zero) {
				result.AgentUID = agentID
				result.AgentBrokerage = orderAmount.Mul(effectivePercent.Div(decimal.NewFromInt(100))).Round(2)
			}
		}
	}

	if divisionID != "" {
		divisionPercent := s.getDivisionPercent(ctx, schema, divisionID)
		// 区域代理佣金 = 区域代理比例 - 代理商比例 - 员工比例
		if divisionPercent.GreaterThan(decimal.Zero) {
			usedPercent := result.StaffBrokerage.Add(result.AgentBrokerage).Div(orderAmount).Mul(decimal.NewFromInt(100))
			effectivePercent := divisionPercent.Sub(usedPercent)
			if effectivePercent.GreaterThan(decimal.Zero) {
				result.DivisionUID = divisionID
				result.DivisionBrokerage = orderAmount.Mul(effectivePercent.Div(decimal.NewFromInt(100))).Round(2)
			}
		}
	}
}

func (s *DistributionService) getDivisionPercent(ctx context.Context, schema, uid string) decimal.Decimal {
	query := fmt.Sprintf(`
		SELECT COALESCE(division_percent, 0) FROM %s.members 
		WHERE id = $1 AND division_status = 1 AND (division_end_time IS NULL OR division_end_time > NOW())
	`, schema)
	var percent float64
	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(&percent)
	if err != nil {
		return decimal.Zero
	}
	return decimal.NewFromFloat(percent)
}

func (s *DistributionService) saveOrderBrokerage(ctx context.Context, schema, orderID string, result *OrderBrokerageResult) {
	query := fmt.Sprintf(`
		UPDATE %s.orders SET 
			spread_uid = $1, one_brokerage = $2,
			spread_two_uid = $3, two_brokerage = $4,
			staff_id = $5, staff_brokerage = $6,
			agent_id = $7, agent_brokerage = $8,
			division_id = $9, division_brokerage = $10,
			updated_at = $11
		WHERE id = $12
	`, schema)

	s.db.Pool().Exec(ctx, query,
		result.SpreadUID, result.OneBrokerage,
		result.SpreadTwoUID, result.TwoBrokerage,
		result.StaffUID, result.StaffBrokerage,
		result.AgentUID, result.AgentBrokerage,
		result.DivisionUID, result.DivisionBrokerage,
		time.Now(), orderID,
	)
}

// DistributeBrokerage 发放佣金
// 在订单收货/完成时调用，将佣金发放给各级推广人
func (s *DistributionService) DistributeBrokerage(ctx context.Context, tenantID, orderID string) error {
	settings, err := s.GetSettings(ctx, tenantID)
	if err != nil || !settings.Enabled {
		return nil
	}

	schema := database.GetSchemaName(tenantID)

	// 获取订单佣金信息
	query := fmt.Sprintf(`
		SELECT id, uid, %s, spread_uid, one_brokerage, spread_two_uid, two_brokerage,
			COALESCE(staff_id, ''), COALESCE(staff_brokerage, 0),
			COALESCE(agent_id, ''), COALESCE(agent_brokerage, 0),
			COALESCE(division_id, ''), COALESCE(division_brokerage, 0)
		FROM %s.orders WHERE id = $1
	`, distributionOrderAmountExpr(""), schema)

	var orderUID string
	var payPrice, oneBrokerage, twoBrokerage, staffBrokerage, agentBrokerage, divisionBrokerage decimal.Decimal
	var spreadUID, spreadTwoUID, staffID, agentID, divisionID string

	err = s.db.Pool().QueryRow(ctx, query, orderID).Scan(
		&orderID, &orderUID, &payPrice,
		&spreadUID, &oneBrokerage, &spreadTwoUID, &twoBrokerage,
		&staffID, &staffBrokerage, &agentID, &agentBrokerage,
		&divisionID, &divisionBrokerage,
	)
	if err != nil {
		return err
	}

	frozenTime := settings.FrozenDays * 24 * 3600 // 转换为秒

	// 发放自购佣金
	if settings.SelfBrokerage {
		isPromoter, _ := s.IsPromoter(ctx, tenantID, orderUID)
		if isPromoter && oneBrokerage.GreaterThan(decimal.Zero) {
			selfBrokerage := oneBrokerage // 自购佣金等于一级佣金
			s.addBrokerage(ctx, schema, orderUID, orderID, orderUID, payPrice, BrokerageSelf, selfBrokerage, frozenTime)
		}
	}

	// 发放一级佣金
	if spreadUID != "" && oneBrokerage.GreaterThan(decimal.Zero) {
		s.addBrokerage(ctx, schema, spreadUID, orderID, orderUID, payPrice, BrokerageOne, oneBrokerage, frozenTime)
	}

	// 发放二级佣金
	if spreadTwoUID != "" && twoBrokerage.GreaterThan(decimal.Zero) {
		s.addBrokerage(ctx, schema, spreadTwoUID, orderID, orderUID, payPrice, BrokerageTwo, twoBrokerage, frozenTime)
	}

	// 发放员工佣金
	if staffID != "" && staffBrokerage.GreaterThan(decimal.Zero) {
		s.addBrokerage(ctx, schema, staffID, orderID, orderUID, payPrice, BrokerageStaff, staffBrokerage, frozenTime)
	}

	// 发放代理商佣金
	if agentID != "" && agentBrokerage.GreaterThan(decimal.Zero) {
		s.addBrokerage(ctx, schema, agentID, orderID, orderUID, payPrice, BrokerageAgent, agentBrokerage, frozenTime)
	}

	// 发放区域代理佣金
	if divisionID != "" && divisionBrokerage.GreaterThan(decimal.Zero) {
		s.addBrokerage(ctx, schema, divisionID, orderID, orderUID, payPrice, BrokerageDivision, divisionBrokerage, frozenTime)
	}

	s.log.Info("Brokerage distributed", "order_id", orderID)
	return nil
}

// addBrokerage 添加佣金记录并更新用户余额
func (s *DistributionService) addBrokerage(ctx context.Context, schema, uid, orderID, orderUID string, orderPrice decimal.Decimal, brokerageType BrokerageType, amount decimal.Decimal, frozenTime int) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil
	}

	// 获取用户当前佣金余额
	var currentBalance decimal.Decimal
	balanceQuery := fmt.Sprintf(`SELECT COALESCE(brokerage_price, 0) FROM %s.members WHERE id = $1`, schema)
	s.db.Pool().QueryRow(ctx, balanceQuery, uid).Scan(&currentBalance)

	newBalance := currentBalance.Add(amount)

	// 创建佣金记录
	id := uuid.New().String()
	title := s.getBrokerageTitle(brokerageType)
	mark := s.getBrokerageMark(brokerageType, orderPrice, amount)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.user_brokerages (id, uid, link_id, order_uid, order_price, type, title, number, balance, mark, status, frozen_time, pm, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 1, $11, 1, $12)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, insertQuery,
		id, uid, orderID, orderUID, orderPrice, string(brokerageType),
		title, amount, newBalance, mark, frozenTime, time.Now(),
	)
	if err != nil {
		s.log.Error("Failed to insert brokerage record", "error", err)
		return err
	}

	// 更新用户佣金余额
	updateQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, newBalance, time.Now(), uid)

	return err
}

func (s *DistributionService) getBrokerageTitle(t BrokerageType) string {
	titles := map[BrokerageType]string{
		BrokerageSelf:     "获得自购订单佣金",
		BrokerageOne:      "获得一级推广订单佣金",
		BrokerageTwo:      "获得二级推广订单佣金",
		BrokerageStaff:    "获得员工推广订单佣金",
		BrokerageAgent:    "获得代理推广订单佣金",
		BrokerageDivision: "获得区域代理推广订单佣金",
		BrokerageExtract:  "佣金提现",
		BrokerageRefund:   "退款扣除佣金",
	}
	return titles[t]
}

func (s *DistributionService) getBrokerageMark(t BrokerageType, orderPrice, amount decimal.Decimal) string {
	switch t {
	case BrokerageSelf:
		return fmt.Sprintf("自购消费%s元,奖励佣金%s元", orderPrice.String(), amount.String())
	case BrokerageOne:
		return fmt.Sprintf("下级消费%s元,奖励一级佣金%s元", orderPrice.String(), amount.String())
	case BrokerageTwo:
		return fmt.Sprintf("下级消费%s元,奖励二级佣金%s元", orderPrice.String(), amount.String())
	case BrokerageStaff:
		return fmt.Sprintf("团队消费%s元,奖励员工佣金%s元", orderPrice.String(), amount.String())
	case BrokerageAgent:
		return fmt.Sprintf("团队消费%s元,奖励代理佣金%s元", orderPrice.String(), amount.String())
	case BrokerageDivision:
		return fmt.Sprintf("团队消费%s元,奖励区域代理佣金%s元", orderPrice.String(), amount.String())
	default:
		return ""
	}
}

// RefundBrokerage 退款时扣除佣金
func (s *DistributionService) RefundBrokerage(ctx context.Context, tenantID, orderID string) error {
	schema := database.GetSchemaName(tenantID)

	// 获取该订单的所有佣金记录
	query := fmt.Sprintf(`
		SELECT id, uid, number, type FROM %s.user_brokerages 
		WHERE link_id = $1 AND pm = 1 AND status = 1
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, uid string
		var amount decimal.Decimal
		var brokerageType string
		if err := rows.Scan(&id, &uid, &amount, &brokerageType); err != nil {
			continue
		}

		// 获取用户当前余额
		var currentBalance decimal.Decimal
		balanceQuery := fmt.Sprintf(`SELECT COALESCE(brokerage_price, 0) FROM %s.members WHERE id = $1`, schema)
		s.db.Pool().QueryRow(ctx, balanceQuery, uid).Scan(&currentBalance)

		// 扣除金额不能超过当前余额
		deductAmount := amount
		if deductAmount.GreaterThan(currentBalance) {
			deductAmount = currentBalance
		}

		if deductAmount.LessThanOrEqual(decimal.Zero) {
			continue
		}

		newBalance := currentBalance.Sub(deductAmount)

		// 创建扣除记录
		refundID := uuid.New().String()
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.user_brokerages (id, uid, link_id, type, title, number, balance, mark, status, pm, created_at)
			VALUES ($1, $2, $3, 'refund', '退款扣除佣金', $4, $5, $6, 1, 0, $7)
		`, schema)
		s.db.Pool().Exec(ctx, insertQuery, refundID, uid, orderID, deductAmount, newBalance,
			fmt.Sprintf("订单退款扣除佣金%s元", deductAmount.String()), time.Now())

		// 更新用户余额
		updateQuery := fmt.Sprintf(`UPDATE %s.members SET brokerage_price = $1, updated_at = $2 WHERE id = $3`, schema)
		s.db.Pool().Exec(ctx, updateQuery, newBalance, time.Now(), uid)

		// 标记原佣金记录为无效
		s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.user_brokerages SET status = 0 WHERE id = $1`, schema), id)
	}

	s.log.Info("Brokerage refunded", "order_id", orderID)
	return nil
}

// GetUserBrokerageInfo 获取用户佣金信息
func (s *DistributionService) GetUserBrokerageInfo(ctx context.Context, tenantID, uid string) (*UserBrokerageInfo, error) {
	schema := database.GetSchemaName(tenantID)
	info := &UserBrokerageInfo{}

	// 获取用户基本信息 - 使用 COALESCE 处理可能不存在的字段
	query := fmt.Sprintf(`
		SELECT COALESCE(brokerage_price, 0), COALESCE(is_promoter, 0), COALESCE(agent_level, ''),
			COALESCE(spread_uid, '')
		FROM %s.members WHERE id = $1
	`, schema)

	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(
		&info.BrokeragePrice, &info.IsPromoter, &info.AgentLevel,
		&info.SpreadUID,
	)
	if err != nil {
		// 如果查询失败，返回空的佣金信息而不是错误
		return &UserBrokerageInfo{}, nil
	}

	// 计算累计佣金 - 检查表是否存在
	sumQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(CASE WHEN pm = 1 THEN number ELSE 0 END), 0),
			   COALESCE(SUM(CASE WHEN pm = 0 THEN number ELSE 0 END), 0)
		FROM %s.user_brokerages WHERE uid = $1 AND status = 1
	`, schema)
	var income, expense decimal.Decimal
	s.db.Pool().QueryRow(ctx, sumQuery, uid).Scan(&income, &expense)
	info.TotalBrokerage = income.Sub(expense)

	// 计算冻结佣金
	frozenQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages 
		WHERE uid = $1 AND pm = 1 AND status = 1 AND frozen_time > 0 
		AND created_at + (frozen_time || ' seconds')::interval > NOW()
	`, schema)
	s.db.Pool().QueryRow(ctx, frozenQuery, uid).Scan(&info.FrozenBrokerage)

	// 可提现佣金 = 当前余额 - 冻结佣金
	info.AvailableBrokerage = info.BrokeragePrice.Sub(info.FrozenBrokerage)
	if info.AvailableBrokerage.LessThan(decimal.Zero) {
		info.AvailableBrokerage = decimal.Zero
	}

	// 已提现金额
	extractQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(extract_price), 0) FROM %s.user_extracts WHERE uid = $1 AND status = 1
	`, schema)
	s.db.Pool().QueryRow(ctx, extractQuery, uid).Scan(&info.ExtractedBrokerage)

	// 推广人数 - 使用安全查询
	spreadCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE spread_uid = $1`, schema)
	s.db.Pool().QueryRow(ctx, spreadCountQuery, uid).Scan(&info.SpreadCount)

	// 推广订单数 - 使用 status 字段而不是 pay_status
	orderCountQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.orders WHERE (spread_uid = $1 OR spread_two_uid = $1) AND status IN ('paid', 'completed', 'shipped')
	`, schema)
	s.db.Pool().QueryRow(ctx, orderCountQuery, uid).Scan(&info.SpreadOrderCount)

	return info, nil
}

// UserBrokerageInfo 用户佣金信息
type UserBrokerageInfo struct {
	BrokeragePrice     decimal.Decimal `json:"brokerage_price"`     // 当前佣金余额
	TotalBrokerage     decimal.Decimal `json:"total_brokerage"`     // 累计佣金
	FrozenBrokerage    decimal.Decimal `json:"frozen_brokerage"`    // 冻结佣金
	AvailableBrokerage decimal.Decimal `json:"available_brokerage"` // 可提现佣金
	ExtractedBrokerage decimal.Decimal `json:"extracted_brokerage"` // 已提现金额
	IsPromoter         int             `json:"is_promoter"`         // 是否推广员
	AgentLevel         string          `json:"agent_level"`         // 分销员等级
	SpreadUID          string          `json:"spread_uid"`          // 推广人ID
	SpreadCount        int             `json:"spread_count"`        // 推广人数
	SpreadOrderCount   int             `json:"spread_order_count"`  // 推广订单数
}

// GetBrokerageList 获取佣金记录列表
func (s *DistributionService) GetBrokerageList(ctx context.Context, tenantID, uid string, brokerageType string, pm int, page, pageSize int) ([]*UserBrokerage, int64, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if uid != "" {
		where += fmt.Sprintf(" AND uid = $%d", argIndex)
		args = append(args, uid)
		argIndex++
	}
	if brokerageType != "" {
		where += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, brokerageType)
		argIndex++
	}
	if pm >= 0 {
		where += fmt.Sprintf(" AND pm = $%d", argIndex)
		args = append(args, pm)
		argIndex++
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_brokerages %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 分页查询
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT id, uid, link_id, COALESCE(order_uid, ''), COALESCE(order_price, 0), type, title, number, balance, COALESCE(mark, ''), status, frozen_time, pm, created_at
		FROM %s.user_brokerages %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*UserBrokerage
	for rows.Next() {
		var b UserBrokerage
		var typeStr string
		if err := rows.Scan(&b.ID, &b.UID, &b.LinkID, &b.OrderUID, &b.OrderPrice, &typeStr, &b.Title, &b.Number, &b.Balance, &b.Mark, &b.Status, &b.FrozenTime, &b.PM, &b.CreatedAt); err != nil {
			continue
		}
		b.Type = BrokerageType(typeStr)
		list = append(list, &b)
	}

	return list, total, nil
}

// GetSpreadUserList 获取推广用户列表
func (s *DistributionService) GetSpreadUserList(ctx context.Context, tenantID, uid string, level int, page, pageSize int) ([]*SpreadUser, int64, error) {
	schema := database.GetSchemaName(tenantID)

	var where string
	if level == 1 {
		where = "WHERE spread_uid = $1"
	} else {
		// 二级：推广人的推广人是当前用户
		where = fmt.Sprintf("WHERE spread_uid IN (SELECT id FROM %s.members WHERE spread_uid = $1)", schema)
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, uid).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT id, nickname, avatar, phone, spread_time, created_at
		FROM %s.members %s
		ORDER BY spread_time DESC
		LIMIT $2 OFFSET $3
	`, schema, where)

	rows, err := s.db.Pool().Query(ctx, query, uid, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*SpreadUser
	for rows.Next() {
		var u SpreadUser
		if err := rows.Scan(&u.ID, &u.Nickname, &u.Avatar, &u.Phone, &u.SpreadTime, &u.CreatedAt); err != nil {
			continue
		}
		u.Level = level
		list = append(list, &u)
	}

	return list, total, nil
}

// SpreadUser 推广用户
type SpreadUser struct {
	ID         string     `json:"id"`
	Nickname   string     `json:"nickname"`
	Avatar     string     `json:"avatar"`
	Phone      string     `json:"phone"`
	Level      int        `json:"level"` // 1一级 2二级
	SpreadTime *time.Time `json:"spread_time"`
	CreatedAt  time.Time  `json:"created_at"`
}

// DistributionPromoterInfo 推广员信息（分销系统）
type DistributionPromoterInfo struct {
	ID               string          `json:"id"`
	MemberID         string          `json:"member_id"`
	Nickname         string          `json:"nickname"`
	Name             string          `json:"name"`        // 别名，兼容前端
	MemberName       string          `json:"member_name"` // 别名，兼容前端
	Avatar           string          `json:"avatar"`
	MemberAvatar     string          `json:"member_avatar"` // 别名，兼容前端
	Phone            string          `json:"phone"`
	MemberPhone      string          `json:"member_phone"` // 别名，兼容前端
	IsPromoter       int             `json:"is_promoter"`
	Status           string          `json:"status"` // pending/active/disabled
	AgentLevel       string          `json:"agent_level"`
	AgentLevelName   string          `json:"agent_level_name"`
	LevelName        string          `json:"level_name"` // 别名，兼容前端
	SpreadUID        string          `json:"spread_uid"`
	SpreadName       string          `json:"spread_name"`
	BrokeragePrice   decimal.Decimal `json:"brokerage_price"`
	SpreadCount      int             `json:"spread_count"`
	SpreadOrderCount int             `json:"spread_order_count"`
	TotalBrokerage   decimal.Decimal `json:"total_brokerage"`
	TotalCommission  decimal.Decimal `json:"total_commission"` // 别名，兼容前端
	PromoterTime     *time.Time      `json:"promoter_time"`
	CreatedAt        time.Time       `json:"created_at"`
}

// mapIsPromoterToStatus converts is_promoter int to status string
func mapIsPromoterToStatus(isPromoter int) string {
	switch isPromoter {
	case 1:
		return "active"
	case 2:
		return "pending"
	case 3:
		return "disabled"
	default:
		return "none"
	}
}

// GetPromoterList 获取推广员列表
// is_promoter: -1=已清退, 0=未申请, 1=已通过, 2=待审核, 3=已拒绝
func (s *DistributionService) GetPromoterList(ctx context.Context, tenantID string, keyword string, parentID string, status int, page, pageSize int) ([]*DistributionPromoterInfo, int64, error) {
	schema := database.GetSchemaName(tenantID)

	// 默认显示所有申请过的推广员（is_promoter != 0）
	where := "WHERE m.is_promoter != 0"
	args := []interface{}{}
	argIndex := 1

	if keyword != "" {
		where += fmt.Sprintf(" AND (m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	// 获取某个推广员的下级（spread_uid = parentID）
	if parentID != "" {
		where += fmt.Sprintf(" AND m.spread_uid = $%d", argIndex)
		args = append(args, parentID)
		argIndex++
	}
	if status != 0 {
		if status == 3 || status == -1 {
			// disabled 状态包括已拒绝(3)和已清退(-1)
			where += " AND m.is_promoter IN (-1, 3)"
		} else {
			where += fmt.Sprintf(" AND m.is_promoter = $%d", argIndex)
			args = append(args, status)
			argIndex++
		}
	}

	// 统计总数
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members m %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT m.id, m.id as member_id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(m.phone, ''),
			m.is_promoter, COALESCE(m.agent_level, ''), COALESCE(al.name, '默认等级'),
			COALESCE(m.spread_uid, ''), COALESCE(sm.nickname, ''),
			COALESCE(m.brokerage_price, 0), m.promoter_time, m.created_at
		FROM %s.members m
		LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
		LEFT JOIN %s.members sm ON m.spread_uid = sm.id
		%s
		ORDER BY m.promoter_time DESC NULLS LAST
		LIMIT $%d OFFSET $%d
	`, schema, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*DistributionPromoterInfo
	for rows.Next() {
		var p DistributionPromoterInfo
		if err := rows.Scan(
			&p.ID, &p.MemberID, &p.Nickname, &p.Avatar, &p.Phone,
			&p.IsPromoter, &p.AgentLevel, &p.AgentLevelName,
			&p.SpreadUID, &p.SpreadName,
			&p.BrokeragePrice, &p.PromoterTime, &p.CreatedAt,
		); err != nil {
			continue
		}

		// 设置别名字段，兼容前端
		p.Name = p.Nickname
		p.MemberName = p.Nickname
		p.MemberAvatar = p.Avatar
		p.MemberPhone = p.Phone
		p.LevelName = p.AgentLevelName
		p.Status = mapIsPromoterToStatus(p.IsPromoter)

		// 获取推广人数
		spreadCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE spread_uid = $1`, schema)
		s.db.Pool().QueryRow(ctx, spreadCountQuery, p.ID).Scan(&p.SpreadCount)

		// 获取推广订单数 - 使用 status 字段
		orderCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.orders WHERE (spread_uid = $1 OR spread_two_uid = $1) AND status IN ('paid', 'completed', 'shipped')`, schema)
		s.db.Pool().QueryRow(ctx, orderCountQuery, p.ID).Scan(&p.SpreadOrderCount)

		// 获取累计佣金
		brokerageQuery := fmt.Sprintf(`SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages WHERE uid = $1 AND pm = 1 AND status = 1`, schema)
		s.db.Pool().QueryRow(ctx, brokerageQuery, p.ID).Scan(&p.TotalBrokerage)
		p.TotalCommission = p.TotalBrokerage

		list = append(list, &p)
	}

	return list, total, nil
}

// GetPromoterByID 获取推广员详情
func (s *DistributionService) GetPromoterByID(ctx context.Context, tenantID, uid string) (*DistributionPromoterInfo, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT m.id, m.id as member_id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(m.phone, ''),
			COALESCE(m.is_promoter, 0), COALESCE(m.agent_level, ''), COALESCE(al.name, '默认等级'),
			COALESCE(m.spread_uid, ''), COALESCE(sm.nickname, ''),
			COALESCE(m.brokerage_price, 0), m.promoter_time, m.created_at
		FROM %s.members m
		LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
		LEFT JOIN %s.members sm ON m.spread_uid = sm.id
		WHERE m.id = $1
	`, schema, schema, schema)

	var p DistributionPromoterInfo
	var promoterTime *time.Time
	err := s.db.Pool().QueryRow(ctx, query, uid).Scan(
		&p.ID, &p.MemberID, &p.Nickname, &p.Avatar, &p.Phone,
		&p.IsPromoter, &p.AgentLevel, &p.AgentLevelName,
		&p.SpreadUID, &p.SpreadName,
		&p.BrokeragePrice, &promoterTime, &p.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("推广员不存在: %v", err)
	}
	p.PromoterTime = promoterTime

	// 设置别名字段，兼容前端
	p.Name = p.Nickname
	p.MemberName = p.Nickname
	p.MemberAvatar = p.Avatar
	p.MemberPhone = p.Phone
	p.LevelName = p.AgentLevelName
	p.Status = mapIsPromoterToStatus(p.IsPromoter)

	// 获取推广人数
	spreadCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE spread_uid = $1`, schema)
	s.db.Pool().QueryRow(ctx, spreadCountQuery, p.ID).Scan(&p.SpreadCount)

	// 获取推广订单数 - 使用 status 字段
	orderCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.orders WHERE (spread_uid = $1 OR spread_two_uid = $1) AND status IN ('paid', 'completed', 'shipped')`, schema)
	s.db.Pool().QueryRow(ctx, orderCountQuery, p.ID).Scan(&p.SpreadOrderCount)

	// 获取累计佣金
	brokerageQuery := fmt.Sprintf(`SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages WHERE uid = $1 AND pm = 1 AND status = 1`, schema)
	s.db.Pool().QueryRow(ctx, brokerageQuery, p.ID).Scan(&p.TotalBrokerage)
	p.TotalCommission = p.TotalBrokerage

	return &p, nil
}

// AuditPromoter 审核推广员申请
func (s *DistributionService) AuditPromoter(ctx context.Context, tenantID, uid string, approved bool, remark string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	status := 0 // 拒绝
	if approved {
		status = 1 // 通过
	}

	query := fmt.Sprintf(`UPDATE %s.members SET is_promoter = $1, promoter_time = $2, updated_at = $3 WHERE id = $4`, schema)
	_, err := s.db.Pool().Exec(ctx, query, status, now, now, uid)
	return err
}

// UpdatePromoterAgentLevel 更新推广员等级
func (s *DistributionService) UpdatePromoterAgentLevel(ctx context.Context, tenantID, uid, levelID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`UPDATE %s.members SET agent_level = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err := s.db.Pool().Exec(ctx, query, levelID, now, uid)
	return err
}

// DisablePromoter 清退推广员
func (s *DistributionService) DisablePromoter(ctx context.Context, tenantID, uid, reason string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// 设置 is_promoter = -1 表示已清退
	query := fmt.Sprintf(`UPDATE %s.members SET is_promoter = -1, updated_at = $1 WHERE id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, now, uid)
	return err
}

// DistributionOverview 分销统计概览
type DistributionOverview struct {
	TotalPromoters       int64           `json:"total_promoters"`
	TodayNewPromoters    int64           `json:"today_new_promoters"`
	ActivePromoters      int64           `json:"active_promoters"`
	PendingPromoters     int64           `json:"pending_promoters"`
	TotalCommission      decimal.Decimal `json:"total_commission"`
	PendingCommission    decimal.Decimal `json:"pending_commission"`
	SettledCommission    decimal.Decimal `json:"settled_commission"`
	WithdrawnCommission  decimal.Decimal `json:"withdrawn_commission"`
	TotalPromotionOrders int64           `json:"total_promotion_orders"`
	TodayPromotionOrders int64           `json:"today_promotion_orders"`
	TotalPromotionAmount decimal.Decimal `json:"total_promotion_amount"`
	TodayPromotionAmount decimal.Decimal `json:"today_promotion_amount"`
}

// GetDistributionOverview 获取分销统计概览
func (s *DistributionService) GetDistributionOverview(ctx context.Context, tenantID string) (*DistributionOverview, error) {
	schema := database.GetSchemaName(tenantID)
	overview := &DistributionOverview{}
	today := time.Now().Format("2006-01-02")

	// 推广员统计
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE is_promoter = 1`, schema)).Scan(&overview.TotalPromoters)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE is_promoter = 1 AND promoter_time::date = $1`, schema), today).Scan(&overview.TodayNewPromoters)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE is_promoter = 1`, schema)).Scan(&overview.ActivePromoters)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE is_promoter = 2`, schema)).Scan(&overview.PendingPromoters)

	// 佣金统计
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages WHERE pm = 1 AND status = 1`, schema)).Scan(&overview.TotalCommission)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
		SELECT COALESCE(SUM(number), 0) FROM %s.user_brokerages 
		WHERE pm = 1 AND status = 1 AND frozen_time > 0 
		AND created_at + (frozen_time || ' seconds')::interval > NOW()
	`, schema)).Scan(&overview.PendingCommission)
	overview.SettledCommission = overview.TotalCommission.Sub(overview.PendingCommission)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COALESCE(SUM(extract_price), 0) FROM %s.user_extracts WHERE status = 1`, schema)).Scan(&overview.WithdrawnCommission)

	// 推广订单统计 - 使用 status 字段
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped')`, schema)).Scan(&overview.TotalPromotionOrders)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped') AND paid_at::date = $1`, schema), today).Scan(&overview.TodayPromotionOrders)
	amountExpr := "COALESCE(SUM(" + distributionOrderAmountExpr("") + "), 0)"
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT %s FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped')`, amountExpr, schema)).Scan(&overview.TotalPromotionAmount)
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT %s FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped') AND paid_at::date = $1`, amountExpr, schema), today).Scan(&overview.TodayPromotionAmount)

	return overview, nil
}

// DistributionRankItem 分销排行项
type DistributionRankItem struct {
	Rank           int             `json:"rank"`
	PromoterID     string          `json:"promoter_id"`
	PromoterName   string          `json:"promoter_name"`
	PromoterAvatar string          `json:"promoter_avatar"`
	LevelName      string          `json:"level_name"`
	Value          decimal.Decimal `json:"value"`
}

// GetDistributionRank 获取分销排行榜
func (s *DistributionService) GetDistributionRank(ctx context.Context, tenantID, rankType string, limit int, startDate, endDate string) ([]*DistributionRankItem, error) {
	schema := database.GetSchemaName(tenantID)
	if limit <= 0 {
		limit = 10
	}

	var query string
	var args []interface{}

	switch rankType {
	case "commission":
		query = fmt.Sprintf(`
			SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(al.name, '普通推广员'),
				COALESCE(SUM(ub.number), 0) as value
			FROM %s.members m
			LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
			LEFT JOIN %s.user_brokerages ub ON m.id = ub.uid AND ub.pm = 1 AND ub.status = 1
			WHERE m.is_promoter = 1
			GROUP BY m.id, m.nickname, m.avatar, al.name
			ORDER BY value DESC
			LIMIT $1
		`, schema, schema, schema)
		args = []interface{}{limit}
	case "orders":
		query = fmt.Sprintf(`
			SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(al.name, '普通推广员'),
				COUNT(o.id) as value
			FROM %s.members m
			LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
			LEFT JOIN %s.orders o ON (m.id = o.spread_uid OR m.id = o.spread_two_uid) AND o.status IN ('paid', 'completed', 'shipped')
			WHERE m.is_promoter = 1
			GROUP BY m.id, m.nickname, m.avatar, al.name
			ORDER BY value DESC
			LIMIT $1
		`, schema, schema, schema)
		args = []interface{}{limit}
	case "sales":
		query = fmt.Sprintf(`
			SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(al.name, '普通推广员'),
				COALESCE(SUM(%s), 0) as value
			FROM %s.members m
			LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
			LEFT JOIN %s.orders o ON (m.id = o.spread_uid OR m.id = o.spread_two_uid) AND o.status IN ('paid', 'completed', 'shipped')
			WHERE m.is_promoter = 1
			GROUP BY m.id, m.nickname, m.avatar, al.name
			ORDER BY value DESC
			LIMIT $1
		`, distributionOrderAmountExpr("o"), schema, schema, schema)
		args = []interface{}{limit}
	case "team":
		query = fmt.Sprintf(`
			SELECT m.id, COALESCE(m.nickname, ''), COALESCE(m.avatar, ''), COALESCE(al.name, '普通推广员'),
				COUNT(sm.id) as value
			FROM %s.members m
			LEFT JOIN %s.agent_levels al ON m.agent_level = al.id
			LEFT JOIN %s.members sm ON m.id = sm.spread_uid
			WHERE m.is_promoter = 1
			GROUP BY m.id, m.nickname, m.avatar, al.name
			ORDER BY value DESC
			LIMIT $1
		`, schema, schema, schema)
		args = []interface{}{limit}
	default:
		return nil, fmt.Errorf("invalid rank type: %s", rankType)
	}

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*DistributionRankItem
	rank := 1
	for rows.Next() {
		var item DistributionRankItem
		if err := rows.Scan(&item.PromoterID, &item.PromoterName, &item.PromoterAvatar, &item.LevelName, &item.Value); err != nil {
			continue
		}
		item.Rank = rank
		rank++
		list = append(list, &item)
	}

	return list, nil
}

// DistributionTrendItem 分销趋势项
type DistributionTrendItem struct {
	Date           string          `json:"date"`
	NewPromoters   int64           `json:"new_promoters"`
	NewCommission  decimal.Decimal `json:"new_commission"`
	NewOrders      int64           `json:"new_orders"`
	NewOrderAmount decimal.Decimal `json:"new_order_amount"`
}

// GetDistributionTrend 获取分销趋势
func (s *DistributionService) GetDistributionTrend(ctx context.Context, tenantID, period, startDate, endDate string) ([]*DistributionTrendItem, error) {
	schema := database.GetSchemaName(tenantID)

	// 解析日期
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)
	if start.IsZero() {
		start = time.Now().AddDate(0, 0, -30)
	}
	if end.IsZero() {
		end = time.Now()
	}

	var dateFormat string
	var interval string
	switch period {
	case "week":
		dateFormat = "YYYY-IW"
		interval = "1 week"
	case "month":
		dateFormat = "YYYY-MM"
		interval = "1 month"
	default:
		dateFormat = "YYYY-MM-DD"
		interval = "1 day"
	}

	amountExpr := distributionOrderAmountExpr("")
	query := fmt.Sprintf(`
		WITH date_series AS (
			SELECT generate_series($1::date, $2::date, $3::interval)::date as date
		)
		SELECT
			to_char(ds.date, '%s') as date_str,
			COALESCE((SELECT COUNT(*) FROM %s.members WHERE is_promoter = 1 AND promoter_time::date = ds.date), 0) as new_promoters,
			COALESCE((SELECT SUM(number) FROM %s.user_brokerages WHERE pm = 1 AND status = 1 AND created_at::date = ds.date), 0) as new_commission,
			COALESCE((SELECT COUNT(*) FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped') AND paid_at::date = ds.date), 0) as new_orders,
			COALESCE((SELECT SUM(%s) FROM %s.orders WHERE (spread_uid IS NOT NULL OR spread_two_uid IS NOT NULL) AND status IN ('paid', 'completed', 'shipped') AND paid_at::date = ds.date), 0) as new_order_amount
		FROM date_series ds
		ORDER BY ds.date
	`, dateFormat, schema, schema, schema, amountExpr, schema)

	rows, err := s.db.Pool().Query(ctx, query, start, end, interval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*DistributionTrendItem
	for rows.Next() {
		var item DistributionTrendItem
		if err := rows.Scan(&item.Date, &item.NewPromoters, &item.NewCommission, &item.NewOrders, &item.NewOrderAmount); err != nil {
			continue
		}
		list = append(list, &item)
	}

	return list, nil
}

// PromotionOrder 推广订单
type PromotionOrder struct {
	ID             string          `json:"id"`
	OrderNo        string          `json:"order_no"`
	MemberID       string          `json:"member_id"`
	MemberNickname string          `json:"member_nickname"`
	MemberPhone    string          `json:"member_phone"`
	TotalAmount    decimal.Decimal `json:"total_amount"`
	PayAmount      decimal.Decimal `json:"pay_amount"`
	Status         string          `json:"status"`
	SpreadUID      string          `json:"spread_uid"`
	SpreadName     string          `json:"spread_name"`
	SpreadTwoUID   string          `json:"spread_two_uid"`
	SpreadTwoName  string          `json:"spread_two_name"`
	OneBrokerage   decimal.Decimal `json:"one_brokerage"`
	TwoBrokerage   decimal.Decimal `json:"two_brokerage"`
	PaidAt         *time.Time      `json:"paid_at"`
	CreatedAt      time.Time       `json:"created_at"`
}

// GetPromotionOrderList 获取推广订单列表
func (s *DistributionService) GetPromotionOrderList(ctx context.Context, tenantID, promoterID, keyword, status, startDate, endDate string, page, pageSize int) ([]*PromotionOrder, int64, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE (o.spread_uid IS NOT NULL OR o.spread_two_uid IS NOT NULL)"
	args := []interface{}{}
	argIndex := 1

	if promoterID != "" {
		where += fmt.Sprintf(" AND (o.spread_uid = $%d OR o.spread_two_uid = $%d)", argIndex, argIndex)
		args = append(args, promoterID)
		argIndex++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (o.order_no ILIKE $%d OR m.nickname ILIKE $%d OR m.phone ILIKE $%d)", argIndex, argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	if status != "" {
		where += fmt.Sprintf(" AND o.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	if startDate != "" {
		where += fmt.Sprintf(" AND o.created_at >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}
	if endDate != "" {
		where += fmt.Sprintf(" AND o.created_at < $%d::date + interval '1 day'", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	// 统计总数
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		%s
	`, schema, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// 分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT o.id, o.order_no, COALESCE(o.member_id, ''), COALESCE(m.nickname, ''), COALESCE(m.phone, ''),
			o.total_amount, %s, o.status,
			COALESCE(o.spread_uid, ''), COALESCE(s1.nickname, ''),
			COALESCE(o.spread_two_uid, ''), COALESCE(s2.nickname, ''),
			COALESCE(o.one_brokerage, 0), COALESCE(o.two_brokerage, 0),
			o.paid_at, o.created_at
		FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		LEFT JOIN %s.members s1 ON o.spread_uid = s1.id
		LEFT JOIN %s.members s2 ON o.spread_two_uid = s2.id
		%s
		ORDER BY o.created_at DESC
		LIMIT $%d OFFSET $%d
	`, distributionOrderAmountExpr("o"), schema, schema, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*PromotionOrder
	for rows.Next() {
		var order PromotionOrder
		if err := rows.Scan(
			&order.ID, &order.OrderNo, &order.MemberID, &order.MemberNickname, &order.MemberPhone,
			&order.TotalAmount, &order.PayAmount, &order.Status,
			&order.SpreadUID, &order.SpreadName,
			&order.SpreadTwoUID, &order.SpreadTwoName,
			&order.OneBrokerage, &order.TwoBrokerage,
			&order.PaidAt, &order.CreatedAt,
		); err != nil {
			continue
		}
		list = append(list, &order)
	}

	return list, total, nil
}
