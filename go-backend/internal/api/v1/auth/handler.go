package auth

import (
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/honeypot"
	"commerce-platform/internal/pkg/logger"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/pkg/securecookie"
	"commerce-platform/internal/service"
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	authService    *service.AuthService
	cartService    *service.CartService
	cookieOptions  securecookie.Options
	honeypotPolicy honeypot.Policy
}

func (h *Handler) ConfigureHoneypot(policy honeypot.Policy) {
	if h != nil {
		h.honeypotPolicy = policy
	}
}

// ConfigureCartService wires the persistent cart merger used after an
// authentication event. Keeping this optional preserves the handler's use in
// isolated auth tests and deployments that do not expose carts.
func (h *Handler) ConfigureCartService(cartService *service.CartService) {
	if h != nil {
		h.cartService = cartService
	}
}

func (h *Handler) mergeGuestCartOnLogin(c *gin.Context, userID uint) {
	if h == nil || h.cartService == nil || c == nil {
		return
	}
	sessionID, err := c.Cookie("session_id")
	if err != nil || sessionID == "" {
		return
	}
	if err := h.cartService.MergeGuestCartOnLogin(userID, sessionID); err != nil {
		// Authentication must remain available even if cart storage is
		// temporarily unavailable; the guest cart remains intact for retry.
		logger.Error("guest cart merge after authentication failed",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)
	}
}

func (h *Handler) setStorefrontSessionCookies(c *gin.Context, accessToken string, authenticatedUser *user.User, remember bool) error {
	refreshToken, err := h.authService.GenerateRefreshTokenWithRemember(authenticatedUser, remember)
	if err != nil {
		return err
	}

	accessMaxAge := h.authService.AccessTokenMaxAgeSeconds()
	sessionMaxAge := h.authService.RefreshTokenMaxAgeSeconds()
	if !remember {
		accessMaxAge = 0
		sessionMaxAge = 0
	}

	return securecookie.SetAuthenticatedSessionCookies(
		c,
		accessToken,
		refreshToken,
		accessMaxAge,
		sessionMaxAge,
		h.cookieOptions,
	)
}

func NewHandler(authService *service.AuthService, cookieOptions ...securecookie.Options) *Handler {
	return &Handler{
		authService:    authService,
		cookieOptions:  resolveCookieOptions(cookieOptions),
		honeypotPolicy: honeypot.NewPolicy(honeypot.ModeEnforce),
	}
}

func resolveCookieOptions(cookieOptions []securecookie.Options) securecookie.Options {
	if len(cookieOptions) == 0 {
		return securecookie.StorefrontOptions()
	}
	resolved := securecookie.NormalizeOptions(cookieOptions[0])
	if cookieOptions[0].Path == "" {
		resolved.Path = "/api/v1"
	}
	return resolved
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Email            string `json:"email" binding:"required,email"`
	Username         string `json:"username" binding:"required,min=3,max=50"`
	Password         string `json:"password" binding:"required,min=6"`
	CorporateWebsite string `json:"corporate_website"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	EmailOrUsername  string `json:"email_or_username" binding:"required"`
	Password         string `json:"password" binding:"required"`
	CorporateWebsite string `json:"corporate_website"`
	Remember         *bool  `json:"remember"`
}

type GoogleLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

// Register 用户注册
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}
	if h.honeypotPolicy.ShouldDrop(req.CorporateWebsite, "auth_register", "corporate_website", c.Request.URL.Path) {
		response.Created(c, gin.H{
			"message": "User registered successfully",
		})
		return
	}

	user, err := h.authService.Register(req.Email, req.Username, req.Password)
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	h.mergeGuestCartOnLogin(c, user.ID)

	response.Created(c, gin.H{
		"message": "User registered successfully",
		"user":    user.ToResponse(),
	})
}

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}
	if h.honeypotPolicy.ShouldDrop(req.CorporateWebsite, "auth_login", "corporate_website", c.Request.URL.Path) {
		response.Success(c, gin.H{"user": nil})
		return
	}

	token, user, err := h.authService.Login(req.EmailOrUsername, req.Password)
	if err != nil {
		apierror.RespondUnauthorized(c)
		return
	}
	remember := req.Remember == nil || *req.Remember
	if err := h.setStorefrontSessionCookies(c, token, user, remember); err != nil {
		apierror.RespondInternalError(c, errors.New("failed to generate authentication cookies"))
		return
	}
	h.mergeGuestCartOnLogin(c, user.ID)

	response.Success(c, gin.H{
		"user": user.ToResponse(),
	})
}

// GetProfile 获取当前用户信息
func (h *Handler) GoogleLogin(c *gin.Context) {
	var req GoogleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}

	token, user, err := h.authService.LoginWithGoogle(c.Request.Context(), req.IDToken)
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	if err := h.setStorefrontSessionCookies(c, token, user, true); err != nil {
		apierror.RespondInternalError(c, errors.New("failed to generate authentication cookies"))
		return
	}
	h.mergeGuestCartOnLogin(c, user.ID)

	response.Success(c, gin.H{
		"user": user.ToResponse(),
	})
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.NoContent(c)
		return
	}

	user, err := h.authService.GetUserByID(userID.(uint))
	if err != nil {
		apierror.RespondNotFound(c, "User")
		return
	}

	response.Success(c, user.ToResponse())
}

func (h *Handler) RefreshSession(c *gin.Context) {
	refreshToken, err := c.Cookie(h.cookieOptions.Names.RefreshToken)
	if err != nil || refreshToken == "" {
		apierror.RespondUnauthorized(c)
		return
	}

	claims, err := h.authService.ValidateRefreshToken(refreshToken)
	if err != nil {
		apierror.RespondUnauthorized(c)
		return
	}

	authenticatedUser, err := h.authService.GetUserByID(claims.UserID)
	if err != nil {
		apierror.RespondUnauthorized(c)
		return
	}

	accessToken, err := h.authService.GenerateToken(authenticatedUser)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	remember := claims.Remember == nil || *claims.Remember
	if err := h.setStorefrontSessionCookies(c, accessToken, authenticatedUser, remember); err != nil {
		apierror.RespondInternalError(c, errors.New("failed to generate authentication cookies"))
		return
	}

	response.SuccessWithMessage(c, "Session refreshed successfully", nil)
}

// Logout 用户登出
func (h *Handler) Logout(c *gin.Context) {
	// JWT是无状态的，客户端删除token即可
	securecookie.ClearAuthenticatedSessionCookies(c, h.cookieOptions)
	response.SuccessWithMessage(c, "Logged out successfully", nil)
}
