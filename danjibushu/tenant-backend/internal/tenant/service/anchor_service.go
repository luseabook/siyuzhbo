package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// Anchor represents an anchor (live streamer)
type Anchor struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Avatar      string    `json:"avatar" db:"avatar"`
	Phone       string    `json:"phone" db:"phone"`
	Description string    `json:"description" db:"description"`
	Status      string    `json:"status" db:"status"` // active/disabled
	LiveCount   int       `json:"live_count" db:"live_count"`
	TotalViews  int       `json:"total_views" db:"total_views"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CreateAnchorRequest represents request to create an anchor
type CreateAnchorRequest struct {
	Name        string `json:"name" validate:"required"`
	Avatar      string `json:"avatar"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
}

// UpdateAnchorRequest represents request to update an anchor
type UpdateAnchorRequest struct {
	Name        string `json:"name"`
	Avatar      string `json:"avatar"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// AnchorService handles anchor business logic
type AnchorService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewAnchorService creates a new anchor service
func NewAnchorService(db *database.PostgresPool, log *logger.Logger) *AnchorService {
	return &AnchorService{db: db, log: log}
}

// ListAll returns all active anchors (for dropdown selection)
func (s *AnchorService) ListAll(ctx context.Context, tenantSchema string) ([]Anchor, error) {
	query := fmt.Sprintf(`
		SELECT a.id, a.name, a.avatar, a.phone, a.description, a.status,
		       0 as live_count, 0 as total_views,
		       a.created_at, a.updated_at
		FROM %s.anchors a
		WHERE a.status = 'active'
		ORDER BY a.name ASC
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query anchors: %w", err)
	}
	defer rows.Close()

	var anchors []Anchor
	for rows.Next() {
		var a Anchor
		err := rows.Scan(
			&a.ID, &a.Name, &a.Avatar, &a.Phone, &a.Description, &a.Status,
			&a.LiveCount, &a.TotalViews, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan anchor: %w", err)
		}
		anchors = append(anchors, a)
	}

	return anchors, nil
}

