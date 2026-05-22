package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/repository"
)

var (
	// ErrGameNotFound 游戏不存在
	ErrGameNotFound = errors.New("游戏不存在")
	// ErrGameNotStarted 游戏未开始
	ErrGameNotStarted = errors.New("游戏未开始")
	// ErrGameEnded 游戏已结束
	ErrGameEnded = errors.New("游戏已结束")
	// ErrAlreadyJoined 已参与游戏
	ErrAlreadyJoined = errors.New("已参与该游戏")
)

// ShakeService 摇一摇游戏服务
type ShakeService struct {
	repos *repository.MySQLRepos
}

// NewShakeService 创建摇一摇游戏服务
func NewShakeService(repos *repository.MySQLRepos) *ShakeService {
	return &ShakeService{repos: repos}
}

// Join 加入游戏
func (s *ShakeService) Join(ctx context.Context, activityID int64, userID int64) (*JoinGameResult, error) {
	// 获取当前正在进行的游戏
	game, err := s.repos.Shake.GetLatestGame(ctx, activityID)
	if err != nil {
		// 没有进行中的游戏
		return &JoinGameResult{
			GameID:    0,
			Status:    "waiting",
			HasJoined: false,
		}, nil
	}

	// 检查游戏状态
	if game.Status == "ended" {
		return nil, ErrGameEnded
	}

	if game.Status == "countdown" {
		return &JoinGameResult{
			GameID:    game.ID,
			Status:    game.Status,
			HasJoined: false,
			Message:   "游戏即将开始",
		}, nil
	}

	if game.Status == "waiting" {
		return &JoinGameResult{
			GameID:    game.ID,
			Status:    game.Status,
			HasJoined: false,
			Message:   "等待游戏开始",
		}, nil
	}

	// 游戏进行中
	return &JoinGameResult{
		GameID:    game.ID,
		Status:    game.Status,
		HasJoined: true,
		Message:   "游戏进行中",
	}, nil
}

// JoinGameResult 加入游戏结果
type JoinGameResult struct {
	GameID    int64  `json:"game_id"`
	Status    string `json:"status"`
	HasJoined bool   `json:"has_joined"`
	Message   string `json:"message,omitempty"`
}

// SubmitScore 提交分数
func (s *ShakeService) SubmitScore(ctx context.Context, userID int64, gameID int64, shakeCount int, duration int) (*ScoreResult, error) {
	// 检查游戏是否存在
	game, err := s.repos.Shake.GetGame(ctx, gameID)
	if err != nil {
		return nil, ErrGameNotFound
	}

	// 检查游戏状态
	if game.Status != "playing" {
		return nil, ErrGameNotStarted
	}

	// 提交分数
	params := &repository.ScoreCreateParams{
		GameID:     gameID,
		UserID:     userID,
		ShakeCount: shakeCount,
		Duration:   duration,
	}

	scoreID, err := s.repos.Shake.SubmitScore(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("提交分数失败: %w", err)
	}

	return &ScoreResult{
		ScoreID:    scoreID,
		ShakeCount: shakeCount,
		Duration:   duration,
	}, nil
}

// ScoreResult 分数结果
type ScoreResult struct {
	ScoreID    int64 `json:"score_id"`
	ShakeCount int   `json:"shake_count"`
	Duration   int   `json:"duration"`
}

// GetRanking 获取排行榜
func (s *ShakeService) GetRanking(ctx context.Context, gameID int64) ([]*RankingItem, error) {
	scores, err := s.repos.Shake.GetRanking(ctx, gameID, 50)
	if err != nil {
		return nil, fmt.Errorf("获取排行榜失败: %w", err)
	}

	result := make([]*RankingItem, 0, len(scores))
	for _, s := range scores {
		result = append(result, &RankingItem{
			Rank:       s.Rank,
			UserID:     s.UserID,
			NickName:   s.NickName,
			Avatar:     s.Avatar,
			ShakeCount: s.ShakeCount,
			Duration:   s.Duration,
		})
	}

	return result, nil
}

// RankingItem 排行榜项
type RankingItem struct {
	Rank       int    `json:"rank"`
	UserID     int64  `json:"user_id"`
	NickName   string `json:"nick_name"`
	Avatar     string `json:"avatar"`
	ShakeCount int    `json:"shake_count"`
	Duration   int    `json:"duration"`
}

// GetStatus 获取游戏状态
func (s *ShakeService) GetStatus(ctx context.Context, activityID int64) (*GameStatus, error) {
	game, err := s.repos.Shake.GetLatestGame(ctx, activityID)
	if err != nil {
		return &GameStatus{
			Status: "no_game",
		}, nil
	}

	return &GameStatus{
		GameID:     game.ID,
		Status:     game.Status,
		Duration:   game.Duration,
		MaxPlayers: game.MaxPlayers,
		StartedAt:  game.StartedAt,
		EndedAt:    game.EndedAt,
	}, nil
}

// GameStatus 游戏状态
type GameStatus struct {
	GameID     int64   `json:"game_id"`
	Status     string  `json:"status"`
	Duration   int     `json:"duration"`
	MaxPlayers int     `json:"max_players"`
	StartedAt  *string `json:"started_at,omitempty"`
	EndedAt    *string `json:"ended_at,omitempty"`
}

// GetMyBest 获取个人最佳
func (s *ShakeService) GetMyBest(ctx context.Context, activityID int64, userID int64) (*MyBestScore, error) {
	score, err := s.repos.Shake.GetMyBestScore(ctx, activityID, userID)
	if err != nil {
		return &MyBestScore{
			HasRecord: false,
		}, nil
	}

	return &MyBestScore{
		HasRecord:   true,
		ShakeCount:  score.ShakeCount,
		Duration:    score.Duration,
		Rank:        score.Rank,
		CreatedAt:   score.CreatedAt,
	}, nil
}

// MyBestScore 个人最佳成绩
type MyBestScore struct {
	HasRecord   bool   `json:"has_record"`
	ShakeCount  int    `json:"shake_count"`
	Duration    int    `json:"duration"`
	Rank        int    `json:"rank"`
	CreatedAt   string `json:"created_at"`
}

// GetGameHistory 获取游戏历史
func (s *ShakeService) GetGameHistory(ctx context.Context, activityID int64, page, pageSize int) ([]*GameHistoryItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	games, total, err := s.repos.Shake.GetGameHistory(ctx, activityID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取游戏历史失败: %w", err)
	}

	result := make([]*GameHistoryItem, 0, len(games))
	for _, g := range games {
		result = append(result, &GameHistoryItem{
			ID:        g.ID,
			Status:    g.Status,
			Duration:  g.Duration,
			StartedAt: g.StartedAt,
			EndedAt:   g.EndedAt,
			CreatedAt: g.CreatedAt,
		})
	}

	return result, total, nil
}

// GameHistoryItem 游戏历史项
type GameHistoryItem struct {
	ID        int64   `json:"id"`
	Status    string  `json:"status"`
	Duration  int     `json:"duration"`
	StartedAt *string `json:"started_at,omitempty"`
	EndedAt   *string `json:"ended_at,omitempty"`
	CreatedAt string  `json:"created_at"`
}
