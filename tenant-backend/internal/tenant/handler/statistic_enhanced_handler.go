package handler

import (
	"net/http"
	"strconv"
	"strings"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// GetProductBasicStats returns product basic statistics
// GET /api/v1/operator/statistic/product/basic
func (h *StatisticHandler) GetProductBasicStats(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	data := c.QueryParam("data")

	stats, err := h.service.GetProductBasicStats(c.Request().Context(), tenantSchema, data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get product basic stats: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetProductTrendData returns product trend data
// GET /api/v1/operator/statistic/product/trend
func (h *StatisticHandler) GetProductTrendData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	data := c.QueryParam("data")

	trend, err := h.service.GetProductTrendData(c.Request().Context(), tenantSchema, data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get product trend: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": trend,
	})
}

// GetProductRankingList returns product ranking list
// GET /api/v1/operator/statistic/product/ranking
func (h *StatisticHandler) GetProductRankingList(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	data := c.QueryParam("data")
	sort := normalizeProductRankSort(c.QueryParam("sort"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	// Parse cate_id
	cateID := parseProductCateIDs(c.QueryParam("cate_id"))

	ranking, err := h.service.GetProductRankingList(c.Request().Context(), tenantSchema, data, sort, cateID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get product ranking: " + err.Error(),
		})
	}

	// Ensure we return an empty array instead of null
	if ranking == nil {
		ranking = []service.ProductRankItemEnhanced{}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": ranking,
	})
}

// GetProductExport exports product statistics
// GET /api/v1/operator/statistic/product/export
func (h *StatisticHandler) GetProductExport(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	data := c.QueryParam("data")
	sort := normalizeProductRankSort(c.QueryParam("sort"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 10000
	}
	cateID := parseProductCateIDs(c.QueryParam("cate_id"))

	ranking, err := h.service.GetProductRankingList(c.Request().Context(), tenantSchema, data, sort, cateID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to export product stats: " + err.Error(),
		})
	}
	if ranking == nil {
		ranking = []service.ProductRankItemEnhanced{}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": buildProductExport(ranking),
	})
}

type productExportData struct {
	Filename string                   `json:"filename"`
	FileKey  []string                 `json:"filekey"`
	Header   []string                 `json:"header"`
	Export   []map[string]interface{} `json:"export"`
}

func buildProductExport(rows []service.ProductRankItemEnhanced) productExportData {
	data := productExportData{
		Filename: "product_stats.csv",
		FileKey: []string{
			"product_id",
			"store_name",
			"visit",
			"user",
			"cart",
			"orders",
			"pay",
			"price",
			"profit",
			"collect",
			"changes",
		},
		Header: []string{
			"商品ID",
			"商品名称",
			"浏览量",
			"访客数",
			"加购件数",
			"下单件数",
			"支付件数",
			"支付金额",
			"毛利率",
			"收藏数",
			"访客-支付转化率",
		},
		Export: []map[string]interface{}{},
	}

	for _, item := range rows {
		data.Export = append(data.Export, map[string]interface{}{
			"product_id": item.ProductID,
			"store_name": item.StoreName,
			"visit":      item.Visit,
			"user":       item.User,
			"cart":       item.Cart,
			"orders":     item.Orders,
			"pay":        item.Pay,
			"price":      item.Price,
			"profit":     item.Profit,
			"collect":    item.Collect,
			"changes":    item.Changes,
		})
	}

	return data
}

func parseProductCateIDs(cateIDStr string) []int {
	if cateIDStr == "" {
		return nil
	}

	var cateID []int
	for _, id := range strings.Split(cateIDStr, ",") {
		if i, err := strconv.Atoi(id); err == nil {
			cateID = append(cateID, i)
		}
	}
	return cateID
}

func normalizeProductRankSort(sort string) string {
	allowedSorts := map[string]string{
		"visit":   "visit",
		"user":    "user_count",
		"cart":    "cart",
		"orders":  "orders",
		"pay":     "pay",
		"price":   "price",
		"profit":  "profit",
		"collect": "collect",
		"changes": "changes",
	}
	if field, ok := allowedSorts[sort]; ok {
		return field
	}
	return "pay"
}

// GetTradeTopData returns trade top data (today's overview)
// GET /api/v1/operator/statistic/trade/top
func (h *StatisticHandler) GetTradeTopData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	data, err := h.service.GetTradeTopData(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get trade top data: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": data,
	})
}

// GetTradeBottomData returns trade bottom data (overview)
// GET /api/v1/operator/statistic/trade/bottom
func (h *StatisticHandler) GetTradeBottomData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	data := c.QueryParam("data")

	result, err := h.service.GetTradeBottomData(c.Request().Context(), tenantSchema, data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get trade bottom data: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": result,
	})
}

// GetOrderBasicStats returns order basic statistics
// GET /api/v1/operator/statistic/order/basic
func (h *StatisticHandler) GetOrderBasicStats(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	timeRange := c.QueryParam("time")

	stats, err := h.service.GetOrderBasicStats(c.Request().Context(), tenantSchema, timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get order basic stats: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetOrderTrendData returns order trend data
// GET /api/v1/operator/statistic/order/trend
func (h *StatisticHandler) GetOrderTrendData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	timeRange := c.QueryParam("time")

	trend, err := h.service.GetOrderTrendData(c.Request().Context(), tenantSchema, timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get order trend: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": trend,
	})
}

// GetOrderChannelData returns order channel analysis data
// GET /api/v1/operator/statistic/order/channel
func (h *StatisticHandler) GetOrderChannelData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	timeRange := c.QueryParam("time")

	data, err := h.service.GetOrderChannelData(c.Request().Context(), tenantSchema, timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get order channel data: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": data,
	})
}

// GetOrderTypeData returns order type analysis data
// GET /api/v1/operator/statistic/order/type
func (h *StatisticHandler) GetOrderTypeData(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	timeRange := c.QueryParam("time")

	data, err := h.service.GetOrderTypeData(c.Request().Context(), tenantSchema, timeRange)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get order type data: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": data,
	})
}
