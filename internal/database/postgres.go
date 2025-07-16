package database

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"wg-manager/internal/config"
	"wg-manager/internal/model"
)

// NewPostgreSQL 创建PostgreSQL数据库连接
func NewPostgreSQL(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := cfg.GetDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Info),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 获取底层sql.DB对象进行连接池配置
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to auto migrate: %w", err)
	}

	// 初始化基础数据
	if err := initializeData(db); err != nil {
		return nil, fmt.Errorf("failed to initialize data: %w", err)
	}

	return db, nil
}

// autoMigrate 自动迁移数据库表
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.UserRole{},
		&model.RolePermission{},
	)
}

// initializeData 初始化基础数据
func initializeData(db *gorm.DB) error {
	// 初始化系统角色
	if err := initializeRoles(db); err != nil {
		return err
	}

	// 初始化权限
	if err := initializePermissions(db); err != nil {
		return err
	}

	// 初始化角色权限关联
	if err := initializeRolePermissions(db); err != nil {
		return err
	}

	// 初始化管理用户
	if err := initializeAdminUser(db); err != nil {
		return err
	}

	return nil
}

// initializeRoles 初始化系统角色
func initializeRoles(db *gorm.DB) error {
	roles := []model.Role{
		{
			Name:        "admin",
			DisplayName: "系统管理员",
			Description: "拥有所有权限的系统管理员",
			IsSystem:    true,
			Status:      "active",
		},
		{
			Name:        "operator",
			DisplayName: "运维人员",
			Description: "负责系统运维和监控",
			IsSystem:    true,
			Status:      "active",
		},
		{
			Name:        "user_manager",
			DisplayName: "用户管理员",
			Description: "负责用户管理和权限分配",
			IsSystem:    true,
			Status:      "active",
		},
		{
			Name:        "normal_user",
			DisplayName: "普通用户",
			Description: "普通用户角色",
			IsSystem:    true,
			Status:      "active",
		},
	}

	for _, role := range roles {
		var existingRole model.Role
		if err := db.Where("name = ?", role.Name).First(&existingRole).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&role).Error; err != nil {
					return fmt.Errorf("failed to create role %s: %w", role.Name, err)
				}
			} else {
				return fmt.Errorf("failed to check role %s: %w", role.Name, err)
			}
		}
	}

	return nil
}

// initializePermissions 初始化权限
func initializePermissions(db *gorm.DB) error {
	permissions := []model.Permission{
		// 用户管理权限
		{Name: "user:create", DisplayName: "创建用户", Resource: "user", Action: "create"},
		{Name: "user:read", DisplayName: "查看用户", Resource: "user", Action: "read"},
		{Name: "user:update", DisplayName: "更新用户", Resource: "user", Action: "update"},
		{Name: "user:delete", DisplayName: "删除用户", Resource: "user", Action: "delete"},

		// 网络管理权限
		{Name: "network:create", DisplayName: "创建网络配置", Resource: "network", Action: "create"},
		{Name: "network:read", DisplayName: "查看网络配置", Resource: "network", Action: "read"},
		{Name: "network:update", DisplayName: "更新网络配置", Resource: "network", Action: "update"},
		{Name: "network:delete", DisplayName: "删除网络配置", Resource: "network", Action: "delete"},

		// 策略管理权限
		{Name: "policy:create", DisplayName: "创建策略", Resource: "policy", Action: "create"},
		{Name: "policy:read", DisplayName: "查看策略", Resource: "policy", Action: "read"},
		{Name: "policy:update", DisplayName: "更新策略", Resource: "policy", Action: "update"},
		{Name: "policy:delete", DisplayName: "删除策略", Resource: "policy", Action: "delete"},

		// 监控权限
		{Name: "monitoring:read", DisplayName: "查看监控", Resource: "monitoring", Action: "read"},

		// 系统管理权限
		{Name: "system:read", DisplayName: "查看系统信息", Resource: "system", Action: "read"},
		{Name: "system:update", DisplayName: "更新系统配置", Resource: "system", Action: "update"},
	}

	for _, permission := range permissions {
		var existingPermission model.Permission
		if err := db.Where("name = ?", permission.Name).First(&existingPermission).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&permission).Error; err != nil {
					return fmt.Errorf("failed to create permission %s: %w", permission.Name, err)
				}
			} else {
				return fmt.Errorf("failed to check permission %s: %w", permission.Name, err)
			}
		}
	}

	return nil
}

// initializeRolePermissions 初始化角色权限关联
func initializeRolePermissions(db *gorm.DB) error {
	// 管理员拥有所有权限
	var adminRole model.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
		return fmt.Errorf("failed to find admin role: %w", err)
	}

	var permissions []model.Permission
	if err := db.Find(&permissions).Error; err != nil {
		return fmt.Errorf("failed to find permissions: %w", err)
	}

	for _, permission := range permissions {
		var existingRolePermission model.RolePermission
		if err := db.Where("role_id = ? AND permission_id = ?", adminRole.ID, permission.ID).First(&existingRolePermission).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				rolePermission := model.RolePermission{
					RoleID:       adminRole.ID,
					PermissionID: permission.ID,
				}
				if err := db.Create(&rolePermission).Error; err != nil {
					return fmt.Errorf("failed to create role permission: %w", err)
				}
			} else {
				return fmt.Errorf("failed to check role permission: %w", err)
			}
		}
	}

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

// hashPassword 加密密码（与service/user.go中的逻辑保持一致）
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

// initializeAdminUser 初始化管理用户
func initializeAdminUser(db *gorm.DB) error {
	// 检查是否已存在管理用户
	var existingUser model.User
	if err := db.Where("username = ?", "admin").First(&existingUser).Error; err == nil {
		// 管理用户已存在，跳过创建
		return nil
	} else if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("failed to check existing admin user: %w", err)
	}

	// 生成随机盐
	salt, err := generateSalt()
	if err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// 默认密码：admin123
	password := "admin123"

	// 生成密码哈希（使用与service/user.go相同的逻辑）
	passwordHash, err := hashPassword(password, salt)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建管理用户
	adminUser := model.User{
		Username:     "admin",
		Email:        "admin@wg-manager.local",
		PasswordHash: passwordHash,
		Salt:         salt,
		RealName:     "系统管理员",
		UserType:     model.UserTypeSystem,
		Status:       model.UserStatusActive,
	}

	if err := db.Create(&adminUser).Error; err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	// 获取管理员角色
	var adminRole model.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
		return fmt.Errorf("failed to find admin role: %w", err)
	}

	// 为管理用户分配管理员角色
	userRole := model.UserRole{
		UserID: adminUser.ID,
		RoleID: adminRole.ID,
	}

	if err := db.Create(&userRole).Error; err != nil {
		return fmt.Errorf("failed to assign admin role to user: %w", err)
	}

	fmt.Printf("管理用户创建成功：\n")
	fmt.Printf("用户名: %s\n", adminUser.Username)
	fmt.Printf("邮箱: %s\n", adminUser.Email)
	fmt.Printf("默认密码: %s\n", password)
	fmt.Printf("请在首次登录后修改密码！\n")

	return nil
}
