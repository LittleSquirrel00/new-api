package database

import (
	"fmt"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/internal/config"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database 数据库接口
type Database interface {
	GetDB() *gorm.DB
	GetLogDB() *gorm.DB
	Close() error
	Ping() error
}

// database 数据库实现
type database struct {
	db     *gorm.DB
	logDB  *gorm.DB
	config config.DatabaseConfig
	logger logger.Logger
}

// NewDatabase 创建数据库实例
func NewDatabase(cfg config.DatabaseConfig, log logger.Logger) (Database, error) {
	db, err := initDB(cfg, log, false)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize main database: %w", err)
	}

	var logDB *gorm.DB
	if cfg.LogDSN != "" {
		logDB, err = initDB(cfg, log, true)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize log database: %w", err)
		}
	} else {
		logDB = db
	}

	return &database{
		db:     db,
		logDB:  logDB,
		config: cfg,
		logger: log,
	}, nil
}

// initDB 初始化数据库连接
func initDB(cfg config.DatabaseConfig, log logger.Logger, isLog bool) (*gorm.DB, error) {
	var dsn string
	if isLog && cfg.LogDSN != "" {
		dsn = cfg.LogDSN
	} else {
		dsn = cfg.DSN
	}

	var db *gorm.DB
	var err error

	// 配置GORM日志级别
	var gormLogger logger.Interface
	if cfg.EnableDebug {
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		gormLogger = logger.Default.LogMode(logger.Silent)
	}

	gormConfig := &gorm.Config{
		Logger: gormLogger,
		PrepareStmt: true,
	}

	switch cfg.Type {
	case "mysql":
		// 检查parseTime参数
		if !strings.Contains(dsn, "parseTime") {
			if strings.Contains(dsn, "?") {
				dsn += "&parseTime=true"
			} else {
				dsn += "?parseTime=true"
			}
		}
		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
		}
		log.Info("Connected to MySQL database")

	case "postgresql":
		db, err = gorm.Open(postgres.New(postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: true,
		}), gormConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
		}
		log.Info("Connected to PostgreSQL database")

	case "sqlite":
		if dsn == "local" {
			dsn = "data.db"
		}
		db, err = gorm.Open(sqlite.Open(dsn), gormConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
		}
		log.Info("Connected to SQLite database")

	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Type)
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetime) * time.Second)

	return db, nil
}

// GetDB 获取主数据库连接
func (d *database) GetDB() *gorm.DB {
	return d.db
}

// GetLogDB 获取日志数据库连接
func (d *database) GetLogDB() *gorm.DB {
	return d.logDB
}

// Close 关闭数据库连接
func (d *database) Close() error {
	var errs []error

	if d.logDB != d.db {
		if sqlDB, err := d.logDB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("failed to close log database: %w", err))
			}
		}
	}

	if sqlDB, err := d.db.DB(); err == nil {
		if err := sqlDB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close main database: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("database close errors: %v", errs)
	}

	d.logger.Info("Database connections closed")
	return nil
}

// Ping 检查数据库连接
func (d *database) Ping() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// AutoMigrate 自动迁移数据库表结构
func (d *database) AutoMigrate(models ...interface{}) error {
	if err := d.db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}
	return nil
}

// Transaction 执行事务
func (d *database) Transaction(fn func(*gorm.DB) error) error {
	return d.db.Transaction(fn)
}
