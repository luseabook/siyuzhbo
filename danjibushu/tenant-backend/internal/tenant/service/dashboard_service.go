package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// DashboardService handles dashboard statistics
type DashboardService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewDashboardService creates a new DashboardService
func NewDashboardService(db *database.PostgresPool, log *logger.Logger) *DashboardService {
	return &DashboardService{db: db, log: log}
}

// DashboardOverview represents overview statistics
type DashboardOverview struct {
	TodaySales    float64 `json:"today_sales"`
	SalesGrowth   float64 `json:"sales_growth"`
	TodayOrders   int     `json:"today_orders"`
	OrdersGrowth  float64 `json:"orders_growth"`
	TodayUsers    int     `json:"today_users"`
	UsersGrowth   float64 `json:"users_growth"`
	TodayLives    int     `json:"today_lives"`
	TodayViews    int     `json:"today_views"`
}

// DashboardTodos represents pending tasks
type DashboardTodos struct {
	PendingShip      int `json:"pending_ship"`
	PendingAftersale int `json:"pending_aftersale"`
	PendingWithdraw  int `json:"pending_withdraw"`
	LowStock         int `json:"low_stock"`
}

// DashboardLiveRoom represents live room summary
type DashboardLiveRoom struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Cover         string `json:"cover"`
	Status        string `json:"status"`
	ScheduledTime string `json:"scheduled_time,omitempty"`
}

// DashboardOverviewResponse represents full overview response
type DashboardOverviewResponse struct {
	Stats     DashboardOverview   `json:"stats"`
	Todos     DashboardTodos      `json:"todos"`
	LiveRooms []DashboardLiveRoom `json:"live_rooms"`
}

// ChartDataset represents a chart dataset
type ChartDataset struct {
	Label string    `json:"label"`
	Data  []float64 `json:"data"`
}

// ChartDataResponse represents chart data
type ChartDataResponse struct {
	Labels   []string       `json:"labels"`
	Datasets []ChartDataset `json:"datasets"`
}

// ProductRankItem represents a product in ranking
type ProductRankItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Image    string  `json:"image"`
	Quantity int     `json:"quantity"`
	Amount   float64 `json:"amount"`
}

// ProductRankResponse represents product ranking response
type ProductRankResponse struct {
	Items []ProductRankItem `json:"items"`
	Total int               `json:"total"`
}

// GetOverview gets dashboard overview data
func (s *DashboardService) GetOverview(ctx context.Context, schema string) (*DashboardOverviewResponse, error) {
	stats := &DashboardOverview{}
	todos := &DashboardTodos{}
	
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	// Today's sales and orders
	salesQuery := fmt.Sprintf(`
		SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(total_amount), 0)
		FROM %s.orders 
		WHERE DATE(created_at) = $1 AND status != 'cancelled'
	`, schema)
	_ = s.db.Pool().QueryRow(ctx, salesQuery, today).Scan(&stats.TodayOrders, &stats.TodaySales)

	// Yesterday's sales and orders for growth calculation
	var yesterdayOrders int
	var yesterdaySales float64
	_ = s.db.Pool().QueryRow(ctx, salesQuery, yesterday).Scan(&yesterdayOrders, &yesterdaySales)

	// Calculate growth
	if yesterdaySales > 0 {
		stats.SalesGrowth = ((stats.TodaySales - yesterdaySales) / yesterdaySales) * 100
	}
	if yesterdayOrders > 0 {
		stats.OrdersGrowth = ((float64(stats.TodayOrders) - float64(yesterdayOrders)) / float64(yesterdayOrders)) * 100
	}

	// Today's new users
	usersQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.members WHERE DATE(created_at) = $1
	`, schema)
	_ = s.db.Pool().QueryRow(ctx, usersQuery, today).Scan(&stats.TodayUsers)

	var yesterdayUsers int
	_ = s.db.Pool().QueryRow(ctx, usersQuery, yesterday).Scan(&yesterdayUsers)
	if yesterdayUsers > 0 {
		stats.UsersGrowth = ((float64(stats.TodayUsers) - float64(yesterdayUsers)) / float64(yesterdayUsers)) * 100
	}

	// Today's live rooms
	livesQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.live_rooms WHERE DATE(created_at) = $1 OR status = 'live'
	`, schema)
	_ = s.db.Pool().QueryRow(ctx, livesQuery, today).Scan(&stats.TodayLives)

	// Today's views
	viewsQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(view_count), 0) FROM %s.live_rooms WHERE DATE(created_at) = $1
	`, schema)
	_ = s.db.Pool().QueryRow(ctx, viewsQuery, today).Scan(&stats.TodayViews)

	// Pending tasks
	pendingShipQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.orders WHERE status = 'paid'`, schema)
	_ = s.db.Pool().QueryRow(ctx, pendingShipQuery).Scan(&todos.PendingShip)

	pendingAftersaleQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.after_sales WHERE status = 'pending'`, schema)
	_ = s.db.Pool().QueryRow(ctx, pendingAftersaleQuery).Scan(&todos.PendingAftersale)

	lowStockQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE stock < 10 AND status = 'online'`, schema)
	_ = s.db.Pool().QueryRow(ctx, lowStockQuery).Scan(&todos.LowStock)

	// Recent live rooms
	liveRooms := []DashboardLiveRoom{}
	liveRoomsQuery := fmt.Sprintf(`
		SELECT id, name, COALESCE(cover, ''), status, COALESCE(scheduled_at::text, '')
		FROM %s.live_rooms 
		ORDER BY created_at DESC LIMIT 5
	`, schema)
	rows, err := s.db.Pool().Query(ctx, liveRoomsQuery)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var room DashboardLiveRoom
			if err := rows.Scan(&room.ID, &room.Name, &room.Cover, &room.Status, &room.ScheduledTime); err == nil {
				liveRooms = append(liveRooms, room)
			}
		}
	}

	return &DashboardOverviewResponse{
		Stats:     *stats,
		Todos:     *todos,
		LiveRooms: liveRooms,
	}, nil
}

