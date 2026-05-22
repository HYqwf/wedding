package model

import "time"

// Photo 照片模型
type Photo struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityID  int64      `json:"activity_id" gorm:"not null;index:idx_activity_status_created,priority:1"`
	UserID      int64      `json:"user_id" gorm:"not null;index"`
	URL         string     `json:"url" gorm:"type:varchar(512);not null;comment:图片CDN地址"`
	ThumbURL    string     `json:"thumb_url" gorm:"type:varchar(512);default:'';comment:缩略图"`
	Description string     `json:"description" gorm:"type:varchar(256);default:'';comment:描述"`
	LikeCount   int        `json:"like_count" gorm:"type:int;default:0"`
	IsFeatured  int8       `json:"is_featured" gorm:"type:tinyint;default:0;comment:是否精选"`
	Status      string     `json:"status" gorm:"type:varchar(20);default:'approved';comment:pending/approved/rejected"`
	ReviewedAt  *time.Time `json:"reviewed_at" gorm:"default:null"`
	ReviewedBy  *int64     `json:"reviewed_by" gorm:"default:null"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (Photo) TableName() string {
	return "photos"
}
