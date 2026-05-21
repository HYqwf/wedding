package repository

import (
	"context"
)

// WeddingRepo 婚礼数据访问接口
type WeddingRepo interface {
	Create(ctx context.Context, params *WeddingCreateParams) (int64, error)
	GetByID(ctx context.Context, id int64) (*WeddingRow, error)
	GetByInviteCode(ctx context.Context, code string) (*WeddingRow, error)
	GetByCreator(ctx context.Context, creatorID int64) ([]*WeddingRow, error)
	Update(ctx context.Context, id int64, params *WeddingUpdateParams) error
	GetPublicWeddings(ctx context.Context, page, pageSize int) ([]*WeddingRow, int64, error)
	GetWeddingStats(ctx context.Context, weddingID int64) (*WeddingStats, error)
	GetByDateRange(ctx context.Context, startDate, endDate string) ([]*WeddingRow, error)
}

type WeddingCreateParams struct {
	GroomName   string
	BrideName   string
	WeddingDate string
	Venue       string
	CoverURL    string
	Description string
	InviteCode  string
	CreatorID   int64
	IsPublic    int8
	ShakeConfig string
}

type WeddingUpdateParams struct {
	GroomName   *string
	BrideName   *string
	WeddingDate *string
	Venue       *string
	CoverURL    *string
	Description *string
	Status      *string
	IsPublic    *int8
	ShakeConfig *string
	CityCode    *string // 城市代码 (QWeather location ID)
	Location    *string // 详细地址
}

type WeddingRow struct {
	ID          int64
	GroomName   string
	BrideName   string
	WeddingDate string
	Venue       string
	CoverURL    string
	Description string
	Status      string
	InviteCode  string
	CreatorID   int64
	IsPublic    int8
	ShakeConfig string
	CityCode    string // 城市代码
	Location    string // 详细地址
}

type WeddingStats struct {
	TotalGuests    int64 `json:"total_guests"`
	CheckedInCount int64 `json:"checked_in_count"`
	TotalWishes    int64 `json:"total_wishes"`
	TotalPhotos    int64 `json:"total_photos"`
	TotalLikes     int64 `json:"total_likes"`
	TotalGames     int64 `json:"total_games"`
}

// WeddingMemberRepo 婚礼成员数据访问接口
type WeddingMemberRepo interface {
	AddMember(ctx context.Context, weddingID, userID int64, role string, guestID *int64) error
	GetRole(ctx context.Context, weddingID, userID int64) (string, error)
	GetMembers(ctx context.Context, weddingID int64) ([]*WeddingMemberRow, error)
	GetUserWeddings(ctx context.Context, userID int64) ([]*WeddingMemberWithWedding, error)
	RemoveMember(ctx context.Context, weddingID, userID int64) error
	IsMember(ctx context.Context, weddingID, userID int64) (bool, error)
}

type WeddingMemberRow struct {
	ID        int64
	WeddingID int64
	UserID    int64
	Role      string
	GuestID   *int64
}

type WeddingMemberWithWedding struct {
	WeddingMemberRow
	WeddingRow
}
