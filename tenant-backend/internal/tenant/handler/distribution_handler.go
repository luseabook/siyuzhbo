package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

// DistributionHandler 分销管理Handler
type DistributionHandler struct {
	distributionSvc *service.DistributionService
	extractSvc      *service.ExtractService
	agentLevelSvc   *service.AgentLevelService
}

// NewDistributionHandler creates a new distribution handler
func NewDistributionHandler(
	distributionSvc *service.DistributionService,
	extractSvc *service.ExtractService,
	agentLevelSvc *service.AgentLevelService,
) *DistributionHandler {
	return &DistributionHandler{
		distributionSvc: distributionSvc,
		extractSvc:      extractSvc,
		agentLevelSvc:   agentLevelSvc,
	}
}

// GetSettings 获取分销配置
func (h *DistributionHandler) GetSettings(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	settings, err := h.distributionSvc.GetSettings(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// 返回兼容前端的格式
	return c.JSON(http.StatusOK, map[string]interface{}{
		"settings": settings,
		"config": map[string]interface{}{
			"enabled":                  settings.Enabled,
			"mode":                     map[bool]string{true: "two_level", false: "one_level"}[settings.BrokerageLevel == 2],
			"self_purchase":            settings.SelfBrokerage,
			"binding_rule":             map[int]string{1: "first_click", 2: "first_click", 3: "first_order"}[settings.BindingType],
			"need_audit":               settings.NeedAudit,
			"personal_commission_rate": settings.OneBrokerageRate,
			"team_commission_rate":     settings.TwoBrokerageRate,
			"poster_image":             settings.PosterImage,
			"qrcode_position":          settings.QrcodePosition,
		},
	})
}

// SaveSettings 保存分销配置
func (h *DistributionHandler) SaveSettings(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	var req map[string]json.RawMessage
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	present := make(map[string]bool, len(req))
	for key := range req {
		present[key] = true
	}

	var settings service.DistributionSettings
	if raw, ok := req["enabled"]; ok {
		json.Unmarshal(raw, &settings.Enabled)
	}
	if raw, ok := req["brokerage_level"]; ok {
		json.Unmarshal(raw, &settings.BrokerageLevel)
	}
	if raw, ok := req["one_brokerage_rate"]; ok {
		json.Unmarshal(raw, &settings.OneBrokerageRate)
	}
	if raw, ok := req["two_brokerage_rate"]; ok {
		json.Unmarshal(raw, &settings.TwoBrokerageRate)
	}
	if raw, ok := req["self_brokerage"]; ok {
		json.Unmarshal(raw, &settings.SelfBrokerage)
	}
	if raw, ok := req["binding_type"]; ok {
		json.Unmarshal(raw, &settings.BindingType)
	} else if raw, ok := req["binding_rule"]; ok {
		var bindingRule string
		if err := json.Unmarshal(raw, &bindingRule); err == nil {
			if bindingRule == "first_order" {
				settings.BindingType = 3
			} else {
				settings.BindingType = 1
			}
		}
	}
	if raw, ok := req["binding_days"]; ok {
		json.Unmarshal(raw, &settings.BindingDays)
	}
	if raw, ok := req["frozen_days"]; ok {
		json.Unmarshal(raw, &settings.FrozenDays)
	}
	if raw, ok := req["extract_min_price"]; ok {
		json.Unmarshal(raw, &settings.ExtractMinPrice)
	}
	if raw, ok := req["extract_max_price"]; ok {
		json.Unmarshal(raw, &settings.ExtractMaxPrice)
	}
	if raw, ok := req["division_enabled"]; ok {
		json.Unmarshal(raw, &settings.DivisionEnabled)
	}
	if raw, ok := req["need_audit"]; ok {
		json.Unmarshal(raw, &settings.NeedAudit)
	}
	if raw, ok := req["become_condition"]; ok {
		json.Unmarshal(raw, &settings.BecomeCondition)
	}
	if raw, ok := req["become_condition_value"]; ok {
		json.Unmarshal(raw, &settings.BecomeConditionValue)
	}
	if raw, ok := req["poster_image"]; ok {
		json.Unmarshal(raw, &settings.PosterImage)
	}
	if raw, ok := req["qrcode_position"]; ok {
		json.Unmarshal(raw, &settings.QrcodePosition)
	}

	if raw, ok := req["mode"]; ok {
		var mode string
		if err := json.Unmarshal(raw, &mode); err == nil {
			if mode == "two_level" {
				settings.BrokerageLevel = 2
			} else {
				settings.BrokerageLevel = 1
			}
		}
	}
	if raw, ok := req["personal_commission_rate"]; ok {
		json.Unmarshal(raw, &settings.OneBrokerageRate)
	}
	if raw, ok := req["team_commission_rate"]; ok {
		json.Unmarshal(raw, &settings.TwoBrokerageRate)
	}
	if raw, ok := req["self_purchase"]; ok {
		json.Unmarshal(raw, &settings.SelfBrokerage)
	}

	if err := h.distributionSvc.SaveSettings(c.Request().Context(), tenantID, &settings, present); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "配置保存成功"})
}

