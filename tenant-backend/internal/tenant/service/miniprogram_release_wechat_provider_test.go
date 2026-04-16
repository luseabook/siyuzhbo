package service

import (
	"encoding/json"
	"testing"

	"live-commerce-tenant/pkg/wechat"
)

func TestBuildDefaultAuditItemList(t *testing.T) {
	itemList, err := buildDefaultAuditItemList("tenant_shop_demo", "1.2.3", "版本说明")
	if err != nil {
		t.Fatalf("buildDefaultAuditItemList failed: %v", err)
	}

	var items []map[string]string
	if err := json.Unmarshal(itemList, &items); err != nil {
		t.Fatalf("unmarshal itemList failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0]["tag"] != "电商平台" {
		t.Fatalf("expected tag=电商平台, got %s", items[0]["tag"])
	}
	if items[0]["remark"] != "版本说明" {
		t.Fatalf("expected remark=版本说明, got %s", items[0]["remark"])
	}
}

func TestMapWechatAuditStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   string
	}{
		{name: "auditing", status: 0, want: "auditing"},
		{name: "rejected", status: 1, want: "audit_rejected"},
		{name: "approved", status: 2, want: "approved"},
		{name: "withdrawn", status: 3, want: "audit_withdrawn"},
		{name: "unknown", status: 9, want: "audit_unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &wechat.GetAuditStatusResponse{Status: tt.status}
			if got := mapWechatAuditStatus(resp); got != tt.want {
				t.Fatalf("mapWechatAuditStatus(%d)=%s, want=%s", tt.status, got, tt.want)
			}
		})
	}
}

func TestWechatAuditReason(t *testing.T) {
	if got := wechatAuditReason(&wechat.GetAuditStatusResponse{Status: 2, Reason: "  "}); got != "审核通过" {
		t.Fatalf("expected 审核通过, got %s", got)
	}
	if got := wechatAuditReason(&wechat.GetAuditStatusResponse{Status: 1, Reason: "驳回原因"}); got != "驳回原因" {
		t.Fatalf("expected 驳回原因, got %s", got)
	}
}
