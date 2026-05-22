package model

import "time"

// Wish 祝福模型
type Wish struct {
	ID         int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityID  int64      `json:"activity_id" gorm:"not null;index:idx_activity_status_created,priority:1;composite:idx_activity_status_created"`
	UserID     int64      `json:"user_id" gorm:"not null;index"`
	Content    string     `json:"content" gorm:"type:text;not null;comment:祝福内容"`
	ImageURL   string     `json:"image_url" gorm:"type:varchar(512);default:'';comment:配图"`
	LikeCount  int        `json:"like_count" gorm:"type:int;default:0;comment:点赞数"`
	Status     string     `json:"status" gorm:"type:varchar(20);default:'approved';comment:pending/approved/rejected"`
	ReviewedAt *time.Time `json:"reviewed_at" gorm:"default:null"`
	ReviewedBy *int64     `json:"reviewed_by" gorm:"default:null"`
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt  *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (Wish) TableName() string {
	return "wishes"
}

// 审核状态常量
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// 注意：TargetType* 常量统一定义在 like.go
