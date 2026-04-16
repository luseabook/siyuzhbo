package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

var miniProgramVersionPattern = regexp.MustCompile(`^[0-9A-Za-z._-]{1,64}$`)

var (
	ErrMiniProgramNotConfigured       = errors.New("MINIPROGRAM_NOT_CONFIGURED")
	ErrMiniProgramInvalidRequest      = errors.New("MINIPROGRAM_INVALID_REQUEST")
	ErrMiniProgramActionNotAllowed    = errors.New("MINIPROGRAM_ACTION_NOT_ALLOWED")
	ErrMiniProgramVersionNotUploaded  = errors.New("MINIPROGRAM_VERSION_NOT_UPLOADED")
	ErrMiniProgramMissingAuditID      = errors.New("MINIPROGRAM_MISSING_AUDIT_ID")
	ErrMiniProgramProviderUnavailable = errors.New("MINIPROGRAM_PROVIDER_UNAVAILABLE")
)

type MiniProgramReleaseRecord struct {
	ID           int64      `json:"id"`
	Version      string     `json:"version"`
	VersionDesc  string     `json:"version_desc"`
	RecordType   string     `json:"record_type"`
	Status       string     `json:"status"`
	AuditStatus  string     `json:"audit_status"`
	AuditID      string     `json:"audit_id"`
	AuditReason  string     `json:"audit_reason"`
	OperatorName string     `json:"operator_name"`
	Source       string     `json:"source"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at"`
}

type MiniProgramReleaseRecordList struct {
	Data    []MiniProgramReleaseRecord `json:"data"`
	Total   int64                      `json:"total"`
	Page    int                        `json:"page"`
	PerPage int                        `json:"per_page"`
}

type MiniProgramReleaseActionRequest struct {
	Version      string `json:"version"`
	VersionDesc  string `json:"version_desc"`
	OperatorName string `json:"operator_name"`
	AuditID      string `json:"audit_id"`
	AuditReason  string `json:"audit_reason"`
}

type MiniProgramAuditStatus struct {
	AppStatus          string `json:"app_status"`
	AuditStatus        string `json:"audit_status"`
	AuditID            string `json:"audit_id"`
	AuditReason        string `json:"audit_reason"`
	CurrentVersion     string `json:"current_version"`
	CurrentVersionDesc string `json:"current_version_desc"`
	CanUpload          bool   `json:"can_upload"`
	CanSubmitAudit     bool   `json:"can_submit_audit"`
	CanRelease         bool   `json:"can_release"`
}

type MiniProgramProviderUploadRequest struct {
	Version      string
	VersionDesc  string
	OperatorName string
}

type MiniProgramProviderSubmitAuditRequest struct {
	Version      string
	VersionDesc  string
	OperatorName string
	AuditID      string
	AuditReason  string
}

type MiniProgramProviderReleaseRequest struct {
	Version      string
	VersionDesc  string
	OperatorName string
	AuditID      string
}

type MiniProgramProviderUploadResult struct {
	ProviderStatus string
}

type MiniProgramProviderSubmitAuditResult struct {
	AuditID     string
	AuditStatus string
	AuditReason string
}

type MiniProgramProviderReleaseResult struct {
	ReleaseStatus string
}

type MiniProgramProviderAuditStatusResult struct {
	AuditID     string
	AuditStatus string
	AuditReason string
}

type MiniProgramReleaseProvider interface {
	UploadExperience(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderUploadRequest) (*MiniProgramProviderUploadResult, error)
	SubmitAudit(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderSubmitAuditRequest) (*MiniProgramProviderSubmitAuditResult, error)
	Release(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderReleaseRequest) (*MiniProgramProviderReleaseResult, error)
	GetAuditStatus(ctx context.Context, tenantSchema string, app *MiniProgramApp, auditID string) (*MiniProgramProviderAuditStatusResult, error)
}

type StubMiniProgramReleaseProvider struct{}

