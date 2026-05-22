package model

import "time"

// BrowseHistory 浏览记录模型
type BrowseHistory struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     int64     `json:"user_id" gorm:"not null;index:idx_user_time,priority:1"`
	TargetType string    `json:"target_type" gorm:"type:varchar(20);not null;comment:photo/wish/message/shake/checkin/activity"`
	TargetID   int64     `json:"target_id" gorm:"not null"`
	ActivityID *int64    `json:"activity_id" gorm:"default:null"`
	Title      string    `json:"title" gorm:"type:varchar(128);default:''"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime;index:idx_user_time,priority:2,sort:desc"`
}

func (BrowseHistory) TableName() string {
	return "browse_history"
}

// 浏览目标类型常量
const (
	BrowseTypePhoto    = "photo"
	BrowseTypeWish     = "wish"
	BrowseTypeShake    = "shake"
	BrowseTypeCheckin  = "checkin"
	// Deprecated: BrowseTypeWedding 已废弃，请使用 BrowseTypeActivity
	// 保留此常量仅用于历史数据兼容，新代码不应再使用
	BrowseTypeWedding  = "wedding"
	BrowseTypeActivity = "activity" // 活动浏览（推荐使用）
)
