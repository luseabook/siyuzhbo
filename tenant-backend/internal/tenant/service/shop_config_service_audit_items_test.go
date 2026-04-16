package service

import (
	"errors"
	"strings"
	"testing"

	"live-commerce-tenant/pkg/database"
)

func TestBuildMiniProgramBuildConfig(t *testing.T) {
	app := &MiniProgramApp{
		AppID:              "wx123456",
		AppName:            "演示租户小程序",
		Status:             "configured",
		CurrentVersion:     "1.2.3",
		CurrentVersionDesc: "独立构建验证",
	}

	config := buildMiniProgramBuildConfig("tenant_demo", "", "https://tenant.example.com/", app.AppID, app)
	if config.TenantID != "tenant_demo" {
		t.Fatalf("TenantID = %s", config.TenantID)
	}
	if config.TenantSchema != database.GetSchemaName("tenant_demo") {
		t.Fatalf("TenantSchema = %s", config.TenantSchema)
	}
	if config.APIBaseURL != "https://tenant.example.com/api/v1/user" {
		t.Fatalf("APIBaseURL = %s", config.APIBaseURL)
	}
	if config.APIPublicURL != "https://tenant.example.com/api/v1/public" {
		t.Fatalf("APIPublicURL = %s", config.APIPublicURL)
	}
	if config.WSURL != "wss://tenant.example.com" {
		t.Fatalf("WSURL = %s", config.WSURL)
	}
	if config.WSBaseURL != "wss://tenant.example.com" {
		t.Fatalf("WSBaseURL = %s", config.WSBaseURL)
	}
	if config.OutputDir != "dist/tenant-builds" {
		t.Fatalf("OutputDir = %s", config.OutputDir)
	}
	if config.CurrentVersion != "1.2.3" {
		t.Fatalf("CurrentVersion = %s", config.CurrentVersion)
	}
	if config.Status != "configured" {
		t.Fatalf("Status = %s", config.Status)
	}
}

func TestBuildMiniProgramBuildConfigWithoutAppID(t *testing.T) {
	config := buildMiniProgramBuildConfig("tenant_demo", "tenant_demo", "http://tenant.example.com", "", nil)
	if config.WSURL != "ws://tenant.example.com" {
		t.Fatalf("WSURL = %s", config.WSURL)
	}
	if config.Status != "unconfigured" {
		t.Fatalf("Status = %s", config.Status)
	}
}

func TestValidateMiniProgramAuditItems(t *testing.T) {
	tests := []struct {
		name    string
		items   []MiniProgramAuditItem
		wantErr string
	}{
		{
			name: "valid item",
			items: []MiniProgramAuditItem{{
				Address:     "pages/index/index",
				Tag:         "工具",
				FirstClass:  "工具",
				SecondClass: "信息查询",
				Title:       "租户小程序发布",
				Remark:      "版本说明",
			}},
		},
		{
			name: "too many items",
			items: func() []MiniProgramAuditItem {
				items := make([]MiniProgramAuditItem, 21)
				for i := range items {
					items[i] = MiniProgramAuditItem{
						Address:     "pages/index/index",
						Tag:         "工具",
						FirstClass:  "工具",
						SecondClass: "信息查询",
						Title:       "租户小程序发布",
					}
				}
				return items
			}(),
			wantErr: "提审配置最多支持20条",
		},
		{
			name: "invalid address",
			items: []MiniProgramAuditItem{{
				Address:     "pages-index-index",
				Tag:         "工具",
				FirstClass:  "工具",
				SecondClass: "信息查询",
				Title:       "租户小程序发布",
			}},
			wantErr: "第1条页面地址不合法",
		},
		{
			name: "empty tag",
			items: []MiniProgramAuditItem{{
				Address:     "pages/index/index",
				Tag:         " ",
				FirstClass:  "工具",
				SecondClass: "信息查询",
				Title:       "租户小程序发布",
			}},
			wantErr: "第1条标签不能为空且长度不能超过30",
		},
		{
			name: "remark too long",
			items: []MiniProgramAuditItem{{
				Address:     "pages/index/index",
				Tag:         "工具",
				FirstClass:  "工具",
				SecondClass: "信息查询",
				Title:       "租户小程序发布",
				Remark:      strings.Repeat("备", 101),
			}},
			wantErr: "第1条备注长度不能超过100",
		},
		{
			name: "title too long by rune",
			items: []MiniProgramAuditItem{{
				Address:     "pages/index/index",
				Tag:         "工具",
				FirstClass:  "工具",
				SecondClass: "信息查询",
				Title:       strings.Repeat("标", 31),
			}},
			wantErr: "第1条标题不能为空且长度不能超过30",
		},
		{
			name: "trimmed values still valid",
			items: []MiniProgramAuditItem{{
				Address:     " pages/index/index ",
				Tag:         " 工具 ",
				FirstClass:  " 工具 ",
				SecondClass: " 信息查询 ",
				Title:       " 租户小程序发布 ",
				Remark:      " 版本说明 ",
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMiniProgramAuditItems(tt.items)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateMiniProgramAuditItems() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateMiniProgramAuditItems() = nil, want error %q", tt.wantErr)
			}
			if !errors.Is(err, ErrInvalidMiniProgramAuditItems) {
				t.Fatalf("validateMiniProgramAuditItems() error = %v, want ErrInvalidMiniProgramAuditItems", err)
			}
			if err.Error() != ErrInvalidMiniProgramAuditItems.Error()+": "+tt.wantErr {
				t.Fatalf("validateMiniProgramAuditItems() error = %q, want %q", err.Error(), ErrInvalidMiniProgramAuditItems.Error()+": "+tt.wantErr)
			}
		})
	}
}
