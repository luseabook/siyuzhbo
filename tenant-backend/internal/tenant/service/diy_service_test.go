package service

import (
	"encoding/json"
	"testing"
)

func TestDiyPageConfigPreservesFooterNavigation(t *testing.T) {
	raw := []byte(`{
		"page": {
			"title": "首页",
			"backgroundColor": "#f5f5f5",
			"backgroundImage": ""
		},
		"components": [],
		"footer": {
			"enabled": false,
			"style": "custom",
			"backgroundColor": "#ffffff",
			"activeColor": "#e93323",
			"inactiveColor": "#999999",
			"items": [
				{
					"icon": "home",
					"activeIcon": "home-filled",
					"text": "首页",
					"link": "/pages/index/index"
				}
			]
		}
	}`)

	var config DiyPageConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var saved map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &saved); err != nil {
		t.Fatalf("json.Unmarshal(saved) error = %v", err)
	}

	if _, ok := saved["footer"]; !ok {
		t.Fatalf("DiyPageConfig lost footer navigation config after round trip: %s", encoded)
	}
}
