package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrRobotNotFound      = errors.New("robot not found")
	ErrRobotAlreadyExists = errors.New("robot with this nickname already exists")
	ErrRoomRobotNotFound  = errors.New("room robot not found")
	ErrRoomRobotExists    = errors.New("robot already assigned to this room")
)

// RobotRepository handles robot database operations
type RobotRepository struct {
	db *database.PostgresPool
}

// NewRobotRepository creates a new RobotRepository
func NewRobotRepository(db *database.PostgresPool) *RobotRepository {
	return &RobotRepository{db: db}
}

// Create creates a new robot
// Requirements 22.1: Create robot with nickname and avatar
func (r *RobotRepository) Create(ctx context.Context, tenantID string, robot *models.Robot) error {
	if robot.ID == "" {
		robot.ID = uuid.New().String()
	}
	robot.CreatedAt = time.Now()
	if robot.Gender == 0 {
		robot.Gender = 1 // Default to male
	}

	schema := database.GetSchemaName(tenantID)
	contentJSON, _ := json.Marshal(robot.Content)

	query := fmt.Sprintf(`
		INSERT INTO %s.robots (id, nickname, avatar, gender, content, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		robot.ID, robot.Nickname, robot.Avatar, robot.Gender, contentJSON, robot.CreatedAt,
	)
	if err != nil {
		if isRobotUniqueViolation(err) {
			return ErrRobotAlreadyExists
		}
		return fmt.Errorf("failed to create robot: %w", err)
	}
	return nil
}

func isRobotUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a robot by ID
func (r *RobotRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Robot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, nickname, avatar, gender, content, created_at
		FROM %s.robots WHERE id = $1
	`, schema)

	robot := &models.Robot{}
	var avatar sql.NullString
	var contentJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&robot.ID, &robot.Nickname, &avatar, &robot.Gender, &contentJSON, &robot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRobotNotFound
		}
		return nil, fmt.Errorf("failed to get robot: %w", err)
	}

	if avatar.Valid {
		robot.Avatar = avatar.String
	}
	if len(contentJSON) > 0 {
		json.Unmarshal(contentJSON, &robot.Content)
	}

	return robot, nil
}

