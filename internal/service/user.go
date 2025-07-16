package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"wg-manager/internal/model"
	"wg-manager/pkg/logger"
)

// UserService 用户服务接口
type UserService interface {
	CreateUser(req *CreateUserRequest) (*model.User, error)
	GetUserByID(id uint64) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	UpdateUser(id uint64, req *UpdateUserRequest) (*model.User, error)
	DeleteUser(id uint64) error
	ListUsers(req *ListUsersRequest) (*ListUsersResponse, error)
	ActivateUser(id uint64) error
	DeactivateUser(id uint64) error
	ResetPassword(id uint64, newPassword string) error
	ChangePassword(id uint64, oldPassword, newPassword string) error
	AssignRole(userID, roleID uint64) error
	RemoveRole(userID, roleID uint64) error
	GetUserRoles(userID uint64) ([]model.Role, error)
	GetUserPermissions(userID uint64) ([]model.Permission, error)
}

// userService 用户服务实现
type userService struct {
	db     *gorm.DB
	redis  *redis.Client
	logger logger.Logger
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, redis *redis.Client, logger logger.Logger) UserService {
	return &userService{
		db:     db,
		redis:  redis,
		logger: logger,
	}
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username   string           `json:"username" binding:"required,min=3,max=50"`
	Email      string           `json:"email" binding:"required,email"`
	Password   string           `json:"password" binding:"required,min=6"`
	RealName   string           `json:"real_name"`
	Phone      string           `json:"phone"`
	Department string           `json:"department"`
	UserType   model.UserType   `json:"user_type"`
	Status     model.UserStatus `json:"status"`
	RoleIDs    []uint64         `json:"role_ids"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email      string           `json:"email" binding:"omitempty,email"`
	RealName   string           `json:"real_name"`
	Phone      string           `json:"phone"`
	Department string           `json:"department"`
	UserType   model.UserType   `json:"user_type"`
	Status     model.UserStatus `json:"status"`
}

// ListUsersRequest 用户列表请求
type ListUsersRequest struct {
	Page     int              `json:"page" form:"page"`
	Size     int              `json:"size" form:"size"`
	Search   string           `json:"search" form:"search"`
	UserType model.UserType   `json:"user_type" form:"user_type"`
	Status   model.UserStatus `json:"status" form:"status"`
	SortBy   string           `json:"sort_by" form:"sort_by"`
	SortDesc bool             `json:"sort_desc" form:"sort_desc"`
}

// ListUsersResponse 用户列表响应
type ListUsersResponse struct {
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
	Items []model.User `json:"items"`
}

// CreateUser 创建用户
func (s *userService) CreateUser(req *CreateUserRequest) (*model.User, error) {
	// 检查用户名是否已存在
	var existingUser model.User
	if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, fmt.Errorf("username already exists")
	} else if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to check username: %w", err)
	}

	// 检查邮箱是否已存在
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, fmt.Errorf("email already exists")
	} else if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}

	// 生成盐值
	salt, err := generateSalt()
	if err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// 加密密码
	passwordHash, err := hashPassword(req.Password, salt)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 设置默认值
	if req.UserType == "" {
		req.UserType = model.UserTypeIndividual
	}
	if req.Status == "" {
		req.Status = model.UserStatusPending
	}

	// 创建用户
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Salt:         salt,
		RealName:     req.RealName,
		Phone:        req.Phone,
		Department:   req.Department,
		UserType:     req.UserType,
		Status:       req.Status,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// 分配角色
	if len(req.RoleIDs) > 0 {
		for _, roleID := range req.RoleIDs {
			if err := s.AssignRole(user.ID, roleID); err != nil {
				s.logger.Error("Failed to assign role", "user_id", user.ID, "role_id", roleID, "error", err)
			}
		}
	} else {
		// 默认分配普通用户角色
		var normalRole model.Role
		if err := s.db.Where("name = ?", "normal_user").First(&normalRole).Error; err == nil {
			s.AssignRole(user.ID, normalRole.ID)
		}
	}

	s.logger.Info("User created", "user_id", user.ID, "username", user.Username)
	return user, nil
}

// GetUserByID 根据ID获取用户
func (s *userService) GetUserByID(id uint64) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *userService) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (s *userService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(id uint64, req *UpdateUserRequest) (*model.User, error) {
	user, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// 检查邮箱是否已被其他用户使用
	if req.Email != "" && req.Email != user.Email {
		var existingUser model.User
		if err := s.db.Where("email = ? AND id != ?", req.Email, id).First(&existingUser).Error; err == nil {
			return nil, fmt.Errorf("email already exists")
		} else if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		user.Email = req.Email
	}

	// 更新字段
	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Department != "" {
		user.Department = req.Department
	}
	if req.UserType != "" {
		user.UserType = req.UserType
	}
	if req.Status != "" {
		user.Status = req.Status
	}

	if err := s.db.Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.Info("User updated", "user_id", user.ID, "username", user.Username)
	return user, nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(id uint64) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	// 软删除：更新状态为已删除
	user.Status = model.UserStatusDeleted
	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	s.logger.Info("User deleted", "user_id", user.ID, "username", user.Username)
	return nil
}

// ListUsers 获取用户列表
func (s *userService) ListUsers(req *ListUsersRequest) (*ListUsersResponse, error) {
	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}
	if req.Size > 100 {
		req.Size = 100
	}

	query := s.db.Model(&model.User{})

	// 搜索条件
	if req.Search != "" {
		query = query.Where("username ILIKE ? OR email ILIKE ? OR real_name ILIKE ?",
			"%"+req.Search+"%", "%"+req.Search+"%", "%"+req.Search+"%")
	}

	// 过滤条件
	if req.UserType != "" {
		query = query.Where("user_type = ?", req.UserType)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// 排序
	orderBy := "created_at"
	if req.SortBy != "" {
		orderBy = req.SortBy
	}
	if req.SortDesc {
		orderBy += " DESC"
	}
	query = query.Order(orderBy)

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// 分页查询
	var users []model.User
	offset := (req.Page - 1) * req.Size
	if err := query.Offset(offset).Limit(req.Size).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return &ListUsersResponse{
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
		Items: users,
	}, nil
}

// ActivateUser 激活用户
func (s *userService) ActivateUser(id uint64) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	user.Status = model.UserStatusActive
	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to activate user: %w", err)
	}

	s.logger.Info("User activated", "user_id", user.ID, "username", user.Username)
	return nil
}

// DeactivateUser 停用用户
func (s *userService) DeactivateUser(id uint64) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	user.Status = model.UserStatusSuspended
	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	s.logger.Info("User deactivated", "user_id", user.ID, "username", user.Username)
	return nil
}

// generateSalt 生成盐值
func generateSalt() (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return hex.EncodeToString(salt), nil
}

// hashPassword 加密密码
func hashPassword(password, salt string) (string, error) {
	// 使用SHA256+盐值进行第一次哈希
	h := sha256.New()
	h.Write([]byte(password + salt))
	firstHash := hex.EncodeToString(h.Sum(nil))

	// 使用bcrypt进行第二次哈希
	hash, err := bcrypt.GenerateFromPassword([]byte(firstHash), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// ResetPassword 重置密码
func (s *userService) ResetPassword(id uint64, newPassword string) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	// 生成新的盐值
	salt, err := generateSalt()
	if err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// 加密新密码
	passwordHash, err := hashPassword(newPassword, salt)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.PasswordHash = passwordHash
	user.Salt = salt
	user.FailedLoginCount = 0
	user.LockedUntil = nil

	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to reset password: %w", err)
	}

	s.logger.Info("Password reset", "user_id", user.ID, "username", user.Username)
	return nil
}

// ChangePassword 修改密码
func (s *userService) ChangePassword(id uint64, oldPassword, newPassword string) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	// 验证旧密码
	if !VerifyPassword(oldPassword, user.Salt, user.PasswordHash) {
		return fmt.Errorf("old password is incorrect")
	}

	// 生成新的盐值
	salt, err := generateSalt()
	if err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// 加密新密码
	passwordHash, err := hashPassword(newPassword, salt)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.PasswordHash = passwordHash
	user.Salt = salt

	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to change password: %w", err)
	}

	s.logger.Info("Password changed", "user_id", user.ID, "username", user.Username)
	return nil
}

// AssignRole 分配角色
func (s *userService) AssignRole(userID, roleID uint64) error {
	// 检查用户是否存在
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// 检查角色是否存在
	var role model.Role
	if err := s.db.First(&role, roleID).Error; err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// 检查是否已经分配了该角色
	var existingUserRole model.UserRole
	if err := s.db.Where("user_id = ? AND role_id = ?", userID, roleID).First(&existingUserRole).Error; err == nil {
		return fmt.Errorf("role already assigned")
	} else if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("failed to check existing role: %w", err)
	}

	// 创建用户角色关联
	userRole := &model.UserRole{
		UserID:    userID,
		RoleID:    roleID,
		GrantedAt: time.Now(),
	}

	if err := s.db.Create(userRole).Error; err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	s.logger.Info("Role assigned", "user_id", userID, "role_id", roleID)
	return nil
}

// RemoveRole 移除角色
func (s *userService) RemoveRole(userID, roleID uint64) error {
	if err := s.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&model.UserRole{}).Error; err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}

	s.logger.Info("Role removed", "user_id", userID, "role_id", roleID)
	return nil
}

// GetUserRoles 获取用户角色
func (s *userService) GetUserRoles(userID uint64) ([]model.Role, error) {
	var roles []model.Role
	if err := s.db.Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	return roles, nil
}

// GetUserPermissions 获取用户权限
func (s *userService) GetUserPermissions(userID uint64) ([]model.Permission, error) {
	var permissions []model.Permission
	if err := s.db.Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Distinct().
		Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	return permissions, nil
}

// VerifyPassword 验证密码
func VerifyPassword(password, salt, hash string) bool {
	// 使用SHA256+盐值进行第一次哈希
	h := sha256.New()
	h.Write([]byte(password + salt))
	firstHash := hex.EncodeToString(h.Sum(nil))

	// 使用bcrypt验证
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(firstHash))
	return err == nil
}
