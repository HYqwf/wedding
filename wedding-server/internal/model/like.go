package model

import "time"

// Like 点赞模型 (统一点赞表, 支持祝福和照片)
type Like struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TargetID   int64     `json:"target_id" gorm:"not null;uniqueIndex:uk_target_user,priority:1"`
	TargetType string    `json:"target_type" gorm:"type:varchar(20);not null;uniqueIndex:uk_target_user,priority:2;comment:wish/photo/message"`
	UserID     int64     `json:"user_id" gorm:"not null;uniqueIndex:uk_target_user,priority:3;index"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (Like) TableName() string {
	return "likes"
}

// 点赞目标类型常量
const (
	TargetTypeWish     = "wish"
	TargetTypePhoto    = "photo"
	TargetTypeMessage = "message" // 新增
)
