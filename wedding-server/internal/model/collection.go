package model

import "time"

// Collection 收藏模型
type Collection struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     int64     `json:"user_id" gorm:"not null;uniqueIndex:uk_user_target,priority:1;index"`
	TargetID   int64     `json:"target_id" gorm:"not null;uniqueIndex:uk_user_target,priority:2"`
	TargetType string    `json:"target_type" gorm:"type:varchar(20);not null;uniqueIndex:uk_user_target,priority:3;comment:photo/wish/message"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (Collection) TableName() string {
	return "collections"
}
