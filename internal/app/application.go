package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/cache"
	"github.com/QuantumNous/new-api/internal/infrastructure/database"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/infrastructure/metrics"
	"github.com/QuantumNous/new-api/internal/infrastructure/queue"
	"github.com/QuantumNous/new-api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Application 应用结构
type Application struct {
	config   *config.Config
	logger   logger.Logger
	database database.Database
	cache    cache.Cache
	metrics  metrics.Metrics
	queue    queue.Queue
	
	// 服务
	userService         service.UserService
	channelService      service.ChannelService
	tokenService        service.TokenService
	authService         service.AuthService
	notificationService service.NotificationService
	
	// HTTP服务器
	server *http.Server
}

// NewApplication 创建应用实例
func NewApplication(
	cfg *config.Config,
	log logger.Logger,
	db database.Database,
	cache cache.Cache,
	metrics metrics.Metrics,
	queue queue.Queue,
	userService service.UserService,
	channelService service.ChannelService,
	tokenService service.TokenService,
	authService service.AuthService,
	notificationService service.NotificationService,
) *Application {
	return &Application{
		config:              cfg,
		logger:              log,
		database:            db,
		cache:               cache,
		metrics:             metrics,
		queue:               queue,
		userService:         userService,
		channelService:      channelService,
		tokenService:        tokenService,
		authService:         authService,
		notificationService: notificationService,
	}
}

// Start 启动应用
func (a *Application) Start() error {
	// 设置Gin模式
	gin.SetMode(a.config.Server.Mode)
	
	// 启动监控服务器
	if a.metrics != nil {
		if err := a.metrics.StartServer(); err != nil {
			a.logger.Error("Failed to start metrics server", zap.Error(err))
		}
	}
	
	// 启动任务队列
	if a.queue != nil {
		if err := a.queue.Start(); err != nil {
			a.logger.Error("Failed to start queue", zap.Error(err))
		}
	}
	
	// 创建HTTP服务器
	router := a.setupRouter()
	
	a.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", a.config.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(a.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(a.config.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(a.config.Server.IdleTimeout) * time.Second,
	}
	
	// 启动HTTP服务器
	go func() {
		a.logger.Info("Starting HTTP server", 
			zap.String("addr", a.server.Addr),
			zap.String("mode", a.config.Server.Mode))
		
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()
	
	// 启动pprof服务器（如果启用）
	if a.config.Server.EnablePprof {
		go a.startPprofServer()
	}
	
	a.logger.Info("Application started successfully")
	return nil
}

// Stop 停止应用
func (a *Application) Stop(ctx context.Context) error {
	a.logger.Info("Shutting down application...")
	
	// 停止HTTP服务器
	if a.server != nil {
		shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		
		if err := a.server.Shutdown(shutdownCtx); err != nil {
			a.logger.Error("Failed to shutdown HTTP server", zap.Error(err))
		}
	}
	
	// 停止任务队列
	if a.queue != nil {
		a.queue.Stop()
	}
	
	// 停止监控服务器
	if a.metrics != nil {
		a.metrics.Stop()
	}
	
	// 关闭数据库连接
	if a.database != nil {
		if err := a.database.Close(); err != nil {
			a.logger.Error("Failed to close database", zap.Error(err))
		}
	}
	
	// 关闭缓存连接
	if a.cache != nil {
		if err := a.cache.Close(); err != nil {
			a.logger.Error("Failed to close cache", zap.Error(err))
		}
	}
	
	// 同步日志
	if a.logger != nil {
		if err := a.logger.Sync(); err != nil {
			// 忽略同步错误
		}
	}
	
	a.logger.Info("Application stopped")
	return nil
}

// setupRouter 设置路由
func (a *Application) setupRouter() *gin.Engine {
	router := gin.New()
	
	// 全局中间件
	router.Use(gin.Recovery())
	router.Use(a.requestIDMiddleware())
	router.Use(a.loggingMiddleware())
	router.Use(a.corsMiddleware())
	
	// 健康检查
	router.GET("/health", a.healthCheck)
	router.GET("/ready", a.readinessCheck)
	
	// API路由
	api := router.Group("/api/v1")
	{
		// 认证相关
		auth := api.Group("/auth")
		{
			auth.POST("/login", a.login)
			auth.POST("/logout", a.logout)
			auth.POST("/refresh", a.refreshToken)
		}
		
		// 用户相关
		users := api.Group("/users")
		users.Use(a.authMiddleware())
		{
			users.GET("", a.getUsers)
			users.GET("/:id", a.getUser)
			users.POST("", a.createUser)
			users.PUT("/:id", a.updateUser)
			users.DELETE("/:id", a.deleteUser)
		}
		
		// 通道相关
		channels := api.Group("/channels")
		channels.Use(a.authMiddleware())
		{
			channels.GET("", a.getChannels)
			channels.GET("/:id", a.getChannel)
			channels.POST("", a.createChannel)
			channels.PUT("/:id", a.updateChannel)
			channels.DELETE("/:id", a.deleteChannel)
			channels.POST("/:id/test", a.testChannel)
		}
		
		// Token相关
		tokens := api.Group("/tokens")
		tokens.Use(a.authMiddleware())
		{
			tokens.GET("", a.getTokens)
			tokens.GET("/:id", a.getToken)
			tokens.POST("", a.createToken)
			tokens.PUT("/:id", a.updateToken)
			tokens.DELETE("/:id", a.deleteToken)
		}
	}
	
	// 监控指标
	if a.metrics != nil {
		router.GET(a.config.Metrics.Path, gin.WrapH(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 这里需要实现Prometheus指标处理
		})))
	}
	
	return router
}

