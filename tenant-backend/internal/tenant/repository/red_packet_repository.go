package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// RedPacketRepository handles red packet database operations
type RedPacketRepository struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewRedPacketRepository creates a new red packet repository
func NewRedPacketRepository(db *database.PostgresPool, log *logger.Logger) *RedPacketRepository {
	return &RedPacketRepository{db: db, log: log}
}

// Create creates a new red packet
func (r *RedPacketRepository) Create(ctx context.Context, tenantID string, req *models.CreateRedPacketRequest) (*models.RedPacket, error) {
	schema := database.GetSchemaName(tenantID)

	// 同时填充新旧字段以兼容不同版本的表结构
	query := fmt.Sprintf(`
		INSERT INTO %s.red_packets (name, type, cashout_type, total_amount, remain_amount, total_num, remain_num, total_count, countdown, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4, $5, $5, $5, $6, 'pending', NOW(), NOW())
		RETURNING id, name, type, cashout_type, total_amount, remain_amount, total_num, remain_num, countdown, status, created_at, updated_at
	`, schema)

	packet := &models.RedPacket{}
	err := r.db.Pool().QueryRow(ctx, query,
		req.Name, req.Type, req.CashoutType, req.TotalAmount, req.TotalNum, req.Countdown,
	).Scan(
		&packet.ID, &packet.Name, &packet.Type, &packet.CashoutType,
		&packet.TotalAmount, &packet.RemainAmount, &packet.TotalNum, &packet.RemainNum,
		&packet.Countdown, &packet.Status, &packet.CreatedAt, &packet.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create red packet: %w", err)
	}

	return packet, nil
}

// List lists red packets with pagination
func (r *RedPacketRepository) List(ctx context.Context, tenantID string, req *models.ListRedPacketRequest) (*models.RedPacketListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.red_packets WHERE 1=1`, schema)
	args := []interface{}{}
	argIndex := 1

	if req.Status != "" {
		countQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, req.Status)
		argIndex++
	}
	if req.RoomID != "" {
		countQuery += fmt.Sprintf(" AND room_id = $%d", argIndex)
		args = append(args, req.RoomID)
		argIndex++
	}

	var total int
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count red packets: %w", err)
	}

	// Data query
	dataQuery := fmt.Sprintf(`
		SELECT id, name, type, cashout_type, total_amount, remain_amount, total_num, remain_num, 
		       COALESCE(countdown, 10) as countdown, status, room_id, scheduled_at, sent_at, created_at, updated_at
		FROM %s.red_packets WHERE 1=1
	`, schema)

	args = []interface{}{}
	argIndex = 1

	if req.Status != "" {
		dataQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, req.Status)
		argIndex++
	}
	if req.RoomID != "" {
		dataQuery += fmt.Sprintf(" AND room_id = $%d", argIndex)
		args = append(args, req.RoomID)
		argIndex++
	}

	dataQuery += " ORDER BY created_at DESC"
	dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, req.PerPage, (req.Page-1)*req.PerPage)

	rows, err := r.db.Pool().Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list red packets: %w", err)
	}
	defer rows.Close()

	var packets []*models.RedPacket
	for rows.Next() {
		p := &models.RedPacket{}
		var roomID sql.NullString
		var scheduledTime, sentTime sql.NullTime

		err := rows.Scan(
			&p.ID, &p.Name, &p.Type, &p.CashoutType, &p.TotalAmount, &p.RemainAmount,
			&p.TotalNum, &p.RemainNum, &p.Countdown, &p.Status, &roomID, &scheduledTime, &sentTime,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if roomID.Valid {
			p.RoomID = roomID.String
		}
		if scheduledTime.Valid {
			p.ScheduledAt = &scheduledTime.Time
		}
		if sentTime.Valid {
			p.SentAt = &sentTime.Time
		}

		packets = append(packets, p)
	}

	return &models.RedPacketListResponse{
		Total: total,
		Data:  packets,
	}, nil
}

// GetByID gets a red packet by ID
func (r *RedPacketRepository) GetByID(ctx context.Context, tenantID, id string) (*models.RedPacket, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, type, cashout_type, total_amount, remain_amount, total_num, remain_num,
		       COALESCE(countdown, 10) as countdown, status, room_id, scheduled_at, sent_at, created_at, updated_at
		FROM %s.red_packets WHERE id = $1
	`, schema)

	p := &models.RedPacket{}
	var roomID sql.NullString
	var scheduledTime, sentTime sql.NullTime

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.Type, &p.CashoutType, &p.TotalAmount, &p.RemainAmount,
		&p.TotalNum, &p.RemainNum, &p.Countdown, &p.Status, &roomID, &scheduledTime, &sentTime,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("red packet not found: %w", err)
	}

	if roomID.Valid {
		p.RoomID = roomID.String
	}
	if scheduledTime.Valid {
		p.ScheduledAt = &scheduledTime.Time
	}
	if sentTime.Valid {
		p.SentAt = &sentTime.Time
	}

	return p, nil
}

