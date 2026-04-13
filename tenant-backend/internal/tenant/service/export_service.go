package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/xuri/excelize/v2"
)

// ExportFilter common export filter
type ExportFilter struct {
	StartDate string `json:"start_date" query:"start_date"`
	EndDate   string `json:"end_date" query:"end_date"`
	Status    string `json:"status" query:"status"`
	Keyword   string `json:"keyword" query:"keyword"`
}

// ExportService handles data export
type ExportService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewExportService creates export service
func NewExportService(db *database.PostgresPool, log *logger.Logger) *ExportService {
	return &ExportService{db: db, log: log}
}

func exportTableName(tenantID, tableName string) (string, error) {
	return database.TenantGormTableName(tenantID, tableName)
}

// ExportOrders exports orders to Excel
func (s *ExportService) ExportOrders(ctx context.Context, tenantID string, filter *ExportFilter) (*excelize.File, error) {
	ordersTable, err := exportTableName(tenantID, "orders")
	if err != nil {
		return nil, err
	}
	membersTable, err := exportTableName(tenantID, "members")
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB()

	query := fmt.Sprintf(`SELECT o.id, o.order_no, o.status, o.total_amount, o.pay_amount, 
		o.freight_amount, o.discount_amount, o.payment_method, o.pay_time, 
		o.receiver_name, o.receiver_phone, o.receiver_address,
		o.buyer_remark, o.seller_remark, o.created_at,
		m.nickname as member_nickname, m.phone as member_phone
		FROM %s o
		LEFT JOIN %s m ON o.member_id = m.id
		WHERE 1=1`, ordersTable, membersTable)

	var args []interface{}
	argIdx := 1

	if filter.Status != "" {
		query += fmt.Sprintf(" AND o.status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(" AND o.created_at >= $%d", argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(" AND o.created_at <= $%d", argIdx)
		args = append(args, filter.EndDate+" 23:59:59")
		argIdx++
	}
	if filter.Keyword != "" {
		// PostgreSQL 支持同一 $N 占位符多次引用，此处两个字段共用一个参数
		query += fmt.Sprintf(" AND (o.order_no ILIKE $%d OR o.receiver_name ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+filter.Keyword+"%")
		argIdx++
	}
	query += " ORDER BY o.created_at DESC LIMIT 100000"

	type OrderRow struct {
		ID              string     `gorm:"column:id"`
		OrderNo         string     `gorm:"column:order_no"`
		Status          string     `gorm:"column:status"`
		TotalAmount     float64    `gorm:"column:total_amount"`
		PayAmount       float64    `gorm:"column:pay_amount"`
		FreightAmount   float64    `gorm:"column:freight_amount"`
		DiscountAmount  float64    `gorm:"column:discount_amount"`
		PaymentMethod   string     `gorm:"column:payment_method"`
		PayTime         *time.Time `gorm:"column:pay_time"`
		ReceiverName    string     `gorm:"column:receiver_name"`
		ReceiverPhone   string     `gorm:"column:receiver_phone"`
		ReceiverAddress string     `gorm:"column:receiver_address"`
		BuyerRemark     string     `gorm:"column:buyer_remark"`
		SellerRemark    string     `gorm:"column:seller_remark"`
		CreatedAt       time.Time  `gorm:"column:created_at"`
		MemberNickname  string     `gorm:"column:member_nickname"`
		MemberPhone     string     `gorm:"column:member_phone"`
	}

	var rows []OrderRow
	if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "订单数据"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"订单号", "状态", "会员昵称", "会员手机", "收件人", "收件电话", "收件地址",
		"商品金额", "运费", "优惠金额", "实付金额", "支付方式", "支付时间", "买家备注", "商家备注", "下单时间"}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E8F5E9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	statusMap := map[string]string{
		"pending": "待付款", "paid": "待发货", "shipped": "已发货",
		"completed": "已完成", "cancelled": "已取消", "refunding": "退款中",
	}

	for i, row := range rows {
		r := i + 2
		f.SetCellValue(sheet, cellName(1, r), row.OrderNo)
		f.SetCellValue(sheet, cellName(2, r), statusMap[row.Status])
		f.SetCellValue(sheet, cellName(3, r), row.MemberNickname)
		f.SetCellValue(sheet, cellName(4, r), row.MemberPhone)
		f.SetCellValue(sheet, cellName(5, r), row.ReceiverName)
		f.SetCellValue(sheet, cellName(6, r), row.ReceiverPhone)
		f.SetCellValue(sheet, cellName(7, r), row.ReceiverAddress)
		f.SetCellValue(sheet, cellName(8, r), row.TotalAmount)
		f.SetCellValue(sheet, cellName(9, r), row.FreightAmount)
		f.SetCellValue(sheet, cellName(10, r), row.DiscountAmount)
		f.SetCellValue(sheet, cellName(11, r), row.PayAmount)
		f.SetCellValue(sheet, cellName(12, r), row.PaymentMethod)
		if row.PayTime != nil {
			f.SetCellValue(sheet, cellName(13, r), row.PayTime.Format("2006-01-02 15:04:05"))
		}
		f.SetCellValue(sheet, cellName(14, r), row.BuyerRemark)
		f.SetCellValue(sheet, cellName(15, r), row.SellerRemark)
		f.SetCellValue(sheet, cellName(16, r), row.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Auto-width
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 15)
	}

	return f, nil
}

// ExportUsers exports users/members to Excel
func (s *ExportService) ExportUsers(ctx context.Context, tenantID string, filter *ExportFilter) (*excelize.File, error) {
	membersTable, err := exportTableName(tenantID, "members")
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB()

	query := fmt.Sprintf(`SELECT id, nickname, phone, avatar, balance, total_spend, order_count, 
		points, level, status, last_login_at, created_at
		FROM %s WHERE 1=1`, membersTable)

	var args []interface{}
	argIdx := 1
	if filter.Keyword != "" {
		// PostgreSQL 支持同一 $N 占位符多次引用，此处两个字段共用一个参数
		query += fmt.Sprintf(" AND (nickname ILIKE $%d OR phone ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+filter.Keyword+"%")
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, filter.EndDate+" 23:59:59")
		argIdx++
	}
	query += " ORDER BY created_at DESC LIMIT 100000"

	type UserRow struct {
		ID          string     `gorm:"column:id"`
		Nickname    string     `gorm:"column:nickname"`
		Phone       string     `gorm:"column:phone"`
		Balance     float64    `gorm:"column:balance"`
		TotalSpend  float64    `gorm:"column:total_spend"`
		OrderCount  int        `gorm:"column:order_count"`
		Points      int        `gorm:"column:points"`
		Level       int        `gorm:"column:level"`
		Status      string     `gorm:"column:status"`
		LastLoginAt *time.Time `gorm:"column:last_login_at"`
		CreatedAt   time.Time  `gorm:"column:created_at"`
	}

	var rows []UserRow
	if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "用户数据"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"用户ID", "昵称", "手机号", "余额", "消费总额", "订单数", "积分", "等级", "状态", "最后登录", "注册时间"}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E3F2FD"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for i, row := range rows {
		r := i + 2
		f.SetCellValue(sheet, cellName(1, r), row.ID)
		f.SetCellValue(sheet, cellName(2, r), row.Nickname)
		f.SetCellValue(sheet, cellName(3, r), row.Phone)
		f.SetCellValue(sheet, cellName(4, r), row.Balance)
		f.SetCellValue(sheet, cellName(5, r), row.TotalSpend)
		f.SetCellValue(sheet, cellName(6, r), row.OrderCount)
		f.SetCellValue(sheet, cellName(7, r), row.Points)
		f.SetCellValue(sheet, cellName(8, r), row.Level)
		f.SetCellValue(sheet, cellName(9, r), row.Status)
		if row.LastLoginAt != nil {
			f.SetCellValue(sheet, cellName(10, r), row.LastLoginAt.Format("2006-01-02 15:04:05"))
		}
		f.SetCellValue(sheet, cellName(11, r), row.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 15)
	}
	return f, nil
}