func NewStubMiniProgramReleaseProvider() *StubMiniProgramReleaseProvider {
	return &StubMiniProgramReleaseProvider{}
}

func (p *StubMiniProgramReleaseProvider) UploadExperience(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderUploadRequest) (*MiniProgramProviderUploadResult, error) {
	_ = ctx
	_ = tenantSchema
	if app == nil || strings.TrimSpace(app.AppID) == "" || req == nil {
		return nil, fmt.Errorf("%w: 缺少应用标识或请求参数", ErrMiniProgramProviderUnavailable)
	}
	return &MiniProgramProviderUploadResult{ProviderStatus: "uploaded"}, nil
}

func (p *StubMiniProgramReleaseProvider) SubmitAudit(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderSubmitAuditRequest) (*MiniProgramProviderSubmitAuditResult, error) {
	_ = ctx
	_ = tenantSchema
	if app == nil || strings.TrimSpace(app.AppID) == "" || req == nil {
		return nil, fmt.Errorf("%w: 缺少应用标识或请求参数", ErrMiniProgramProviderUnavailable)
	}

	auditID := strings.TrimSpace(req.AuditID)
	if auditID == "" {
		auditID = buildAuditID(time.Now())
	}

	return &MiniProgramProviderSubmitAuditResult{
		AuditID:     auditID,
		AuditStatus: "auditing",
		AuditReason: strings.TrimSpace(req.AuditReason),
	}, nil
}

func (p *StubMiniProgramReleaseProvider) Release(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderReleaseRequest) (*MiniProgramProviderReleaseResult, error) {
	_ = ctx
	_ = tenantSchema
	if app == nil || strings.TrimSpace(app.AppID) == "" || req == nil {
		return nil, fmt.Errorf("%w: 缺少应用标识或请求参数", ErrMiniProgramProviderUnavailable)
	}
	if strings.TrimSpace(req.AuditID) == "" {
		return nil, fmt.Errorf("%w: 缺少审核单号", ErrMiniProgramProviderUnavailable)
	}
	return &MiniProgramProviderReleaseResult{ReleaseStatus: "released"}, nil
}

func (p *StubMiniProgramReleaseProvider) GetAuditStatus(ctx context.Context, tenantSchema string, app *MiniProgramApp, auditID string) (*MiniProgramProviderAuditStatusResult, error) {
	_ = ctx
	_ = tenantSchema
	if app == nil || strings.TrimSpace(app.AppID) == "" {
		return nil, fmt.Errorf("%w: 缺少应用标识", ErrMiniProgramProviderUnavailable)
	}
	if strings.TrimSpace(auditID) == "" {
		return &MiniProgramProviderAuditStatusResult{}, nil
	}
	return &MiniProgramProviderAuditStatusResult{
		AuditID:     strings.TrimSpace(auditID),
		AuditStatus: "auditing",
	}, nil
}

type MiniProgramReleaseService struct {
	db       *database.PostgresPool
	log      *logger.Logger
	appSvc   *MiniProgramAppService
	provider MiniProgramReleaseProvider
}

func NewMiniProgramReleaseService(db *database.PostgresPool, log *logger.Logger) *MiniProgramReleaseService {
	return NewMiniProgramReleaseServiceWithProvider(db, log, NewStubMiniProgramReleaseProvider())
}

func NewMiniProgramReleaseServiceWithProvider(db *database.PostgresPool, log *logger.Logger, provider MiniProgramReleaseProvider) *MiniProgramReleaseService {
	if provider == nil {
		provider = NewStubMiniProgramReleaseProvider()
	}
	return &MiniProgramReleaseService{
		db:       db,
		log:      log,
		appSvc:   NewMiniProgramAppService(db, log),
		provider: provider,
	}
}

