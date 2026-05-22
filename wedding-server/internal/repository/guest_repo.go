package repository

import (
	"context"
	"database/sql"
	"time"
)

// GuestRepo 来宾数据访问接口
type GuestRepo interface {
	Create(ctx context.Context, params *GuestCreateParams) (int64, error)
	GetByID(ctx context.Context, id int64) (*GuestRow, error)
	GetByActivity(ctx context.Context, activityID int64, page, pageSize int) ([]*GuestRow, int64, error)
	Search(ctx context.Context, activityID int64, keyword string) ([]*GuestRow, error)
	Update(ctx context.Context, id int64, params *GuestUpdateParams) error
	Delete(ctx context.Context, id int64) error
	CheckIn(ctx context.Context, id int64) error
	CancelCheckIn(ctx context.Context, id int64) error
	GetCheckinStats(ctx context.Context, activityID int64) (*CheckinStats, error)
	GetGroups(ctx context.Context, activityID int64) ([]string, error)
	BatchCreate(ctx context.Context, guests []*GuestCreateParams) (int64, error)
}

type GuestCreateParams struct {
	ActivityID int64
	Name       string
	Phone      *string
	SeatName   string // 原 TableName，改名为 SeatName
	GroupName  string
	Invited    int8
}

type GuestUpdateParams struct {
	Name      *string
	Phone     *string
	SeatName  *string // 原 TableName
	GroupName *string
	Invited   *int8
}

type GuestRow struct {
	ID          int64
	ActivityID  int64
	Name        string
	Phone       sql.NullString
	SeatName    string // 原 TableName
	GroupName   string
	CheckedIn   int8
	CheckedInAt *time.Time
	Invited     int8
}

type CheckinStats struct {
	Total      int64 `json:"total"`
	CheckedIn  int64 `json:"checked_in"`
	Unchecked  int64 `json:"unchecked"`
	ByGroup    []GroupStats `json:"by_group"`
}

type GroupStats struct {
	GroupName  string `json:"group_name"`
	Total      int64  `json:"total"`
	CheckedIn  int64  `json:"checked_in"`
}
