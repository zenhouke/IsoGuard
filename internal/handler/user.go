package handler

import (
	"net/http"
	"strconv"

	"wg-manager/internal/service"
	"wg-manager/pkg/logger"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService service.UserService
	logger      logger.Logger
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService service.UserService, logger logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// Response 通用响应结构
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// NewResponse 创建响应
func NewResponse(c *gin.Context, code int, message string, data interface{}) {
	requestID, _ := c.Get("request_id")
	c.JSON(code, Response{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: c.GetInt64("timestamp"),
		RequestID: requestID.(string),
	})
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(c *gin.Context, data interface{}) {
	NewResponse(c, http.StatusOK, "success", data)
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(c *gin.Context, code int, message string) {
	NewResponse(c, code, message, nil)
}

// Create 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body service.CreateUserRequest true "创建用户请求"
// @Success 200 {object} Response{data=object} "创建成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req service.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	user, err := h.userService.CreateUser(&req)
	if err != nil {
		h.logger.Error("Failed to create user", "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User created successfully", "user_id", user.ID)
	NewSuccessResponse(c, user)
}

// GetByID 根据ID获取用户
// @Summary 根据ID获取用户
// @Description 根据用户ID获取用户详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Success 200 {object} Response{data=object} "获取成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 404 {object} Response "用户不存在"
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		h.logger.Error("Failed to get user", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	NewSuccessResponse(c, user)
}

// Update 更新用户
// @Summary 更新用户
// @Description 更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Param request body service.UpdateUserRequest true "更新用户请求"
// @Success 200 {object} Response{data=object} "更新成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	user, err := h.userService.UpdateUser(id, &req)
	if err != nil {
		h.logger.Error("Failed to update user", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User updated successfully", "user_id", user.ID)
	NewSuccessResponse(c, user)
}

// Delete 删除用户
// @Summary 删除用户
// @Description 删除指定用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Success 200 {object} Response "删除成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		h.logger.Error("Failed to delete user", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User deleted successfully", "user_id", id)
	NewSuccessResponse(c, gin.H{"message": "User deleted successfully"})
}

// List 获取用户列表
// @Summary 获取用户列表
// @Description 获取用户列表，支持分页和筛选
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param page query int false "页码"
// @Param limit query int false "每页数量"
// @Param search query string false "搜索关键词"
// @Success 200 {object} Response{data=object} "获取成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	var req service.ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Error("Invalid query parameters", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid query parameters")
		return
	}

	response, err := h.userService.ListUsers(&req)
	if err != nil {
		h.logger.Error("Failed to list users", "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	NewSuccessResponse(c, response)
}

// Activate 激活用户
// @Summary 激活用户
// @Description 激活指定的用户账户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Success 200 {object} Response "激活成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id}/activate [post]
func (h *UserHandler) Activate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.ActivateUser(id); err != nil {
		h.logger.Error("Failed to activate user", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User activated successfully", "user_id", id)
	NewSuccessResponse(c, gin.H{"message": "User activated successfully"})
}

// Deactivate 停用用户
// @Summary 停用用户
// @Description 停用指定的用户账户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Success 200 {object} Response "停用成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id}/deactivate [post]
func (h *UserHandler) Deactivate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.DeactivateUser(id); err != nil {
		h.logger.Error("Failed to deactivate user", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("User deactivated successfully", "user_id", id)
	NewSuccessResponse(c, gin.H{"message": "User deactivated successfully"})
}

// ResetPassword 重置密码
// @Summary 重置用户密码
// @Description 管理员重置指定用户的密码
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Param request body object{new_password=string} true "重置密码请求"
// @Success 200 {object} Response "重置成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id}/reset-password [post]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req struct {
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	if err := h.userService.ResetPassword(id, req.NewPassword); err != nil {
		h.logger.Error("Failed to reset password", "user_id", id, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("Password reset successfully", "user_id", id)
	NewSuccessResponse(c, gin.H{"message": "Password reset successfully"})
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 用户修改自己的密码
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body object{old_password=string,new_password=string} true "修改密码请求"
// @Success 200 {object} Response "修改成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/change-password [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		NewErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	if err := h.userService.ChangePassword(userID.(uint64), req.OldPassword, req.NewPassword); err != nil {
		h.logger.Error("Failed to change password", "user_id", userID, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("Password changed successfully", "user_id", userID)
	NewSuccessResponse(c, gin.H{"message": "Password changed successfully"})
}

// AssignRole 分配角色
// @Summary 分配角色
// @Description 为用户分配角色
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Param request body object{role_id=uint64} true "分配角色请求"
// @Success 200 {object} Response "分配成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id}/assign-role [post]
func (h *UserHandler) AssignRole(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req struct {
		RoleID uint64 `json:"role_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request", "error", err)
		NewErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	if err := h.userService.AssignRole(userID, req.RoleID); err != nil {
		h.logger.Error("Failed to assign role", "user_id", userID, "role_id", req.RoleID, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("Role assigned successfully", "user_id", userID, "role_id", req.RoleID)
	NewSuccessResponse(c, gin.H{"message": "Role assigned successfully"})
}

// RemoveRole 移除角色
// @Summary 移除角色
// @Description 移除用户的指定角色
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path uint64 true "用户ID"
// @Param role_id path uint64 true "角色ID"
// @Success 200 {object} Response "移除成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "未认证"
// @Failure 500 {object} Response "服务器错误"
// @Router /users/{id}/roles/{role_id} [delete]
func (h *UserHandler) RemoveRole(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	roleIDStr := c.Param("role_id")
	roleID, err := strconv.ParseUint(roleIDStr, 10, 64)
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "Invalid role ID")
		return
	}

	if err := h.userService.RemoveRole(userID, roleID); err != nil {
		h.logger.Error("Failed to remove role", "user_id", userID, "role_id", roleID, "error", err)
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	h.logger.Info("Role removed successfully", "user_id", userID, "role_id", roleID)
	NewSuccessResponse(c, gin.H{"message": "Role removed successfully"})
}
