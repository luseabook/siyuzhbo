package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/wechat"
)

type WechatMiniProgramReleaseProvider struct {
	newClient     func(appID, appSecret string) *wechat.MiniProgramClient
	shopConfigSvc *ShopConfigService
}

const defaultMiniProgramTemplateID int64 = 1

func NewWechatMiniProgramReleaseProvider(db *database.PostgresPool, log *logger.Logger) *WechatMiniProgramReleaseProvider {
	return &WechatMiniProgramReleaseProvider{
		newClient:     wechat.NewMiniProgramClient,
		shopConfigSvc: NewShopConfigService(db, log),
	}
}

func (p *WechatMiniProgramReleaseProvider) UploadExperience(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderUploadRequest) (*MiniProgramProviderUploadResult, error) {
	_ = ctx
	_ = tenantSchema
	appID, appSecret, err := p.resolveConfig(app)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("%w: 上传请求不能为空", ErrMiniProgramProviderUnavailable)
	}
	accessToken, err := p.getAccessToken(appID, appSecret)
	if err != nil {
		return nil, err
	}
	client := p.newClient(appID, appSecret)
	_, err = client.CommitCode(accessToken, &wechat.CommitCodeRequest{
		TemplateID:  defaultMiniProgramTemplateID,
		ExtJSON:     buildCommitExtJSON(tenantSchema),
		UserVersion: strings.TrimSpace(req.Version),
		UserDesc:    strings.TrimSpace(req.VersionDesc),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: 提交代码失败: %v", ErrMiniProgramProviderUnavailable, err)
	}
	return &MiniProgramProviderUploadResult{ProviderStatus: "uploaded"}, nil
}

func (p *WechatMiniProgramReleaseProvider) SubmitAudit(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderSubmitAuditRequest) (*MiniProgramProviderSubmitAuditResult, error) {
	_ = ctx
	appID, appSecret, err := p.resolveConfig(app)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("%w: 审核请求不能为空", ErrMiniProgramProviderUnavailable)
	}
	accessToken, err := p.getAccessToken(appID, appSecret)
	if err != nil {
		return nil, err
	}

	client := p.newClient(appID, appSecret)
	itemList, err := p.buildAuditItemList(ctx, tenantSchema, req.Version, req.VersionDesc)
	if err != nil {
		return nil, fmt.Errorf("%w: 构建审核参数失败: %v", ErrMiniProgramProviderUnavailable, err)
	}

	resp, err := client.SubmitAudit(accessToken, &wechat.SubmitAuditRequest{
		ItemList:    itemList,
		VersionDesc: strings.TrimSpace(req.VersionDesc),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: 提交审核失败: %v", ErrMiniProgramProviderUnavailable, err)
	}
	auditID := strings.TrimSpace(req.AuditID)
	if resp != nil && resp.AuditID > 0 {
		auditID = fmt.Sprintf("%d", resp.AuditID)
	}
	if auditID == "" {
		auditID = fmt.Sprintf("%d", time.Now().Unix())
	}
	return &MiniProgramProviderSubmitAuditResult{
		AuditID:     auditID,
		AuditStatus: "auditing",
		AuditReason: strings.TrimSpace(req.AuditReason),
	}, nil
}

func (p *WechatMiniProgramReleaseProvider) Release(ctx context.Context, tenantSchema string, app *MiniProgramApp, req *MiniProgramProviderReleaseRequest) (*MiniProgramProviderReleaseResult, error) {
	_ = ctx
	_ = tenantSchema
	appID, appSecret, err := p.resolveConfig(app)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("%w: 发布请求不能为空", ErrMiniProgramProviderUnavailable)
	}
	if strings.TrimSpace(req.AuditID) == "" {
		return nil, fmt.Errorf("%w: 审核单号不能为空", ErrMiniProgramProviderUnavailable)
	}
	accessToken, err := p.getAccessToken(appID, appSecret)
	if err != nil {
		return nil, err
	}
	client := p.newClient(appID, appSecret)
	if _, err := client.Release(accessToken); err != nil {
		return nil, fmt.Errorf("%w: 发布上线失败: %v", ErrMiniProgramProviderUnavailable, err)
	}
	return &MiniProgramProviderReleaseResult{ReleaseStatus: "released"}, nil
}

