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

// channelRepository 通道仓储实现
type channelRepository struct {
	db     database.Database
	logger logger.Logger
}

// NewChannelRepository 创建通道仓储
func NewChannelRepository(db database.Database, logger logger.Logger) ChannelRepository {
	return &channelRepository{
		db:     db,
		logger: logger,
	}
}

// GetByID 根据ID获取通道
func (r *channelRepository) GetByID(ctx context.Context, id int) (*dto.Channel, error) {
	r.logger.Debug("Getting channel by ID", zap.Int("channel_id", id))
	
	var channel dto.Channel
	err := r.db.GetDB().WithContext(ctx).First(&channel, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("channel not found")
		}
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}
	
	return &channel, nil
}

// List 获取通道列表
func (r *channelRepository) List(ctx context.Context, req *dto.GetChannelsRequest) ([]dto.Channel, int64, error) {
	r.logger.Debug("Getting channel list", zap.Any("request", req))
	
	var channels []dto.Channel
	var total int64
	
	query := r.db.GetDB().WithContext(ctx).Model(&dto.Channel{})
	
	// 搜索条件
	if req.Search != "" {
		query = query.Where("name LIKE ?", "%"+req.Search+"%")
	}
	
	// 类型过滤
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count channels: %w", err)
	}
	
	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Find(&channels).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get channels: %w", err)
	}
	
	return channels, total, nil
}

// Create 创建通道
func (r *channelRepository) Create(ctx context.Context, channel *dto.Channel) error {
	r.logger.Debug("Creating channel", zap.String("name", channel.Name))
	
	if err := r.db.GetDB().WithContext(ctx).Create(channel).Error; err != nil {
		return fmt.Errorf("failed to create channel: %w", err)
	}
	
	return nil
}

// Update 更新通道
func (r *channelRepository) Update(ctx context.Context, channel *dto.Channel) error {
	r.logger.Debug("Updating channel", zap.Int("channel_id", channel.ID))
	
	if err := r.db.GetDB().WithContext(ctx).Save(channel).Error; err != nil {
		return fmt.Errorf("failed to update channel: %w", err)
	}
	
	return nil
}

// Delete 删除通道
func (r *channelRepository) Delete(ctx context.Context, id int) error {
	r.logger.Debug("Deleting channel", zap.Int("channel_id", id))
	
	if err := r.db.GetDB().WithContext(ctx).Delete(&dto.Channel{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete channel: %w", err)
	}
	
	return nil
}