// GetPromoterList 获取推广员列表
func (h *DistributionHandler) GetPromoterList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	keyword := c.QueryParam("keyword")
	parentID := c.QueryParam("parent_id") // 获取某个推广员的下级

	// 支持字符串状态和整数状态
	// is_promoter: 0=未申请, 1=已通过(active), 2=待审核(pending), 3=已拒绝(disabled)
	statusStr := c.QueryParam("status")
	var status int
	switch statusStr {
	case "pending":
		status = 2
	case "active":
		status = 1
	case "disabled":
		status = 3
	default:
		status, _ = strconv.Atoi(statusStr)
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, err := h.distributionSvc.GetPromoterList(c.Request().Context(), tenantID, keyword, parentID, status, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"items": list,
		"total": total,
	})
}

// GetPromotionOrderList 获取推广订单列表
func (h *DistributionHandler) GetPromotionOrderList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	promoterID := c.QueryParam("promoter_id")
	keyword := c.QueryParam("keyword")
	status := c.QueryParam("status")
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	list, total, err := h.distributionSvc.GetPromotionOrderList(c.Request().Context(), tenantID, promoterID, keyword, status, startDate, endDate, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  list,
		"total": total,
	})
}

// GetBrokerageList 获取佣金记录列表
func (h *DistributionHandler) GetBrokerageList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	uid := c.QueryParam("uid")
	brokerageType := c.QueryParam("type")
	pm := -1
	if pmStr := c.QueryParam("pm"); pmStr != "" {
		pm, _ = strconv.Atoi(pmStr)
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, err := h.distributionSvc.GetBrokerageList(c.Request().Context(), tenantID, uid, brokerageType, pm, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  list,
		"total": total,
	})
}

// GetExtractList 获取提现列表
func (h *DistributionHandler) GetExtractList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	keyword := c.QueryParam("keyword")
	var status *int
	if statusStr := c.QueryParam("status"); statusStr != "" {
		s, _ := strconv.Atoi(statusStr)
		status = &s
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, err := h.extractSvc.GetExtractList(c.Request().Context(), tenantID, status, keyword, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  list,
		"total": total,
	})
}