func (p *WechatMiniProgramReleaseProvider) GetAuditStatus(ctx context.Context, tenantSchema string, app *MiniProgramApp, auditID string) (*MiniProgramProviderAuditStatusResult, error) {
	_ = ctx
	_ = tenantSchema
	appID, appSecret, err := p.resolveConfig(app)
	if err != nil {
		return nil, err
	}
	auditID = strings.TrimSpace(auditID)
	if auditID == "" {
		return &MiniProgramProviderAuditStatusResult{}, nil
	}
	accessToken, err := p.getAccessToken(appID, appSecret)
	if err != nil {
		return nil, err
	}
	client := p.newClient(appID, appSecret)
	resp, err := client.GetAuditStatus(accessToken, auditID)
	if err != nil {
		return nil, fmt.Errorf("%w: 查询审核状态失败: %v", ErrMiniProgramProviderUnavailable, err)
	}
	return &MiniProgramProviderAuditStatusResult{
		AuditID:     auditID,
		AuditStatus: mapWechatAuditStatus(resp),
		AuditReason: wechatAuditReason(resp),
	}, nil
}

func (p *WechatMiniProgramReleaseProvider) resolveConfig(app *MiniProgramApp) (string, string, error) {
	if app == nil {
		return "", "", fmt.Errorf("%w: 小程序配置不完整", ErrMiniProgramProviderUnavailable)
	}
	appID := strings.TrimSpace(app.AppID)
	appSecret := strings.TrimSpace(app.AppSecret)
	if appID == "" || appSecret == "" {
		return "", "", fmt.Errorf("%w: 小程序配置不完整", ErrMiniProgramProviderUnavailable)
	}
	return appID, appSecret, nil
}

func buildCommitExtJSON(tenantSchema string) string {
	cleanSchema := strings.TrimSpace(tenantSchema)
	if cleanSchema == "" {
		cleanSchema = "default"
	}
	b, err := json.Marshal(map[string]string{"tenant_schema": cleanSchema})
	if err != nil {
		return "{}"
	}
	return string(b)
}

func buildDefaultAuditItemList(tenantSchema, version, versionDesc string) (json.RawMessage, error) {
	cleanSchema := strings.TrimSpace(tenantSchema)
	if cleanSchema == "" {
		cleanSchema = "default"
	}
	cleanVersion := strings.TrimSpace(version)
	if cleanVersion == "" {
		cleanVersion = "v1"
	}
	cleanVersionDesc := strings.TrimSpace(versionDesc)
	if cleanVersionDesc == "" {
		cleanVersionDesc = "租户小程序版本发布"
	}
	title := fmt.Sprintf("租户%s发布%s", cleanSchema, cleanVersion)
	if len([]rune(title)) > 30 {
		title = "租户小程序发布"
	}
	tag := "工具"
	if strings.Contains(cleanSchema, "shop") || strings.Contains(cleanSchema, "store") {
		tag = "电商平台"
	}
	items := []map[string]string{
		{
			"address":      "pages/index/index",
			"tag":          tag,
			"first_class":  "工具",
			"second_class": "信息查询",
			"title":        title,
			"remark":       cleanVersionDesc,
		},
	}
	b, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func mapWechatAuditStatus(resp *wechat.GetAuditStatusResponse) string {
	if resp == nil {
		return ""
	}
	switch resp.Status {
	case 0:
		return "auditing"
	case 1:
		return "audit_rejected"
	case 2:
		return "approved"
	case 3:
		return "audit_withdrawn"
	default:
		return "audit_unknown"
	}
}

func wechatAuditReason(resp *wechat.GetAuditStatusResponse) string {
	if resp == nil {
		return ""
	}
	reason := strings.TrimSpace(resp.Reason)
	if reason != "" {
		return reason
	}
	switch resp.Status {
	case 0:
		return "审核中"
	case 1:
		return "审核未通过"
	case 2:
		return "审核通过"
	case 3:
		return "审核已撤回"
	default:
		return "审核状态未知"
	}
}

func (p *WechatMiniProgramReleaseProvider) buildAuditItemList(ctx context.Context, tenantSchema, version, versionDesc string) (json.RawMessage, error) {
	if p.shopConfigSvc == nil {
		return buildDefaultAuditItemList(tenantSchema, version, versionDesc)
	}
	items, err := p.shopConfigSvc.GetMiniProgramAuditItems(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return buildDefaultAuditItemList(tenantSchema, version, versionDesc)
	}
	for i := range items {
		if strings.TrimSpace(items[i].Remark) == "" {
			items[i].Remark = strings.TrimSpace(versionDesc)
		}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func (p *WechatMiniProgramReleaseProvider) getAccessToken(appID, appSecret string) (string, error) {
	client := p.newClient(strings.TrimSpace(appID), strings.TrimSpace(appSecret))
	resp, err := client.GetAccessToken()
	if err != nil {
		return "", fmt.Errorf("%w: 获取微信 access_token 失败: %v", ErrMiniProgramProviderUnavailable, err)
	}
	if resp == nil || strings.TrimSpace(resp.AccessToken) == "" {
		return "", fmt.Errorf("%w: 微信 access_token 为空", ErrMiniProgramProviderUnavailable)
	}
	return strings.TrimSpace(resp.AccessToken), nil
}