// ExportProducts exports products to Excel
func (s *ExportService) ExportProducts(ctx context.Context, tenantID string, filter *ExportFilter) (*excelize.File, error) {
	productsTable, err := exportTableName(tenantID, "products")
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB()

	query := fmt.Sprintf(`SELECT id, name, price, cost_price, stock, sold_count, status, 
		category_id, is_hot, is_new, is_recommend, created_at
		FROM %s WHERE 1=1`, productsTable)

	var args []interface{}
	argIdx := 1
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.Keyword != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argIdx)
		args = append(args, "%"+filter.Keyword+"%")
		argIdx++
	}
	query += " ORDER BY created_at DESC LIMIT 100000"

	type ProductRow struct {
		ID          string    `gorm:"column:id"`
		Name        string    `gorm:"column:name"`
		Price       float64   `gorm:"column:price"`
		CostPrice   float64   `gorm:"column:cost_price"`
		Stock       int       `gorm:"column:stock"`
		SoldCount   int       `gorm:"column:sold_count"`
		Status      string    `gorm:"column:status"`
		CategoryID  string    `gorm:"column:category_id"`
		IsHot       bool      `gorm:"column:is_hot"`
		IsNew       bool      `gorm:"column:is_new"`
		IsRecommend bool      `gorm:"column:is_recommend"`
		CreatedAt   time.Time `gorm:"column:created_at"`
	}

	var rows []ProductRow
	if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "商品数据"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"商品ID", "商品名称", "售价", "成本价", "库存", "销量", "状态", "热门", "新品", "推荐", "创建时间"}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FFF3E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	statusMap := map[string]string{"on_sale": "上架", "off_sale": "下架", "draft": "草稿"}
	boolStr := func(b bool) string {
		if b {
			return "是"
		}
		return "否"
	}

	for i, row := range rows {
		r := i + 2
		f.SetCellValue(sheet, cellName(1, r), row.ID)
		f.SetCellValue(sheet, cellName(2, r), row.Name)
		f.SetCellValue(sheet, cellName(3, r), row.Price)
		f.SetCellValue(sheet, cellName(4, r), row.CostPrice)
		f.SetCellValue(sheet, cellName(5, r), row.Stock)
		f.SetCellValue(sheet, cellName(6, r), row.SoldCount)
		f.SetCellValue(sheet, cellName(7, r), statusMap[row.Status])
		f.SetCellValue(sheet, cellName(8, r), boolStr(row.IsHot))
		f.SetCellValue(sheet, cellName(9, r), boolStr(row.IsNew))
		f.SetCellValue(sheet, cellName(10, r), boolStr(row.IsRecommend))
		f.SetCellValue(sheet, cellName(11, r), row.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 15)
	}
	return f, nil
}

