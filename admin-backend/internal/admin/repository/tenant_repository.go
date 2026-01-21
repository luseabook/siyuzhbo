package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrTenantNotFound      = errors.New("tenant not found")
	ErrTenantAlreadyExists = errors.New("tenant already exists")
)

// TenantRepository handles tenant database operations
type TenantRepository struct {
	db *database.PostgresPool
}

// NewTenantRepository creates a new TenantRepository
func NewTenantRepository(db *database.PostgresPool) *TenantRepository {
	return &TenantRepository{db: db}
}

// Create creates a new tenant
func (r *TenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}
	tenant.CreatedAt = time.Now()
	tenant.UpdatedAt = time.Now()

	query := `
		INSERT INTO public.tenants (id, name, contact_name, contact_phone, email, logo, status, secret_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		tenant.ID, tenant.Name, tenant.ContactName, tenant.ContactPhone,
		tenant.Email, tenant.Logo, tenant.Status, tenant.SecretKey,
		tenant.CreatedAt, tenant.UpdatedAt,
	)
	if err != nil {
		if isTenantUniqueViolation(err) {
			return ErrTenantAlreadyExists
		}
		return fmt.Errorf("failed to create tenant: %w", err)
	}
	return nil
}

// isTenantUniqueViolation checks if the error is a unique constraint violation
func isTenantUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a tenant by ID
func (r *TenantRepository) GetByID(ctx context.Context, id string) (*models.Tenant, error) {
	query := `
		SELECT id, name, contact_name, contact_phone, email, logo, status, secret_key, created_at, updated_at
		FROM public.tenants WHERE id = $1
	`
	tenant := &models.Tenant{}
	var logo, secretKey sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&tenant.ID, &tenant.Name, &tenant.ContactName, &tenant.ContactPhone,
		&tenant.Email, &logo, &tenant.Status, &secretKey,
		&tenant.CreatedAt, &tenant.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTenantNotFound
		}
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	if logo.Valid {
		tenant.Logo = logo.String
	}
	if secretKey.Valid {
		tenant.SecretKey = secretKey.String
	}
	return tenant, nil
}

// Update updates a tenant
func (r *TenantRepository) Update(ctx context.Context, id string, req *models.UpdateTenantRequest) (*models.Tenant, error) {
	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, req.Name)
		argIndex++
	}
	if req.ContactName != "" {
		updates = append(updates, fmt.Sprintf("contact_name = $%d", argIndex))
		args = append(args, req.ContactName)
		argIndex++
	}
	if req.ContactPhone != "" {
		updates = append(updates, fmt.Sprintf("contact_phone = $%d", argIndex))
		args = append(args, req.ContactPhone)
		argIndex++
	}
	if req.Email != "" {
		updates = append(updates, fmt.Sprintf("email = $%d", argIndex))
		args = append(args, req.Email)
		argIndex++
	}
	if req.Logo != "" {
		updates = append(updates, fmt.Sprintf("logo = $%d", argIndex))
		args = append(args, req.Logo)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE public.tenants SET %s WHERE id = $%d", strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrTenantNotFound
	}

	return r.GetByID(ctx, id)
}

// UpdateStatus updates a tenant's status
func (r *TenantRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	query := `UPDATE public.tenants SET status = $1, updated_at = $2 WHERE id = $3`
	result, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update tenant status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTenantNotFound
	}
	return nil
}

// UpdateSecretKey updates a tenant's secret key
func (r *TenantRepository) UpdateSecretKey(ctx context.Context, id string, secretKey string) error {
	query := `UPDATE public.tenants SET secret_key = $1, updated_at = $2 WHERE id = $3`
	result, err := r.db.Pool().Exec(ctx, query, secretKey, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update tenant secret key: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTenantNotFound
	}
	return nil
}

// Delete deletes a tenant
func (r *TenantRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM public.tenants WHERE id = $1`
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete tenant: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTenantNotFound
	}
	return nil
}

