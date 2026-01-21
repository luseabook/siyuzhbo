package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// StatItem represents a statistic item with value and percent
type StatItem struct {
	Num     interface{} `json:"num"`
	Percent float64     `json:"percent"`
}

// ProductBasicStats represents product basic statistics
type ProductBasicStats struct {
	Browse      StatItem `json:"browse"`
	User        StatItem `json:"user"`
	Cart        StatItem `json:"cart"`
	Order       StatItem `json:"order"`
	Pay         StatItem `json:"pay"`
	PayPrice    StatItem `json:"payPrice"`
	Cost        StatItem `json:"cost"`
	RefundPrice StatItem `json:"refundPrice"`
	Refund      StatItem `json:"refund"`
	PayPercent  StatItem `json:"payPercent"`
}

// TrendSeries represents trend series data
type TrendSeries struct {
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Data       []float64 `json:"data"`
	YAxisIndex int       `json:"yAxisIndex,omitempty"`
}

// ProductTrendData represents product trend data
type ProductTrendData struct {
	XAxis  []string      `json:"xAxis"`
	Series []TrendSeries `json:"series"`
}

// ProductRankItemEnhanced represents product ranking item for enhanced statistics
type ProductRankItemEnhanced struct {
	ProductID string  `json:"product_id"`
	Image     string  `json:"image"`
	StoreName string  `json:"store_name"`
	Visit     int     `json:"visit"`
	User      int     `json:"user"`
	Cart      int     `json:"cart"`
	Orders    int     `json:"orders"`
	Pay       int     `json:"pay"`
	Price     float64 `json:"price"`
	Profit    float64 `json:"profit"`
	Collect   int     `json:"collect"`
	Changes   float64 `json:"changes"`
}


// TradeSeries represents trade series data
type TradeSeries struct {
	Money float64            `json:"money"`
	Value map[string]float64 `json:"value"`
}

// TodaySeries represents today series data
type TodaySeries struct {
	NowMoney  float64            `json:"now_money"`
	LastMoney float64            `json:"last_money"`
	Rate      float64            `json:"rate"`
	Value     map[string]float64 `json:"value"`
}

// MonthSeries represents month series data
type MonthSeries struct {
	NowMoney  float64 `json:"now_money"`
	LastMoney float64 `json:"last_money"`
	Rate      float64 `json:"rate"`
}

// TradeTopData represents trade top data
type TradeTopData struct {
	Left struct {
		X      []string      `json:"x"`
		Series []TradeSeries `json:"series"`
	} `json:"left"`
	Right struct {
		Today struct {
			X      []string      `json:"x"`
			Series []TodaySeries `json:"series"`
		} `json:"today"`
		Month []MonthSeries `json:"month"`
	} `json:"right"`
}

// TradeStatItem represents trade stat item
type TradeStatItem struct {
	Name  string             `json:"name"`
	Money float64            `json:"money"`
	Rate  float64            `json:"rate"`
	Type  int                `json:"type"`
	Value map[string]float64 `json:"value"`
	Desc  string             `json:"desc"`
}

// TradeBottomData represents trade bottom data
type TradeBottomData struct {
	X      []string        `json:"x"`
	Series []TradeStatItem `json:"series"`
	Export string          `json:"export"`
}


// OrderBasicStats represents order basic statistics
type OrderBasicStats struct {
	PayCount    int     `json:"pay_count"`
	PayPrice    float64 `json:"pay_price"`
	RefundCount int     `json:"refund_count"`
	RefundPrice float64 `json:"refund_price"`
	CouponPrice float64 `json:"coupon_price"`
	CouponCount int     `json:"coupon_count"`
}

// OrderTrendData represents order trend data
type OrderTrendData struct {
	XAxis  []string      `json:"xAxis"`
	Series []TrendSeries `json:"series"`
}

// AnalysisItem represents analysis item
type AnalysisItem struct {
	Name    string  `json:"name"`
	Value   float64 `json:"value"`
	Percent float64 `json:"percent"`
}

// OrderAnalysisData represents order analysis data
type OrderAnalysisData struct {
	List []AnalysisItem `json:"list"`
}

