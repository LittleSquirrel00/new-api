package service

import (
	"context"
	"github.com/QuantumNous/new-api/internal/dto"
)

// UserService 用户服务接口
type UserService interface {
	GetUser(ctx context.Context, id int) (*dto.User, error)
	GetUsers(ctx context.Context, req *dto.GetUsersRequest) (*dto.GetUsersResponse, error)
	CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.User, error)
	UpdateUser(ctx context.Context, id int, req *dto.UpdateUserRequest) (*dto.User, error)
	DeleteUser(ctx context.Context, id int) error
}

// ChannelService 通道服务接口
type ChannelService interface {
	GetChannel(ctx context.Context, id int) (*dto.Channel, error)
	GetChannels(ctx context.Context, req *dto.GetChannelsRequest) (*dto.GetChannelsResponse, error)
	CreateChannel(ctx context.Context, req *dto.CreateChannelRequest) (*dto.Channel, error)
	UpdateChannel(ctx context.Context, id int, req *dto.UpdateChannelRequest) (*dto.Channel, error)
	DeleteChannel(ctx context.Context, id int) error
	TestChannel(ctx context.Context, id int) error
}

// TokenService Token服务接口
type TokenService interface {
	GetToken(ctx context.Context, id int) (*dto.Token, error)
	GetTokens(ctx context.Context, req *dto.GetTokensRequest) (*dto.GetTokensResponse, error)
	CreateToken(ctx context.Context, req *dto.CreateTokenRequest) (*dto.Token, error)
	UpdateToken(ctx context.Context, id int, req *dto.UpdateTokenRequest) (*dto.Token, error)
	DeleteToken(ctx context.Context, id int) error
}

// AuthService 认证服务接口
type AuthService interface {
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	Logout(ctx context.Context, token string) error
	RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error)
	ValidateToken(ctx context.Context, token string) (*dto.User, error)
}

// NotificationService 通知服务接口
type NotificationService interface {
	SendEmail(ctx context.Context, req *dto.SendEmailRequest) error
	SendNotification(ctx context.Context, req *dto.SendNotificationRequest) error
}