func (s *MiniProgramReleaseService) ensureTable(ctx context.Context, tenantSchema string) error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.tenant_miniprogram_release_records (
			id BIGSERIAL PRIMARY KEY,
			version VARCHAR(64) NOT NULL DEFAULT '',
			version_desc TEXT NOT NULL DEFAULT '',
			record_type VARCHAR(32) NOT NULL DEFAULT 'release',
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			audit_status VARCHAR(32) NOT NULL DEFAULT '',
			audit_id VARCHAR(64) NOT NULL DEFAULT '',
			audit_reason TEXT NOT NULL DEFAULT '',
			operator_name VARCHAR(64) NOT NULL DEFAULT '',
			source VARCHAR(32) NOT NULL DEFAULT 'manual',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ NULL
		)
	`, tenantSchema)

	_, err := s.db.Pool().Exec(ctx, query)
	return err
}

func (s *MiniProgramReleaseService) ListVersionHistory(ctx context.Context, tenantSchema string, page, perPage int) (*MiniProgramReleaseRecordList, error) {
	return s.listRecords(ctx, tenantSchema, "version", page, perPage)
}

func (s *MiniProgramReleaseService) ListPublishRecords(ctx context.Context, tenantSchema string, page, perPage int) (*MiniProgramReleaseRecordList, error) {
	return s.listRecords(ctx, tenantSchema, "release", page, perPage)
}

func (s *MiniProgramReleaseService) UploadExperience(ctx context.Context, tenantSchema string, req *MiniProgramReleaseActionRequest) (*MiniProgramReleaseRecord, error) {
	app, err := s.requireConfiguredApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if err := validateActionRequest("upload", req); err != nil {
		return nil, err
	}
	if !canUploadFromStatus(app.Status) {
		return nil, fmt.Errorf("%w: 当前状态不允许上传体验版: %s", ErrMiniProgramActionNotAllowed, app.Status)
	}

	now := time.Now()
	version := firstNonEmpty(req.Version, app.CurrentVersion, buildDraftVersion(now))
	versionDesc := firstNonEmpty(req.VersionDesc, app.CurrentVersionDesc, "体验版上传")
	operatorName := firstNonEmpty(req.OperatorName, "系统")

	if _, err := s.provider.UploadExperience(ctx, tenantSchema, app, &MiniProgramProviderUploadRequest{
		Version:      version,
		VersionDesc:  versionDesc,
		OperatorName: operatorName,
	}); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMiniProgramProviderUnavailable, err)
	}

	record, err := s.insertRecord(ctx, tenantSchema, &MiniProgramReleaseRecord{
		Version:      version,
		VersionDesc:  versionDesc,
		RecordType:   "version",
		Status:       "success",
		AuditStatus:  "pending",
		OperatorName: operatorName,
		Source:       "manual",
		CreatedAt:    now,
		CompletedAt:  &now,
	})
	if err != nil {
		return nil, err
	}

	app.Status = "uploaded"
	app.CurrentVersion = version
	app.CurrentVersionDesc = versionDesc
	app.LastAuditStatus = "pending"
	app.LastAuditReason = ""
	app.LastAuditID = ""
	app.LastUploadedAt = &now
	if err := s.appSvc.SaveApp(ctx, tenantSchema, app); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *MiniProgramReleaseService) SubmitAudit(ctx context.Context, tenantSchema string, req *MiniProgramReleaseActionRequest) (*MiniProgramReleaseRecord, error) {
	app, err := s.requireConfiguredApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if err := validateActionRequest("audit", req); err != nil {
		return nil, err
	}
	if !canSubmitAuditFromStatus(app.Status) {
		return nil, fmt.Errorf("%w: 当前状态不允许提交审核: %s", ErrMiniProgramActionNotAllowed, app.Status)
	}
	if app.CurrentVersion == "" {
		return nil, fmt.Errorf("%w: 请先上传体验版", ErrMiniProgramVersionNotUploaded)
	}

	now := time.Now()
	auditID := firstNonEmpty(req.AuditID, buildAuditID(now))
	version := firstNonEmpty(req.Version, app.CurrentVersion)
	versionDesc := firstNonEmpty(req.VersionDesc, app.CurrentVersionDesc)
	operatorName := firstNonEmpty(req.OperatorName, "系统")
	auditReason := strings.TrimSpace(req.AuditReason)

	providerResult, err := s.provider.SubmitAudit(ctx, tenantSchema, app, &MiniProgramProviderSubmitAuditRequest{
		Version:      version,
		VersionDesc:  versionDesc,
		OperatorName: operatorName,
		AuditID:      auditID,
		AuditReason:  auditReason,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMiniProgramProviderUnavailable, err)
	}

	if providerResult != nil {
		auditID = firstNonEmpty(providerResult.AuditID, auditID)
		auditReason = firstNonEmpty(providerResult.AuditReason, auditReason)
	}
	if strings.TrimSpace(auditID) == "" {
		return nil, fmt.Errorf("%w: 提交审核后未获取到审核单号", ErrMiniProgramProviderUnavailable)
	}

	record, err := s.insertRecord(ctx, tenantSchema, &MiniProgramReleaseRecord{
		Version:      version,
		VersionDesc:  versionDesc,
		RecordType:   "release",
		Status:       "processing",
		AuditStatus:  firstNonEmpty(providerAuditStatus(providerResult), "auditing"),
		AuditID:      auditID,
		AuditReason:  auditReason,
		OperatorName: operatorName,
		Source:       "manual",
		CreatedAt:    now,
	})
	if err != nil {
		return nil, err
	}

	app.Status = "auditing"
	app.CurrentVersion = version
	app.CurrentVersionDesc = versionDesc
	app.LastAuditStatus = firstNonEmpty(providerAuditStatus(providerResult), "auditing")
	app.LastAuditID = auditID
	app.LastAuditReason = auditReason
	if err := s.appSvc.SaveApp(ctx, tenantSchema, app); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *MiniProgramReleaseService) Release(ctx context.Context, tenantSchema string, req *MiniProgramReleaseActionRequest) (*MiniProgramReleaseRecord, error) {
	app, err := s.requireConfiguredApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if err := validateActionRequest("release", req); err != nil {
		return nil, err
	}
	if !canReleaseFromStatus(app.Status) {
		return nil, fmt.Errorf("%w: 当前状态不允许发布上线: %s", ErrMiniProgramActionNotAllowed, app.Status)
	}
	if app.CurrentVersion == "" {
		return nil, fmt.Errorf("%w: 请先上传体验版", ErrMiniProgramVersionNotUploaded)
	}
	if strings.TrimSpace(app.LastAuditID) == "" {
		return nil, fmt.Errorf("%w: 缺少审核单号，无法发布", ErrMiniProgramMissingAuditID)
	}

	now := time.Now()
	version := firstNonEmpty(req.Version, app.CurrentVersion)
	versionDesc := firstNonEmpty(req.VersionDesc, app.CurrentVersionDesc)
	operatorName := firstNonEmpty(req.OperatorName, "系统")
	auditID := firstNonEmpty(req.AuditID, app.LastAuditID)
	auditReason := strings.TrimSpace(req.AuditReason)

	if _, err := s.provider.Release(ctx, tenantSchema, app, &MiniProgramProviderReleaseRequest{
		Version:      version,
		VersionDesc:  versionDesc,
		OperatorName: operatorName,
		AuditID:      auditID,
	}); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMiniProgramProviderUnavailable, err)
	}

	record, err := s.insertRecord(ctx, tenantSchema, &MiniProgramReleaseRecord{
		Version:      version,
		VersionDesc:  versionDesc,
		RecordType:   "release",
		Status:       "success",
		AuditStatus:  "approved",
		AuditID:      auditID,
		AuditReason:  auditReason,
		OperatorName: operatorName,
		Source:       "manual",
		CreatedAt:    now,
		CompletedAt:  &now,
	})
	if err != nil {
		return nil, err
	}

	app.Status = "released"
	app.CurrentVersion = version
	app.CurrentVersionDesc = versionDesc
	app.LastAuditStatus = "approved"
	app.LastAuditID = auditID
	app.LastAuditReason = auditReason
	app.LastReleasedAt = &now
	if err := s.appSvc.SaveApp(ctx, tenantSchema, app); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *MiniProgramReleaseService) GetAuditStatus(ctx context.Context, tenantSchema, auditID string) (*MiniProgramAuditStatus, error) {
	app, err := s.requireConfiguredApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	status := &MiniProgramAuditStatus{
		AppStatus:          app.Status,
		AuditStatus:        app.LastAuditStatus,
		AuditID:            app.LastAuditID,
		AuditReason:        app.LastAuditReason,
		CurrentVersion:     app.CurrentVersion,
		CurrentVersionDesc: app.CurrentVersionDesc,
		CanUpload:          canUploadFromStatus(app.Status),
		CanSubmitAudit:     canSubmitAuditFromStatus(app.Status),
		CanRelease:         canReleaseFromStatus(app.Status) && strings.TrimSpace(app.LastAuditID) != "",
	}

	targetAuditID := strings.TrimSpace(firstNonEmpty(auditID, app.LastAuditID))
	if targetAuditID == "" {
		return status, nil
	}

	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT audit_status, audit_id, audit_reason
		FROM %s.tenant_miniprogram_release_records
		WHERE record_type = 'release' AND audit_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`, tenantSchema)

	var latestStatus, latestAuditID, latestReason string
	if err := s.db.Pool().QueryRow(ctx, query, targetAuditID).Scan(&latestStatus, &latestAuditID, &latestReason); err == nil {
		status.AuditStatus = firstNonEmpty(latestStatus, status.AuditStatus)
		status.AuditID = firstNonEmpty(latestAuditID, status.AuditID)
		status.AuditReason = firstNonEmpty(latestReason, status.AuditReason)
	}

	providerStatus, err := s.provider.GetAuditStatus(ctx, tenantSchema, app, targetAuditID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMiniProgramProviderUnavailable, err)
	}
	if providerStatus != nil {
		status.AuditStatus = firstNonEmpty(providerStatus.AuditStatus, status.AuditStatus)
		status.AuditID = firstNonEmpty(providerStatus.AuditID, status.AuditID)
		status.AuditReason = firstNonEmpty(providerStatus.AuditReason, status.AuditReason)
	}
	status.CanRelease = canReleaseFromStatus(status.AppStatus) && strings.TrimSpace(status.AuditID) != ""

	return status, nil
}

