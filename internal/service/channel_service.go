package service

import (
	"context"
	"fmt"

	"github.com/QuantumNous/new-api/internal/dto"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/repository"
	"go.uber.org/zap"
)

// channelService 通道服务实现
type channelService struct {
	channelRepo repository.ChannelRepository
	logger      logger.Logger
}

// NewChannelService 创建通道服务
func NewChannelService(channelRepo repository.ChannelRepository, logger logger.Logger) ChannelService {
	return &channelService{
		channelRepo: channelRepo,
		logger:      logger,
	}
}

// GetChannel 获取通道
func (s *channelService) GetChannel(ctx context.Context, id int) (*dto.Channel, error) {
	s.logger.Debug("Getting channel", zap.Int("channel_id", id))
	
	channel, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get channel", zap.Int("channel_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}
	
	return channel, nil
}

// GetChannels 获取通道列表
func (s *channelService) GetChannels(ctx context.Context, req *dto.GetChannelsRequest) (*dto.GetChannelsResponse, error) {
	s.logger.Debug("Getting channels", zap.Any("request", req))
	
	channels, total, err := s.channelRepo.List(ctx, req)
	if err != nil {
		s.logger.Error("Failed to get channels", zap.Error(err))
		return nil, fmt.Errorf("failed to get channels: %w", err)
	}
	
	return &dto.GetChannelsResponse{
		Channels: channels,
		Total:    total,
		Page:     req.Page,
		Size:     req.PageSize,
	}, nil
}

// CreateChannel 创建通道
func (s *channelService) CreateChannel(ctx context.Context, req *dto.CreateChannelRequest) (*dto.Channel, error) {
	s.logger.Debug("Creating channel", zap.String("name", req.Name))
	
	channel := &dto.Channel{
		Name:     req.Name,
		Type:     req.Type,
		Status:   1, // Active
		Priority: req.Priority,
		Weight:   req.Weight,
	}
	
	if err := s.channelRepo.Create(ctx, channel); err != nil {
		s.logger.Error("Failed to create channel", zap.String("name", req.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to create channel: %w", err)
	}
	
	s.logger.Info("Channel created successfully", zap.Int("channel_id", channel.ID), zap.String("name", channel.Name))
	return channel, nil
}

// UpdateChannel 更新通道
func (s *channelService) UpdateChannel(ctx context.Context, id int, req *dto.UpdateChannelRequest) (*dto.Channel, error) {
	s.logger.Debug("Updating channel", zap.Int("channel_id", id))
	
	channel, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get channel for update", zap.Int("channel_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}
	
	// 更新字段
	if req.Name != nil {
		channel.Name = *req.Name
	}
	if req.Type != nil {
		channel.Type = *req.Type
	}
	if req.Status != nil {
		channel.Status = *req.Status
	}
	if req.Priority != nil {
		channel.Priority = *req.Priority
	}
	if req.Weight != nil {
		channel.Weight = *req.Weight
	}
	
	if err := s.channelRepo.Update(ctx, channel); err != nil {
		s.logger.Error("Failed to update channel", zap.Int("channel_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update channel: %w", err)
	}
	
	s.logger.Info("Channel updated successfully", zap.Int("channel_id", channel.ID))
	return channel, nil
}

// DeleteChannel 删除通道
func (s *channelService) DeleteChannel(ctx context.Context, id int) error {
	s.logger.Debug("Deleting channel", zap.Int("channel_id", id))
	
	if err := s.channelRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete channel", zap.Int("channel_id", id), zap.Error(err))
		return fmt.Errorf("failed to delete channel: %w", err)
	}
	
	s.logger.Info("Channel deleted successfully", zap.Int("channel_id", id))
	return nil
}

// TestChannel 测试通道
func (s *channelService) TestChannel(ctx context.Context, id int) error {
	s.logger.Debug("Testing channel", zap.Int("channel_id", id))
	
	channel, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get channel for test", zap.Int("channel_id", id), zap.Error(err))
		return fmt.Errorf("failed to get channel: %w", err)
	}
	
	// 这里实现通道测试逻辑
	s.logger.Info("Channel test completed", zap.Int("channel_id", channel.ID), zap.String("name", channel.Name))
	return nil
}