// List lists tenants with pagination and filtering
func (r *TenantRepository) List(ctx context.Context, filter *models.TenantFilter) (*models.TenantListResponse, error) {
	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM public.tenants %s", whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count tenants: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, contact_name, contact_phone, email, logo, status, created_at, updated_at
		FROM public.tenants %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenants: %w", err)
	}
	defer rows.Close()

	tenants := []*models.Tenant{}
	for rows.Next() {
		tenant := &models.Tenant{}
		var logo sql.NullString
		err := rows.Scan(
			&tenant.ID, &tenant.Name, &tenant.ContactName, &tenant.ContactPhone,
			&tenant.Email, &logo, &tenant.Status, &tenant.CreatedAt, &tenant.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tenant: %w", err)
		}
		if logo.Valid {
			tenant.Logo = logo.String
		}
		tenants = append(tenants, tenant)
	}

	return &models.TenantListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    tenants,
	}, nil
}

// GetSecretKey gets a tenant's secret key
func (r *TenantRepository) GetSecretKey(ctx context.Context, id string) (string, error) {
	query := `SELECT secret_key FROM public.tenants WHERE id = $1`
	var secretKey string
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(&secretKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrTenantNotFound
		}
		return "", fmt.Errorf("failed to get secret key: %w", err)
	}
	return secretKey, nil
}

// ========== 任务 4.3: 租户资源配额管理 ==========

// GetQuota gets tenant quota settings
func (r *TenantRepository) GetQuota(ctx context.Context, tenantID string) (*models.TenantQuota, error) {
	query := `
		SELECT tenant_id, traffic_quota, max_rooms, max_products, max_members,
		       COALESCE(max_concurrent_live, 3) as max_concurrent_live,
		       COALESCE(max_storage, 100) as max_storage,
		       COALESCE(max_bandwidth, 100) as max_bandwidth
		FROM public.tenant_configs WHERE tenant_id = $1
	`
	quota := &models.TenantQuota{}
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(
		&quota.TenantID, &quota.TrafficQuota, &quota.MaxRooms, &quota.MaxProducts,
		&quota.MaxMembers, &quota.MaxConcurrentLive, &quota.MaxStorage, &quota.MaxBandwidth,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return default quota if not configured
			return &models.TenantQuota{
				TenantID:          tenantID,
				TrafficQuota:      0,
				MaxRooms:          10,
				MaxProducts:       1000,
				MaxMembers:        100000,
				MaxConcurrentLive: 3,
				MaxStorage:        100,
				MaxBandwidth:      100,
			}, nil
		}
		return nil, fmt.Errorf("failed to get tenant quota: %w", err)
	}
	return quota, nil
}

