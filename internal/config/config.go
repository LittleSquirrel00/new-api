package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Etcd       EtcdConfig       `mapstructure:"etcd"`
	Log        LogConfig        `mapstructure:"log"`
	Metrics    MetricsConfig    `mapstructure:"metrics"`
	Queue      QueueConfig      `mapstructure:"queue"`
	Auth       AuthConfig       `mapstructure:"auth"`
	Deployment DeploymentConfig `mapstructure:"deployment"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int    `mapstructure:"port" validate:"required,min=1,max=65535"`
	Mode         string `mapstructure:"mode" validate:"required,oneof=debug release test"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	IdleTimeout  int    `mapstructure:"idle_timeout"`
	EnablePprof  bool   `mapstructure:"enable_pprof"`
	PprofPort    int    `mapstructure:"pprof_port"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type         string `mapstructure:"type" validate:"required,oneof=mysql postgresql sqlite"`
	DSN          string `mapstructure:"dsn"`
	LogDSN       string `mapstructure:"log_dsn"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxLifetime  int    `mapstructure:"max_lifetime"`
	EnableDebug  bool   `mapstructure:"enable_debug"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	Addr         string `mapstructure:"addr"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdleConns int    `mapstructure:"min_idle_conns"`
	MaxRetries   int    `mapstructure:"max_retries"`
}

// EtcdConfig Etcd配置
type EtcdConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	Endpoints  []string `mapstructure:"endpoints"`
	Username   string   `mapstructure:"username"`
	Password   string   `mapstructure:"password"`
	Timeout    int      `mapstructure:"timeout"`
	Namespace  string   `mapstructure:"namespace"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level" validate:"required,oneof=debug info warn error"`
	Format     string `mapstructure:"format" validate:"required,oneof=json console"`
	Output     string `mapstructure:"output" validate:"required,oneof=stdout file both"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
	Compress   bool   `mapstructure:"compress"`
}

// MetricsConfig 监控配置
type MetricsConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Port       int    `mapstructure:"port"`
	Path       string `mapstructure:"path"`
	EnablePprof bool  `mapstructure:"enable_pprof"`
}

// QueueConfig 任务队列配置
type QueueConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Redis    string `mapstructure:"redis"`
	Concurrency int `mapstructure:"concurrency"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	SessionSecret string `mapstructure:"session_secret" validate:"required"`
	CryptoSecret  string `mapstructure:"crypto_secret" validate:"required"`
	JWTSecret     string `mapstructure:"jwt_secret" validate:"required"`
	TokenExpiry   int    `mapstructure:"token_expiry"`
}

// DeploymentConfig 部署配置
type DeploymentConfig struct {
	Mode string `mapstructure:"mode" validate:"required,oneof=core full"`
}

// NewConfig 创建配置实例
func NewConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("/etc/new-api")

	// 设置环境变量前缀
	viper.SetEnvPrefix("NEW_API")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 3000)
	viper.SetDefault("server.mode", "release")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.idle_timeout", 120)
	viper.SetDefault("server.enable_pprof", false)
	viper.SetDefault("server.pprof_port", 8005)

	// Database defaults
	viper.SetDefault("database.type", "sqlite")
	viper.SetDefault("database.dsn", "local")
	viper.SetDefault("database.max_idle_conns", 100)
	viper.SetDefault("database.max_open_conns", 1000)
	viper.SetDefault("database.max_lifetime", 60)
	viper.SetDefault("database.enable_debug", false)

	// Redis defaults
	viper.SetDefault("redis.enabled", false)
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("redis.min_idle_conns", 5)
	viper.SetDefault("redis.max_retries", 3)

	// Etcd defaults
	viper.SetDefault("etcd.enabled", false)
	viper.SetDefault("etcd.endpoints", []string{"localhost:2379"})
	viper.SetDefault("etcd.timeout", 5)
	viper.SetDefault("etcd.namespace", "new-api")

	// Log defaults
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")
	viper.SetDefault("log.filename", "logs/app.log")
	viper.SetDefault("log.max_size", 100)
	viper.SetDefault("log.max_age", 30)
	viper.SetDefault("log.max_backups", 10)
	viper.SetDefault("log.compress", true)

	// Metrics defaults
	viper.SetDefault("metrics.enabled", true)
	viper.SetDefault("metrics.port", 9090)
	viper.SetDefault("metrics.path", "/metrics")
	viper.SetDefault("metrics.enable_pprof", false)

	// Queue defaults
	viper.SetDefault("queue.enabled", false)
	viper.SetDefault("queue.redis", "localhost:6379")
	viper.SetDefault("queue.concurrency", 10)

	// Auth defaults
	viper.SetDefault("auth.token_expiry", 3600)

	// Deployment defaults
	viper.SetDefault("deployment.mode", "full")
}

// IsCoreMode 检查是否为精简部署模式
func (c *Config) IsCoreMode() bool {
	return c.Deployment.Mode == "core"
}

// IsFullMode 检查是否为全量部署模式
func (c *Config) IsFullMode() bool {
	return c.Deployment.Mode == "full"
}
