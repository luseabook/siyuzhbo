package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/shopspring/decimal"
)

// SalesStatistics represents sales statistics
type SalesStatistics struct {
	TotalSales      decimal.Decimal   `json:"total_sales"`
	TotalOrders     int               `json:"total_orders"`
	AvgOrderAmount  decimal.Decimal   `json:"avg_order_amount"`
	RefundAmount    decimal.Decimal   `json:"refund_amount"`
	RefundCount     int               `json:"refund_count"`
	TodaySales      decimal.Decimal   `json:"today_sales"`
	TodayOrders     int               `json:"today_orders"`
	YesterdaySales  decimal.Decimal   `json:"yesterday_sales"`
	YesterdayOrders int               `json:"yesterday_orders"`
	SalesGrowth     float64           `json:"sales_growth"`
	OrdersGrowth    float64           `json:"orders_growth"`
	Trend           []DailyStatistic  `json:"trend"`
}

// UserStatistics represents user statistics
type UserStatistics struct {
	TotalUsers      int              `json:"total_users"`
	TodayNewUsers   int              `json:"today_new_users"`
	YesterdayUsers  int              `json:"yesterday_new_users"`
	UsersGrowth     float64          `json:"users_growth"`
	ActiveUsers     int              `json:"active_users"`
	PromoterCount   int              `json:"promoter_count"`
	Trend           []DailyStatistic `json:"trend"`
}

// LiveStatistics represents live statistics
type LiveStatistics struct {
	TotalRooms      int              `json:"total_rooms"`
	TotalViews      int              `json:"total_views"`
	TotalLikes      int              `json:"total_likes"`
	TodayRooms      int              `json:"today_rooms"`
	TodayViews      int              `json:"today_views"`
	AvgViewDuration float64          `json:"avg_view_duration"`
	Trend           []DailyStatistic `json:"trend"`
}

// ProductStatistics represents product statistics
type ProductStatistics struct {
	TotalProducts   int               `json:"total_products"`
	OnSaleProducts  int               `json:"on_sale_products"`
	LowStockCount   int               `json:"low_stock_count"`
	TopProducts     []ProductRanking  `json:"top_products"`
}

// DailyStatistic represents daily statistic data
type DailyStatistic struct {
	Date  string          `json:"date"`
	Value decimal.Decimal `json:"value"`
	Count int             `json:"count"`
}

// ProductRanking represents product ranking data
type ProductRanking struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Image     string          `json:"image"`
	Sales     int             `json:"sales"`
	Amount    decimal.Decimal `json:"amount"`
}

// StatisticService handles statistic business logic
type StatisticService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewStatisticService creates a new statistic service
func NewStatisticService(db *database.PostgresPool, log *logger.Logger) *StatisticService {
	return &StatisticService{db: db, log: log}
}