// parseTimeRange parses time range string like "2024/01/01-2024/01/31"
func parseTimeRange(data string) (time.Time, time.Time, error) {
	parts := strings.Split(data, "-")
	if len(parts) != 2 {
		// Default to last 30 days
		end := time.Now()
		start := end.AddDate(0, 0, -29)
		return start, end, nil
	}
	
	start, err := time.Parse("2006/01/02", parts[0])
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	
	end, err := time.Parse("2006/01/02", parts[1])
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	
	return start, end, nil
}


// GetProductBasicStats returns product basic statistics
func (s *StatisticService) GetProductBasicStats(ctx context.Context, tenantSchema string, data string) (*ProductBasicStats, error) {
	start, end, err := parseTimeRange(data)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	// Calculate previous period for comparison
	duration := end.Sub(start)
	prevStart := start.Add(-duration)
	prevEnd := start.Add(-time.Hour * 24)
	
	stats := &ProductBasicStats{}
	
	// Current period stats
	currentQuery := fmt.Sprintf(`
		SELECT 
			COALESCE(SUM(oi.quantity), 0) as pay_count,
			COALESCE(SUM(oi.total_amount), 0) as pay_price
		FROM %s.order_items oi
		JOIN %s.orders o ON oi.order_id = o.id
		WHERE o.status IN ('paid', 'shipped', 'completed')
		AND o.created_at BETWEEN $1 AND $2
	`, tenantSchema, tenantSchema)
	
	var currentPayCount int
	var currentPayPrice decimal.Decimal
	err = s.db.Pool().QueryRow(ctx, currentQuery, start, end).Scan(&currentPayCount, &currentPayPrice)
	if err != nil {
		s.log.Warn("failed to get current stats", "error", err)
	}
	
	// Previous period stats
	var prevPayCount int
	var prevPayPrice decimal.Decimal
	err = s.db.Pool().QueryRow(ctx, currentQuery, prevStart, prevEnd).Scan(&prevPayCount, &prevPayPrice)
	if err != nil {
		s.log.Warn("failed to get previous stats", "error", err)
	}
	
	// Calculate percentages
	payCountPercent := 0.0
	if prevPayCount > 0 {
		payCountPercent = float64(currentPayCount-prevPayCount) / float64(prevPayCount) * 100
	}
	
	payPricePercent := 0.0
	if !prevPayPrice.IsZero() {
		p, _ := currentPayPrice.Sub(prevPayPrice).Div(prevPayPrice).Mul(decimal.NewFromInt(100)).Float64()
		payPricePercent = p
	}
	
	// 使用真实数据，没有数据时显示0
	stats.Browse = StatItem{Num: 0, Percent: 0}
	stats.User = StatItem{Num: 0, Percent: 0}
	stats.Cart = StatItem{Num: 0, Percent: 0}
	stats.Order = StatItem{Num: 0, Percent: 0}
	stats.Pay = StatItem{Num: currentPayCount, Percent: payCountPercent}
	stats.PayPrice = StatItem{Num: currentPayPrice.InexactFloat64(), Percent: payPricePercent}
	stats.Cost = StatItem{Num: 0, Percent: 0}
	stats.RefundPrice = StatItem{Num: 0, Percent: 0}
	stats.Refund = StatItem{Num: 0, Percent: 0}
	stats.PayPercent = StatItem{Num: "0%", Percent: 0}
	
	return stats, nil
}