// Delete deletes a red packet
func (r *RedPacketRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`DELETE FROM %s.red_packets WHERE id = $1`, schema)
	_, err := r.db.Pool().Exec(ctx, query, id)
	return err
}

// Send marks a red packet as sent
func (r *RedPacketRepository) Send(ctx context.Context, tenantID, roomID, packetID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.red_packets 
		SET status = 'sent', room_id = $1, sent_at = NOW(), updated_at = NOW()
		WHERE id = $2 AND status = 'pending'
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, roomID, packetID)
	if err != nil {
		return fmt.Errorf("failed to send red packet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("red packet not found or already sent")
	}

	return nil
}

// HasClaimed checks if a member has already claimed a red packet
func (r *RedPacketRepository) HasClaimed(ctx context.Context, tenantID, packetID, memberID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.red_packet_claims WHERE red_packet_id = $1 AND member_id = $2)`, schema)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, packetID, memberID).Scan(&exists)
	return exists, err
}

// Claim creates a claim record and updates red packet
func (r *RedPacketRepository) Claim(ctx context.Context, tenantID, packetID, memberID string, amount float64) (*models.RedPacketClaim, error) {
	schema := database.GetSchemaName(tenantID)

	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Update red packet
	updateQuery := fmt.Sprintf(`
		UPDATE %s.red_packets 
		SET remain_amount = remain_amount - $1, remain_num = remain_num - 1, updated_at = NOW()
		WHERE id = $2 AND remain_num > 0
		RETURNING remain_num
	`, schema)

	var remainNum int
	err = tx.QueryRow(ctx, updateQuery, amount, packetID).Scan(&remainNum)
	if err != nil {
		return nil, fmt.Errorf("failed to update red packet: %w", err)
	}

	// If no more packets, mark as finished
	if remainNum == 0 {
		finishQuery := fmt.Sprintf(`UPDATE %s.red_packets SET status = 'finished', updated_at = NOW() WHERE id = $1`, schema)
		_, err = tx.Exec(ctx, finishQuery, packetID)
		if err != nil {
			return nil, err
		}
	}

	// Create claim record
	claimQuery := fmt.Sprintf(`
		INSERT INTO %s.red_packet_claims (red_packet_id, member_id, amount)
		VALUES ($1, $2, $3)
		RETURNING id, claimed_at
	`, schema)

	claim := &models.RedPacketClaim{
		RedPacketID: packetID,
		MemberID:    memberID,
		Amount:      amount,
	}
	err = tx.QueryRow(ctx, claimQuery, packetID, memberID, amount).Scan(&claim.ID, &claim.ClaimedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create claim: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return claim, nil
}

// AddMemberBalance adds amount to member's balance
func (r *RedPacketRepository) AddMemberBalance(ctx context.Context, tenantID, memberID string, amount float64) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.members 
		SET balance = COALESCE(balance, 0) + $1, updated_at = NOW()
		WHERE id = $2
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, amount, memberID)
	return err
}

// GetClaimHistory gets claim history for a red packet
func (r *RedPacketRepository) GetClaimHistory(ctx context.Context, tenantID, packetID string) ([]*models.RedPacketClaim, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT c.id, c.red_packet_id, c.member_id, COALESCE(m.nickname, '未知用户') as member_name, c.amount, c.claimed_at
		FROM %s.red_packet_claims c
		LEFT JOIN %s.members m ON c.member_id = m.id
		WHERE c.red_packet_id = $1
		ORDER BY c.claimed_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, packetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var claims []*models.RedPacketClaim
	for rows.Next() {
		c := &models.RedPacketClaim{}
		err := rows.Scan(&c.ID, &c.RedPacketID, &c.MemberID, &c.MemberName, &c.Amount, &c.ClaimedAt)
		if err != nil {
			continue
		}
		claims = append(claims, c)
	}

	return claims, nil
}

// ScheduleSend schedules a red packet to be sent
func (r *RedPacketRepository) ScheduleSend(ctx context.Context, tenantID, roomID, packetID string, scheduledAt time.Time) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.red_packets 
		SET room_id = $1, scheduled_at = $2, updated_at = NOW()
		WHERE id = $3 AND status = 'pending'
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID, scheduledAt, packetID)
	return err
}

// GetStatistics gets red packet statistics
func (r *RedPacketRepository) GetStatistics(ctx context.Context, tenantID string) (*models.RedPacketStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	stats := &models.RedPacketStatistics{}

	// Get counts by status
	countQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'pending') as pending,
			COUNT(*) FILTER (WHERE status = 'sent') as sent,
			COUNT(*) FILTER (WHERE status = 'finished') as finished,
			COALESCE(SUM(total_amount), 0) as total_amount,
			COALESCE(SUM(total_amount - remain_amount), 0) as claimed_amount
		FROM %s.red_packets
	`, schema)

	err := r.db.Pool().QueryRow(ctx, countQuery).Scan(
		&stats.TotalCount,
		&stats.PendingCount,
		&stats.SentCount,
		&stats.FinishedCount,
		&stats.TotalAmount,
		&stats.ClaimedAmount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get red packet statistics: %w", err)
	}

	// Get total claim count
	claimCountQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.red_packet_claims`, schema)
	err = r.db.Pool().QueryRow(ctx, claimCountQuery).Scan(&stats.TotalClaimCount)
	if err != nil {
		stats.TotalClaimCount = 0
	}

	// Get today's statistics
	todayQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as today_count,
			COALESCE(SUM(total_amount), 0) as today_amount
		FROM %s.red_packets
		WHERE sent_at >= CURRENT_DATE
	`, schema)

	err = r.db.Pool().QueryRow(ctx, todayQuery).Scan(&stats.TodayCount, &stats.TodayAmount)
	if err != nil {
		stats.TodayCount = 0
		stats.TodayAmount = 0
	}

	// Get today's claim count
	todayClaimQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.red_packet_claims WHERE claimed_at >= CURRENT_DATE
	`, schema)
	err = r.db.Pool().QueryRow(ctx, todayClaimQuery).Scan(&stats.TodayClaimCount)
	if err != nil {
		stats.TodayClaimCount = 0
	}

	return stats, nil
}

// GetActiveByRoomID gets active red packets for a room (status = 'sent' and remain_num > 0)
func (r *RedPacketRepository) GetActiveByRoomID(ctx context.Context, tenantID, roomID string) ([]*models.RedPacket, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, type, cashout_type, total_amount, remain_amount, total_num, remain_num,
		       status, room_id, scheduled_at, sent_at, created_at, updated_at
		FROM %s.red_packets 
		WHERE room_id = $1 AND status = 'sent' AND remain_num > 0
		ORDER BY sent_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active red packets: %w", err)
	}
	defer rows.Close()

	var packets []*models.RedPacket
	for rows.Next() {
		p := &models.RedPacket{}
		var roomIDVal sql.NullString
		var scheduledTime, sentTime sql.NullTime

		err := rows.Scan(
			&p.ID, &p.Name, &p.Type, &p.CashoutType, &p.TotalAmount, &p.RemainAmount,
			&p.TotalNum, &p.RemainNum, &p.Status, &roomIDVal, &scheduledTime, &sentTime,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if roomIDVal.Valid {
			p.RoomID = roomIDVal.String
		}
		if scheduledTime.Valid {
			p.ScheduledAt = &scheduledTime.Time
		}
		if sentTime.Valid {
			p.SentAt = &sentTime.Time
		}

		packets = append(packets, p)
	}

	return packets, nil
}

// GetUserBalance gets user's red packet balance
func (r *RedPacketRepository) GetUserBalance(ctx context.Context, tenantID, memberID string) (*models.UserRedPacketBalance, error) {
	schema := database.GetSchemaName(tenantID)

	balance := &models.UserRedPacketBalance{}

	// Get member balance
	balanceQuery := fmt.Sprintf(`
		SELECT COALESCE(balance, 0) as balance
		FROM %s.members WHERE id = $1
	`, schema)
	err := r.db.Pool().QueryRow(ctx, balanceQuery, memberID).Scan(&balance.Balance)
	if err != nil {
		balance.Balance = 0
	}

	// Get total received amount
	totalQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) as total_received, COUNT(*) as total_count
		FROM %s.red_packet_claims WHERE member_id = $1
	`, schema)
	err = r.db.Pool().QueryRow(ctx, totalQuery, memberID).Scan(&balance.TotalReceived, &balance.TotalCount)
	if err != nil {
		balance.TotalReceived = 0
		balance.TotalCount = 0
	}

	return balance, nil
}