func (s *MiniProgramReleaseService) listRecords(ctx context.Context, tenantSchema string, recordType string, page, perPage int) (*MiniProgramReleaseRecordList, error) {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return nil, err
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	countQuery := fmt.Sprintf(`
		SELECT COUNT(1)
		FROM %s.tenant_miniprogram_release_records
		WHERE record_type = $1
	`, tenantSchema)

	var total int64
	if err := s.db.Pool().QueryRow(ctx, countQuery, recordType).Scan(&total); err != nil {
		return nil, err
	}

	offset := (page - 1) * perPage
	listQuery := fmt.Sprintf(`
		SELECT id, version, version_desc, record_type, status, audit_status,
			audit_id, audit_reason, operator_name, source, created_at, completed_at
		FROM %s.tenant_miniprogram_release_records
		WHERE record_type = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, tenantSchema)

	rows, err := s.db.Pool().Query(ctx, listQuery, recordType, perPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]MiniProgramReleaseRecord, 0)
	for rows.Next() {
		var item MiniProgramReleaseRecord
		if err := rows.Scan(
			&item.ID,
			&item.Version,
			&item.VersionDesc,
			&item.RecordType,
			&item.Status,
			&item.AuditStatus,
			&item.AuditID,
			&item.AuditReason,
			&item.OperatorName,
			&item.Source,
			&item.CreatedAt,
			&item.CompletedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &MiniProgramReleaseRecordList{
		Data:    items,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	}, nil
}

func (s *MiniProgramReleaseService) requireConfiguredApp(ctx context.Context, tenantSchema string) (*MiniProgramApp, error) {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return nil, err
	}

	app, err := s.appSvc.GetApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if app == nil || strings.TrimSpace(app.AppID) == "" {
		return nil, fmt.Errorf("%w: 请先完成小程序应用配置", ErrMiniProgramNotConfigured)
	}

	effectiveAppID, effectiveAppSecret, err := s.appSvc.GetEffectiveConfig(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(effectiveAppID) != "" {
		app.AppID = strings.TrimSpace(effectiveAppID)
	}
	if strings.TrimSpace(effectiveAppSecret) != "" {
		app.AppSecret = strings.TrimSpace(effectiveAppSecret)
	}
	return app, nil
}

func (s *MiniProgramReleaseService) insertRecord(ctx context.Context, tenantSchema string, record *MiniProgramReleaseRecord) (*MiniProgramReleaseRecord, error) {
	if err := s.ensureTable(ctx, tenantSchema); err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.tenant_miniprogram_release_records (
			version, version_desc, record_type, status, audit_status,
			audit_id, audit_reason, operator_name, source, created_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11
		)
		RETURNING id
	`, tenantSchema)

	createdAt := record.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	result := *record
	result.CreatedAt = createdAt
	if err := s.db.Pool().QueryRow(
		ctx,
		query,
		result.Version,
		result.VersionDesc,
		result.RecordType,
		result.Status,
		result.AuditStatus,
		result.AuditID,
		result.AuditReason,
		result.OperatorName,
		result.Source,
		result.CreatedAt,
		result.CompletedAt,
	).Scan(&result.ID); err != nil {
		return nil, err
	}

	return &result, nil
}