// List returns a paginated list of anchors
func (s *AnchorService) List(ctx context.Context, tenantSchema string, page, pageSize int, keyword string) ([]Anchor, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	baseQuery := fmt.Sprintf(`
		SELECT a.id, a.name, a.avatar, a.phone, a.description, a.status,
		       COALESCE((SELECT COUNT(*) FROM %s.live_rooms WHERE anchor_id = a.id), 0) as live_count,
		       COALESCE((SELECT SUM(view_count) FROM %s.live_rooms WHERE anchor_id = a.id), 0) as total_views,
		       a.created_at, a.updated_at
		FROM %s.anchors a
		WHERE 1=1
	`, tenantSchema, tenantSchema, tenantSchema)

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.anchors WHERE 1=1`, tenantSchema)

	args := []interface{}{}
	argIndex := 1

	if keyword != "" {
		baseQuery += fmt.Sprintf(" AND (a.name ILIKE $%d OR a.phone ILIKE $%d)", argIndex, argIndex)
		countQuery += fmt.Sprintf(" AND (name ILIKE $%d OR phone ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}

	// Get total count
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count anchors: %w", err)
	}

	// Add pagination
	offset := (page - 1) * pageSize
	baseQuery += fmt.Sprintf(" ORDER BY a.created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	// Execute query
	rows, err := s.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query anchors: %w", err)
	}
	defer rows.Close()

	var anchors []Anchor
	for rows.Next() {
		var a Anchor
		err := rows.Scan(
			&a.ID, &a.Name, &a.Avatar, &a.Phone, &a.Description, &a.Status,
			&a.LiveCount, &a.TotalViews, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan anchor: %w", err)
		}
		anchors = append(anchors, a)
	}

	return anchors, total, nil
}

// GetByID returns an anchor by ID
func (s *AnchorService) GetByID(ctx context.Context, tenantSchema string, id string) (*Anchor, error) {
	query := fmt.Sprintf(`
		SELECT a.id, a.name, a.avatar, a.phone, a.description, a.status,
		       COALESCE((SELECT COUNT(*) FROM %s.live_rooms WHERE anchor_id = a.id), 0) as live_count,
		       COALESCE((SELECT SUM(view_count) FROM %s.live_rooms WHERE anchor_id = a.id), 0) as total_views,
		       a.created_at, a.updated_at
		FROM %s.anchors a
		WHERE a.id = $1
	`, tenantSchema, tenantSchema, tenantSchema)

	var a Anchor
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(
		&a.ID, &a.Name, &a.Avatar, &a.Phone, &a.Description, &a.Status,
		&a.LiveCount, &a.TotalViews, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get anchor: %w", err)
	}

	return &a, nil
}

// Create creates a new anchor
func (s *AnchorService) Create(ctx context.Context, tenantSchema string, req CreateAnchorRequest) (*Anchor, error) {
	query := fmt.Sprintf(`
		INSERT INTO %s.anchors (id, name, avatar, phone, description, status, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, 'active', NOW(), NOW())
		RETURNING id, created_at, updated_at
	`, tenantSchema)

	var a Anchor
	a.Name = req.Name
	a.Avatar = req.Avatar
	a.Phone = req.Phone
	a.Description = req.Description
	a.Status = "active"

	err := s.db.Pool().QueryRow(ctx, query, req.Name, req.Avatar, req.Phone, req.Description).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create anchor: %w", err)
	}

	return &a, nil
}

// Update updates an anchor
func (s *AnchorService) Update(ctx context.Context, tenantSchema string, id string, req UpdateAnchorRequest) error {
	query := fmt.Sprintf(`
		UPDATE %s.anchors SET
			name = COALESCE(NULLIF($2, ''), name),
			avatar = COALESCE(NULLIF($3, ''), avatar),
			phone = COALESCE(NULLIF($4, ''), phone),
			description = COALESCE(NULLIF($5, ''), description),
			status = COALESCE(NULLIF($6, ''), status),
			updated_at = NOW()
		WHERE id = $1
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id, req.Name, req.Avatar, req.Phone, req.Description, req.Status)
	if err != nil {
		return fmt.Errorf("failed to update anchor: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("anchor not found")
	}

	return nil
}

// Delete deletes an anchor
func (s *AnchorService) Delete(ctx context.Context, tenantSchema string, id string) error {
	// Check if anchor has live rooms
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.live_rooms WHERE anchor_id = $1`, tenantSchema)
	var count int
	err := s.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check anchor usage: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("cannot delete anchor with %d live rooms", count)
	}

	query := fmt.Sprintf(`DELETE FROM %s.anchors WHERE id = $1`, tenantSchema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete anchor: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("anchor not found")
	}

	return nil
}


// AnchorLiveRoom represents a live room associated with an anchor
type AnchorLiveRoom struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Cover     string     `json:"cover"`
	Status    string     `json:"status"`
	ViewCount int        `json:"view_count"`
	StartedAt *time.Time `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// GetLiveRooms returns live rooms for an anchor
func (s *AnchorService) GetLiveRooms(ctx context.Context, tenantSchema string, anchorID string) ([]AnchorLiveRoom, error) {
	query := fmt.Sprintf(`
		SELECT id, name, COALESCE(cover, ''), status, COALESCE(view_count, 0), 
		       started_at, ended_at, created_at
		FROM %s.live_rooms
		WHERE anchor_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, query, anchorID)
	if err != nil {
		return nil, fmt.Errorf("failed to query live rooms: %w", err)
	}
	defer rows.Close()

	var rooms []AnchorLiveRoom
	for rows.Next() {
		var r AnchorLiveRoom
		err := rows.Scan(&r.ID, &r.Name, &r.Cover, &r.Status, &r.ViewCount, &r.StartedAt, &r.EndedAt, &r.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan live room: %w", err)
		}
		rooms = append(rooms, r)
	}

	return rooms, nil
}