// GetProductTrendData returns product trend data
func (s *StatisticService) GetProductTrendData(ctx context.Context, tenantSchema string, data string) (*ProductTrendData, error) {
	start, end, err := parseTimeRange(data)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	result := &ProductTrendData{
		XAxis:  []string{},
		Series: []TrendSeries{},
	}
	
	// Generate date range
	payPriceData := []float64{}
	payCountData := []float64{}
	refundPriceData := []float64{}
	refundCountData := []float64{}
	
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		result.XAxis = append(result.XAxis, d.Format("01/02"))
		
		// Query daily stats
		query := fmt.Sprintf(`
			SELECT 
				COALESCE(SUM(oi.total_amount), 0) as pay_price,
				COALESCE(SUM(oi.quantity), 0) as pay_count
			FROM %s.order_items oi
			JOIN %s.orders o ON oi.order_id = o.id
			WHERE o.status IN ('paid', 'shipped', 'completed')
			AND DATE(o.created_at) = $1
		`, tenantSchema, tenantSchema)
		
		var payPrice decimal.Decimal
		var payCount int
		err := s.db.Pool().QueryRow(ctx, query, d.Format("2006-01-02")).Scan(&payPrice, &payCount)
		if err != nil {
			payPrice = decimal.Zero
			payCount = 0
		}
		
		payPriceData = append(payPriceData, payPrice.InexactFloat64())
		payCountData = append(payCountData, float64(payCount))
		refundPriceData = append(refundPriceData, 0)
		refundCountData = append(refundCountData, 0)
	}
	
	result.Series = []TrendSeries{
		{Name: "支付金额", Type: "line", Data: payPriceData, YAxisIndex: 0},
		{Name: "支付件数", Type: "line", Data: payCountData, YAxisIndex: 1},
		{Name: "退款金额", Type: "line", Data: refundPriceData, YAxisIndex: 0},
		{Name: "退款件数", Type: "line", Data: refundCountData, YAxisIndex: 1},
	}
	
	return result, nil
}


// GetProductRankingList returns product ranking list
func (s *StatisticService) GetProductRankingList(ctx context.Context, tenantSchema string, data string, sort string, cateID []int, limit int) ([]ProductRankItemEnhanced, error) {
	if limit <= 0 {
		limit = 10
	}
	if sort == "" {
		sort = "pay"
	}

	start, end, err := parseTimeRange(data)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}

	// Build query
	query := fmt.Sprintf(`
		SELECT 
			p.id as product_id,
			COALESCE(p.main_image, '') as image,
			p.name as store_name,
			0 as visit,
			0 as user_count,
			0 as cart,
			COALESCE(SUM(CASE WHEN o.status = 'pending' THEN oi.quantity ELSE 0 END), 0) as orders,
			COALESCE(SUM(CASE WHEN o.status IN ('paid', 'shipped', 'completed') THEN oi.quantity ELSE 0 END), 0) as pay,
			COALESCE(SUM(CASE WHEN o.status IN ('paid', 'shipped', 'completed') THEN oi.total_amount ELSE 0 END), 0) as price,
			0.0 as profit,
			0 as collect,
			0.0 as changes
		FROM %s.products p
		LEFT JOIN %s.order_items oi ON p.id = oi.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.created_at BETWEEN $1 AND $2
		WHERE p.status != 'deleted'
		GROUP BY p.id, p.name, p.main_image
		ORDER BY %s DESC
		LIMIT $3
	`, tenantSchema, tenantSchema, tenantSchema, sort)

	rows, err := s.db.Pool().Query(ctx, query, start, end, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get product ranking: %w", err)
	}
	defer rows.Close()

	var result []ProductRankItemEnhanced
	for rows.Next() {
		var item ProductRankItemEnhanced
		var price decimal.Decimal
		err := rows.Scan(
			&item.ProductID, &item.Image, &item.StoreName,
			&item.Visit, &item.User, &item.Cart, &item.Orders,
			&item.Pay, &price, &item.Profit, &item.Collect, &item.Changes,
		)
		if err != nil {
			continue
		}
		item.Price = price.InexactFloat64()
		result = append(result, item)
	}

	return result, nil
}


