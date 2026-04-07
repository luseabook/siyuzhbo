package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// ============================================================
// 万能表单
// ============================================================

type FormTemplate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SchemaJSON  string    `json:"schema_json"` // JSONB
	Status      string    `json:"status"`
	SubmitCount int       `json:"submit_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateFormTemplateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SchemaJSON  string `json:"schema_json"`
}

type UpdateFormTemplateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SchemaJSON  string `json:"schema_json"`
	Status      string `json:"status"`
}

type FormSubmission struct {
	ID         string    `json:"id"`
	TemplateID string    `json:"template_id"`
	UserID     string    `json:"user_id"`
	Data       string    `json:"data"` // JSONB
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	Nickname   string    `json:"nickname,omitempty"`
}

type FormService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewFormService(db *database.PostgresPool, log *logger.Logger) *FormService {
	return &FormService{db: db, log: log}
}

// ==================== 模板管理 ====================

func (s *FormService) ListTemplates(ctx context.Context, schema string, page, pageSize int) ([]FormTemplate, int, error) {
	if page <= 0 { page = 1 }
	if pageSize <= 0 { pageSize = 20 }

	var total int
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.form_templates`, schema)).Scan(&total)

	offset := (page - 1) * pageSize
	q := fmt.Sprintf(`
		SELECT id, name, COALESCE(description,''), COALESCE(schema_json::text,'[]'), status, submit_count, created_at
		FROM %s.form_templates ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, schema)
	rows, err := s.db.Pool().Query(ctx, q, pageSize, offset)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	items := make([]FormTemplate, 0)
	for rows.Next() {
		var t FormTemplate
		rows.Scan(&t.ID, &t.Name, &t.Description, &t.SchemaJSON, &t.Status, &t.SubmitCount, &t.CreatedAt)
		items = append(items, t)
	}
	return items, total, nil
}

func (s *FormService) CreateTemplate(ctx context.Context, schema string, req CreateFormTemplateRequest) (*FormTemplate, error) {
	id := uuid.New().String()
	if req.SchemaJSON == "" { req.SchemaJSON = "[]" }
	q := fmt.Sprintf(`
		INSERT INTO %s.form_templates (id, name, description, schema_json, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4::jsonb,'active',NOW(),NOW())
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q, id, req.Name, req.Description, req.SchemaJSON)
	if err != nil { return nil, err }
	return &FormTemplate{ID: id, Name: req.Name}, nil
}

func (s *FormService) UpdateTemplate(ctx context.Context, schema, id string, req UpdateFormTemplateRequest) error {
	if req.SchemaJSON == "" { req.SchemaJSON = "[]" }
	q := fmt.Sprintf(`
		UPDATE %s.form_templates SET name=$1, description=$2, schema_json=$3::jsonb, status=$4, updated_at=NOW()
		WHERE id=$5
	`, schema)
	_, err := s.db.Pool().Exec(ctx, q, req.Name, req.Description, req.SchemaJSON, req.Status, id)
	return err
}

func (s *FormService) DeleteTemplate(ctx context.Context, schema, id string) error {
	s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.form_submissions WHERE template_id=$1`, schema), id)
	_, err := s.db.Pool().Exec(ctx, fmt.Sprintf(`DELETE FROM %s.form_templates WHERE id=$1`, schema), id)
	return err
}

// ==================== 提交数据 ====================

func (s *FormService) ListSubmissions(ctx context.Context, schema, templateID string, page, pageSize int) ([]FormSubmission, int, error) {
	if page <= 0 { page = 1 }
	if pageSize <= 0 { pageSize = 20 }

	var total int
	s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s.form_submissions WHERE template_id=$1`, schema), templateID).Scan(&total)

	offset := (page - 1) * pageSize
	q := fmt.Sprintf(`
		SELECT s.id, s.template_id, COALESCE(s.user_id,''), COALESCE(s.data::text,'{}'), s.status, s.created_at,
		       COALESCE(m.nickname,'')
		FROM %s.form_submissions s
		LEFT JOIN %s.members m ON s.user_id = m.id
		WHERE s.template_id=$1 ORDER BY s.created_at DESC LIMIT $2 OFFSET $3
	`, schema, schema)
	rows, err := s.db.Pool().Query(ctx, q, templateID, pageSize, offset)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	items := make([]FormSubmission, 0)
	for rows.Next() {
		var sub FormSubmission
		rows.Scan(&sub.ID, &sub.TemplateID, &sub.UserID, &sub.Data, &sub.Status, &sub.CreatedAt, &sub.Nickname)
		items = append(items, sub)
	}
	return items, total, nil
}
