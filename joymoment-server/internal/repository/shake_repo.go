package repository

import "context"

// ShakeRepo 摇一摇数据访问接口
type ShakeRepo interface {
	CreateGame(ctx context.Context, activityID int64, duration, maxPlayers int) (int64, error)
	GetGame(ctx context.Context, gameID int64) (*ShakeGameRow, error)
	GetLatestGame(ctx context.Context, activityID int64) (*ShakeGameRow, error)
	UpdateGameStatus(ctx context.Context, gameID int64, status string) error
	SubmitScore(ctx context.Context, params *ScoreCreateParams) (int64, error)
	GetRanking(ctx context.Context, gameID int64, limit int) ([]*ScoreRow, error)
	GetMyBestScore(ctx context.Context, activityID, userID int64) (*ScoreRow, error)
	GetGameHistory(ctx context.Context, activityID int64, page, pageSize int) ([]*ShakeGameRow, int64, error)
	UpdateRanks(ctx context.Context, gameID int64) error
}

type ShakeGameRow struct {
	ID         int64
	ActivityID int64
	Status     string
	Duration   int
	MaxPlayers int
	StartedAt  *string
	EndedAt    *string
	CreatedAt  string
}

type ScoreCreateParams struct {
	GameID     int64
	UserID     int64
	ShakeCount int
	Duration   int
}

type ScoreRow struct {
	ID         int64
	GameID     int64
	UserID     int64
	ShakeCount int
	Duration   int
	Rank       int
	CreatedAt  string
	// JOIN 字段
	NickName string `json:"nick_name"`
	Avatar   string `json:"avatar_url"`
}
