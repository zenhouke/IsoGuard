package handler

import (
	"fmt"
	"net/http"

	"wg-manager/internal/service"
	"wg-manager/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService service.AuthService
	logger      logger.Logger
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService service.AuthService, logger logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body service.LoginRequest true "登录请求"
// @Success 200 {object} Response{data=service.LoginResponse} "登录成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "认证失败"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid login request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	// TODO: 验证验证码
	if req.Captcha != "" {
		// 这里应该验证验证码
	}

	response, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		h.logger.Error("Login failed", "username", req.Username, "error", err)
		NewErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}
	// 将Token写入Authorization头
	c.Header("Authorization", fmt.Sprintf("Bearer %s", response.AccessToken))

	h.logger.Info("User logged in successfully", "username", req.Username)
	NewSuccessResponse(c, response)
}

// RefreshToken 刷新令牌
// @Summary 刷新访问令牌
// @Description 使用刷新令牌获取新的访问令牌
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body object{refresh_token=string} true "刷新令牌请求"
// @Success 200 {object} Response{data=service.LoginResponse} "刷新成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "令牌无效"
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid refresh token request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	response, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		h.logger.Error("Token refresh failed", "error", err)
		NewErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	h.logger.Info("Token refreshed successfully")
	NewSuccessResponse(c, response)
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出接口
// @Tags 认证
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} Response "登出成功"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		NewErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// 从Authorization头获取token
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		NewErrorResponse(c, http.StatusBadRequest, "Authorization header required")
		return
	}

	// 提取token（去掉"Bearer "前缀）
	token := authHeader[7:]

	if err := h.authService.Logout(userID.(uint64), token); err != nil {
		h.logger.Error("Logout failed", "user_id", userID, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User logged out successfully", "user_id", userID)
	NewSuccessResponse(c, gin.H{"message": "Logged out successfully"})
}

// GetProfile 获取用户资料
// @Summary 获取用户资料
// @Description 获取当前登录用户的资料信息
// @Tags 认证
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} Response{data=object} "获取成功"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		NewErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// 从Authorization头获取token
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		NewErrorResponse(c, http.StatusBadRequest, "Authorization header required")
		return
	}

	token := authHeader[7:]
	user, err := h.authService.GetUserByToken(token)
	if err != nil {
		h.logger.Error("Failed to get user profile", "user_id", userID, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	NewSuccessResponse(c, user)
}

// VerifyToken 验证令牌
// @Summary 验证令牌
// @Description 验证访问令牌是否有效
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body object{token=string} true "验证令牌请求"
// @Success 200 {object} Response{data=object} "验证成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "令牌无效"
// @Router /auth/verify [post]
func (h *AuthHandler) VerifyToken(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid verify token request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	user_id, username, role, err := h.authService.ValidateToken(req.Token)
	if err != nil {
		h.logger.Error("Token validation failed", "error", err)
		NewErrorResponse(c, http.StatusUnauthorized, "Invalid token")
		return
	}

	NewSuccessResponse(c, gin.H{
		"valid":    true,
		"user_id":  user_id,
		"username": username,
		"role":     role,
	})
}
