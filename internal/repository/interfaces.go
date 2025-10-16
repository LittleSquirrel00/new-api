package repository

import (
	"context"
	"github.com/QuantumNous/new-api/internal/dto"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	GetByID(ctx context.Context, id int) (*dto.User, error)
	GetByUsername(ctx context.Context, username string) (*dto.User, error)
	GetByEmail(ctx context.Context, email string) (*dto.User, error)
	List(ctx context.Context, req *dto.GetUsersRequest) ([]dto.User, int64, error)
	Create(ctx context.Context, user *dto.User) error
	Update(ctx context.Context, user *dto.User) error
	Delete(ctx context.Context, id int) error
}

// ChannelRepository 通道仓储接口
type ChannelRepository interface {
	GetByID(ctx context.Context, id int) (*dto.Channel, error)
	List(ctx context.Context, req *dto.GetChannelsRequest) ([]dto.Channel, int64, error)
	Create(ctx context.Context, channel *dto.Channel) error
	Update(ctx context.Context, channel *dto.Channel) error
	Delete(ctx context.Context, id int) error
}

// TokenRepository Token仓储接口
type TokenRepository interface {
	GetByID(ctx context.Context, id int) (*dto.Token, error)
	GetByKey(ctx context.Context, key string) (*dto.Token, error)
	List(ctx context.Context, req *dto.GetTokensRequest) ([]dto.Token, int64, error)
	Create(ctx context.Context, token *dto.Token) error
	Update(ctx context.Context, token *dto.Token) error
	Delete(ctx context.Context, id int) error
}

// LogRepository 日志仓储接口
type LogRepository interface {
	Create(ctx context.Context, log *dto.Log) error
	List(ctx context.Context, req *dto.GetLogsRequest) ([]dto.Log, int64, error)
	Delete(ctx context.Context, id int) error
}