// GetSalesStatistics returns sales statistics
func (s *StatisticService) GetSalesStatistics(ctx context.Context, tenantSchema string, days int) (*SalesStatistics, error) {
	if days <= 0 {
		days = 7
	}

	stats := &SalesStatistics{
		Trend: []DailyStatistic{},
	}
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	// Total statistics
	totalQuery := fmt.Sprintf(`
		SELECT 
			COALESCE(SUM(pay_amount), 0) as total_sales,
			COUNT(*) as total_orders,
			COALESCE(AVG(pay_amount), 0) as avg_amount
		FROM %s.orders
		WHERE status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, totalQuery).Scan(&stats.TotalSales, &stats.TotalOrders, &stats.AvgOrderAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get total stats: %w", err)
	}

	// Refund statistics
	refundQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(refund_amount), 0), COUNT(*)
		FROM %s.refunds
		WHERE status = 'completed'
	`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, refundQuery).Scan(&stats.RefundAmount, &stats.RefundCount)
	if err != nil {
		s.log.Warn("failed to get refund stats", "error", err)
	}

	// Today statistics
	todayQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(pay_amount), 0), COUNT(*)
		FROM %s.orders
		WHERE DATE(created_at) = $1 AND status IN ('paid', 'shipped', 'completed')
	`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, todayQuery, today).Scan(&stats.TodaySales, &stats.TodayOrders)
	if err != nil {
		s.log.Warn("failed to get today stats", "error", err)
	}

	// Yesterday statistics
	err = s.db.Pool().QueryRow(ctx, todayQuery, yesterday).Scan(&stats.YesterdaySales, &stats.YesterdayOrders)
	if err != nil {
		s.log.Warn("failed to get yesterday stats", "error", err)
	}

	// Calculate growth
	if !stats.YesterdaySales.IsZero() {
		growth := stats.TodaySales.Sub(stats.YesterdaySales).Div(stats.YesterdaySales).Mul(decimal.NewFromInt(100))
		stats.SalesGrowth, _ = growth.Float64()
	}
	if stats.YesterdayOrders > 0 {
		stats.OrdersGrowth = float64(stats.TodayOrders-stats.YesterdayOrders) / float64(stats.YesterdayOrders) * 100
	}

	// Trend data
	trendQuery := fmt.Sprintf(`
		SELECT DATE(created_at) as date, COALESCE(SUM(pay_amount), 0) as value, COUNT(*) as count
		FROM %s.orders
		WHERE created_at >= NOW() - INTERVAL '%d days' AND status IN ('paid', 'shipped', 'completed')
		GROUP BY DATE(created_at)
		ORDER BY date
	`, tenantSchema, days)

	rows, err := s.db.Pool().Query(ctx, trendQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get trend: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d DailyStatistic
		var date time.Time
		err := rows.Scan(&date, &d.Value, &d.Count)
		if err != nil {
			continue
		}
		d.Date = date.Format("01/02")
		stats.Trend = append(stats.Trend, d)
	}

	return stats, nil
}

// GetUserStatistics returns user statistics
func (s *StatisticService) GetUserStatistics(ctx context.Context, tenantSchema string, days int) (*UserStatistics, error) {
	if days <= 0 {
		days = 7
	}

	stats := &UserStatistics{
		Trend: []DailyStatistic{},
	}
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	// Total users
	totalQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE status = 'active'`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, totalQuery).Scan(&stats.TotalUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get total users: %w", err)
	}

	// Today new users
	todayQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members WHERE DATE(created_at) = $1`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, todayQuery, today).Scan(&stats.TodayNewUsers)
	if err != nil {
		s.log.Warn("failed to get today users", "error", err)
	}

	// Yesterday new users
	err = s.db.Pool().QueryRow(ctx, todayQuery, yesterday).Scan(&stats.YesterdayUsers)
	if err != nil {
		s.log.Warn("failed to get yesterday users", "error", err)
	}

	// Calculate growth
	if stats.YesterdayUsers > 0 {
		stats.UsersGrowth = float64(stats.TodayNewUsers-stats.YesterdayUsers) / float64(stats.YesterdayUsers) * 100
	}

	// Active users (last 7 days)
	activeQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT user_id) FROM %s.orders WHERE created_at >= NOW() - INTERVAL '7 days'
	`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, activeQuery).Scan(&stats.ActiveUsers)
	if err != nil {
		s.log.Warn("failed to get active users", "error", err)
	}

	// Promoter count
	promoterQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.promoters WHERE status = 'active'`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, promoterQuery).Scan(&stats.PromoterCount)
	if err != nil {
		s.log.Warn("failed to get promoter count", "error", err)
	}

	// Trend data
	trendQuery := fmt.Sprintf(`
		SELECT DATE(created_at) as date, 0 as value, COUNT(*) as count
		FROM %s.members
		WHERE created_at >= NOW() - INTERVAL '%d days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`, tenantSchema, days)

	rows, err := s.db.Pool().Query(ctx, trendQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get trend: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d DailyStatistic
		var date time.Time
		err := rows.Scan(&date, &d.Value, &d.Count)
		if err != nil {
			continue
		}
		d.Date = date.Format("01/02")
		stats.Trend = append(stats.Trend, d)
	}

	return stats, nil
}

