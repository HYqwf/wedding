package model

import "time"

// ShakeGame 摇一摇游戏模型
type ShakeGame struct {
	ID         int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ActivityID  int64      `json:"activity_id" gorm:"not null;index:idx_activity_created,priority:1"`
	Status     string     `json:"status" gorm:"type:varchar(20);default:'waiting';comment:waiting/countdown/playing/ended"`
	Duration   int        `json:"duration" gorm:"type:int;default:10;comment:游戏时长(秒)"`
	MaxPlayers int        `json:"max_players" gorm:"type:int;default:100"`
	StartedAt  *time.Time `json:"started_at" gorm:"default:null"`
	EndedAt    *time.Time `json:"ended_at" gorm:"default:null"`
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
}

func (ShakeGame) TableName() string {
	return "shake_games"
}

// ShakeScore 摇一摇成绩模型
type ShakeScore struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	GameID     int64     `json:"game_id" gorm:"not null;uniqueIndex:uk_game_user,priority:1"`
	UserID     int64     `json:"user_id" gorm:"not null;uniqueIndex:uk_game_user,priority:2"`
	ShakeCount int       `json:"shake_count" gorm:"type:int;default:0;comment:摇动次数"`
	Duration   int       `json:"duration" gorm:"type:int;default:0;comment:用时(ms)"`
	Rank       int       `json:"rank" gorm:"type:int;default:0;comment:最终排名"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (ShakeScore) TableName() string {
	return "shake_scores"
}

// 摇一摇状态常量
const (
	ShakeStatusWaiting   = "waiting"
	ShakeStatusCountdown = "countdown"
	ShakeStatusPlaying   = "playing"
	ShakeStatusEnded     = "ended"
)
