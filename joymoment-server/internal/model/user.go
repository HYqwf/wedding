package model

import "time"

// User 用户模型
type User struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	OpenID    string    `json:"openid" gorm:"type:varchar(64);not null;uniqueIndex;comment:微信openid"`
	UnionID   string    `json:"union_id" gorm:"type:varchar(64);default:null;comment:微信unionid(多端)"`
	NickName  string    `json:"nick_name" gorm:"type:varchar(64);default:'';comment:昵称"`
	AvatarURL string    `json:"avatar_url" gorm:"type:varchar(512);default:'';comment:头像URL"`
	Phone     string    `json:"phone" gorm:"type:varchar(20);default:null;comment:手机号"`
	Status    int8      `json:"status" gorm:"type:tinyint;default:1;comment:1正常 0禁用"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserProfile 用户公开资料 (API 返回用, 隐藏敏感信息)
type UserProfile struct {
	ID        int64  `json:"id"`
	OpenID    string `json:"-"`                      // 不返回给前端
	UnionID   string `json:"-"`                      // 不返回给前端
	NickName  string `json:"nick_name"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone"`                  // 前端需要显示绑定状态
	Status    int8   `json:"status"`
}
