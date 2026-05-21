package model

import "time"

// Wedding 婚礼模型
type Wedding struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	GroomName   string    `json:"groom_name" gorm:"type:varchar(32);not null;comment:新郎名"`
	BrideName   string    `json:"bride_name" gorm:"type:varchar(32);not null;comment:新娘名"`
	WeddingDate string    `json:"wedding_date" gorm:"type:date;not null;comment:婚礼日期"`
	Venue       string    `json:"venue" gorm:"type:varchar(128);default:'';comment:场地"`
	CoverURL    string    `json:"cover_url" gorm:"type:varchar(512);default:'';comment:封面图"`
	Description string    `json:"description" gorm:"type:text;comment:婚礼简介"`
	Status      string    `json:"status" gorm:"type:varchar(20);default:'preparing';comment:preparing/ceremony/banquet/ended"`
	InviteCode  string    `json:"invite_code" gorm:"type:varchar(16);uniqueIndex;comment:邀请码"`
	CreatorID   int64     `json:"creator_id" gorm:"not null;index;comment:创建者user_id"`
	IsPublic    int8      `json:"is_public" gorm:"type:tinyint;default:0;comment:是否公开"`
	ShakeConfig string    `json:"shake_config" gorm:"type:json;comment:摇一摇配置"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (Wedding) TableName() string {
	return "weddings"
}

// WeddingMember 婚礼成员关系 (多对多)
type WeddingMember struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	WeddingID int64     `json:"wedding_id" gorm:"not null;uniqueIndex:uk_wedding_user"`
	UserID    int64     `json:"user_id" gorm:"not null;uniqueIndex:uk_wedding_user;index"`
	Role      string    `json:"role" gorm:"type:varchar(20);not null;comment:admin/host/guest"`
	GuestID   *int64    `json:"guest_id" gorm:"default:null;comment:关联guest表ID"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	DeletedAt *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (WeddingMember) TableName() string {
	return "wedding_members"
}

// 婚礼角色常量
const (
	RoleAdmin = "admin"
	RoleHost  = "host"
	RoleGuest = "guest"
)

// 婚礼状态常量
const (
	WeddingStatusPreparing = "preparing"
	WeddingStatusCeremony  = "ceremony"
	WeddingStatusBanquet   = "banquet"
	WeddingStatusEnded     = "ended"
)