// GetTradeTopData returns trade top data (today's overview)
func (s *StatisticService) GetTradeTopData(ctx context.Context, tenantSchema string) (*TradeTopData, error) {
	result := &TradeTopData{}
	
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	
	// Generate hourly data
	hours := []string{}
	for i := 0; i < 24; i++ {
		hours = append(hours, fmt.Sprintf("%d:00", i))
	}
	result.Left.X = hours
	result.Right.Today.X = hours
	
	// Today's total
	todayQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(pay_amount), 0)
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	
	var todayTotal decimal.Decimal
	s.db.Pool().QueryRow(ctx, todayQuery, today).Scan(&todayTotal)
	
	var yesterdayTotal decimal.Decimal
	s.db.Pool().QueryRow(ctx, todayQuery, yesterday).Scan(&yesterdayTotal)
	
	// Query real hourly data for today
	hourlyQuery := fmt.Sprintf(`
		SELECT EXTRACT(HOUR FROM created_at)::int as hour, COALESCE(SUM(pay_amount), 0) as amount
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY EXTRACT(HOUR FROM created_at)
		ORDER BY hour
	`, tenantSchema)
	
	todayHourlyMap := make(map[int]float64)
	rows, err := s.db.Pool().Query(ctx, hourlyQuery, today)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var hour int
			var amount decimal.Decimal
			if err := rows.Scan(&hour, &amount); err == nil {
				todayHourlyMap[hour] = amount.InexactFloat64()
			}
		}
	}
	
	yesterdayHourlyMap := make(map[int]float64)
	rows2, err := s.db.Pool().Query(ctx, hourlyQuery, yesterday)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var hour int
			var amount decimal.Decimal
			if err := rows2.Scan(&hour, &amount); err == nil {
				yesterdayHourlyMap[hour] = amount.InexactFloat64()
			}
		}
	}
	
	// Build hourly values with zeros for missing hours
	todayValues := make(map[string]float64)
	yesterdayValues := make(map[string]float64)
	for i := 0; i < 24; i++ {
		h := fmt.Sprintf("%d:00", i)
		if val, ok := todayHourlyMap[i]; ok {
			todayValues[h] = val
		} else {
			todayValues[h] = 0
		}
		if val, ok := yesterdayHourlyMap[i]; ok {
			yesterdayValues[h] = val
		} else {
			yesterdayValues[h] = 0
		}
	}
	
	result.Left.Series = []TradeSeries{
		{Money: todayTotal.InexactFloat64(), Value: todayValues},
		{Money: yesterdayTotal.InexactFloat64(), Value: yesterdayValues},
	}
	
	// Today's order count and pay users - query hourly
	orderCountQuery := fmt.Sprintf(`
		SELECT COUNT(*), COUNT(DISTINCT user_id)
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	
	var todayOrderCount, todayPayUsers int
	s.db.Pool().QueryRow(ctx, orderCountQuery, today).Scan(&todayOrderCount, &todayPayUsers)
	
	var yesterdayOrderCount, yesterdayPayUsers int
	s.db.Pool().QueryRow(ctx, orderCountQuery, yesterday).Scan(&yesterdayOrderCount, &yesterdayPayUsers)
	
	// Query hourly order count
	hourlyOrderQuery := fmt.Sprintf(`
		SELECT EXTRACT(HOUR FROM created_at)::int as hour, COUNT(*) as cnt
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY EXTRACT(HOUR FROM created_at)
		ORDER BY hour
	`, tenantSchema)
	
	todayOrderHourlyMap := make(map[int]float64)
	rows3, err := s.db.Pool().Query(ctx, hourlyOrderQuery, today)
	if err == nil {
		defer rows3.Close()
		for rows3.Next() {
			var hour int
			var cnt int
			if err := rows3.Scan(&hour, &cnt); err == nil {
				todayOrderHourlyMap[hour] = float64(cnt)
			}
		}
	}
	
	// Query hourly pay users
	hourlyPayUserQuery := fmt.Sprintf(`
		SELECT EXTRACT(HOUR FROM created_at)::int as hour, COUNT(DISTINCT user_id) as cnt
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY EXTRACT(HOUR FROM created_at)
		ORDER BY hour
	`, tenantSchema)
	
	todayPayUserHourlyMap := make(map[int]float64)
	rows4, err := s.db.Pool().Query(ctx, hourlyPayUserQuery, today)
	if err == nil {
		defer rows4.Close()
		for rows4.Next() {
			var hour int
			var cnt int
			if err := rows4.Scan(&hour, &cnt); err == nil {
				todayPayUserHourlyMap[hour] = float64(cnt)
			}
		}
	}
	
	// Build hourly order count values
	orderHourlyValues := make(map[string]float64)
	payUserHourlyValues := make(map[string]float64)
	for i := 0; i < 24; i++ {
		h := fmt.Sprintf("%d:00", i)
		if val, ok := todayOrderHourlyMap[i]; ok {
			orderHourlyValues[h] = val
		} else {
			orderHourlyValues[h] = 0
		}
		if val, ok := todayPayUserHourlyMap[i]; ok {
			payUserHourlyValues[h] = val
		} else {
			payUserHourlyValues[h] = 0
		}
	}
	
	// Calculate rates
	orderRate := 0.0
	if yesterdayOrderCount > 0 {
		orderRate = float64(todayOrderCount-yesterdayOrderCount) / float64(yesterdayOrderCount) * 100
	}
	
	payUserRate := 0.0
	if yesterdayPayUsers > 0 {
		payUserRate = float64(todayPayUsers-yesterdayPayUsers) / float64(yesterdayPayUsers) * 100
	}
	
	result.Right.Today.Series = []TodaySeries{
		{NowMoney: float64(todayOrderCount), LastMoney: float64(yesterdayOrderCount), Rate: orderRate, Value: orderHourlyValues},
		{NowMoney: float64(todayPayUsers), LastMoney: float64(yesterdayPayUsers), Rate: payUserRate, Value: payUserHourlyValues},
	}
	
	// Month data - 查询真实数据
	thisMonth := time.Now().Format("2006-01")
	lastMonth := time.Now().AddDate(0, -1, 0).Format("2006-01")
	
	monthOrderQuery := fmt.Sprintf(`
		SELECT COUNT(*), COUNT(DISTINCT user_id)
		FROM %s.orders
		WHERE TO_CHAR(created_at, 'YYYY-MM') = $1 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	
	var thisMonthOrderCount, thisMonthPayUsers int
	s.db.Pool().QueryRow(ctx, monthOrderQuery, thisMonth).Scan(&thisMonthOrderCount, &thisMonthPayUsers)
	
	var lastMonthOrderCount, lastMonthPayUsers int
	s.db.Pool().QueryRow(ctx, monthOrderQuery, lastMonth).Scan(&lastMonthOrderCount, &lastMonthPayUsers)
	
	monthOrderRate := 0.0
	if lastMonthOrderCount > 0 {
		monthOrderRate = float64(thisMonthOrderCount-lastMonthOrderCount) / float64(lastMonthOrderCount) * 100
	}
	
	monthPayUserRate := 0.0
	if lastMonthPayUsers > 0 {
		monthPayUserRate = float64(thisMonthPayUsers-lastMonthPayUsers) / float64(lastMonthPayUsers) * 100
	}
	
	result.Right.Month = []MonthSeries{
		{NowMoney: float64(thisMonthOrderCount), LastMoney: float64(lastMonthOrderCount), Rate: monthOrderRate},
		{NowMoney: float64(thisMonthPayUsers), LastMoney: float64(lastMonthPayUsers), Rate: monthPayUserRate},
	}
	
	return result, nil
}


