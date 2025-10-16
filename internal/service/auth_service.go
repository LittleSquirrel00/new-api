package service

import (
	"context"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/internal/dto"
	"github.com/QuantumNous/new-api/internal/infrastructure/logger"
	"github.com/QuantumNous/new-api/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

// authService 认证服务实现
type authService struct {
	userRepo repository.UserRepository
	logger   logger.Logger
	secret   string
}

// NewAuthService 创建认证服务
func NewAuthService(userRepo repository.UserRepository, logger logger.Logger, secret string) AuthService {
	return &authService{
		userRepo: userRepo,
		logger:   logger,
		secret:   secret,
	}
}

// Login 用户登录
func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	s.logger.Debug("User login attempt", zap.String("username", req.Username))
	
	// 验证用户凭据
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		s.logger.Error("Failed to get user for login", zap.String("username", req.Username), zap.Error(err))
		return nil, fmt.Errorf("invalid credentials")
	}
	
	// 这里应该验证密码哈希
	// if !verifyPassword(req.Password, user.PasswordHash) {
	//     return nil, fmt.Errorf("invalid credentials")
	// }
	
	// 生成JWT token
	token, err := s.generateToken(user.ID, user.Username)
	if err != nil {
		s.logger.Error("Failed to generate token", zap.String("username", req.Username), zap.Error(err))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	
	// 生成刷新token
	refreshToken, err := s.generateRefreshToken(user.ID)
	if err != nil {
		s.logger.Error("Failed to generate refresh token", zap.String("username", req.Username), zap.Error(err))
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	
	s.logger.Info("User logged in successfully", zap.Int("user_id", user.ID), zap.String("username", user.Username))
	
	return &dto.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    3600, // 1 hour
		User:         *user,
	}, nil
}

// Logout 用户登出
func (s *authService) Logout(ctx context.Context, token string) error {
	s.logger.Debug("User logout")
	
	// 这里可以实现token黑名单逻辑
	// 将token添加到黑名单中
	
	s.logger.Info("User logged out successfully")
	return nil
}

// RefreshToken 刷新Token
func (s *authService) RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	s.logger.Debug("Refreshing token")
	
	// 验证刷新token
	claims, err := s.validateRefreshToken(req.RefreshToken)
	if err != nil {
		s.logger.Error("Invalid refresh token", zap.Error(err))
		return nil, fmt.Errorf("invalid refresh token")
	}
	
	// 生成新的访问token
	token, err := s.generateToken(claims.UserID, claims.Username)
	if err != nil {
		s.logger.Error("Failed to generate new token", zap.Error(err))
		return nil, fmt.Errorf("failed to generate new token: %w", err)
	}
	
	s.logger.Info("Token refreshed successfully", zap.Int("user_id", claims.UserID))
	
	return &dto.RefreshTokenResponse{
		Token:     token,
		ExpiresIn: 3600, // 1 hour
	}, nil
}

// ValidateToken 验证Token
func (s *authService) ValidateToken(ctx context.Context, token string) (*dto.User, error) {
	s.logger.Debug("Validating token")
	
	// 解析JWT token
	claims, err := s.validateToken(token)
	if err != nil {
		s.logger.Error("Invalid token", zap.Error(err))
		return nil, fmt.Errorf("invalid token")
	}
	
	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		s.logger.Error("Failed to get user from token", zap.Int("user_id", claims.UserID), zap.Error(err))
		return nil, fmt.Errorf("user not found")
	}
	
	return user, nil
}

// generateToken 生成JWT token
func (s *authService) generateToken(userID int, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

// generateRefreshToken 生成刷新token
func (s *authService) generateRefreshToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

// validateToken 验证JWT token
func (s *authService) validateToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
		return claims, nil
	}
	
	return nil, fmt.Errorf("invalid token")
}

// validateRefreshToken 验证刷新token
func (s *authService) validateRefreshToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
		if claims.Type != "refresh" {
			return nil, fmt.Errorf("invalid token type")
		}
		return claims, nil
	}
	
	return nil, fmt.Errorf("invalid refresh token")
}

// TokenClaims JWT token claims
type TokenClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Type     string `json:"type,omitempty"`
	jwt.RegisteredClaims
}
