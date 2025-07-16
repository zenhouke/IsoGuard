package model

import (
	"time"

	"gorm.io/gorm"
)

// UserType 用户类型
type UserType string

const (
	UserTypeIndividual UserType = "individual" // 个人用户
	UserTypeEnterprise UserType = "enterprise" // 企业用户
	UserTypeSystem     UserType = "system"     // 系统用户
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"   // 待激活
	UserStatusActive    UserStatus = "active"    // 活跃
	UserStatusSuspended UserStatus = "suspended" // 暂停
	UserStatusDeleted   UserStatus = "deleted"   // 删除
)

// User 用户模型
type User struct {
	ID               uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Username         string     `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Email            string     `json:"email" gorm:"uniqueIndex;size:100;not null"`
	PasswordHash     string     `json:"-" gorm:"size:255;not null"`
	Salt             string     `json:"-" gorm:"size:32;not null"`
	RealName         string     `json:"real_name" gorm:"size:100"`
	Phone            string     `json:"phone" gorm:"size:20"`
	Department       string     `json:"department" gorm:"size:100"`
	UserType         UserType   `json:"user_type" gorm:"size:20;not null;default:individual"`
	Status           UserStatus `json:"status" gorm:"size:20;not null;default:pending"`
	LastLoginAt      *time.Time `json:"last_login_at"`
	LastLoginIP      string     `json:"last_login_ip" gorm:"size:45"`
	FailedLoginCount int        `json:"failed_login_count" gorm:"default:0"`
	LockedUntil      *time.Time `json:"locked_until"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	CreatedBy        *uint64    `json:"created_by"`
	UpdatedBy        *uint64    `json:"updated_by"`

	// 关联关系 - 已注释以避免循环依赖
	// Roles        []Role        `json:"roles" gorm:"many2many:user_roles;"`
	// IPAllocation *IPAllocation `json:"ip_allocation" gorm:"foreignKey:UserID"`
	// WGInterface  *WGInterface  `json:"wg_interface" gorm:"foreignKey:UserID"`
}

// Role 角色模型
type Role struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"uniqueIndex;size:50;not null"`
	DisplayName string    `json:"display_name" gorm:"size:100;not null"`
	Description string    `json:"description" gorm:"type:text"`
	IsSystem    bool      `json:"is_system" gorm:"default:false"`
	Status      string    `json:"status" gorm:"size:20;not null;default:active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联关系 - 已注释以避免循环依赖
	// Users       []User       `json:"users" gorm:"many2many:user_roles;"`
	// Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions;"`
}

// Permission 权限模型
type Permission struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"uniqueIndex;size:100;not null"`
	DisplayName string    `json:"display_name" gorm:"size:100;not null"`
	Resource    string    `json:"resource" gorm:"size:50;not null"`
	Action      string    `json:"action" gorm:"size:20;not null"`
	Description string    `json:"description" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`

	// 关联关系 - 已注释以避免循环依赖
	// Roles []Role `json:"roles" gorm:"many2many:role_permissions;"`
}

// UserRole 用户角色关联模型
type UserRole struct {
	ID        uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    uint64     `json:"user_id" gorm:"not null;index"`
	RoleID    uint64     `json:"role_id" gorm:"not null;index"`
	GrantedBy *uint64    `json:"granted_by"`
	GrantedAt time.Time  `json:"granted_at" gorm:"default:CURRENT_TIMESTAMP"`
	ExpiresAt *time.Time `json:"expires_at"`

	// 关联关系 - 已注释以避免循环依赖
	// User User `json:"user" gorm:"foreignKey:UserID"`
	// Role Role `json:"role" gorm:"foreignKey:RoleID"`
}

// RolePermission 角色权限关联模型
type RolePermission struct {
	ID           uint64 `json:"id" gorm:"primaryKey;autoIncrement"`
	RoleID       uint64 `json:"role_id" gorm:"not null;index"`
	PermissionID uint64 `json:"permission_id" gorm:"not null;index"`

	// 关联关系 - 已注释以避免循环依赖
	// Role       Role       `json:"role" gorm:"foreignKey:RoleID"`
	// Permission Permission `json:"permission" gorm:"foreignKey:PermissionID"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

func (Role) TableName() string {
	return "roles"
}

func (Permission) TableName() string {
	return "permissions"
}

func (UserRole) TableName() string {
	return "user_roles"
}

func (RolePermission) TableName() string {
	return "role_permissions"
}

// BeforeCreate GORM钩子：创建前
func (u *User) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	u.UpdatedAt = time.Now()
	return nil
}

// IsActive 检查用户是否活跃
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsLocked 检查用户是否被锁定
func (u *User) IsLocked() bool {
	return u.LockedUntil != nil && u.LockedUntil.After(time.Now())
}

// HasRole 检查用户是否拥有指定角色
// 注意：由于删除了关联字段，此方法需要通过数据库查询实现
func (u *User) HasRole(roleName string) bool {
	// TODO: 需要通过数据库查询用户角色
	// 暂时返回false，实际使用时需要通过service层查询
	return false
}

// HasPermission 检查用户是否拥有指定权限
// 注意：由于删除了关联字段，此方法需要通过数据库查询实现
func (u *User) HasPermission(resource, action string) bool {
	// TODO: 需要通过数据库查询用户权限
	// 暂时返回false，实际使用时需要通过service层查询
	return false
}