// GetTradeBottomData returns trade bottom data (overview)
func (s *StatisticService) GetTradeBottomData(ctx context.Context, tenantSchema string, data string) (*TradeBottomData, error) {
	start, end, err := parseTimeRange(data)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	result := &TradeBottomData{
		X:      []string{},
		Series: []TradeStatItem{},
	}
	
	// Generate date range
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		result.X = append(result.X, d.Format("01/02"))
	}
	
	// Query total sales
	query := fmt.Sprintf(`
		SELECT COALESCE(SUM(pay_amount), 0)
		FROM %s.orders
		WHERE created_at BETWEEN $1 AND $2 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	
	var totalSales decimal.Decimal
	s.db.Pool().QueryRow(ctx, query, start, end).Scan(&totalSales)
	
	// Query daily sales data
	dailyQuery := fmt.Sprintf(`
		SELECT DATE(created_at) as day, COALESCE(SUM(pay_amount), 0) as amount
		FROM %s.orders
		WHERE created_at BETWEEN $1 AND $2 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY DATE(created_at)
		ORDER BY day
	`, tenantSchema)
	
	dailySalesMap := make(map[string]float64)
	rows, err := s.db.Pool().Query(ctx, dailyQuery, start, end)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var day time.Time
			var amount decimal.Decimal
			if err := rows.Scan(&day, &amount); err == nil {
				dailySalesMap[day.Format("01/02")] = amount.InexactFloat64()
			}
		}
	}
	
	// Build daily values with zeros for missing dates
	dailyValues := make(map[string]float64)
	for _, d := range result.X {
		if val, ok := dailySalesMap[d]; ok {
			dailyValues[d] = val
		} else {
			dailyValues[d] = 0
		}
	}
	
	// Build series data - 使用真实数据
	result.Series = []TradeStatItem{
		{Name: "营业额", Money: totalSales.InexactFloat64(), Rate: 0, Type: 1, Value: dailyValues, Desc: "营业额统计"},
		{Name: "交易金额", Money: totalSales.InexactFloat64(), Rate: 0, Type: 1, Value: dailyValues, Desc: "交易金额统计"},
		{Name: "商品支付金额", Money: totalSales.InexactFloat64(), Rate: 0, Type: 1, Value: dailyValues, Desc: "商品支付金额"},
		{Name: "购买会员金额", Money: 0, Rate: 0, Type: 1, Value: dailyValues, Desc: "购买会员金额"},
		{Name: "充值件数", Money: 0, Rate: 0, Type: 0, Value: dailyValues, Desc: "充值件数"},
		{Name: "线下收银金额", Money: 0, Rate: 0, Type: 1, Value: dailyValues, Desc: "线下收银金额"},
		{Name: "支出金额", Money: 0, Rate: 0, Type: 0, Value: dailyValues, Desc: "支出金额"},
		{Name: "余额支付金额", Money: 0, Rate: 0, Type: 1, Value: dailyValues, Desc: "余额支付金额"},
		{Name: "支付佣金金额", Money: 0, Rate: 0, Type: 1, Value: dailyValues, Desc: "支付佣金金额"},
		{Name: "商品退款金额", Money: 0, Rate: 0, Type: 0, Value: dailyValues, Desc: "商品退款金额"},
	}
	
	return result, nil
}


// GetOrderBasicStats returns order basic statistics
func (s *StatisticService) GetOrderBasicStats(ctx context.Context, tenantSchema string, timeRange string) (*OrderBasicStats, error) {
	start, end, err := parseTimeRange(timeRange)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	stats := &OrderBasicStats{}
	
	// Pay count and price
	payQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(pay_amount), 0)
		FROM %s.orders
		WHERE created_at BETWEEN $1 AND $2 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	
	var payPrice decimal.Decimal
	err = s.db.Pool().QueryRow(ctx, payQuery, start, end).Scan(&stats.PayCount, &payPrice)
	if err != nil {
		s.log.Warn("failed to get pay stats", "error", err)
	}
	stats.PayPrice = payPrice.InexactFloat64()
	
	// Refund count and price
	refundQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(refund_amount), 0)
		FROM %s.refunds
		WHERE created_at BETWEEN $1 AND $2 AND status = 'completed'
	`, tenantSchema)
	
	var refundPrice decimal.Decimal
	err = s.db.Pool().QueryRow(ctx, refundQuery, start, end).Scan(&stats.RefundCount, &refundPrice)
	if err != nil {
		s.log.Warn("failed to get refund stats", "error", err)
	}
	stats.RefundPrice = refundPrice.InexactFloat64()
	
	// Coupon stats - 暂无数据
	stats.CouponPrice = 0
	stats.CouponCount = 0
	
	return stats, nil
}