// Update updates a robot
// Requirements 22.2: Update robot information
func (r *RobotRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateRobotRequest) (*models.Robot, error) {
	schema := database.GetSchemaName(tenantID)

	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Nickname != nil {
		updates = append(updates, fmt.Sprintf("nickname = $%d", argIndex))
		args = append(args, *req.Nickname)
		argIndex++
	}
	if req.Avatar != nil {
		updates = append(updates, fmt.Sprintf("avatar = $%d", argIndex))
		args = append(args, *req.Avatar)
		argIndex++
	}
	if req.Gender != nil {
		updates = append(updates, fmt.Sprintf("gender = $%d", argIndex))
		args = append(args, *req.Gender)
		argIndex++
	}
	if req.Content != nil {
		contentJSON, _ := json.Marshal(*req.Content)
		updates = append(updates, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, contentJSON)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.robots SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update robot: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrRobotNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a robot
// Requirements 22.3: Delete robot
func (r *RobotRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// First delete all room robot associations
	deleteAssocQuery := fmt.Sprintf(`DELETE FROM %s.room_robots WHERE robot_id = $1`, schema)
	_, err := r.db.Pool().Exec(ctx, deleteAssocQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete room robot associations: %w", err)
	}

	// Then delete the robot
	query := fmt.Sprintf(`DELETE FROM %s.robots WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete robot: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRobotNotFound
	}
	return nil
}

// List lists robots with pagination
func (r *RobotRepository) List(ctx context.Context, tenantID string, filter *models.RobotFilter) (*models.RobotListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.Nickname != "" {
		conditions = append(conditions, fmt.Sprintf("nickname ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Nickname+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.robots %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count robots: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, nickname, avatar, gender, content, created_at
		FROM %s.robots %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list robots: %w", err)
	}
	defer rows.Close()

	robots := []*models.Robot{}
	for rows.Next() {
		robot := &models.Robot{}
		var avatar sql.NullString
		var contentJSON []byte

		err := rows.Scan(
			&robot.ID, &robot.Nickname, &avatar, &robot.Gender, &contentJSON, &robot.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan robot: %w", err)
		}

		if avatar.Valid {
			robot.Avatar = avatar.String
		}
		if len(contentJSON) > 0 {
			json.Unmarshal(contentJSON, &robot.Content)
		}

		robots = append(robots, robot)
	}

	return &models.RobotListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    robots,
	}, nil
}

// ListAll lists all robots without pagination
func (r *RobotRepository) ListAll(ctx context.Context, tenantID string) ([]*models.Robot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, nickname, avatar, gender, content, created_at
		FROM %s.robots ORDER BY created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all robots: %w", err)
	}
	defer rows.Close()

	robots := []*models.Robot{}
	for rows.Next() {
		robot := &models.Robot{}
		var avatar sql.NullString
		var contentJSON []byte

		err := rows.Scan(
			&robot.ID, &robot.Nickname, &avatar, &robot.Gender, &contentJSON, &robot.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan robot: %w", err)
		}

		if avatar.Valid {
			robot.Avatar = avatar.String
		}
		if len(contentJSON) > 0 {
			json.Unmarshal(contentJSON, &robot.Content)
		}

		robots = append(robots, robot)
	}

	return robots, nil
}


// ============== Room Robot Operations ==============

// AddRobotToRoom adds a robot to a room
// Requirements 22.4: Assign robot to live room
func (r *RobotRepository) AddRobotToRoom(ctx context.Context, tenantID string, roomRobot *models.RoomRobot) error {
	if roomRobot.ID == "" {
		roomRobot.ID = uuid.New().String()
	}
	roomRobot.CreatedAt = time.Now()
	if roomRobot.SendInterval == 0 {
		roomRobot.SendInterval = 30 // Default 30 seconds
	}

	schema := database.GetSchemaName(tenantID)
	contentJSON, _ := json.Marshal(roomRobot.Content)

	query := fmt.Sprintf(`
		INSERT INTO %s.room_robots (id, room_id, robot_id, content, auto_send, send_interval, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		roomRobot.ID, roomRobot.RoomID, roomRobot.RobotID, contentJSON,
		roomRobot.AutoSend, roomRobot.SendInterval, roomRobot.CreatedAt,
	)
	if err != nil {
		if isRobotUniqueViolation(err) {
			return ErrRoomRobotExists
		}
		return fmt.Errorf("failed to add robot to room: %w", err)
	}
	return nil
}

// GetRoomRobotByID gets a room robot by ID
func (r *RobotRepository) GetRoomRobotByID(ctx context.Context, tenantID, id string) (*models.RoomRobot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rr.id, rr.room_id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content, rr.auto_send, rr.send_interval, rr.created_at
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.id = $1
	`, schema, schema)

	roomRobot := &models.RoomRobot{}
	var nickname, avatar sql.NullString
	var contentJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&roomRobot.ID, &roomRobot.RoomID, &roomRobot.RobotID,
		&nickname, &avatar, &contentJSON,
		&roomRobot.AutoSend, &roomRobot.SendInterval, &roomRobot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomRobotNotFound
		}
		return nil, fmt.Errorf("failed to get room robot: %w", err)
	}

	if nickname.Valid {
		roomRobot.Nickname = nickname.String
	}
	if avatar.Valid {
		roomRobot.Avatar = avatar.String
	}
	if len(contentJSON) > 0 {
		json.Unmarshal(contentJSON, &roomRobot.Content)
	}

	return roomRobot, nil
}

// GetRoomRobotByRoomAndRobot gets a room robot by room ID and robot ID
func (r *RobotRepository) GetRoomRobotByRoomAndRobot(ctx context.Context, tenantID, roomID, robotID string) (*models.RoomRobot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rr.id, rr.room_id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content, rr.auto_send, rr.send_interval, rr.created_at
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.room_id = $1 AND rr.robot_id = $2
	`, schema, schema)

	roomRobot := &models.RoomRobot{}
	var nickname, avatar sql.NullString
	var contentJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, roomID, robotID).Scan(
		&roomRobot.ID, &roomRobot.RoomID, &roomRobot.RobotID,
		&nickname, &avatar, &contentJSON,
		&roomRobot.AutoSend, &roomRobot.SendInterval, &roomRobot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomRobotNotFound
		}
		return nil, fmt.Errorf("failed to get room robot: %w", err)
	}

	if nickname.Valid {
		roomRobot.Nickname = nickname.String
	}
	if avatar.Valid {
		roomRobot.Avatar = avatar.String
	}
	if len(contentJSON) > 0 {
		json.Unmarshal(contentJSON, &roomRobot.Content)
	}

	return roomRobot, nil
}

