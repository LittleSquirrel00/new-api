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

// userRepository 用户仓储实现
type userRepository struct {
	db     database.Database
	logger logger.Logger
}

// NewUserRepository 创建用户仓储
func NewUserRepository(db database.Database, logger logger.Logger) UserRepository {
	return &userRepository{
		db:     db,
		logger: logger,
	}
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, id int) (*dto.User, error) {
	r.logger.Debug("Getting user by ID", zap.Int("user_id", id))
	
	var user dto.User
	err := r.db.GetDB().WithContext(ctx).First(&user, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*dto.User, error) {
	r.logger.Debug("Getting user by username", zap.String("username", username))
	
	var user dto.User
	err := r.db.GetDB().WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

// GetByEmail 根据邮箱获取用户
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*dto.User, error) {
	r.logger.Debug("Getting user by email", zap.String("email", email))
	
	var user dto.User
	err := r.db.GetDB().WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

// List 获取用户列表
func (r *userRepository) List(ctx context.Context, req *dto.GetUsersRequest) ([]dto.User, int64, error) {
	r.logger.Debug("Getting user list", zap.Any("request", req))
	
	var users []dto.User
	var total int64
	
	query := r.db.GetDB().WithContext(ctx).Model(&dto.User{})
	
	// 搜索条件
	if req.Search != "" {
		query = query.Where("username LIKE ? OR email LIKE ? OR display_name LIKE ?", 
			"%"+req.Search+"%", "%"+req.Search+"%", "%"+req.Search+"%")
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}
	
	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(offset).Limit(req.PageSize).Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}
	
	return users, total, nil
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *dto.User) error {
	r.logger.Debug("Creating user", zap.String("username", user.Username))
	
	if err := r.db.GetDB().WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, user *dto.User) error {
	r.logger.Debug("Updating user", zap.Int("user_id", user.ID))
	
	if err := r.db.GetDB().WithContext(ctx).Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

// Delete 删除用户
func (r *userRepository) Delete(ctx context.Context, id int) error {
	r.logger.Debug("Deleting user", zap.Int("user_id", id))
	
	if err := r.db.GetDB().WithContext(ctx).Delete(&dto.User{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	return nil
}