// ExportCommissions exports commission data to Excel
func (s *ExportService) ExportCommissions(ctx context.Context, tenantID string, filter *ExportFilter) (*excelize.File, error) {
	commissionLogsTable, err := exportTableName(tenantID, "commission_logs")
	if err != nil {
		return nil, err
	}
	membersTable, err := exportTableName(tenantID, "members")
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB()

	query := fmt.Sprintf(`SELECT cl.id, cl.user_id, cl.order_id, cl.amount, cl.type, 
		cl.status, cl.created_at,
		m.nickname as user_nickname, m.phone as user_phone
		FROM %s cl
		LEFT JOIN %s m ON cl.user_id = m.id
		WHERE 1=1`, commissionLogsTable, membersTable)

	var args []interface{}
	argIdx := 1
	if filter.Status != "" {
		query += fmt.Sprintf(" AND cl.status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(" AND cl.created_at >= $%d", argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(" AND cl.created_at <= $%d", argIdx)
		args = append(args, filter.EndDate+" 23:59:59")
		argIdx++
	}
	query += " ORDER BY cl.created_at DESC LIMIT 100000"

	type CommRow struct {
		ID           string    `gorm:"column:id"`
		UserID       string    `gorm:"column:user_id"`
		OrderID      string    `gorm:"column:order_id"`
		Amount       float64   `gorm:"column:amount"`
		Type         string    `gorm:"column:type"`
		Status       string    `gorm:"column:status"`
		CreatedAt    time.Time `gorm:"column:created_at"`
		UserNickname string    `gorm:"column:user_nickname"`
		UserPhone    string    `gorm:"column:user_phone"`
	}

	var rows []CommRow
	if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "佣金数据"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"ID", "分销员昵称", "分销员手机", "关联订单", "佣金金额", "类型", "状态", "创建时间"}
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FCE4EC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for i, row := range rows {
		r := i + 2
		f.SetCellValue(sheet, cellName(1, r), row.ID)
		f.SetCellValue(sheet, cellName(2, r), row.UserNickname)
		f.SetCellValue(sheet, cellName(3, r), row.UserPhone)
		f.SetCellValue(sheet, cellName(4, r), row.OrderID)
		f.SetCellValue(sheet, cellName(5, r), row.Amount)
		f.SetCellValue(sheet, cellName(6, r), row.Type)
		f.SetCellValue(sheet, cellName(7, r), row.Status)
		f.SetCellValue(sheet, cellName(8, r), row.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 15)
	}
	return f, nil
}

// cellName helper
func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}
