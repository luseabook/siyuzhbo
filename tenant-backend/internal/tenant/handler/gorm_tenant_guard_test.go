package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestStockHandlerLockStock_RejectsMissingTenantContext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/stock/lock", strings.NewReader(`{"product_id":"p1","member_id":"m1","order_id":"o1","quantity":1}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := NewStockHandler(nil)
	if err := handler.LockStock(c); err != nil {
		t.Fatalf("expected JSON response, got error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestLiveRoomProductHandlerAddProduct_RejectsMissingTenantContext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/rooms-v2/room-1/products", strings.NewReader(`{"product_id":"p1"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("room_id")
	c.SetParamValues("room-1")

	handler := NewLiveRoomProductHandler(nil)
	if err := handler.AddProduct(c); err != nil {
		t.Fatalf("expected JSON response, got error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestSeckillHandlerCreateActivity_RejectsMissingTenantContext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/seckill/activities", strings.NewReader(`{"name":"flash","start_time":"2026-01-01T00:00:00Z","end_time":"2026-01-02T00:00:00Z"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := NewSeckillHandler(nil)
	if err := handler.CreateActivity(c); err != nil {
		t.Fatalf("expected JSON response, got error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestGrouponHandlerCreateActivity_RejectsMissingTenantContext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/groupon/activities", strings.NewReader(`{"name":"group","product_id":"p1","groupon_price":10,"original_price":20,"group_size":2,"time_limit":1,"stock":10,"start_time":"2026-01-01T00:00:00Z","end_time":"2026-01-02T00:00:00Z"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := NewGrouponHandler(nil)
	if err := handler.CreateActivity(c); err != nil {
		t.Fatalf("expected JSON response, got error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
