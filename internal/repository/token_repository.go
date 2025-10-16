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

// tokenRepository Token仓储实现
type tokenRepository struct {
	db     database.Database
	logger logger.Logger
}

// NewTokenRepository 创建Token仓储
func NewTokenRepository(db database.Database, logger logger.Logger) TokenRepository {
	return &tokenRepository{
		db:     db,
		logger: logger,
	}
}

// GetByID 根据ID获取Token
func (r *tokenRepository) GetByID(ctx context.Context, id int) (*dto.Token, error) {
	r.logger.Debug("Getting token by ID", zap.Int("token_id", id))
	
	var token dto.Token
	err := r.db.GetDB().WithContext(ctx).First(&token, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("token not found")
		}
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	
	return &token, nil
}

// GetByKey 根据密钥获取Token
func (r *tokenRepository) GetByKey(ctx context.Context, key string) (*dto.Token, error) {
	r.logger.Debug("Getting token by key", zap.String("key", key))
	
	var token dto.Token
	err := r.db.GetDB().WithContext(ctx).Where("key = ?", key).First(&token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("token not found")
		}
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	
	return &token, nil
}

// List 获取Token列表
func (r *tokenRepository) List(ctx context.Context, req *dto.GetTokensRequest) ([]dto.Token, int64, error) {
	r.logger.Debug("Getting token list", zap.Any("request", req))
	
	var tokens []dto.Token
	var total int64
	
	query := r.db.GetDB().WithContext(ctx).Model(&dto.Token{})
	
	// 搜索条件
	if req.Search != "" {
		query = query.Where("name LIKE ?", "%"+req.Search+"%")
	}
	
	// 用户ID过滤
	if req.UserID > 0 {
		query = query.Where("user_id = ?", req.UserID)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tokens: %w", err)
	}
	
	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Find(&tokens).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get tokens: %w", err)
	}
	
	return tokens, total, nil
}

// Create 创建Token
func (r *tokenRepository) Create(ctx context.Context, token *dto.Token) error {
	r.logger.Debug("Creating token", zap.String("name", token.Name))
	
	if err := r.db.GetDB().WithContext(ctx).Create(token).Error; err != nil {
		return fmt.Errorf("failed to create token: %w", err)
	}
	
	return nil
}

// Update 更新Token
func (r *tokenRepository) Update(ctx context.Context, token *dto.Token) error {
	r.logger.Debug("Updating token", zap.Int("token_id", token.ID))
	
	if err := r.db.GetDB().WithContext(ctx).Save(token).Error; err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}
	
	return nil
}

// Delete 删除Token
func (r *tokenRepository) Delete(ctx context.Context, id int) error {
	r.logger.Debug("Deleting token", zap.Int("token_id", id))
	
	if err := r.db.GetDB().WithContext(ctx).Delete(&dto.Token{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	
	return nil
}
