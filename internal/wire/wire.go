//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/QuantumNous/new-api/internal/app"
	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/cache"
	"github.com/QuantumNous/new-api/internal/infrastructure/database"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/infrastructure/metrics"
	"github.com/QuantumNous/new-api/internal/infrastructure/queue"
	"github.com/QuantumNous/new-api/internal/repository"
	"github.com/QuantumNous/new-api/internal/service"
	"github.com/google/wire"
)

// InitializeApp 初始化应用
func InitializeApp() (*app.Application, error) {
	wire.Build(
		// 配置
		config.NewConfig,
		
		// 基础设施
		logger.NewLogger,
		database.NewDatabase,
		cache.NewRedisCache,
		metrics.NewMetrics,
		queue.NewQueue,
		
		// 仓储层
		repository.NewUserRepository,
		repository.NewChannelRepository,
		repository.NewTokenRepository,
		repository.NewLogRepository,
		
		// 服务层
		service.NewUserService,
		service.NewChannelService,
		service.NewTokenService,
		service.NewAuthService,
		service.NewNotificationService,
		
		// 应用层
		app.NewApplication,
	)
	return &app.Application{}, nil
}

// InitializeCoreApp 初始化精简版应用
func InitializeCoreApp() (*app.Application, error) {
	wire.Build(
		// 配置
		config.NewConfig,
		
		// 基础设施（精简版）
		logger.NewLogger,
		database.NewDatabase,
		cache.NewRedisCache,
		
		// 仓储层
		repository.NewUserRepository,
		repository.NewChannelRepository,
		repository.NewTokenRepository,
		
		// 服务层（精简版）
		service.NewUserService,
		service.NewChannelService,
		service.NewTokenService,
		service.NewAuthService,
		
		// 应用层
		app.NewApplication,
	)
	return &app.Application{}, nil
}
