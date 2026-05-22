package model

import "time"

// Activity 活动模型（替代原 Wedding 模型）
type Activity struct {
	ID            int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityType  string     `json:"activity_type" gorm:"type:varchar(20);not null;default:'wedding';index;comment:活动类型:birthday/anniversary/graduation/wedding"`
	Title         string     `json:"title" gorm:"type:varchar(128);not null;default:'';comment:活动标题"`
	Organizers    string     `json:"organizers" gorm:"type:json;not null;comment:主办方信息JSON"`
	ActivityDate  string     `json:"activity_date" gorm:"type:date;not null;comment:活动日期"`
	Venue         string     `json:"venue" gorm:"type:varchar(128);default:'';comment:场地"`
	CoverURL      string     `json:"cover_url" gorm:"type:varchar(512);default:'';comment:封面图"`
	Description   string     `json:"description" gorm:"type:text;comment:活动简介"`
	Status        string     `json:"status" gorm:"type:varchar(20);default:'draft';comment:draft/upcoming/ongoing/ended"`
	InviteCode    string     `json:"invite_code" gorm:"type:varchar(16);uniqueIndex;comment:邀请码"`
	CreatorID     int64      `json:"creator_id" gorm:"not null;index;comment:创建者user_id"`
	IsPublic      int8       `json:"is_public" gorm:"type:tinyint;default:0;comment:是否公开"`
	ShakeConfig   string     `json:"shake_config" gorm:"type:json;comment:摇一摇配置"`
	ExtraConfig   string     `json:"extra_config" gorm:"type:json;comment:活动类型特化配置"`
	CreatedAt     time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt     *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (Activity) TableName() string {
	return "activities"
}

// ActivityMember 活动成员关系 (多对多)
type ActivityMember struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityID  int64      `json:"activity_id" gorm:"not null;uniqueIndex:uk_activity_user,priority:1"`
	UserID      int64      `json:"user_id" gorm:"not null;uniqueIndex:uk_activity_user,priority:2;index"`
	Role        string     `json:"role" gorm:"type:varchar(20);not null;comment:admin/host/guest/organizer"`
	GuestID     *int64     `json:"guest_id" gorm:"default:null;comment:关联guest表ID"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	DeletedAt   *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (ActivityMember) TableName() string {
	return "activity_members"
}