func validateActionRequest(action string, req *MiniProgramReleaseActionRequest) error {
	if req == nil {
		return fmt.Errorf("%w: 请求参数不能为空", ErrMiniProgramInvalidRequest)
	}

	version := strings.TrimSpace(req.Version)
	if version != "" && !miniProgramVersionPattern.MatchString(version) {
		return fmt.Errorf("%w: 版本号格式不正确，仅支持字母、数字、点、下划线、中划线，且长度不超过64", ErrMiniProgramInvalidRequest)
	}

	if len([]rune(strings.TrimSpace(req.OperatorName))) > 64 {
		return fmt.Errorf("%w: 操作人长度不能超过64", ErrMiniProgramInvalidRequest)
	}
	if len([]rune(strings.TrimSpace(req.VersionDesc))) > 200 {
		return fmt.Errorf("%w: 版本说明长度不能超过200", ErrMiniProgramInvalidRequest)
	}
	if len([]rune(strings.TrimSpace(req.AuditReason))) > 500 {
		return fmt.Errorf("%w: 审核说明长度不能超过500", ErrMiniProgramInvalidRequest)
	}

	if action == "release" && strings.TrimSpace(req.AuditID) != "" && len(strings.TrimSpace(req.AuditID)) > 64 {
		return fmt.Errorf("%w: 审核单号长度不能超过64", ErrMiniProgramInvalidRequest)
	}

	return nil
}

func canUploadFromStatus(status string) bool {
	switch status {
	case "configured", "uploaded", "released", "audit_rejected":
		return true
	default:
		return false
	}
}

func canSubmitAuditFromStatus(status string) bool {
	return status == "uploaded"
}

func canReleaseFromStatus(status string) bool {
	return status == "auditing"
}

func buildDraftVersion(now time.Time) string {
	return now.Format("20060102.150405")
}

func buildAuditID(now time.Time) string {
	return "AUDIT-" + now.Format("20060102150405")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func providerAuditStatus(result *MiniProgramProviderSubmitAuditResult) string {
	if result == nil {
		return ""
	}
	return strings.TrimSpace(result.AuditStatus)
}