// ReviewExtract 审核提现
func (h *DistributionHandler) ReviewExtract(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	extractID := c.Param("id")

	var req struct {
		Approved bool   `json:"approved"`
		FailMsg  string `json:"fail_msg"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.extractSvc.ReviewExtract(c.Request().Context(), tenantID, extractID, req.Approved, req.FailMsg); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "审核完成"})
}

// GetExtractStatistics 获取提现统计
func (h *DistributionHandler) GetExtractStatistics(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	stats, err := h.extractSvc.GetExtractStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, stats)
}

// convertLevelToFrontend 将后端等级数据转换为前端格式
func convertLevelToFrontend(level *service.AgentLevel) map[string]interface{} {
	// 将decimal转换为float64，确保JSON序列化为数字而非字符串
	commissionRate1, _ := level.OneBrokerage.Float64()
	commissionRate2, _ := level.TwoBrokerage.Float64()
	upgradeSales, _ := level.UpgradeSales.Float64()

	return map[string]interface{}{
		"id":                level.ID,
		"name":              level.Name,
		"icon":              level.Icon,
		"sort_order":        level.Grade,
		"commission_rate_1": commissionRate1,
		"commission_rate_2": commissionRate2,
		"upgrade_type":      level.UpgradeType,
		"upgrade_sales":     upgradeSales,
		"upgrade_orders":    level.UpgradeOrders,
		"upgrade_sub_count": level.UpgradeSubCount,
		"promoter_count":    0,
		"status":            level.Status,
		"created_at":        level.CreatedAt,
		"updated_at":        level.UpdatedAt,
	}
}

// GetAgentLevelList 获取分销员等级列表
func (h *DistributionHandler) GetAgentLevelList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	list, err := h.agentLevelSvc.GetLevelList(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// 转换为前端格式
	items := make([]map[string]interface{}, 0, len(list))
	for _, level := range list {
		items = append(items, convertLevelToFrontend(level))
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list": items,
	})
}

// GetAgentLevel 获取分销员等级详情
func (h *DistributionHandler) GetAgentLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	level, err := h.agentLevelSvc.GetLevelByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "等级不存在")
	}

	// 转换为前端格式
	return c.JSON(http.StatusOK, convertLevelToFrontend(level))
}

// CreateAgentLevel 创建分销员等级
func (h *DistributionHandler) CreateAgentLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	// 解析前端请求 - 必须初始化map，否则Bind会panic
	req := make(map[string]interface{})
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// 转换字段名
	level := &service.AgentLevel{
		Status:      1,
		UpgradeType: "manual",
	}
	if name, ok := req["name"].(string); ok {
		level.Name = name
	}
	if icon, ok := req["icon"].(string); ok {
		level.Icon = icon
	}
	if sortOrder, ok := req["sort_order"].(float64); ok {
		level.Grade = int(sortOrder)
	}
	if grade, ok := req["grade"].(float64); ok {
		level.Grade = int(grade)
	}
	if rate1, ok := req["commission_rate_1"].(float64); ok {
		level.OneBrokerage = decimal.NewFromFloat(rate1)
	}
	if rate1, ok := req["one_brokerage"].(float64); ok {
		level.OneBrokerage = decimal.NewFromFloat(rate1)
	}
	if rate2, ok := req["commission_rate_2"].(float64); ok {
		level.TwoBrokerage = decimal.NewFromFloat(rate2)
	}
	if rate2, ok := req["two_brokerage"].(float64); ok {
		level.TwoBrokerage = decimal.NewFromFloat(rate2)
	}
	// 升级条件
	if upgradeType, ok := req["upgrade_type"].(string); ok {
		level.UpgradeType = upgradeType
	}
	if upgradeSales, ok := req["upgrade_sales"].(float64); ok {
		level.UpgradeSales = decimal.NewFromFloat(upgradeSales)
	}
	if upgradeOrders, ok := req["upgrade_orders"].(float64); ok {
		level.UpgradeOrders = int(upgradeOrders)
	}
	if upgradeSubCount, ok := req["upgrade_sub_count"].(float64); ok {
		level.UpgradeSubCount = int(upgradeSubCount)
	}

	if err := h.agentLevelSvc.CreateLevel(c.Request().Context(), tenantID, level); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "创建成功"})
}

// UpdateAgentLevel 更新分销员等级
func (h *DistributionHandler) UpdateAgentLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	// 先获取现有等级数据
	existingLevel, err := h.agentLevelSvc.GetLevelByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "等级不存在")
	}

	// 解析前端请求 - 必须初始化map，否则Bind会panic
	req := make(map[string]interface{})
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// 基于现有数据更新字段
	level := existingLevel
	if name, ok := req["name"].(string); ok {
		level.Name = name
	}
	if icon, ok := req["icon"].(string); ok {
		level.Icon = icon
	}
	if image, ok := req["image"].(string); ok {
		level.Image = image
	}
	if sortOrder, ok := req["sort_order"].(float64); ok {
		level.Grade = int(sortOrder)
	}
	if grade, ok := req["grade"].(float64); ok {
		level.Grade = int(grade)
	}
	if rate1, ok := req["commission_rate_1"].(float64); ok {
		level.OneBrokerage = decimal.NewFromFloat(rate1)
	}
	if rate1, ok := req["one_brokerage"].(float64); ok {
		level.OneBrokerage = decimal.NewFromFloat(rate1)
	}
	if rate2, ok := req["commission_rate_2"].(float64); ok {
		level.TwoBrokerage = decimal.NewFromFloat(rate2)
	}
	if rate2, ok := req["two_brokerage"].(float64); ok {
		level.TwoBrokerage = decimal.NewFromFloat(rate2)
	}
	// 升级条件
	if upgradeType, ok := req["upgrade_type"].(string); ok {
		level.UpgradeType = upgradeType
	}
	if upgradeSales, ok := req["upgrade_sales"].(float64); ok {
		level.UpgradeSales = decimal.NewFromFloat(upgradeSales)
	}
	if upgradeOrders, ok := req["upgrade_orders"].(float64); ok {
		level.UpgradeOrders = int(upgradeOrders)
	}
	if upgradeSubCount, ok := req["upgrade_sub_count"].(float64); ok {
		level.UpgradeSubCount = int(upgradeSubCount)
	}
	if status, ok := req["status"].(float64); ok {
		level.Status = int(status)
	}

	if err := h.agentLevelSvc.UpdateLevel(c.Request().Context(), tenantID, level); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "更新成功"})
}

// DeleteAgentLevel 删除分销员等级
func (h *DistributionHandler) DeleteAgentLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	if err := h.agentLevelSvc.DeleteLevel(c.Request().Context(), tenantID, id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "删除成功"})
}

// GetAgentLevelTasks 获取等级任务列表
func (h *DistributionHandler) GetAgentLevelTasks(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	levelID := c.Param("id")

	tasks, err := h.agentLevelSvc.GetLevelTasks(c.Request().Context(), tenantID, levelID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list": tasks,
	})
}

// CreateAgentLevelTask 创建等级任务
func (h *DistributionHandler) CreateAgentLevelTask(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	levelID := c.Param("id")

	var task service.AgentLevelTask
	if err := c.Bind(&task); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	task.LevelID = levelID

	if err := h.agentLevelSvc.CreateLevelTask(c.Request().Context(), tenantID, &task); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "创建成功"})
}

// DeleteAgentLevelTask 删除等级任务
func (h *DistributionHandler) DeleteAgentLevelTask(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	taskID := c.Param("taskId")

	if err := h.agentLevelSvc.DeleteLevelTask(c.Request().Context(), tenantID, taskID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "删除成功"})
}

// GiveAgentLevel 赠送分销员等级
func (h *DistributionHandler) GiveAgentLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	var req struct {
		UID     string `json:"uid"`
		LevelID string `json:"level_id"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.agentLevelSvc.GiveLevel(c.Request().Context(), tenantID, req.UID, req.LevelID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "赠送成功"})
}