// GetLiveStatistics returns live statistics
func (s *StatisticService) GetLiveStatistics(ctx context.Context, tenantSchema string, days int) (*LiveStatistics, error) {
	if days <= 0 {
		days = 7
	}

	stats := &LiveStatistics{}
	today := time.Now().Format("2006-01-02")

	// Total statistics
	totalQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(view_count), 0), COALESCE(SUM(like_count), 0)
		FROM %s.live_rooms
	`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, totalQuery).Scan(&stats.TotalRooms, &stats.TotalViews, &stats.TotalLikes)
	if err != nil {
		return nil, fmt.Errorf("failed to get total stats: %w", err)
	}

	// Today statistics
	todayQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(view_count), 0)
		FROM %s.live_rooms
		WHERE DATE(created_at) = $1
	`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, todayQuery, today).Scan(&stats.TodayRooms, &stats.TodayViews)
	if err != nil {
		s.log.Warn("failed to get today stats", "error", err)
	}

	// Trend data
	trendQuery := fmt.Sprintf(`
		SELECT DATE(created_at) as date, COALESCE(SUM(view_count), 0) as value, COUNT(*) as count
		FROM %s.live_rooms
		WHERE created_at >= NOW() - INTERVAL '%d days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`, tenantSchema, days)

	rows, err := s.db.Pool().Query(ctx, trendQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get trend: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d DailyStatistic
		var date time.Time
		err := rows.Scan(&date, &d.Value, &d.Count)
		if err != nil {
			continue
		}
		d.Date = date.Format("01/02")
		stats.Trend = append(stats.Trend, d)
	}

	return stats, nil
}

// GetProductStatistics returns product statistics
func (s *StatisticService) GetProductStatistics(ctx context.Context, tenantSchema string) (*ProductStatistics, error) {
	stats := &ProductStatistics{
		TopProducts: []ProductRanking{},
	}

	// Total products
	totalQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE status != 'deleted'`, tenantSchema)
	err := s.db.Pool().QueryRow(ctx, totalQuery).Scan(&stats.TotalProducts)
	if err != nil {
		return nil, fmt.Errorf("failed to get total products: %w", err)
	}

	// On sale products
	onSaleQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE status = 'on_sale'`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, onSaleQuery).Scan(&stats.OnSaleProducts)
	if err != nil {
		s.log.Warn("failed to get on sale count", "error", err)
	}

	// Low stock products (stock < 10)
	lowStockQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE stock < 10 AND status = 'on_sale'`, tenantSchema)
	err = s.db.Pool().QueryRow(ctx, lowStockQuery).Scan(&stats.LowStockCount)
	if err != nil {
		s.log.Warn("failed to get low stock count", "error", err)
	}

	// Top products by sales
	topQuery := fmt.Sprintf(`
		SELECT p.id, p.name, COALESCE(p.main_image, '') as image, 
		       COALESCE(SUM(oi.quantity), 0) as sales,
		       COALESCE(SUM(oi.total_amount), 0) as amount
		FROM %s.products p
		LEFT JOIN %s.order_items oi ON p.id = oi.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.status IN ('paid', 'shipped', 'completed')
		WHERE p.status != 'deleted'
		GROUP BY p.id, p.name, p.main_image
		ORDER BY sales DESC
		LIMIT 10
	`, tenantSchema, tenantSchema, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, topQuery)
	if err != nil {
		s.log.Warn("failed to get top products", "error", err)
		return stats, nil
	}
	defer rows.Close()

	for rows.Next() {
		var p ProductRanking
		err := rows.Scan(&p.ID, &p.Name, &p.Image, &p.Sales, &p.Amount)
		if err != nil {
			continue
		}
		stats.TopProducts = append(stats.TopProducts, p)
	}

	return stats, nil
}


// GetProductSalesRank returns product sales ranking
func (s *StatisticService) GetProductSalesRank(ctx context.Context, tenantSchema string, days int, limit int) ([]ProductRanking, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 {
		limit = 10
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.name, COALESCE(p.main_image, '') as image, 
		       COALESCE(SUM(oi.quantity), 0) as sales,
		       COALESCE(SUM(oi.total_amount), 0) as amount
		FROM %s.products p
		LEFT JOIN %s.order_items oi ON p.id = oi.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id 
			AND o.status IN ('paid', 'shipped', 'completed')
			AND o.created_at >= NOW() - INTERVAL '%d days'
		WHERE p.status != 'deleted'
		GROUP BY p.id, p.name, p.main_image
		ORDER BY sales DESC
		LIMIT $1
	`, tenantSchema, tenantSchema, tenantSchema, days)

	rows, err := s.db.Pool().Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get product sales rank: %w", err)
	}
	defer rows.Close()

	var result []ProductRanking
	for rows.Next() {
		var p ProductRanking
		err := rows.Scan(&p.ID, &p.Name, &p.Image, &p.Sales, &p.Amount)
		if err != nil {
			continue
		}
		result = append(result, p)
	}

	return result, nil
}
