package repository

import (
	"context"
	"fmt"

	"github.com/QuantumNous/new-api/internal/dto"
	"github.com/QuantumNous/new-api/internal/infrastructure/database"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// logRepository 日志仓储实现
type logRepository struct {
	db     database.Database
	logger logger.Logger
}

// NewLogRepository 创建日志仓储
func NewLogRepository(db database.Database, logger logger.Logger) LogRepository {
	return &logRepository{
		db:     db,
		logger: logger,
	}
}

// Create 创建日志
func (r *logRepository) Create(ctx context.Context, log *dto.Log) error {
	r.logger.Debug("Creating log", zap.String("action", log.Action))
	
	if err := r.db.GetLogDB().WithContext(ctx).Create(log).Error; err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}
	
	return nil
}

// List 获取日志列表
func (r *logRepository) List(ctx context.Context, req *dto.GetLogsRequest) ([]dto.Log, int64, error) {
	r.logger.Debug("Getting log list", zap.Any("request", req))
	
	var logs []dto.Log
	var total int64
	
	query := r.db.GetLogDB().WithContext(ctx).Model(&dto.Log{})
	
	// 搜索条件
	if req.UserID > 0 {
		query = query.Where("user_id = ?", req.UserID)
	}
	
	if req.Action != "" {
		query = query.Where("action = ?", req.Action)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count logs: %w", err)
	}
	
	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get logs: %w", err)
	}
	
	return logs, total, nil
}

// Delete 删除日志
func (r *logRepository) Delete(ctx context.Context, id int) error {
	r.logger.Debug("Deleting log", zap.Int("log_id", id))
	
	if err := r.db.GetLogDB().WithContext(ctx).Delete(&dto.Log{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete log: %w", err)
	}
	
	return nil
}
