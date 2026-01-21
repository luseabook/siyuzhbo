package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

type UserAddressHandler struct {
	service *service.UserAddressService
}

func NewUserAddressHandler(svc *service.UserAddressService) *UserAddressHandler {
	return &UserAddressHandler{service: svc}
}

func (h *UserAddressHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(string)
	addresses, err := h.service.List(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": addresses,
	})
}

func (h *UserAddressHandler) Add(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req service.CreateAddressRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "invalid params"})
	}
	
	address, err := h.service.Create(c.Request().Context(), userID, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    address,
	})
}

func (h *UserAddressHandler) Update(c echo.Context) error {
	userID := c.Get("user_id").(string)
	addressID := c.Param("id")
	
	var req service.UpdateAddressRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "invalid params"})
	}
	
	address, err := h.service.Update(c.Request().Context(), userID, addressID, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    address,
	})
}

func (h *UserAddressHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(string)
	addressID := c.Param("id")
	
	err := h.service.Delete(c.Request().Context(), userID, addressID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

func (h *UserAddressHandler) GetByID(c echo.Context) error {
	userID := c.Get("user_id").(string)
	addressID := c.Param("id")
	
	address, err := h.service.GetByID(c.Request().Context(), userID, addressID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 1, "message": "address not found"})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": address,
	})
}

func (h *UserAddressHandler) GetDefault(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	address, err := h.service.GetDefault(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 1, "message": "no default address"})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": address,
	})
}