// UpdateRoomRobot updates a room robot configuration
// Requirements 22.5, 22.6: Configure robot danmaku and behavior
func (r *RobotRepository) UpdateRoomRobot(ctx context.Context, tenantID, id string, req *models.UpdateRoomRobotRequest) (*models.RoomRobot, error) {
	schema := database.GetSchemaName(tenantID)

	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Content != nil {
		contentJSON, _ := json.Marshal(*req.Content)
		updates = append(updates, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, contentJSON)
		argIndex++
	}
	if req.AutoSend != nil {
		updates = append(updates, fmt.Sprintf("auto_send = $%d", argIndex))
		args = append(args, *req.AutoSend)
		argIndex++
	}
	if req.SendInterval != nil {
		updates = append(updates, fmt.Sprintf("send_interval = $%d", argIndex))
		args = append(args, *req.SendInterval)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetRoomRobotByID(ctx, tenantID, id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.room_robots SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update room robot: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrRoomRobotNotFound
	}

	return r.GetRoomRobotByID(ctx, tenantID, id)
}

// RemoveRobotFromRoom removes a robot from a room
func (r *RobotRepository) RemoveRobotFromRoom(ctx context.Context, tenantID, roomID, robotID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_robots WHERE room_id = $1 AND robot_id = $2`, schema)

	result, err := r.db.Pool().Exec(ctx, query, roomID, robotID)
	if err != nil {
		return fmt.Errorf("failed to remove robot from room: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomRobotNotFound
	}
	return nil
}

// RemoveRoomRobotByID removes a room robot by ID
func (r *RobotRepository) RemoveRoomRobotByID(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_robots WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove room robot: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomRobotNotFound
	}
	return nil
}

// ListRoomRobots lists robots in a room
func (r *RobotRepository) ListRoomRobots(ctx context.Context, tenantID, roomID string, filter *models.RoomRobotFilter) (*models.RoomRobotListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"rr.room_id = $1"}
	args := []interface{}{roomID}
	argIndex := 2

	if filter.RobotID != "" {
		conditions = append(conditions, fmt.Sprintf("rr.robot_id = $%d", argIndex))
		args = append(args, filter.RobotID)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_robots rr %s
	`, schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count room robots: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT rr.id, rr.room_id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content, rr.auto_send, rr.send_interval, rr.created_at
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		%s
		ORDER BY rr.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list room robots: %w", err)
	}
	defer rows.Close()

	roomRobots := []*models.RoomRobot{}
	for rows.Next() {
		roomRobot := &models.RoomRobot{}
		var nickname, avatar sql.NullString
		var contentJSON []byte

		err := rows.Scan(
			&roomRobot.ID, &roomRobot.RoomID, &roomRobot.RobotID,
			&nickname, &avatar, &contentJSON,
			&roomRobot.AutoSend, &roomRobot.SendInterval, &roomRobot.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan room robot: %w", err)
		}

		if nickname.Valid {
			roomRobot.Nickname = nickname.String
		}
		if avatar.Valid {
			roomRobot.Avatar = avatar.String
		}
		if len(contentJSON) > 0 {
			json.Unmarshal(contentJSON, &roomRobot.Content)
		}

		roomRobots = append(roomRobots, roomRobot)
	}

	return &models.RoomRobotListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    roomRobots,
	}, nil
}

// ListAllRoomRobots lists all robots in a room without pagination
func (r *RobotRepository) ListAllRoomRobots(ctx context.Context, tenantID, roomID string) ([]*models.RoomRobot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rr.id, rr.room_id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content, rr.auto_send, rr.send_interval, rr.created_at
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.room_id = $1
		ORDER BY rr.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to list all room robots: %w", err)
	}
	defer rows.Close()

	roomRobots := []*models.RoomRobot{}
	for rows.Next() {
		roomRobot := &models.RoomRobot{}
		var nickname, avatar sql.NullString
		var contentJSON []byte

		err := rows.Scan(
			&roomRobot.ID, &roomRobot.RoomID, &roomRobot.RobotID,
			&nickname, &avatar, &contentJSON,
			&roomRobot.AutoSend, &roomRobot.SendInterval, &roomRobot.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan room robot: %w", err)
		}

		if nickname.Valid {
			roomRobot.Nickname = nickname.String
		}
		if avatar.Valid {
			roomRobot.Avatar = avatar.String
		}
		if len(contentJSON) > 0 {
			json.Unmarshal(contentJSON, &roomRobot.Content)
		}

		roomRobots = append(roomRobots, roomRobot)
	}

	return roomRobots, nil
}

// GetAutoSendRobots gets all robots with auto-send enabled for a room
// Requirements 22.7: Get robots to start when live begins
func (r *RobotRepository) GetAutoSendRobots(ctx context.Context, tenantID, roomID string) ([]*models.RoomRobot, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT rr.id, rr.room_id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content, rr.auto_send, rr.send_interval, rr.created_at
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.room_id = $1 AND rr.auto_send = true
		ORDER BY rr.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get auto-send robots: %w", err)
	}
	defer rows.Close()

	roomRobots := []*models.RoomRobot{}
	for rows.Next() {
		roomRobot := &models.RoomRobot{}
		var nickname, avatar sql.NullString
		var contentJSON []byte

		err := rows.Scan(
			&roomRobot.ID, &roomRobot.RoomID, &roomRobot.RobotID,
			&nickname, &avatar, &contentJSON,
			&roomRobot.AutoSend, &roomRobot.SendInterval, &roomRobot.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan room robot: %w", err)
		}

		if nickname.Valid {
			roomRobot.Nickname = nickname.String
		}
		if avatar.Valid {
			roomRobot.Avatar = avatar.String
		}
		if len(contentJSON) > 0 {
			json.Unmarshal(contentJSON, &roomRobot.Content)
		}

		roomRobots = append(roomRobots, roomRobot)
	}

	return roomRobots, nil
}

// SetRoomRobotActive sets the is_active and auto_send status of a room robot
func (r *RobotRepository) SetRoomRobotActive(ctx context.Context, tenantID, roomID, robotID string, isActive bool) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.room_robots 
		SET is_active = $1, auto_send = $1, updated_at = NOW()
		WHERE room_id = $2 AND robot_id = $3
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, isActive, roomID, robotID)
	if err != nil {
		return fmt.Errorf("failed to update room robot active status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomRobotNotFound
	}

	return nil
}