// GetOrderTrendData returns order trend data
func (s *StatisticService) GetOrderTrendData(ctx context.Context, tenantSchema string, timeRange string) (*OrderTrendData, error) {
	start, end, err := parseTimeRange(timeRange)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	result := &OrderTrendData{
		XAxis:  []string{},
		Series: []TrendSeries{},
	}
	
	payCountData := []float64{}
	payPriceData := []float64{}
	refundCountData := []float64{}
	refundPriceData := []float64{}
	
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		result.XAxis = append(result.XAxis, d.Format("01/02"))
		
		// Query daily order stats
		query := fmt.Sprintf(`
			SELECT COUNT(*), COALESCE(SUM(pay_amount), 0)
			FROM %s.orders
			WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
		`, tenantSchema)
		
		var count int
		var price decimal.Decimal
		s.db.Pool().QueryRow(ctx, query, d.Format("2006-01-02")).Scan(&count, &price)
		
		payCountData = append(payCountData, float64(count))
		payPriceData = append(payPriceData, price.InexactFloat64())
		refundCountData = append(refundCountData, 0)
		refundPriceData = append(refundPriceData, 0)
	}
	
	result.Series = []TrendSeries{
		{Name: "支付订单数", Type: "line", Data: payCountData},
		{Name: "实付金额", Type: "line", Data: payPriceData},
		{Name: "退款订单量", Type: "line", Data: refundCountData},
		{Name: "退款金额", Type: "line", Data: refundPriceData},
	}
	
	return result, nil
}


