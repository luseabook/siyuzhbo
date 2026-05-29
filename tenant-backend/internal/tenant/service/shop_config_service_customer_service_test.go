package service

import (
	"encoding/json"
	"testing"
)

func TestCustomerServiceConfigJSONIncludesLegacyCamelCaseCorpID(t *testing.T) {
	config := &CustomerServiceConfig{
		CorpID: "wx-corp-id",
		URL:    "https://work.weixin.qq.com/kfid/example",
	}

	payload, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal customer service config: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal customer service config: %v", err)
	}

	if decoded["corp_id"] != "wx-corp-id" {
		t.Fatalf("corp_id=%q want wx-corp-id", decoded["corp_id"])
	}
	if decoded["corpId"] != "wx-corp-id" {
		t.Fatalf("corpId=%q want wx-corp-id", decoded["corpId"])
	}
}
