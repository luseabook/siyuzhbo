package service

import "testing"

func TestFilterComponentsHidesVideoAndLiveSurfacesInReviewMode(t *testing.T) {
	service := &DIYService{}

	components := []DIYComponent{
		{ID: "banner-1", Type: "banner"},
		{ID: "video-1", Type: "video"},
		{ID: "live-1", Type: "live-entry"},
		{ID: "live-2", Type: "liveEntry"},
		{
			ID:   "nav-1",
			Type: "category-nav",
			Props: map[string]interface{}{
				"list": []interface{}{
					map[string]interface{}{"name": "分类", "link": "/pages/category/index"},
					map[string]interface{}{"name": "直播", "link": "/packageLive/pages/list/index"},
				},
			},
		},
	}

	filtered := service.filterComponents(components, &featureSwitchConfigHelper{
		ReviewMode: true,
		EnableLive: true,
	})

	if len(filtered) != 2 {
		t.Fatalf("expected 2 components after filtering, got %d: %#v", len(filtered), filtered)
	}
	if filtered[0].Type != "banner" {
		t.Fatalf("expected banner to remain first, got %s", filtered[0].Type)
	}
	if filtered[1].Type != "category-nav" {
		t.Fatalf("expected category-nav to remain second, got %s", filtered[1].Type)
	}

	list, ok := filtered[1].Props["list"].([]interface{})
	if !ok {
		t.Fatalf("expected category-nav list to remain an interface slice")
	}
	if len(list) != 1 {
		t.Fatalf("expected one category-nav item after filtering, got %d", len(list))
	}

	item, ok := list[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected category-nav item to remain a map")
	}
	if item["name"] != "分类" {
		t.Fatalf("expected non-live nav item to remain, got %#v", item)
	}
}
