package interceptor

import (
	"context"
	"time"

	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/infrastructure/metrics"
	"go.uber.org/zap"
)

// Interceptor 拦截器接口
type Interceptor interface {
	Before(ctx context.Context, req interface{}) (context.Context, error)
	After(ctx context.Context, resp interface{}, err error) error
}

// AuthInterceptor 认证拦截器
type AuthInterceptor struct {
	logger logger.Logger
}

// NewAuthInterceptor 创建认证拦截器
func NewAuthInterceptor(logger logger.Logger) *AuthInterceptor {
	return &AuthInterceptor{
		logger: logger,
	}
}

// Before 请求前处理
func (i *AuthInterceptor) Before(ctx context.Context, req interface{}) (context.Context, error) {
	// 实现认证逻辑
	i.logger.Debug("Auth interceptor before", zap.Any("request", req))
	return ctx, nil
}

// After 请求后处理
func (i *AuthInterceptor) After(ctx context.Context, resp interface{}, err error) error {
	i.logger.Debug("Auth interceptor after", zap.Any("response", resp), zap.Error(err))
	return nil
}

// LoggingInterceptor 日志拦截器
type LoggingInterceptor struct {
	logger logger.Logger
}

// NewLoggingInterceptor 创建日志拦截器
func NewLoggingInterceptor(logger logger.Logger) *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger,
	}
}

// Before 请求前处理
func (i *LoggingInterceptor) Before(ctx context.Context, req interface{}) (context.Context, error) {
	startTime := time.Now()
	ctx = context.WithValue(ctx, "start_time", startTime)
	
	i.logger.Info("Request started",
		zap.Any("request", req),
		zap.Time("start_time", startTime))
	
	return ctx, nil
}

// After 请求后处理
func (i *LoggingInterceptor) After(ctx context.Context, resp interface{}, err error) error {
	startTime, ok := ctx.Value("start_time").(time.Time)
	if !ok {
		startTime = time.Now()
	}
	
	duration := time.Since(startTime)
	
	if err != nil {
		i.logger.Error("Request failed",
			zap.Any("response", resp),
			zap.Duration("duration", duration),
			zap.Error(err))
	} else {
		i.logger.Info("Request completed",
			zap.Any("response", resp),
			zap.Duration("duration", duration))
	}
	
	return nil
}

// MetricsInterceptor 监控拦截器
type MetricsInterceptor struct {
	metrics metrics.Metrics
	logger  logger.Logger
}

// NewMetricsInterceptor 创建监控拦截器
func NewMetricsInterceptor(metrics metrics.Metrics, logger logger.Logger) *MetricsInterceptor {
	return &MetricsInterceptor{
		metrics: metrics,
		logger:  logger,
	}
}

// Before 请求前处理
func (i *MetricsInterceptor) Before(ctx context.Context, req interface{}) (context.Context, error) {
	startTime := time.Now()
	ctx = context.WithValue(ctx, "metrics_start_time", startTime)
	return ctx, nil
}

// After 请求后处理
func (i *MetricsInterceptor) After(ctx context.Context, resp interface{}, err error) error {
	startTime, ok := ctx.Value("metrics_start_time").(time.Time)
	if !ok {
		return nil
	}
	
	duration := time.Since(startTime)
	
	// 记录请求指标
	// 这里需要根据具体的请求类型来记录不同的指标
	// 示例：记录HTTP请求指标
	// i.metrics.HTTPRequestsTotal.WithLabelValues("POST", "/api/users", "200").Inc()
	// i.metrics.HTTPRequestDuration.WithLabelValues("POST", "/api/users").Observe(duration.Seconds())
	
	i.logger.Debug("Metrics recorded",
		zap.Duration("duration", duration),
		zap.Error(err))
	
	return nil
}

// RateLimitInterceptor 限流拦截器
type RateLimitInterceptor struct {
	logger logger.Logger
}

// NewRateLimitInterceptor 创建限流拦截器
func NewRateLimitInterceptor(logger logger.Logger) *RateLimitInterceptor {
	return &RateLimitInterceptor{
		logger: logger,
	}
}

// Before 请求前处理
func (i *RateLimitInterceptor) Before(ctx context.Context, req interface{}) (context.Context, error) {
	// 实现限流逻辑
	i.logger.Debug("Rate limit check", zap.Any("request", req))
	return ctx, nil
}

// After 请求后处理
func (i *RateLimitInterceptor) After(ctx context.Context, resp interface{}, err error) error {
	i.logger.Debug("Rate limit after", zap.Any("response", resp), zap.Error(err))
	return nil
}

// ValidationInterceptor 验证拦截器
type ValidationInterceptor struct {
	logger logger.Logger
}

// NewValidationInterceptor 创建验证拦截器
func NewValidationInterceptor(logger logger.Logger) *ValidationInterceptor {
	return &ValidationInterceptor{
		logger: logger,
	}
}

// Before 请求前处理
func (i *ValidationInterceptor) Before(ctx context.Context, req interface{}) (context.Context, error) {
	// 实现请求验证逻辑
	i.logger.Debug("Request validation", zap.Any("request", req))
	return ctx, nil
}

// After 请求后处理
func (i *ValidationInterceptor) After(ctx context.Context, resp interface{}, err error) error {
	i.logger.Debug("Response validation", zap.Any("response", resp), zap.Error(err))
	return nil
}

// Chain 拦截器链
type Chain struct {
	interceptors []Interceptor
}

// NewChain 创建拦截器链
func NewChain(interceptors ...Interceptor) *Chain {
	return &Chain{
		interceptors: interceptors,
	}
}

// Add 添加拦截器
func (c *Chain) Add(interceptor Interceptor) {
	c.interceptors = append(c.interceptors, interceptor)
}

// Execute 执行拦截器链
func (c *Chain) Execute(ctx context.Context, req interface{}, handler func(context.Context, interface{}) (interface{}, error)) (interface{}, error) {
	// 执行前置拦截器
	for _, interceptor := range c.interceptors {
		var err error
		ctx, err = interceptor.Before(ctx, req)
		if err != nil {
			return nil, err
		}
	}
	
	// 执行处理器
	resp, err := handler(ctx, req)
	
	// 执行后置拦截器（逆序）
	for i := len(c.interceptors) - 1; i >= 0; i-- {
		if err := c.interceptors[i].After(ctx, resp, err); err != nil {
			return resp, err
		}
	}
	
	return resp, err
}
