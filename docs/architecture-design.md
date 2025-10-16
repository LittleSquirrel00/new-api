# 新架构设计文档

## 1. 架构概览

### 1.1 设计原则
- **依赖注入**: 使用Google Wire进行依赖管理
- **分层架构**: 清晰的分层结构，职责分离
- **可观测性**: 完整的日志、监控、链路追踪
- **可扩展性**: 支持微服务架构和服务发现
- **部署灵活性**: 支持精简部署和全量部署

### 1.2 技术栈
- **依赖注入**: google/wire
- **数据库**: gorm.io/gorm
- **日志**: uber-go/zap + lumberjack
- **配置**: spf13/viper
- **缓存**: go-redis/redis
- **验证**: go-playground/validator
- **监控**: prometheus/client_golang
- **服务发现**: etcd/client/v3
- **任务队列**: asynq
- **API文档**: swaggo/swag
- **Web框架**: gin-gonic/gin

## 2. 分层架构

```
┌─────────────────────────────────────────┐
│                API Layer                │  ← RESTful API接口
├─────────────────────────────────────────┤
│             Controller Layer            │  ← 控制器层
├─────────────────────────────────────────┤
│              Service Layer              │  ← 业务逻辑层
├─────────────────────────────────────────┤
│            Repository Layer             │  ← 数据访问层
├─────────────────────────────────────────┤
│            Infrastructure               │  ← 基础设施层
└─────────────────────────────────────────┘
```

## 3. 核心组件设计

### 3.1 依赖注入容器
```go
//go:build wireinject
// +build wireinject

package main

import (
    "github.com/google/wire"
    "github.com/QuantumNous/new-api/internal/app"
    "github.com/QuantumNous/new-api/internal/config"
    "github.com/QuantumNous/new-api/internal/infrastructure"
    "github.com/QuantumNous/new-api/internal/service"
    "github.com/QuantumNous/new-api/internal/repository"
)

func InitializeApp() (*app.Application, error) {
    wire.Build(
        config.NewConfig,
        infrastructure.NewLogger,
        infrastructure.NewDatabase,
        infrastructure.NewRedis,
        infrastructure.NewEtcd,
        infrastructure.NewAsynq,
        infrastructure.NewPrometheus,
        repository.NewUserRepository,
        repository.NewChannelRepository,
        service.NewUserService,
        service.NewChannelService,
        app.NewApplication,
    )
    return &app.Application{}, nil
}
```

### 3.2 配置管理
```go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    Etcd     EtcdConfig     `mapstructure:"etcd"`
    Log      LogConfig      `mapstructure:"log"`
    Metrics  MetricsConfig  `mapstructure:"metrics"`
}

type ServerConfig struct {
    Port         int    `mapstructure:"port" validate:"required,min=1,max=65535"`
    Mode         string `mapstructure:"mode" validate:"required,oneof=debug release test"`
    ReadTimeout  int    `mapstructure:"read_timeout"`
    WriteTimeout int    `mapstructure:"write_timeout"`
}
```

### 3.3 日志系统
```go
type Logger struct {
    *zap.Logger
    sugar *zap.SugaredLogger
}

func NewLogger(config LogConfig) (*Logger, error) {
    // 配置zap logger
    // 集成lumberjack进行日志轮转
    // 支持结构化日志和链路追踪
}
```

### 3.4 拦截器系统
```go
type Interceptor interface {
    Before(ctx context.Context, req interface{}) (context.Context, error)
    After(ctx context.Context, resp interface{}, err error) error
}

type AuthInterceptor struct {
    authService service.AuthService
}

type LoggingInterceptor struct {
    logger *Logger
}

type MetricsInterceptor struct {
    metrics *prometheus.Registry
}
```

## 4. 部署方案

### 4.1 精简部署 (Core)
- 核心业务功能
- 基础API接口
- 最小化依赖
- 适合资源受限环境

### 4.2 全量部署 (Full)
- 完整功能集
- 监控和指标
- 任务队列
- 服务发现
- 适合生产环境

## 5. 目录结构

```
internal/
├── app/                 # 应用入口
├── config/              # 配置管理
├── controller/          # 控制器层
├── service/             # 业务逻辑层
├── repository/          # 数据访问层
├── infrastructure/      # 基础设施层
│   ├── database/        # 数据库
│   ├── cache/           # 缓存
│   ├── queue/           # 任务队列
│   ├── metrics/         # 监控指标
│   └── discovery/       # 服务发现
├── middleware/          # 中间件
├── interceptor/         # 拦截器
├── dto/                 # 数据传输对象
├── entity/              # 实体对象
└── pkg/                 # 公共包
    ├── logger/          # 日志工具
    ├── validator/       # 验证工具
    └── utils/           # 工具函数
```

## 6. API设计规范

### 6.1 RESTful设计
- 使用标准HTTP方法
- 统一的响应格式
- 版本化API
- 完整的错误处理

### 6.2 响应格式
```go
type APIResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    RequestID string `json:"request_id"`
    Timestamp int64  `json:"timestamp"`
    Version   string `json:"version"`
}
```

## 7. 监控和可观测性

### 7.1 指标收集
- HTTP请求指标
- 业务指标
- 系统指标
- 自定义指标

### 7.2 日志管理
- 结构化日志
- 日志轮转
- 日志聚合
- 链路追踪

### 7.3 健康检查
- 服务健康状态
- 依赖服务状态
- 资源使用情况