// UpdateQuota updates tenant quota settings
func (r *TenantRepository) UpdateQuota(ctx context.Context, tenantID string, req *models.UpdateQuotaRequest) (*models.TenantQuota, error) {
	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.TrafficQuota != nil {
		updates = append(updates, fmt.Sprintf("traffic_quota = $%d", argIndex))
		args = append(args, *req.TrafficQuota)
		argIndex++
	}
	if req.MaxRooms != nil {
		updates = append(updates, fmt.Sprintf("max_rooms = $%d", argIndex))
		args = append(args, *req.MaxRooms)
		argIndex++
	}
	if req.MaxProducts != nil {
		updates = append(updates, fmt.Sprintf("max_products = $%d", argIndex))
		args = append(args, *req.MaxProducts)
		argIndex++
	}
	if req.MaxMembers != nil {
		updates = append(updates, fmt.Sprintf("max_members = $%d", argIndex))
		args = append(args, *req.MaxMembers)
		argIndex++
	}
	if req.MaxConcurrentLive != nil {
		updates = append(updates, fmt.Sprintf("max_concurrent_live = $%d", argIndex))
		args = append(args, *req.MaxConcurrentLive)
		argIndex++
	}
	if req.MaxStorage != nil {
		updates = append(updates, fmt.Sprintf("max_storage = $%d", argIndex))
		args = append(args, *req.MaxStorage)
		argIndex++
	}
	if req.MaxBandwidth != nil {
		updates = append(updates, fmt.Sprintf("max_bandwidth = $%d", argIndex))
		args = append(args, *req.MaxBandwidth)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetQuota(ctx, tenantID)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, tenantID)
	query := fmt.Sprintf(`
		UPDATE public.tenant_configs SET %s WHERE tenant_id = $%d
	`, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update tenant quota: %w", err)
	}

	if result.RowsAffected() == 0 {
		// Config doesn't exist, create it
		insertQuery := `
			INSERT INTO public.tenant_configs (tenant_id, traffic_quota, max_rooms, max_products, max_members, 
			                                   max_concurrent_live, max_storage, max_bandwidth, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`
		trafficQuota := float64(0)
		maxRooms := 10
		maxProducts := 1000
		maxMembers := 100000
		maxConcurrentLive := 3
		maxStorage := float64(100)
		maxBandwidth := float64(100)

		if req.TrafficQuota != nil {
			trafficQuota = *req.TrafficQuota
		}
		if req.MaxRooms != nil {
			maxRooms = *req.MaxRooms
		}
		if req.MaxProducts != nil {
			maxProducts = *req.MaxProducts
		}
		if req.MaxMembers != nil {
			maxMembers = *req.MaxMembers
		}
		if req.MaxConcurrentLive != nil {
			maxConcurrentLive = *req.MaxConcurrentLive
		}
		if req.MaxStorage != nil {
			maxStorage = *req.MaxStorage
		}
		if req.MaxBandwidth != nil {
			maxBandwidth = *req.MaxBandwidth
		}

		_, err = r.db.Pool().Exec(ctx, insertQuery, tenantID, trafficQuota, maxRooms, maxProducts,
			maxMembers, maxConcurrentLive, maxStorage, maxBandwidth, time.Now())
		if err != nil {
			return nil, fmt.Errorf("failed to create tenant quota: %w", err)
		}
	}

	// 同步更新 traffic_allocations 表（如果修改了流量配额）
	if req.TrafficQuota != nil {
		// 获取当前 traffic_allocations 的总量
		var currentAllocation float64
		allocQuery := `SELECT COALESCE(SUM(amount), 0) FROM admin.traffic_allocations WHERE tenant_id = $1`
		r.db.Pool().QueryRow(ctx, allocQuery, tenantID).Scan(&currentAllocation)

		// 计算差值并更新
		delta := *req.TrafficQuota - currentAllocation
		if delta != 0 {
			if currentAllocation == 0 {
				// 没有分配记录，创建一个
				insertAllocQuery := `
					INSERT INTO admin.traffic_allocations (id, tenant_id, amount, used, allocated_at)
					VALUES ($1, $2, $3, 0, NOW())
				`
				_, err = r.db.Pool().Exec(ctx, insertAllocQuery, uuid.New().String(), tenantID, *req.TrafficQuota)
			} else {
				// 更新最新的分配记录
				updateAllocQuery := `
					UPDATE admin.traffic_allocations
					SET amount = amount + $1
					WHERE id = (
						SELECT id FROM admin.traffic_allocations
						WHERE tenant_id = $2
						ORDER BY allocated_at DESC
						LIMIT 1
					)
				`
				_, err = r.db.Pool().Exec(ctx, updateAllocQuery, delta, tenantID)
			}
			if err != nil {
				// 记录错误但不影响主流程
				fmt.Printf("Warning: failed to sync traffic_allocations: %v\n", err)
			}
		}
	}

	return r.GetQuota(ctx, tenantID)
}

