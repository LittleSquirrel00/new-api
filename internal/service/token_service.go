package service

import (
	"context"
	"fmt"

	"github.com/QuantumNous/new-api/internal/dto"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/repository"
	"go.uber.org/zap"
)

// tokenService Token服务实现
type tokenService struct {
	tokenRepo repository.TokenRepository
	logger    logger.Logger
}

// NewTokenService 创建Token服务
func NewTokenService(tokenRepo repository.TokenRepository, logger logger.Logger) TokenService {
	return &tokenService{
		tokenRepo: tokenRepo,
		logger:    logger,
	}
}

// GetToken 获取Token
func (s *tokenService) GetToken(ctx context.Context, id int) (*dto.Token, error) {
	s.logger.Debug("Getting token", zap.Int("token_id", id))
	
	token, err := s.tokenRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get token", zap.Int("token_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	
	return token, nil
}

// GetTokens 获取Token列表
func (s *tokenService) GetTokens(ctx context.Context, req *dto.GetTokensRequest) (*dto.GetTokensResponse, error) {
	s.logger.Debug("Getting tokens", zap.Any("request", req))
	
	tokens, total, err := s.tokenRepo.List(ctx, req)
	if err != nil {
		s.logger.Error("Failed to get tokens", zap.Error(err))
		return nil, fmt.Errorf("failed to get tokens: %w", err)
	}
	
	return &dto.GetTokensResponse{
		Tokens: tokens,
		Total:  total,
		Page:   req.Page,
		Size:   req.PageSize,
	}, nil
}

// CreateToken 创建Token
func (s *tokenService) CreateToken(ctx context.Context, req *dto.CreateTokenRequest) (*dto.Token, error) {
	s.logger.Debug("Creating token", zap.String("name", req.Name), zap.Int("user_id", req.UserID))
	
	token := &dto.Token{
		UserID: req.UserID,
		Name:   req.Name,
		Key:    generateTokenKey(),
		Status: 1, // Active
	}
	
	if err := s.tokenRepo.Create(ctx, token); err != nil {
		s.logger.Error("Failed to create token", zap.String("name", req.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to create token: %w", err)
	}
	
	s.logger.Info("Token created successfully", zap.Int("token_id", token.ID), zap.String("name", token.Name))
	return token, nil
}

// UpdateToken 更新Token
func (s *tokenService) UpdateToken(ctx context.Context, id int, req *dto.UpdateTokenRequest) (*dto.Token, error) {
	s.logger.Debug("Updating token", zap.Int("token_id", id))
	
	token, err := s.tokenRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get token for update", zap.Int("token_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	
	// 更新字段
	if req.Name != nil {
		token.Name = *req.Name
	}
	if req.Status != nil {
		token.Status = *req.Status
	}
	
	if err := s.tokenRepo.Update(ctx, token); err != nil {
		s.logger.Error("Failed to update token", zap.Int("token_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update token: %w", err)
	}
	
	s.logger.Info("Token updated successfully", zap.Int("token_id", token.ID))
	return token, nil
}

// DeleteToken 删除Token
func (s *tokenService) DeleteToken(ctx context.Context, id int) error {
	s.logger.Debug("Deleting token", zap.Int("token_id", id))
	
	if err := s.tokenRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete token", zap.Int("token_id", id), zap.Error(err))
		return fmt.Errorf("failed to delete token: %w", err)
	}
	
	s.logger.Info("Token deleted successfully", zap.Int("token_id", id))
	return nil
}

// generateTokenKey 生成Token密钥
func generateTokenKey() string {
	// 这里实现Token密钥生成逻辑
	return "sk-" + generateRandomString(32)
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}