// startPprofServer 启动pprof服务器
func (a *Application) startPprofServer() {
	pprofServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", a.config.Server.PprofPort),
		Handler: http.DefaultServeMux,
	}
	
	a.logger.Info("Starting pprof server", zap.String("addr", pprofServer.Addr))
	
	if err := pprofServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		a.logger.Error("Failed to start pprof server", zap.Error(err))
	}
}

// 中间件方法
func (a *Application) requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func (a *Application) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		
		c.Next()
		
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()
		
		if raw != "" {
			path = path + "?" + raw
		}
		
		a.logger.Info("HTTP Request",
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.String("client_ip", clientIP),
			zap.Int("body_size", bodySize),
			zap.String("request_id", c.GetString("request_id")))
	}
}

func (a *Application) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

func (a *Application) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 实现认证逻辑
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}
		
		// 验证token
		user, err := a.authService.ValidateToken(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}
		
		c.Set("user", user)
		c.Next()
	}
}

// 路由处理方法
func (a *Application) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

func (a *Application) readinessCheck(c *gin.Context) {
	// 检查数据库连接
	if err := a.database.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "database connection failed",
		})
		return
	}
	
	// 检查缓存连接
	if a.cache != nil {
		if err := a.cache.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not ready",
				"error":  "cache connection failed",
			})
			return
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().Unix(),
	})
}

// 其他路由处理方法（示例）
func (a *Application) login(c *gin.Context) {
	// 实现登录逻辑
	c.JSON(http.StatusOK, gin.H{"message": "login endpoint"})
}

func (a *Application) logout(c *gin.Context) {
	// 实现登出逻辑
	c.JSON(http.StatusOK, gin.H{"message": "logout endpoint"})
}

func (a *Application) refreshToken(c *gin.Context) {
	// 实现token刷新逻辑
	c.JSON(http.StatusOK, gin.H{"message": "refresh token endpoint"})
}

func (a *Application) getUsers(c *gin.Context) {
	// 实现获取用户列表逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get users endpoint"})
}

func (a *Application) getUser(c *gin.Context) {
	// 实现获取单个用户逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get user endpoint"})
}

func (a *Application) createUser(c *gin.Context) {
	// 实现创建用户逻辑
	c.JSON(http.StatusOK, gin.H{"message": "create user endpoint"})
}

func (a *Application) updateUser(c *gin.Context) {
	// 实现更新用户逻辑
	c.JSON(http.StatusOK, gin.H{"message": "update user endpoint"})
}

func (a *Application) deleteUser(c *gin.Context) {
	// 实现删除用户逻辑
	c.JSON(http.StatusOK, gin.H{"message": "delete user endpoint"})
}

func (a *Application) getChannels(c *gin.Context) {
	// 实现获取通道列表逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get channels endpoint"})
}

func (a *Application) getChannel(c *gin.Context) {
	// 实现获取单个通道逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get channel endpoint"})
}

func (a *Application) createChannel(c *gin.Context) {
	// 实现创建通道逻辑
	c.JSON(http.StatusOK, gin.H{"message": "create channel endpoint"})
}

func (a *Application) updateChannel(c *gin.Context) {
	// 实现更新通道逻辑
	c.JSON(http.StatusOK, gin.H{"message": "update channel endpoint"})
}

func (a *Application) deleteChannel(c *gin.Context) {
	// 实现删除通道逻辑
	c.JSON(http.StatusOK, gin.H{"message": "delete channel endpoint"})
}

func (a *Application) testChannel(c *gin.Context) {
	// 实现测试通道逻辑
	c.JSON(http.StatusOK, gin.H{"message": "test channel endpoint"})
}

func (a *Application) getTokens(c *gin.Context) {
	// 实现获取Token列表逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get tokens endpoint"})
}

func (a *Application) getToken(c *gin.Context) {
	// 实现获取单个Token逻辑
	c.JSON(http.StatusOK, gin.H{"message": "get token endpoint"})
}

func (a *Application) createToken(c *gin.Context) {
	// 实现创建Token逻辑
	c.JSON(http.StatusOK, gin.H{"message": "create token endpoint"})
}

func (a *Application) updateToken(c *gin.Context) {
	// 实现更新Token逻辑
	c.JSON(http.StatusOK, gin.H{"message": "update token endpoint"})
}

func (a *Application) deleteToken(c *gin.Context) {
	// 实现删除Token逻辑
	c.JSON(http.StatusOK, gin.H{"message": "delete token endpoint"})
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
