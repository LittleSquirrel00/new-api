package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// Cache 缓存接口
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, keys ...string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) error
	TTL(ctx context.Context, key string) (time.Duration, error)
	Incr(ctx context.Context, key string) (int64, error)
	Decr(ctx context.Context, key string) (int64, error)
	HGet(ctx context.Context, key, field string) (string, error)
	HSet(ctx context.Context, key string, values ...interface{}) error
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	HDel(ctx context.Context, key string, fields ...string) error
	LPush(ctx context.Context, key string, values ...interface{}) error
	RPush(ctx context.Context, key string, values ...interface{}) error
	LPop(ctx context.Context, key string) (string, error)
	RPop(ctx context.Context, key string) (string, error)
	LLen(ctx context.Context, key string) (int64, error)
	Close() error
	Ping(ctx context.Context) error
}

// redisCache Redis缓存实现
type redisCache struct {
	client *redis.Client
	config config.RedisConfig
	logger logger.Logger
}

// NewRedisCache 创建Redis缓存实例
func NewRedisCache(cfg config.RedisConfig, log logger.Logger) (Cache, error) {
	if !cfg.Enabled {
		return &noopCache{}, nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Info("Connected to Redis", zap.String("addr", cfg.Addr))

	return &redisCache{
		client: client,
		config: cfg,
		logger: log,
	}, nil
}

// Get 获取值
func (r *redisCache) Get(ctx context.Context, key string) (string, error) {
	result := r.client.Get(ctx, key)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return "", nil
		}
		return "", result.Err()
	}
	return result.Val(), nil
}

// Set 设置值
func (r *redisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

// Del 删除键
func (r *redisCache) Del(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (r *redisCache) Exists(ctx context.Context, keys ...string) (int64, error) {
	return r.client.Exists(ctx, keys...).Result()
}

// Expire 设置过期时间
func (r *redisCache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return r.client.Expire(ctx, key, expiration).Err()
}

// TTL 获取剩余过期时间
func (r *redisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return r.client.TTL(ctx, key).Result()
}

// Incr 递增
func (r *redisCache) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// Decr 递减
func (r *redisCache) Decr(ctx context.Context, key string) (int64, error) {
	return r.client.Decr(ctx, key).Result()
}

// HGet 获取哈希字段值
func (r *redisCache) HGet(ctx context.Context, key, field string) (string, error) {
	result := r.client.HGet(ctx, key, field)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return "", nil
		}
		return "", result.Err()
	}
	return result.Val(), nil
}

// HSet 设置哈希字段值
func (r *redisCache) HSet(ctx context.Context, key string, values ...interface{}) error {
	return r.client.HSet(ctx, key, values...).Err()
}

// HGetAll 获取所有哈希字段
func (r *redisCache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return r.client.HGetAll(ctx, key).Result()
}

// HDel 删除哈希字段
func (r *redisCache) HDel(ctx context.Context, key string, fields ...string) error {
	return r.client.HDel(ctx, key, fields...).Err()
}

// LPush 左推入列表
func (r *redisCache) LPush(ctx context.Context, key string, values ...interface{}) error {
	return r.client.LPush(ctx, key, values...).Err()
}

// RPush 右推入列表
func (r *redisCache) RPush(ctx context.Context, key string, values ...interface{}) error {
	return r.client.RPush(ctx, key, values...).Err()
}

// LPop 左弹出列表
func (r *redisCache) LPop(ctx context.Context, key string) (string, error) {
	result := r.client.LPop(ctx, key)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return "", nil
		}
		return "", result.Err()
	}
	return result.Val(), nil
}

// RPop 右弹出列表
func (r *redisCache) RPop(ctx context.Context, key string) (string, error) {
	result := r.client.RPop(ctx, key)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return "", nil
		}
		return "", result.Err()
	}
	return result.Val(), nil
}

// LLen 获取列表长度
func (r *redisCache) LLen(ctx context.Context, key string) (int64, error) {
	return r.client.LLen(ctx, key).Result()
}

// Close 关闭连接
func (r *redisCache) Close() error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}

// Ping 检查连接
func (r *redisCache) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// noopCache 空操作缓存（用于Redis未启用时）
type noopCache struct{}

func (n *noopCache) Get(ctx context.Context, key string) (string, error) {
	return "", nil
}

func (n *noopCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return nil
}

func (n *noopCache) Del(ctx context.Context, keys ...string) error {
	return nil
}

func (n *noopCache) Exists(ctx context.Context, keys ...string) (int64, error) {
	return 0, nil
}

func (n *noopCache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return nil
}

func (n *noopCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return -1, nil
}

func (n *noopCache) Incr(ctx context.Context, key string) (int64, error) {
	return 0, nil
}

func (n *noopCache) Decr(ctx context.Context, key string) (int64, error) {
	return 0, nil
}

func (n *noopCache) HGet(ctx context.Context, key, field string) (string, error) {
	return "", nil
}

func (n *noopCache) HSet(ctx context.Context, key string, values ...interface{}) error {
	return nil
}

func (n *noopCache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return make(map[string]string), nil
}

func (n *noopCache) HDel(ctx context.Context, key string, fields ...string) error {
	return nil
}

func (n *noopCache) LPush(ctx context.Context, key string, values ...interface{}) error {
	return nil
}

func (n *noopCache) RPush(ctx context.Context, key string, values ...interface{}) error {
	return nil
}

func (n *noopCache) LPop(ctx context.Context, key string) (string, error) {
	return "", nil
}

func (n *noopCache) RPop(ctx context.Context, key string) (string, error) {
	return "", nil
}

func (n *noopCache) LLen(ctx context.Context, key string) (int64, error) {
	return 0, nil
}

func (n *noopCache) Close() error {
	return nil
}

func (n *noopCache) Ping(ctx context.Context) error {
	return nil
}
