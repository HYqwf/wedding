package repository

import (
	"context"
	"database/sql"
)

// mysqlShakeRepo ShakeRepo MySQL实现
type mysqlShakeRepo struct {
	db DBExecutor
}

var _ ShakeRepo = (*mysqlShakeRepo)(nil)

func (r *mysqlShakeRepo) CreateGame(ctx context.Context, weddingID int64, duration, maxPlayers int) (int64, error) {
	query := `INSERT INTO shake_games (wedding_id, duration, max_players) VALUES (?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, weddingID, duration, maxPlayers)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlShakeRepo) GetGame(ctx context.Context, gameID int64) (*ShakeGameRow, error) {
	query := `SELECT id, wedding_id, status, duration, max_players, started_at, ended_at, created_at
		FROM shake_games WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, gameID)
	return scanShakeGameRow(row)
}

func (r *mysqlShakeRepo) GetLatestGame(ctx context.Context, weddingID int64) (*ShakeGameRow, error) {
	query := `SELECT id, wedding_id, status, duration, max_players, started_at, ended_at, created_at
		FROM shake_games WHERE wedding_id = ? ORDER BY created_at DESC LIMIT 1`
	row := r.db.QueryRowContext(ctx, query, weddingID)
	return scanShakeGameRow(row)
}

func (r *mysqlShakeRepo) UpdateGameStatus(ctx context.Context, gameID int64, status string) error {
	var query string
	switch status {
	case "playing":
		query = `UPDATE shake_games SET status = ?, started_at = NOW() WHERE id = ?`
	case "ended":
		query = `UPDATE shake_games SET status = ?, ended_at = NOW() WHERE id = ?`
	default:
		query = `UPDATE shake_games SET status = ? WHERE id = ?`
	}
	_, err := r.db.ExecContext(ctx, query, status, gameID)
	return err
}

func (r *mysqlShakeRepo) SubmitScore(ctx context.Context, params *ScoreCreateParams) (int64, error) {
	query := `INSERT INTO shake_scores (game_id, user_id, shake_count, duration) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE shake_count = VALUES(shake_count), duration = VALUES(duration)`
	result, err := r.db.ExecContext(ctx, query, params.GameID, params.UserID, params.ShakeCount, params.Duration)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlShakeRepo) GetRanking(ctx context.Context, gameID int64, limit int) ([]*ScoreRow, error) {
	query := `SELECT s.id, s.game_id, s.user_id, s.shake_count, s.duration, s.rank, s.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM shake_scores s
		LEFT JOIN users u ON s.user_id = u.id
		WHERE s.game_id = ?
		ORDER BY s.shake_count DESC, s.duration ASC
		LIMIT ?`
	rows, err := r.db.QueryContext(ctx, query, gameID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ScoreRow
	for rows.Next() {
		var item ScoreRow
		if err := rows.Scan(&item.ID, &item.GameID, &item.UserID, &item.ShakeCount, &item.Duration,
			&item.Rank, &item.CreatedAt, &item.NickName, &item.Avatar); err != nil {
			return nil, err
		}
		results = append(results, &item)
	}
	return results, rows.Err()
}

func (r *mysqlShakeRepo) GetMyBestScore(ctx context.Context, weddingID, userID int64) (*ScoreRow, error) {
	query := `SELECT s.id, s.game_id, s.user_id, s.shake_count, s.duration, s.rank, s.created_at,
		COALESCE(u.nick_name, ''), COALESCE(u.avatar_url, '')
		FROM shake_scores s
		LEFT JOIN users u ON s.user_id = u.id
		WHERE s.game_id IN (SELECT id FROM shake_games WHERE wedding_id = ?)
		AND s.user_id = ?
		ORDER BY s.shake_count DESC, s.duration ASC
		LIMIT 1`
	row := r.db.QueryRowContext(ctx, query, weddingID, userID)
	return scanScoreRow(row)
}

func (r *mysqlShakeRepo) GetGameHistory(ctx context.Context, weddingID int64, page, pageSize int) ([]*ShakeGameRow, int64, error) {
	countQuery := `SELECT COUNT(*) FROM shake_games WHERE wedding_id = ?`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, weddingID).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `SELECT id, wedding_id, status, duration, max_players, started_at, ended_at, created_at
		FROM shake_games WHERE wedding_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, weddingID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*ShakeGameRow
	for rows.Next() {
		item, err := scanShakeGameRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlShakeRepo) UpdateRanks(ctx context.Context, gameID int64) error {
	// 使用子查询更新排名: 摇动次数降序, 用时升序
	query := `UPDATE shake_scores ss
		SET ss.rank = (
			SELECT COUNT(*) + 1 FROM (
				SELECT user_id FROM shake_scores
				WHERE game_id = ? AND (shake_count > ss.shake_count OR (shake_count = ss.shake_count AND duration < ss.duration))
			) AS ranked
		)
		WHERE ss.game_id = ?`
	_, err := r.db.ExecContext(ctx, query, gameID, gameID)
	return err
}

func scanShakeGameRow(row *sql.Row) (*ShakeGameRow, error) {
	var g ShakeGameRow
	var startedAt, endedAt, createdAt sql.NullString

	err := row.Scan(&g.ID, &g.WeddingID, &g.Status, &g.Duration, &g.MaxPlayers, &startedAt, &endedAt, &createdAt)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if startedAt.Valid {
		g.StartedAt = &startedAt.String
	}
	if endedAt.Valid {
		g.EndedAt = &endedAt.String
	}
	g.CreatedAt = createdAt.String
	return &g, nil
}

func scanShakeGameRowFromRows(rows *sql.Rows) (*ShakeGameRow, error) {
	var g ShakeGameRow
	var startedAt, endedAt, createdAt sql.NullString

	err := rows.Scan(&g.ID, &g.WeddingID, &g.Status, &g.Duration, &g.MaxPlayers, &startedAt, &endedAt, &createdAt)
	if err != nil {
		return nil, err
	}
	if startedAt.Valid {
		g.StartedAt = &startedAt.String
	}
	if endedAt.Valid {
		g.EndedAt = &endedAt.String
	}
	g.CreatedAt = createdAt.String
	return &g, nil
}

func scanScoreRow(row *sql.Row) (*ScoreRow, error) {
	var s ScoreRow
	err := row.Scan(&s.ID, &s.GameID, &s.UserID, &s.ShakeCount, &s.Duration,
		&s.Rank, &s.CreatedAt, &s.NickName, &s.Avatar)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}
