package handler

import (
	"net/http"
	"regexp"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

var phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

type UserAuthHandler struct {
	authService *service.UserAuthService
}

func NewUserAuthHandler(authService *service.UserAuthService) *UserAuthHandler {
	return &UserAuthHandler{authService: authService}
}

// Login 手机号验证码登录
// POST /api/v1/auth/login
func (h *UserAuthHandler) Login(c echo.Context) error {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	if req.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "手机号不能为空",
		})
	}

	tenantSchema := middleware.GetSchema(c)
	resp, err := h.authService.PhoneLogin(c.Request().Context(), tenantSchema, req.Phone, req.Code)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": resp,
	})
}

// WxLogin 微信登录（支持小程序和公众号）
// POST /api/v1/auth/wx-login
func (h *UserAuthHandler) WxLogin(c echo.Context) error {
	var req struct {
		Code      string `json:"code"`       // 微信登录code
		PhoneCode string `json:"phone_code"` // 手机号code（小程序获取手机号）
		Source    string `json:"source"`     // 来源: miniprogram / wechat
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	if req.Code == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "code不能为空",
		})
	}

	tenantSchema := middleware.GetSchema(c)
	var resp *service.UserLoginResponse
	var err error

	// 根据来源选择登录方式
	switch req.Source {
	case "wechat", "h5":
		// 公众号网页授权登录
		resp, err = h.authService.WxOfficialAccountLogin(c.Request().Context(), tenantSchema, req.Code)
	case "miniprogram", "mp":
		// 小程序登录
		if req.PhoneCode != "" {
			// 带手机号的快捷登录
			resp, err = h.authService.WxPhoneLogin(c.Request().Context(), tenantSchema, req.Code, req.PhoneCode)
		} else {
			// 仅openid登录
			resp, err = h.authService.WxMiniProgramLogin(c.Request().Context(), tenantSchema, req.Code)
		}
	default:
		// 默认尝试小程序登录
		if req.PhoneCode != "" {
			resp, err = h.authService.WxPhoneLogin(c.Request().Context(), tenantSchema, req.Code, req.PhoneCode)
		} else {
			resp, err = h.authService.WxMiniProgramLogin(c.Request().Context(), tenantSchema, req.Code)
		}
	}

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": resp,
	})
}

// SendCode 发送验证码
// POST /api/v1/auth/send-code
func (h *UserAuthHandler) SendCode(c echo.Context) error {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	if req.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "手机号不能为空",
		})
	}
	if !phonePattern.MatchString(req.Phone) {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "手机号格式不正确",
		})
	}

	tenantSchema := middleware.GetSchema(c)
	if err := h.authService.SendVerificationCode(c.Request().Context(), tenantSchema, req.Phone); err != nil {
		if err == service.ErrSMSNotReady {
			return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
				"code":    1,
				"message": "短信服务未配置，暂时无法发送验证码",
			})
		}
		return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "验证码已发送",
	})
}

// BindPhone 绑定手机号（已登录用户）
// POST /api/v1/user/bind-phone
func (h *UserAuthHandler) BindPhone(c echo.Context) error {
	var req struct {
		PhoneCode string `json:"phone_code"` // 手机号code（新版API）
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	if req.PhoneCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "phone_code不能为空",
		})
	}

	// 获取当前用户ID
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    1,
			"message": "请先登录",
		})
	}

	tenantSchema := middleware.GetSchema(c)
	phone, err := h.authService.BindPhoneNumber(c.Request().Context(), tenantSchema, userID.(string), req.PhoneCode)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"phone": phone,
		},
	})
}