// GetChartData gets chart data for specified type and days
func (s *DashboardService) GetChartData(ctx context.Context, schema, chartType string, days int) (*ChartDataResponse, error) {
	labels := make([]string, days)
	data := make([]float64, days)

	for i := days - 1; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		labels[days-1-i] = date.Format("01-02")
		dateStr := date.Format("2006-01-02")

		var query string
		switch chartType {
		case "sales":
			query = fmt.Sprintf(`
				SELECT COALESCE(SUM(total_amount), 0) FROM %s.orders 
				WHERE DATE(created_at) = $1 AND status != 'cancelled'
			`, schema)
		case "orders":
			query = fmt.Sprintf(`
				SELECT COUNT(*) FROM %s.orders 
				WHERE DATE(created_at) = $1 AND status != 'cancelled'
			`, schema)
		case "users":
			query = fmt.Sprintf(`
				SELECT COUNT(*) FROM %s.members WHERE DATE(created_at) = $1
			`, schema)
		default:
			query = fmt.Sprintf(`SELECT 0`)
		}

		_ = s.db.Pool().QueryRow(ctx, query, dateStr).Scan(&data[days-1-i])
	}

	labelText := "数据"
	switch chartType {
	case "sales":
		labelText = "销售额"
	case "orders":
		labelText = "订单数"
	case "users":
		labelText = "新增用户"
	}

	return &ChartDataResponse{
		Labels: labels,
		Datasets: []ChartDataset{
			{Label: labelText, Data: data},
		},
	}, nil
}

// GetProductRank gets product sales ranking
func (s *DashboardService) GetProductRank(ctx context.Context, schema string, rangeType string, limit int) (*ProductRankResponse, error) {
	var dateCondition string
	switch rangeType {
	case "today":
		dateCondition = "DATE(o.created_at) = CURRENT_DATE"
	case "7":
		dateCondition = "o.created_at >= CURRENT_DATE - INTERVAL '7 days'"
	case "30":
		dateCondition = "o.created_at >= CURRENT_DATE - INTERVAL '30 days'"
	case "month":
		dateCondition = "DATE_TRUNC('month', o.created_at) = DATE_TRUNC('month', CURRENT_DATE)"
	case "year":
		dateCondition = "DATE_TRUNC('year', o.created_at) = DATE_TRUNC('year', CURRENT_DATE)"
	default:
		dateCondition = "o.created_at >= CURRENT_DATE - INTERVAL '30 days'"
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.name, COALESCE(p.main_image, ''), 
		       COALESCE(SUM(oi.quantity), 0) as quantity,
		       COALESCE(SUM(oi.price * oi.quantity), 0) as amount
		FROM %s.products p
		LEFT JOIN %s.order_items oi ON p.id = oi.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.status != 'cancelled' AND %s
		GROUP BY p.id, p.name, p.main_image
		ORDER BY amount DESC
		LIMIT $1
	`, schema, schema, schema, dateCondition)

	rows, err := s.db.Pool().Query(ctx, query, limit)
	if err != nil {
		return &ProductRankResponse{Items: []ProductRankItem{}, Total: 0}, nil
	}
	defer rows.Close()

	items := []ProductRankItem{}
	for rows.Next() {
		var item ProductRankItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Image, &item.Quantity, &item.Amount); err == nil {
			items = append(items, item)
		}
	}

	return &ProductRankResponse{
		Items: items,
		Total: len(items),
	}, nil
}
