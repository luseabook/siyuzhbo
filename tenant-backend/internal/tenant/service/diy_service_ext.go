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
	return componentType == "live-entry" || componentType == "liveEntry"
}

func isReviewSensitiveComponentType(componentType string) bool {
	return isLiveComponentType(componentType) || componentType == "video"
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

// loadFeatureSwitchConfig loads feature switch config from database
func (s *DIYService) loadFeatureSwitchConfig(ctx context.Context, tenantSchema string) (*featureSwitchConfigHelper, error) {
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

		// Process category-nav component (金刚区)
		if comp.Type == "category-nav" {
			// Start with a shallow copy of the component
			newComp := comp
			// Deep copy the props map to avoid mutating the original cache/object
			newProps := make(map[string]interface{})
			for k, v := range comp.Props {
				newProps[k] = v
			}

			if list, ok := newProps["list"].([]interface{}); ok {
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
				newProps["list"] = newList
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
