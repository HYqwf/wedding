package repository

import (
	"context"
	"database/sql"
)

// UserRepo 用户数据访问接口
type UserRepo interface {
	// Create 创建用户
	Create(ctx context.Context, user *UserCreateParams) (int64, error)
	// GetByOpenID 根据OpenID查询用户
	GetByOpenID(ctx context.Context, openID string) (*UserRow, error)
	// GetByID 根据ID查询用户
	GetByID(ctx context.Context, id int64) (*UserRow, error)
	// GetByPhone 根据手机号查询用户
	GetByPhone(ctx context.Context, phone string) (*UserRow, error)
	// UpdateNickname 更新昵称
	UpdateNickname(ctx context.Context, id int64, nickname string) error
	// UpdateAvatar 更新头像
	UpdateAvatar(ctx context.Context, id int64, avatarURL string) error
	// UpdatePhone 更新手机号
	UpdatePhone(ctx context.Context, id int64, phone string) error
	// UpdateStatus 更新状态
	UpdateStatus(ctx context.Context, id int64, status int8) error
	// UpdateUnionID 更新UnionID
	UpdateUnionID(ctx context.Context, id int64, unionID string) error
}

// UserCreateParams 创建用户参数
type UserCreateParams struct {
	OpenID    string
	UnionID   string
	NickName  string
	AvatarURL string
}

// UserRow 用户数据行 (数据库映射)
type UserRow struct {
	ID        int64
	OpenID    string
	UnionID   sql.NullString
	NickName  string
	AvatarURL string
	Phone     sql.NullString
	Status    int8
}
