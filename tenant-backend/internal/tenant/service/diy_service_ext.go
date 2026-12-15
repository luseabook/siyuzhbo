package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// featureSwitchConfigHelper for internal use
type featureSwitchConfigHelper struct {
	ReviewMode bool `json:"review_mode"`
	EnableLive bool `json:"enable_live"`
}

func isLiveComponentType(componentType string) bool {
	return normalizeComponentType(componentType) == "live-entry"
}

func isReviewSensitiveComponentType(componentType string) bool {
	return isLiveComponentType(componentType) || normalizeComponentType(componentType) == "video"
}

// normalizeComponentType 把组件类型统一成 kebab-case。
//
// 装修组件类型在历史数据里存在两套写法：租户端编辑器内部用 camelCase
// （categoryNav、liveEntry），H5 渲染与后端默认首页用 kebab-case
// （category-nav、live-entry）。这里统一后再比较，避免同一组件因为写法
// 不同而绕过功能开关过滤。
func normalizeComponentType(componentType string) string {
	return strings.ToLower(kebabComponentType(componentType))
}

func kebabComponentType(componentType string) string {
	var b strings.Builder
	b.Grow(len(componentType) + 4)
	for i, r := range componentType {
		if r >= 'A' && r <= 'Z' {
			if i > 0 && componentType[i-1] != '-' {
				b.WriteByte('-')
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// categoryNavItemsKey 返回金刚区组件存放条目列表的字段名。
//
// 编辑器与 H5 使用 categories，后端早期的默认首页使用 list，
// 两种都要能过滤，否则功能开关对存量/新建页面失效。
func categoryNavItemsKey(props map[string]interface{}) string {
	if _, ok := props["categories"]; ok {
		return "categories"
	}
	if _, ok := props["list"]; ok {
		return "list"
	}
	return ""
}

func isLiveNavigationItem(name, link string) bool {
	normalizedLink := link
	if normalizedLink != "" && !strings.HasPrefix(normalizedLink, "/") {
		normalizedLink = "/" + normalizedLink
	}

	return name == "直播" ||
		normalizedLink == "/packageLive" ||
		strings.HasPrefix(normalizedLink, "/packageLive/")
}

func isReviewSensitiveNavigationItem(name, link string) bool {
	if isLiveNavigationItem(name, link) {
		return true
	}

	lowerLink := strings.ToLower(strings.Split(strings.Split(link, "?")[0], "#")[0])
	return name == "视频" ||
		strings.HasSuffix(lowerLink, ".mp4") ||
		strings.HasSuffix(lowerLink, ".m3u8") ||
		strings.HasSuffix(lowerLink, ".mov") ||
		strings.HasSuffix(lowerLink, ".webm")
}

// loadFeatureSwitchConfig loads feature switch config
func (s *DIYService) loadFeatureSwitchConfig(ctx context.Context, tenantSchema string) (*featureSwitchConfigHelper, error) {
	// 优先使用注入的缓存实现：公开首页也会走到这里，不能每次请求都查库
	if s.featureSwitchReader != nil {
		config, err := s.featureSwitchReader.GetConfig(ctx, tenantSchema)
		if err != nil {
			// 读不到时按安全默认处理（不审核、开直播），避免误伤正常租户
			return &featureSwitchConfigHelper{ReviewMode: false, EnableLive: true}, nil
		}
		return &featureSwitchConfigHelper{ReviewMode: config.ReviewMode, EnableLive: config.EnableLive}, nil
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(config, '{}') FROM %s.feature_switch_configs WHERE id = 'default' LIMIT 1
	`, tenantSchema)

	var configJSON string
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)
	if err != nil {
		// Default to enabled if not found (or safe default: ReviewMode=false, EnableLive=true)
		return &featureSwitchConfigHelper{ReviewMode: false, EnableLive: true}, nil
	}

	var config featureSwitchConfigHelper
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return &featureSwitchConfigHelper{ReviewMode: false, EnableLive: true}, nil
	}

	return &config, nil
}

// filterComponents filters components based on feature switch
func (s *DIYService) filterComponents(components []DIYComponent, fs *featureSwitchConfigHelper) []DIYComponent {
	// If Live is enabled AND we are NOT in review mode, return original components
	if fs.EnableLive && !fs.ReviewMode {
		return components
	}

	var filtered []DIYComponent
	for _, comp := range components {
		if fs.ReviewMode && isReviewSensitiveComponentType(comp.Type) {
			continue
		}
		if !fs.EnableLive && isLiveComponentType(comp.Type) {
			continue
		}

		// Process category-nav component (金刚区)，兼容 camelCase(categoryNav) 写法
		if normalizeComponentType(comp.Type) == "category-nav" {
			// Start with a shallow copy of the component
			newComp := comp
			// Deep copy the props map to avoid mutating the original cache/object
			newProps := make(map[string]interface{})
			for k, v := range comp.Props {
				newProps[k] = v
			}

			if itemsKey := categoryNavItemsKey(newProps); itemsKey != "" {
				if list, ok := newProps[itemsKey].([]interface{}); ok {
					var newList []interface{}
					for _, item := range list {
						if itemMap, ok := item.(map[string]interface{}); ok {
							link, _ := itemMap["link"].(string)
							name, _ := itemMap["name"].(string)

							// Filter condition:
							// If (ReviewMode is ON) OR (Live is OFF)
							// AND (Item is related to Live)
							// Then -> SKIP
							if (fs.ReviewMode && isReviewSensitiveNavigationItem(name, link)) ||
								(!fs.EnableLive && isLiveNavigationItem(name, link)) {
								continue
							}
							newList = append(newList, item)
						} else {
							newList = append(newList, item)
						}
					}
					newProps[itemsKey] = newList
				}
			}
			newComp.Props = newProps
			filtered = append(filtered, newComp)
		} else {
			filtered = append(filtered, comp)
		}
	}
	return filtered
}

// GetHomePageWithFilter returns home page with feature switch filtering (Supports new editor)
func (s *DIYService) GetHomePageWithFilter(ctx context.Context, tenantSchema string) (*DiyPage, error) {
	// 1. Get original config using the NEW method
	page, err := s.GetHomePageConfig(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	// 2. Load feature switch
	fs, err := s.loadFeatureSwitchConfig(ctx, tenantSchema)
	if err != nil {
		s.log.Warn("Failed to load feature switch config for filtering", "error", err)
		return page, nil
	}

	// 3. Filter components if config exists
	if page.Config != nil {
		page.Config.Components = s.filterComponents(page.Config.Components, fs)
	}

	return page, nil
}
