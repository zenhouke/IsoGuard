package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"wg-manager/internal/config"
	"wg-manager/internal/model"
	"wg-manager/pkg/logger"
)

// AuthService 认证服务接口
type AuthService interface {
	Login(username, password string) (*LoginResponse, error)
	RefreshToken(refreshToken string) (*LoginResponse, error)
	Logout(userID uint64, token string) error
	ValidateToken(token string) (uint64, string, string, error)
	GetUserByToken(token string) (*model.User, error)
}

// authService 认证服务实现
type authService struct {
	db     *gorm.DB
	redis  *redis.Client
	config config.JWTConfig
	logger logger.Logger
}

// NewAuthService 创建认证服务
func NewAuthService(db *gorm.DB, redis *redis.Client, config config.JWTConfig, logger logger.Logger) AuthService {
	return &authService{
		db:     db,
		redis:  redis,
		config: config,
		logger: logger,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Captcha  string `json:"captcha"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"`
	UserInfo     *UserInfo `json:"user_info"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID          uint64   `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	RealName    string   `json:"real_name"`
	UserType    string   `json:"user_type"`
	Status      string   `json:"status"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// UserClaims JWT用户声明
type UserClaims struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Login 用户登录
func (s *authService) Login(username, password string) (*LoginResponse, error) {
	// 获取用户信息
	var user model.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("invalid username or password")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// 检查用户状态
	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// 检查用户是否被锁定
	if user.IsLocked() {
		return nil, fmt.Errorf("user account is locked")
	}

	// 验证密码
	if !VerifyPassword(password, user.Salt, user.PasswordHash) {
		// 增加失败登录次数
		user.FailedLoginCount++
		if user.FailedLoginCount >= 5 {
			// 锁定用户30分钟
			lockUntil := time.Now().Add(30 * time.Minute)
			user.LockedUntil = &lockUntil
		}
		s.db.Save(&user)
		return nil, fmt.Errorf("invalid username or password")
	}

	// 重置失败登录次数
	user.FailedLoginCount = 0
	user.LockedUntil = nil
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = "" // 这里应该从请求中获取IP
	s.db.Save(&user)

	// 生成JWT令牌
	accessToken, err := s.generateAccessToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.generateRefreshToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// 构建用户信息
	userInfo := s.buildUserInfo(&user)

	s.logger.Info("User logged in", "user_id", user.ID, "username", user.Username)

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.config.AccessTokenTTL,
		UserInfo:     userInfo,
	}, nil
}

// RefreshToken 刷新令牌
func (s *authService) RefreshToken(refreshToken string) (*LoginResponse, error) {
	// 验证refresh token
	claims, err := s.validateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// 获取用户信息
	var user model.User
	if err := s.db.First(&user, claims.UserID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// 检查用户状态
	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// 生成新的令牌
	accessToken, err := s.generateAccessToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.generateRefreshToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// 将旧的refresh token加入黑名单
	ctx := context.Background()
	s.redis.Set(ctx, fmt.Sprintf("blacklist:%s", refreshToken), "1", time.Duration(s.config.RefreshTokenTTL)*time.Second)

	userInfo := s.buildUserInfo(&user)

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    s.config.AccessTokenTTL,
		UserInfo:     userInfo,
	}, nil
}

// Logout 用户登出
func (s *authService) Logout(userID uint64, token string) error {
	// 将token加入黑名单
	ctx := context.Background()
	err := s.redis.Set(ctx, fmt.Sprintf("blacklist:%s", token), "1", time.Duration(s.config.AccessTokenTTL)*time.Second).Err()
	if err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	s.logger.Info("User logged out", "user_id", userID)
	return nil
}

// ValidateToken 验证令牌
func (s *authService) ValidateToken(tokenString string) (uint64, string, string, error) {
	// 检查token是否在黑名单中
	ctx := context.Background()
	if s.redis.Exists(ctx, fmt.Sprintf("blacklist:%s", tokenString)).Val() > 0 {
		return 0, "", "", fmt.Errorf("token is blacklisted")
	}

	// 解析JWT令牌
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.Secret), nil
	})

	if err != nil {
		return 0, "", "", fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return 0, "", "", fmt.Errorf("invalid token")
	}

	return claims.UserID, claims.Username, claims.Role, nil
}

// GetUserByToken 根据令牌获取用户
func (s *authService) GetUserByToken(token string) (*model.User, error) {
	userID, _, _, err := s.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &user, nil
}

// generateAccessToken 生成访问令牌
func (s *authService) generateAccessToken(user *model.User) (string, error) {
	// 获取用户主要角色
	primaryRole := "normal_user"

	// 通过数据库查询获取用户角色
	var roles []model.Role
	if err := s.db.Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", user.ID).
		Find(&roles).Error; err == nil && len(roles) > 0 {
		primaryRole = roles[0].Name
	}

	claims := &UserClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     primaryRole,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.config.AccessTokenTTL) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "wg-manager",
			Subject:   fmt.Sprintf("%d", user.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// generateRefreshToken 生成刷新令牌
func (s *authService) generateRefreshToken(user *model.User) (string, error) {
	claims := &UserClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.config.RefreshTokenTTL) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "wg-manager",
			Subject:   fmt.Sprintf("%d", user.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// validateRefreshToken 验证刷新令牌
func (s *authService) validateRefreshToken(tokenString string) (*UserClaims, error) {
	// 检查token是否在黑名单中
	ctx := context.Background()
	if s.redis.Exists(ctx, fmt.Sprintf("blacklist:%s", tokenString)).Val() > 0 {
		return nil, fmt.Errorf("token is blacklisted")
	}

	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// buildUserInfo 构建用户信息
func (s *authService) buildUserInfo(user *model.User) *UserInfo {
	// 通过数据库查询获取用户角色
	var roles []model.Role
	s.db.Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", user.ID).
		Find(&roles)

	roleNames := make([]string, len(roles))
	for i, role := range roles {
		roleNames[i] = role.Name
	}

	// 通过数据库查询获取用户权限
	var permissions []model.Permission
	s.db.Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", user.ID).
		Distinct().
		Find(&permissions)

	permissionNames := make([]string, len(permissions))
	for i, permission := range permissions {
		permissionNames[i] = permission.Name
	}

	return &UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		RealName:    user.RealName,
		UserType:    string(user.UserType),
		Status:      string(user.Status),
		Roles:       roleNames,
		Permissions: permissionNames,
	}
}
