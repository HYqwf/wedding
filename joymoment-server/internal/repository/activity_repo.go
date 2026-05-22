package repository

import (
	"context"
	"time"
)

// ActivityRepo 活动数据访问接口
type ActivityRepo interface {
	Create(ctx context.Context, params *ActivityCreateParams) (int64, error)
	GetByID(ctx context.Context, id int64) (*ActivityRow, error)
	GetByInviteCode(ctx context.Context, code string) (*ActivityRow, error)
	GetByCreator(ctx context.Context, creatorID int64) ([]*ActivityRow, error)
	Update(ctx context.Context, id int64, params *ActivityUpdateParams) error
	GetPublicActivities(ctx context.Context, activityType string, page, pageSize int) ([]*ActivityRow, int64, error)
	GetActivityStats(ctx context.Context, activityID int64) (*ActivityStats, error)
	GetByDateRange(ctx context.Context, startDate, endDate string) ([]*ActivityRow, error)
}

type ActivityCreateParams struct {
	ActivityType string
	Title        string
	Organizers   string // JSON 字符串
	ActivityDate string
	Venue        string
	CoverURL     string
	Description  string
	InviteCode   string
	CreatorID    int64
	IsPublic     int8
	ShakeConfig  string
	ExtraConfig  string // 活动类型特化配置 JSON
}

type ActivityUpdateParams struct {
	ActivityType *string
	Title        *string
	Organizers   *string // JSON 字符串
	ActivityDate *string
	Venue        *string
	CoverURL     *string
	Description  *string
	Status       *string
	IsPublic     *int8
	ShakeConfig  *string
	ExtraConfig  *string
	CityCode     *string // 城市代码 (QWeather location ID)
	Location     *string // 详细地址
}

type ActivityRow struct {
	ID            int64
	ActivityType  string
	Title         string
	Organizers    string // JSON 字符串
	ActivityDate  string
	Venue         string
	CoverURL      string
	Description   string
	Status        string
	InviteCode    string
	CreatorID     int64
	IsPublic      int8
	ShakeConfig   string
	ExtraConfig   string
	CityCode      string
	Location      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ActivityStats struct {
	TotalGuests    int64 `json:"total_guests"`
	CheckedInCount int64 `json:"checked_in_count"`
	TotalWishes    int64 `json:"total_wishes"`
	TotalPhotos    int64 `json:"total_photos"`
	TotalLikes     int64 `json:"total_likes"`
	TotalGames     int64 `json:"total_games"`
}

// ActivityMemberRepo 活动成员数据访问接口
type ActivityMemberRepo interface {
	AddMember(ctx context.Context, activityID, userID int64, role string, guestID *int64) error
	GetRole(ctx context.Context, activityID, userID int64) (string, error)
	GetMembers(ctx context.Context, activityID int64) ([]*ActivityMemberRow, error)
	GetUserActivities(ctx context.Context, userID int64) ([]*ActivityMemberWithActivity, error)
	RemoveMember(ctx context.Context, activityID, userID int64) error
	IsMember(ctx context.Context, activityID, userID int64) (bool, error)
}

type ActivityMemberRow struct {
	ID         int64
	ActivityID int64
	UserID     int64
	Role       string
	GuestID    *int64
}

type ActivityMemberWithActivity struct {
	ActivityMemberRow
	ActivityRow
}
