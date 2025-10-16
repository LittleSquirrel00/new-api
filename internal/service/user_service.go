package service

import (
	"context"
	"fmt"

	"github.com/QuantumNous/new-api/internal/dto"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/repository"
	"go.uber.org/zap"
)

// userService 用户服务实现
type userService struct {
	userRepo repository.UserRepository
	logger   logger.Logger
}

// NewUserService 创建用户服务
func NewUserService(userRepo repository.UserRepository, logger logger.Logger) UserService {
	return &userService{
		userRepo: userRepo,
		logger:   logger,
	}
}

// GetUser 获取用户
func (s *userService) GetUser(ctx context.Context, id int) (*dto.User, error) {
	s.logger.Debug("Getting user", zap.Int("user_id", id))
	
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get user", zap.Int("user_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

// GetUsers 获取用户列表
func (s *userService) GetUsers(ctx context.Context, req *dto.GetUsersRequest) (*dto.GetUsersResponse, error) {
	s.logger.Debug("Getting users", zap.Any("request", req))
	
	users, total, err := s.userRepo.List(ctx, req)
	if err != nil {
		s.logger.Error("Failed to get users", zap.Error(err))
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	
	return &dto.GetUsersResponse{
		Users: users,
		Total: total,
		Page:  req.Page,
		Size:  req.PageSize,
	}, nil
}

// CreateUser 创建用户
func (s *userService) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.User, error) {
	s.logger.Debug("Creating user", zap.String("username", req.Username))
	
	user := &dto.User{
		Username:    req.Username,
		Email:       req.Email,
		DisplayName: req.DisplayName,
		Role:        req.Role,
		Status:      1, // Active
	}
	
	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("Failed to create user", zap.String("username", req.Username), zap.Error(err))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	
	s.logger.Info("User created successfully", zap.Int("user_id", user.ID), zap.String("username", user.Username))
	return user, nil
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(ctx context.Context, id int, req *dto.UpdateUserRequest) (*dto.User, error) {
	s.logger.Debug("Updating user", zap.Int("user_id", id))
	
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get user for update", zap.Int("user_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	// 更新字段
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update user", zap.Int("user_id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	
	s.logger.Info("User updated successfully", zap.Int("user_id", user.ID))
	return user, nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(ctx context.Context, id int) error {
	s.logger.Debug("Deleting user", zap.Int("user_id", id))
	
	if err := s.userRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete user", zap.Int("user_id", id), zap.Error(err))
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	s.logger.Info("User deleted successfully", zap.Int("user_id", id))
	return nil
}