// GetOrderChannelData returns order channel analysis data
func (s *StatisticService) GetOrderChannelData(ctx context.Context, tenantSchema string, timeRange string) (*OrderAnalysisData, error) {
	start, end, err := parseTimeRange(timeRange)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	result := &OrderAnalysisData{List: []AnalysisItem{}}
	
	// Query order by channel
	query := fmt.Sprintf(`
		SELECT COALESCE(channel, 'unknown') as channel, COUNT(*) as count
		FROM %s.orders
		WHERE created_at BETWEEN $1 AND $2 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY channel
		ORDER BY count DESC
	`, tenantSchema)
	
	rows, err := s.db.Pool().Query(ctx, query, start, end)
	if err != nil {
		// 返回空数据
		return &OrderAnalysisData{List: []AnalysisItem{}}, nil
	}
	defer rows.Close()
	
	var total float64
	items := []AnalysisItem{}
	for rows.Next() {
		var item AnalysisItem
		var count int
		err := rows.Scan(&item.Name, &count)
		if err != nil {
			continue
		}
		item.Value = float64(count)
		total += item.Value
		items = append(items, item)
	}
	
	// Calculate percentages
	for i := range items {
		if total > 0 {
			items[i].Percent = items[i].Value / total * 100
		}
	}
	
	result.List = items
	return result, nil
}

// GetOrderTypeData returns order type analysis data
func (s *StatisticService) GetOrderTypeData(ctx context.Context, tenantSchema string, timeRange string) (*OrderAnalysisData, error) {
	start, end, err := parseTimeRange(timeRange)
	if err != nil {
		return nil, fmt.Errorf("invalid time range: %w", err)
	}
	
	result := &OrderAnalysisData{List: []AnalysisItem{}}
	
	// Query order by type
	query := fmt.Sprintf(`
		SELECT COALESCE(order_type, 'normal') as type, COALESCE(SUM(pay_amount), 0) as amount
		FROM %s.orders
		WHERE created_at BETWEEN $1 AND $2 AND status IN ('paid', 'shipped', 'completed')
		GROUP BY order_type
		ORDER BY amount DESC
	`, tenantSchema)
	
	rows, err := s.db.Pool().Query(ctx, query, start, end)
	if err != nil {
		// 返回空数据
		return &OrderAnalysisData{List: []AnalysisItem{}}, nil
	}
	defer rows.Close()
	
	var total float64
	items := []AnalysisItem{}
	for rows.Next() {
		var item AnalysisItem
		var amount decimal.Decimal
		err := rows.Scan(&item.Name, &amount)
		if err != nil {
			continue
		}
		item.Value = amount.InexactFloat64()
		total += item.Value
		items = append(items, item)
	}
	
	// Calculate percentages
	for i := range items {
		if total > 0 {
			items[i].Percent = items[i].Value / total * 100
		}
	}
	
	result.List = items
	return result, nil
}
