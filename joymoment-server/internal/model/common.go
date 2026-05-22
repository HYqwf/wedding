package model

// CheckinRecord 签到记录模型 (复用 Guest 表的 checked_in 字段, 此表用于记录更详细的签到信息)
// 为保持简洁, 签到直接更新 guests 表
// 如需详细签到日志, 可使用此表

// AdminLog 管理员操作日志
type AdminLog struct {
	ID        int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64  `json:"user_id" gorm:"not null;index"`
	Action    string `json:"action" gorm:"type:varchar(64);not null;comment:操作类型"`
	Target    string `json:"target" gorm:"type:varchar(64);default:'';comment:操作对象"`
	Detail    string `json:"detail" gorm:"type:text;comment:操作详情"`
	IP        string `json:"ip" gorm:"type:varchar(45);default:'';comment:操作IP"`
}

func (AdminLog) TableName() string {
	return "admin_logs"
}
