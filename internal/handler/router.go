package handler

import (
	"net/http"
	"time"

	"wg-manager/internal/middleware"
	"wg-manager/internal/service"
	"wg-manager/pkg/logger"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// RouterConfig 路由配置
type RouterConfig struct {
	UserService service.UserService
	AuthService service.AuthService

	Logger logger.Logger
}

// SetupRouter 设置路由
func SetupRouter(config *RouterConfig) *gin.Engine {
	router := gin.New()

	// 添加中间件
	router.Use(middleware.Logger(config.Logger))
	router.Use(middleware.Recovery(config.Logger))
	router.Use(middleware.CORS())
	router.Use(middleware.RequestID())

	// 健康检查
	// @Summary 健康检查
	// @Description 检查服务健康状态
	// @Tags 系统
	// @Produce json
	// @Success 200 {object} map[string]interface{} "服务正常"
	// @Router /health [get]
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
		})
	})

	// Swagger文档
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 初始化处理器
	userHandler := NewUserHandler(config.UserService, config.Logger)
	authHandler := NewAuthHandler(config.AuthService, config.Logger)

	// API路由组
	v1 := router.Group("/api/v1")
	{
		// 认证路由
		setupAuthRoutes(v1, authHandler, config.AuthService)

		// 需要认证的路由
		authenticated := v1.Group("")
		authenticated.Use(middleware.Auth(config.AuthService))
		{
			// 用户管理
			setupUserRoutes(authenticated, userHandler)

		}
	}

	return router
}

// setupAuthRoutes 设置认证路由
func setupAuthRoutes(rg *gin.RouterGroup, handler *AuthHandler, authService service.AuthService) {
	auth := rg.Group("/auth")
	{
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
		auth.POST("/logout", middleware.Auth(authService), handler.Logout)
		auth.GET("/profile", middleware.Auth(authService), handler.GetProfile)
		auth.POST("/verify", handler.VerifyToken)
	}
}

// setupUserRoutes 设置用户路由
func setupUserRoutes(rg *gin.RouterGroup, handler *UserHandler) {
	users := rg.Group("/users")
	{
		users.GET("", handler.List)
		users.POST("", handler.Create)
		users.GET("/:id", handler.GetByID)
		users.PUT("/:id", handler.Update)
		users.DELETE("/:id", handler.Delete)
		users.POST("/:id/activate", handler.Activate)
		users.POST("/:id/deactivate", handler.Deactivate)
		users.POST("/:id/reset-password", handler.ResetPassword)
		users.POST("/change-password", handler.ChangePassword)
		users.POST("/:id/assign-role", handler.AssignRole)
		users.DELETE("/:id/roles/:role_id", handler.RemoveRole)
	}
}