// GetQuotaUsage gets tenant quota usage
func (r *TenantRepository) GetQuotaUsage(ctx context.Context, tenantID string) (*models.QuotaUsage, error) {
	// Get quota settings
	quota, err := r.GetQuota(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	usage := &models.QuotaUsage{
		TenantID:        tenantID,
		TrafficQuota:    quota.TrafficQuota,
		RoomsQuota:      quota.MaxRooms,
		ProductsQuota:   quota.MaxProducts,
		MembersQuota:    quota.MaxMembers,
		ConcurrentQuota: quota.MaxConcurrentLive,
		StorageQuota:    quota.MaxStorage,
	}

	// Get traffic usage from tenant_configs
	trafficQuery := `SELECT COALESCE(used_traffic, 0) FROM public.tenant_configs WHERE tenant_id = $1`
	_ = r.db.Pool().QueryRow(ctx, trafficQuery, tenantID).Scan(&usage.TrafficUsed)

	// Get resource counts from tenant schema
	schemaName := "tenant_" + strings.ReplaceAll(tenantID, "-", "_")

	// Count rooms
	roomsQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.live_rooms`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, roomsQuery).Scan(&usage.RoomsUsed)

	// Count products
	productsQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, productsQuery).Scan(&usage.ProductsUsed)

	// Count members
	membersQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.members`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, membersQuery).Scan(&usage.MembersUsed)

	// Count concurrent live rooms
	concurrentQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.live_rooms WHERE status = 'live'`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, concurrentQuery).Scan(&usage.ConcurrentLive)

	// Calculate percentages
	if usage.TrafficQuota > 0 {
		usage.TrafficPercent = (usage.TrafficUsed / usage.TrafficQuota) * 100
	}
	if usage.RoomsQuota > 0 {
		usage.RoomsPercent = (float64(usage.RoomsUsed) / float64(usage.RoomsQuota)) * 100
	}
	if usage.ProductsQuota > 0 {
		usage.ProductsPercent = (float64(usage.ProductsUsed) / float64(usage.ProductsQuota)) * 100
	}
	if usage.MembersQuota > 0 {
		usage.MembersPercent = (float64(usage.MembersUsed) / float64(usage.MembersQuota)) * 100
	}
	if usage.ConcurrentQuota > 0 {
		usage.ConcurrentPercent = (float64(usage.ConcurrentLive) / float64(usage.ConcurrentQuota)) * 100
	}
	if usage.StorageQuota > 0 {
		usage.StoragePercent = (usage.StorageUsed / usage.StorageQuota) * 100
	}

	return usage, nil
}

// ========== 任务 4.4: 租户监控数据查询 ==========

// GetTenantStatistics gets tenant business statistics
func (r *TenantRepository) GetTenantStatistics(ctx context.Context, tenantID string) (*models.TenantStatistics, error) {
	stats := &models.TenantStatistics{}
	schemaName := "tenant_" + strings.ReplaceAll(tenantID, "-", "_")

	// Total orders and sales
	ordersQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(total_amount), 0) 
		FROM %s.orders WHERE status != 'cancelled'
	`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, ordersQuery).Scan(&stats.TotalOrders, &stats.TotalSales)

	// Today orders and sales
	todayQuery := fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(SUM(total_amount), 0) 
		FROM %s.orders 
		WHERE status != 'cancelled' AND created_at >= CURRENT_DATE
	`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, todayQuery).Scan(&stats.TodayOrders, &stats.TodaySales)

	// Live rooms
	roomsQuery := fmt.Sprintf(`
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'live')
		FROM %s.live_rooms
	`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, roomsQuery).Scan(&stats.TotalLiveRooms, &stats.ActiveLiveRooms)

	// Products
	productsQuery := fmt.Sprintf(`
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'online')
		FROM %s.products
	`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, productsQuery).Scan(&stats.TotalProducts, &stats.OnlineProducts)

	// Members
	membersQuery := fmt.Sprintf(`
		SELECT COUNT(*), COUNT(*) FILTER (WHERE last_login_at >= NOW() - INTERVAL '30 days')
		FROM %s.members
	`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, membersQuery).Scan(&stats.TotalMembers, &stats.ActiveMembers)

	// Playbacks
	playbacksQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.playbacks`, schemaName)
	_ = r.db.Pool().QueryRow(ctx, playbacksQuery).Scan(&stats.TotalPlaybacks)

	return stats, nil
}

