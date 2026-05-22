package model

import "time"

// Guest 来宾模型
type Guest struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityID  int64      `json:"activity_id" gorm:"not null;index:idx_activity"`
	Name        string     `json:"name" gorm:"type:varchar(32);not null"`
	Phone       *string    `json:"phone" gorm:"type:varchar(20);default:null;index"`
	SeatName    string     `json:"seat_name" gorm:"column:seat_name;type:varchar(32);default:'';comment:座位/桌号"`
	GroupName   string     `json:"group_name" gorm:"type:varchar(32);default:'';comment:分组"`
	CheckedIn   int8       `json:"checked_in" gorm:"type:tinyint;default:0;comment:是否签到"`
	CheckedInAt *time.Time `json:"checked_in_at" gorm:"default:null"`
	Invited     int8       `json:"invited" gorm:"type:tinyint;default:1;comment:是否已邀约"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `json:"deleted_at" gorm:"index"` // 软删除
}

func (Guest) TableName() string {
	return "guests"
}