// GetUserClaimRecords gets user's red packet claim records
func (r *RedPacketRepository) GetUserClaimRecords(ctx context.Context, tenantID, memberID string, page, perPage int) (*models.UserRedPacketRecordsResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.red_packet_claims WHERE member_id = $1`, schema)
	var total int
	err := r.db.Pool().QueryRow(ctx, countQuery, memberID).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Get records
	query := fmt.Sprintf(`
		SELECT c.id, c.red_packet_id, c.amount, c.claimed_at,
		       COALESCE(rp.name, '红包') as red_packet_name,
		       COALESCE(rp.type, 'random') as red_packet_type,
		       COALESCE(rp.cashout_type, 'balance') as cashout_type
		FROM %s.red_packet_claims c
		LEFT JOIN %s.red_packets rp ON c.red_packet_id = rp.id
		WHERE c.member_id = $1
		ORDER BY c.claimed_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, memberID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*models.UserRedPacketRecord
	for rows.Next() {
		r := &models.UserRedPacketRecord{}
		err := rows.Scan(&r.ID, &r.RedPacketID, &r.Amount, &r.ClaimedAt, &r.RedPacketName, &r.RedPacketType, &r.CashoutType)
		if err != nil {
			continue
		}
		records = append(records, r)
	}

	return &models.UserRedPacketRecordsResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    records,
	}, nil
}