// GetSpreadUserList 获取推广用户列表
func (h *DistributionHandler) GetSpreadUserList(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	uid := c.QueryParam("uid")
	level, _ := strconv.Atoi(c.QueryParam("level"))
	if level == 0 {
		level = 1
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, err := h.distributionSvc.GetSpreadUserList(c.Request().Context(), tenantID, uid, level, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  list,
		"total": total,
	})
}

// GetPromoterDetail 获取推广员详情
func (h *DistributionHandler) GetPromoterDetail(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	promoter, err := h.distributionSvc.GetPromoterByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "推广员不存在")
	}

	// 获取佣金统计
	brokerageInfo, _ := h.distributionSvc.GetUserBrokerageInfo(c.Request().Context(), tenantID, id)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"promoter": promoter,
		"commission_stats": map[string]interface{}{
			"total_commission":     brokerageInfo.TotalBrokerage,
			"pending_commission":   brokerageInfo.FrozenBrokerage,
			"settled_commission":   brokerageInfo.AvailableBrokerage,
			"withdrawn_commission": brokerageInfo.ExtractedBrokerage,
		},
		"team_stats": map[string]interface{}{
			"level1_count": promoter.SpreadCount,
			"level2_count": 0,
			"total_count":  promoter.SpreadCount,
		},
	})
}

// AuditPromoter 审核推广员
func (h *DistributionHandler) AuditPromoter(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req struct {
		Approved bool   `json:"approved"`
		Remark   string `json:"remark"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.distributionSvc.AuditPromoter(c.Request().Context(), tenantID, id, req.Approved, req.Remark); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "审核完成"})
}

// UpdatePromoterLevel 更新推广员等级
func (h *DistributionHandler) UpdatePromoterLevel(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req struct {
		Level  string `json:"level"`
		Remark string `json:"remark"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.distributionSvc.UpdatePromoterAgentLevel(c.Request().Context(), tenantID, id, req.Level); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "等级更新成功"})
}

// DisablePromoter 清退推广员
func (h *DistributionHandler) DisablePromoter(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.distributionSvc.DisablePromoter(c.Request().Context(), tenantID, id, req.Reason); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "清退成功"})
}

// GetDistributionOverview 获取分销统计概览
func (h *DistributionHandler) GetDistributionOverview(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	overview, err := h.distributionSvc.GetDistributionOverview(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"overview": overview,
	})
}

// GetDistributionRank 获取分销排行榜
func (h *DistributionHandler) GetDistributionRank(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	rankType := c.QueryParam("type")
	if rankType == "" {
		rankType = "commission"
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 10
	}
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	items, err := h.distributionSvc.GetDistributionRank(c.Request().Context(), tenantID, rankType, limit, startDate, endDate)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"type":  rankType,
		"items": items,
	})
}

// GetDistributionTrend 获取分销趋势
func (h *DistributionHandler) GetDistributionTrend(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	period := c.QueryParam("period")
	if period == "" {
		period = "day"
	}
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	items, err := h.distributionSvc.GetDistributionTrend(c.Request().Context(), tenantID, period, startDate, endDate)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"period": period,
		"items":  items,
	})
}