// GetTenantActivity gets tenant recent activity
func (r *TenantRepository) GetTenantActivity(ctx context.Context, tenantID string) (*models.TenantActivity, error) {
	activity := &models.TenantActivity{
		HeartbeatStatus: "offline",
	}
	schemaName := "tenant_" + strings.ReplaceAll(tenantID, "-", "_")

	// Last order
	orderQuery := fmt.Sprintf(`
		SELECT created_at FROM %s.orders ORDER BY created_at DESC LIMIT 1
	`, schemaName)
	var lastOrderAt time.Time
	if err := r.db.Pool().QueryRow(ctx, orderQuery).Scan(&lastOrderAt); err == nil {
		t := lastOrderAt.Format(time.RFC3339)
		activity.LastOrderAt = &t
	}

	// Last live
	liveQuery := fmt.Sprintf(`
		SELECT start_time FROM %s.live_rooms WHERE start_time IS NOT NULL ORDER BY start_time DESC LIMIT 1
	`, schemaName)
	var lastLiveAt time.Time
	if err := r.db.Pool().QueryRow(ctx, liveQuery).Scan(&lastLiveAt); err == nil {
		t := lastLiveAt.Format(time.RFC3339)
		activity.LastLiveAt = &t
	}

	// Heartbeat status from Redis or tenant_heartbeats table
	heartbeatQuery := `
		SELECT status, last_heartbeat_at FROM public.tenant_heartbeats WHERE tenant_id = $1
	`
	var status string
	var lastHeartbeat time.Time
	if err := r.db.Pool().QueryRow(ctx, heartbeatQuery, tenantID).Scan(&status, &lastHeartbeat); err == nil {
		activity.HeartbeatStatus = status
		t := lastHeartbeat.Format(time.RFC3339)
		activity.LastHeartbeatAt = &t
		
		// Check if heartbeat is stale (> 10 minutes)
		if time.Since(lastHeartbeat) > 10*time.Minute {
			activity.HeartbeatStatus = "offline"
		}
	}

	return activity, nil
}

// GetTenantMonitorData gets complete monitoring data for a tenant
func (r *TenantRepository) GetTenantMonitorData(ctx context.Context, tenantID string) (*models.TenantMonitorData, error) {
	// Get tenant basic info
	tenant, err := r.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	data := &models.TenantMonitorData{
		TenantID:   tenant.ID,
		TenantName: tenant.Name,
		Status:     tenant.Status,
	}

	// Get quota usage
	data.QuotaUsage, _ = r.GetQuotaUsage(ctx, tenantID)

	// Get statistics
	data.Statistics, _ = r.GetTenantStatistics(ctx, tenantID)

	// Get activity
	data.RecentActivity, _ = r.GetTenantActivity(ctx, tenantID)

	return data, nil
}

// GetTenantsOverview gets overview statistics for all tenants
func (r *TenantRepository) GetTenantsOverview(ctx context.Context) (*models.TenantOverview, error) {
	overview := &models.TenantOverview{}

	// Count tenants by status
	countQuery := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'active') as active,
			COUNT(*) FILTER (WHERE status = 'pending') as pending,
			COUNT(*) FILTER (WHERE status = 'disabled') as disabled
		FROM public.tenants
	`
	err := r.db.Pool().QueryRow(ctx, countQuery).Scan(
		&overview.TotalTenants, &overview.ActiveTenants,
		&overview.PendingTenants, &overview.DisabledTenants,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to count tenants: %w", err)
	}

	// Get traffic pool totals
	trafficQuery := `
		SELECT COALESCE(SUM(traffic_quota), 0), COALESCE(SUM(used_traffic), 0)
		FROM public.tenant_configs
	`
	_ = r.db.Pool().QueryRow(ctx, trafficQuery).Scan(&overview.TotalTraffic, &overview.UsedTraffic)

	return overview, nil
}

// ListTenantMonitorData lists tenant monitoring data with pagination
func (r *TenantRepository) ListTenantMonitorData(ctx context.Context, filter *models.TenantMonitorFilter) (*models.TenantMonitorListResponse, error) {
	// Get tenant list first
	tenantFilter := &models.TenantFilter{
		Status:  filter.Status,
		Page:    filter.Page,
		PerPage: filter.PerPage,
	}
	
	tenantList, err := r.List(ctx, tenantFilter)
	if err != nil {
		return nil, err
	}

	// Get monitoring data for each tenant
	data := make([]*models.TenantMonitorData, 0, len(tenantList.Data))
	for _, tenant := range tenantList.Data {
		monitorData, err := r.GetTenantMonitorData(ctx, tenant.ID)
		if err != nil {
			continue
		}
		data = append(data, monitorData)
	}

	return &models.TenantMonitorListResponse{
		Total:   tenantList.Total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    data,
	}, nil
}
