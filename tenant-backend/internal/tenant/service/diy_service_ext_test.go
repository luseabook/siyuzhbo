package service

import (
	"context"
	"errors"
	"testing"
)

// 功能开关读取器：注入后应优先走缓存实现，不再直连数据库。
type fakeFeatureSwitchReader struct {
	config *FeatureSwitchConfig
	err    error
	calls  int
}

func (f *fakeFeatureSwitchReader) GetConfig(_ context.Context, _ string) (*FeatureSwitchConfig, error) {
	f.calls++
	return f.config, f.err
}

func TestLoadFeatureSwitchConfigPrefersInjectedReader(t *testing.T) {
	reader := &fakeFeatureSwitchReader{
		config: &FeatureSwitchConfig{ReviewMode: true, EnableLive: false},
	}
	service := &DIYService{}
	service.SetFeatureSwitchReader(reader)

	fs, err := service.loadFeatureSwitchConfig(context.Background(), "tenant_test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fs == nil {
		t.Fatal("expected a config, got nil")
	}
	if !fs.ReviewMode {
		t.Fatalf("expected ReviewMode to be forwarded from the reader, got %#v", fs)
	}
	if fs.EnableLive {
		t.Fatalf("expected EnableLive to be forwarded from the reader, got %#v", fs)
	}
	if reader.calls != 1 {
		t.Fatalf("expected reader to be used exactly once, got %d", reader.calls)
	}
}

func TestLoadFeatureSwitchConfigFallsBackToSafeDefaultOnReaderError(t *testing.T) {
	// 缓存/数据库都读不到时，必须退化为「不审核 + 开直播」，不能误伤正常租户
	reader := &fakeFeatureSwitchReader{err: errors.New("cache unavailable")}
	service := &DIYService{}
	service.SetFeatureSwitchReader(reader)

	fs, err := service.loadFeatureSwitchConfig(context.Background(), "tenant_test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fs.ReviewMode {
		t.Fatalf("expected ReviewMode=false on reader failure, got %#v", fs)
	}
	if !fs.EnableLive {
		t.Fatalf("expected EnableLive=true on reader failure, got %#v", fs)
	}
}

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

// 租户端编辑器内部用 camelCase(categoryNav) + categories 字段，
// 需要与后端早期的 kebab-case(category-nav) + list 字段同样被过滤，
// 否则「审核模式/关闭直播」对编辑器装修出来的页面完全失效。
func TestFilterComponentsHandlesCamelCaseCategoryNavWithCategoriesKey(t *testing.T) {
	service := &DIYService{}

	originalCategories := []interface{}{
		map[string]interface{}{"name": "分类", "link": "/pages/category/index"},
		map[string]interface{}{"name": "直播", "link": "/packageLive/pages/list/index"},
	}
	components := []DIYComponent{
		{
			ID:   "nav-1",
			Type: "categoryNav",
			Props: map[string]interface{}{
				"style":      "icon",
				"categories": originalCategories,
			},
		},
	}

	filtered := service.filterComponents(components, &featureSwitchConfigHelper{
		ReviewMode: false,
		EnableLive: false,
	})

	if len(filtered) != 1 {
		t.Fatalf("expected 1 component after filtering, got %d", len(filtered))
	}

	categories, ok := filtered[0].Props["categories"].([]interface{})
	if !ok {
		t.Fatalf("expected categories to remain an interface slice, got %#v", filtered[0].Props["categories"])
	}
	if len(categories) != 1 {
		t.Fatalf("expected one nav item after filtering, got %d", len(categories))
	}
	item, ok := categories[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected nav item to remain a map")
	}
	if item["name"] != "分类" {
		t.Fatalf("expected non-live nav item to remain, got %#v", item)
	}

	// 过滤必须基于副本，不能改动原始配置（缓存里存的就是它）
	if len(originalCategories) != 2 {
		t.Fatalf("original props must not be mutated, got %d items", len(originalCategories))
	}
}

func TestNormalizeComponentTypeUnifiesNaming(t *testing.T) {
	cases := map[string]string{
		"categoryNav": "category-nav",
		"category-nav": "category-nav",
		"liveEntry":   "live-entry",
		"live-entry":  "live-entry",
		"groupBuy":    "group-buy",
		"richText":    "rich-text",
		"banner":      "banner",
		"video":       "video",
	}

	for input, want := range cases {
		if got := normalizeComponentType(input); got != want {
			t.Fatalf("normalizeComponentType(%q) = %q, want %q", input, got, want)
		}
	}
}
