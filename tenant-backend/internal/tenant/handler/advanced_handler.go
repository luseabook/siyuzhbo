package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// ==================== 砍价 ====================

type BargainHandler struct{ svc *service.BargainService }
func NewBargainHandler(s *service.BargainService) *BargainHandler { return &BargainHandler{svc: s} }

func (h *BargainHandler) List(c echo.Context) error {
	schema := middleware.GetSchema(c)
	status := c.QueryParam("status")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	items, total, err := h.svc.List(c.Request().Context(), schema, status, page, pageSize)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": map[string]interface{}{"items": items, "total": total}})
}

func (h *BargainHandler) Create(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateBargainRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	item, err := h.svc.Create(c.Request().Context(), schema, req)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"}) }
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

func (h *BargainHandler) Update(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdateBargainRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	if err := h.svc.Update(c.Request().Context(), schema, c.Param("id"), req); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "更新失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

func (h *BargainHandler) Delete(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if err := h.svc.Delete(c.Request().Context(), schema, c.Param("id")); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 预售 ====================

type PresaleHandler struct{ svc *service.PresaleService }
func NewPresaleHandler(s *service.PresaleService) *PresaleHandler { return &PresaleHandler{svc: s} }

func (h *PresaleHandler) List(c echo.Context) error {
	schema := middleware.GetSchema(c)
	status := c.QueryParam("status")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	items, total, err := h.svc.List(c.Request().Context(), schema, status, page, pageSize)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": map[string]interface{}{"items": items, "total": total}})
}

func (h *PresaleHandler) Create(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreatePresaleRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	item, err := h.svc.Create(c.Request().Context(), schema, req)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"}) }
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

func (h *PresaleHandler) Update(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdatePresaleRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	if err := h.svc.Update(c.Request().Context(), schema, c.Param("id"), req); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "更新失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

func (h *PresaleHandler) Delete(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if err := h.svc.Delete(c.Request().Context(), schema, c.Param("id")); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 抽奖 ====================

type LotteryHandler struct{ svc *service.LotteryService }
func NewLotteryHandler(s *service.LotteryService) *LotteryHandler { return &LotteryHandler{svc: s} }

func (h *LotteryHandler) List(c echo.Context) error {
	schema := middleware.GetSchema(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	items, total, err := h.svc.List(c.Request().Context(), schema, page, pageSize)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": map[string]interface{}{"items": items, "total": total}})
}

func (h *LotteryHandler) Create(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateLotteryRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	item, err := h.svc.Create(c.Request().Context(), schema, req)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"}) }
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

func (h *LotteryHandler) Update(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdateLotteryRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	if err := h.svc.Update(c.Request().Context(), schema, c.Param("id"), req); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "更新失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

func (h *LotteryHandler) Delete(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if err := h.svc.Delete(c.Request().Context(), schema, c.Param("id")); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 电子面单 ====================

type WaybillHandler struct{ svc *service.WaybillService }
func NewWaybillHandler(s *service.WaybillService) *WaybillHandler { return &WaybillHandler{svc: s} }

func (h *WaybillHandler) List(c echo.Context) error {
	schema := middleware.GetSchema(c)
	items, err := h.svc.List(c.Request().Context(), schema)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": items})
}

func (h *WaybillHandler) Save(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.SaveWaybillConfigRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	if err := h.svc.Save(c.Request().Context(), schema, req); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "保存失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "保存成功"})
}

func (h *WaybillHandler) Delete(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if err := h.svc.Delete(c.Request().Context(), schema, c.Param("id")); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 万能表单 ====================

type FormHandler struct{ svc *service.FormService }
func NewFormHandler(s *service.FormService) *FormHandler { return &FormHandler{svc: s} }

func (h *FormHandler) ListTemplates(c echo.Context) error {
	schema := middleware.GetSchema(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	items, total, err := h.svc.ListTemplates(c.Request().Context(), schema, page, pageSize)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": map[string]interface{}{"items": items, "total": total}})
}

func (h *FormHandler) CreateTemplate(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateFormTemplateRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	item, err := h.svc.CreateTemplate(c.Request().Context(), schema, req)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"}) }
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

func (h *FormHandler) UpdateTemplate(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdateFormTemplateRequest
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"}) }
	if err := h.svc.UpdateTemplate(c.Request().Context(), schema, c.Param("id"), req); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "更新失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

func (h *FormHandler) DeleteTemplate(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if err := h.svc.DeleteTemplate(c.Request().Context(), schema, c.Param("id")); err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

func (h *FormHandler) ListSubmissions(c echo.Context) error {
	schema := middleware.GetSchema(c)
	templateID := c.Param("id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	items, total, err := h.svc.ListSubmissions(c.Request().Context(), schema, templateID, page, pageSize)
	if err != nil { return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"}) }
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": map[string]interface{}{"items": items, "total": total}})
}
