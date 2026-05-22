package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// mysqlActivityRepo ActivityRepo MySQL实现
type mysqlActivityRepo struct {
	db DBExecutor
}

var _ ActivityRepo = (*mysqlActivityRepo)(nil)

func (r *mysqlActivityRepo) Create(ctx context.Context, params *ActivityCreateParams) (int64, error) {
	query := `INSERT INTO activities (activity_type, title, organizers, activity_date, venue, cover_url, description, invite_code, creator_id, is_public, shake_config, extra_config)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		params.ActivityType, params.Title, params.Organizers, params.ActivityDate,
		params.Venue, params.CoverURL, params.Description, params.InviteCode,
		params.CreatorID, params.IsPublic, params.ShakeConfig, params.ExtraConfig)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlActivityRepo) GetByID(ctx context.Context, id int64) (*ActivityRow, error) {
	query := `SELECT id, activity_type, title, organizers, activity_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, extra_config, city_code, location, created_at, updated_at
		FROM activities WHERE id = ? AND deleted_at IS NULL`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanActivityRow(row)
}

func (r *mysqlActivityRepo) GetByInviteCode(ctx context.Context, code string) (*ActivityRow, error) {
	query := `SELECT id, activity_type, title, organizers, activity_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, extra_config, city_code, location, created_at, updated_at
		FROM activities WHERE invite_code = ? AND deleted_at IS NULL`
	row := r.db.QueryRowContext(ctx, query, code)
	return scanActivityRow(row)
}

func (r *mysqlActivityRepo) GetByCreator(ctx context.Context, creatorID int64) ([]*ActivityRow, error) {
	query := `SELECT id, activity_type, title, organizers, activity_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, extra_config, city_code, location, created_at, updated_at
		FROM activities WHERE creator_id = ? AND deleted_at IS NULL ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, creatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ActivityRow
	for rows.Next() {
		item, err := scanActivityRowFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *mysqlActivityRepo) Update(ctx context.Context, id int64, params *ActivityUpdateParams) error {
	var sets []string
	var args []interface{}

	if params.ActivityType != nil {
		sets = append(sets, "activity_type = ?")
		args = append(args, *params.ActivityType)
	}
	if params.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *params.Title)
	}
	if params.Organizers != nil {
		sets = append(sets, "organizers = ?")
		args = append(args, *params.Organizers)
	}
	if params.ActivityDate != nil {
		sets = append(sets, "activity_date = ?")
		args = append(args, *params.ActivityDate)
	}
	if params.Venue != nil {
		sets = append(sets, "venue = ?")
		args = append(args, *params.Venue)
	}
	if params.CoverURL != nil {
		sets = append(sets, "cover_url = ?")
		args = append(args, *params.CoverURL)
	}
	if params.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *params.Description)
	}
	if params.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *params.Status)
	}
	if params.IsPublic != nil {
		sets = append(sets, "is_public = ?")
		args = append(args, *params.IsPublic)
	}
	if params.ShakeConfig != nil {
		sets = append(sets, "shake_config = ?")
		args = append(args, *params.ShakeConfig)
	}
	if params.ExtraConfig != nil {
		sets = append(sets, "extra_config = ?")
		args = append(args, *params.ExtraConfig)
	}
	if params.CityCode != nil {
		sets = append(sets, "city_code = ?")
		args = append(args, *params.CityCode)
	}
	if params.Location != nil {
		sets = append(sets, "location = ?")
		args = append(args, *params.Location)
	}

	if len(sets) == 0 {
		return nil
	}

	query := fmt.Sprintf("UPDATE activities SET %s WHERE id = ?", strings.Join(sets, ", "))
	args = append(args, id)
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *mysqlActivityRepo) GetPublicActivities(ctx context.Context, activityType string, page, pageSize int) ([]*ActivityRow, int64, error) {
	var countQuery string
	var dataQuery string
	var args []interface{}

	baseWhere := "WHERE is_public = 1 AND deleted_at IS NULL"
	if activityType != "" {
		baseWhere += " AND activity_type = ?"
		args = append(args, activityType)
	}

	countQuery = `SELECT COUNT(*) FROM activities ` + baseWhere
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	dataQuery = `SELECT id, activity_type, title, organizers, activity_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, extra_config, city_code, location, created_at, updated_at
		FROM activities ` + baseWhere + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	dataArgs := append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*ActivityRow
	for rows.Next() {
		item, err := scanActivityRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlActivityRepo) GetActivityStats(ctx context.Context, activityID int64) (*ActivityStats, error) {
	stats := &ActivityStats{}

	queries := []struct {
		sql  string
		dest *int64
	}{
		{`SELECT COUNT(*) FROM guests WHERE activity_id = ?`, &stats.TotalGuests},
		{`SELECT COUNT(*) FROM guests WHERE activity_id = ? AND checked_in = 1`, &stats.CheckedInCount},
		{`SELECT COUNT(*) FROM wishes WHERE activity_id = ? AND status = 'approved'`, &stats.TotalWishes},
		{`SELECT COUNT(*) FROM photos WHERE activity_id = ? AND status = 'approved'`, &stats.TotalPhotos},
		{`SELECT COUNT(*) FROM likes WHERE target_type = 'photo' AND target_id IN (SELECT id FROM photos WHERE activity_id = ?)`, &stats.TotalLikes},
		{`SELECT COUNT(*) FROM shake_games WHERE activity_id = ?`, &stats.TotalGames},
	}

	for _, q := range queries {
		if err := r.db.QueryRowContext(ctx, q.sql, activityID).Scan(q.dest); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	return stats, nil
}

func (r *mysqlActivityRepo) GetByDateRange(ctx context.Context, startDate, endDate string) ([]*ActivityRow, error) {
	query := `SELECT id, activity_type, title, organizers, activity_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, extra_config, city_code, location, created_at, updated_at
		FROM activities WHERE activity_date >= ? AND activity_date <= ? AND deleted_at IS NULL`
	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ActivityRow
	for rows.Next() {
		item, err := scanActivityRowFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

// ==================== scan 辅助函数 ====================

func scanActivityRow(row *sql.Row) (*ActivityRow, error) {
	var a ActivityRow
	err := row.Scan(&a.ID, &a.ActivityType, &a.Title, &a.Organizers, &a.ActivityDate,
		&a.Venue, &a.CoverURL, &a.Description, &a.Status, &a.InviteCode,
		&a.CreatorID, &a.IsPublic, &a.ShakeConfig, &a.ExtraConfig,
		&a.CityCode, &a.Location, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func scanActivityRowFromRows(rows *sql.Rows) (*ActivityRow, error) {
	var a ActivityRow
	err := rows.Scan(&a.ID, &a.ActivityType, &a.Title, &a.Organizers, &a.ActivityDate,
		&a.Venue, &a.CoverURL, &a.Description, &a.Status, &a.InviteCode,
		&a.CreatorID, &a.IsPublic, &a.ShakeConfig, &a.ExtraConfig,
		&a.CityCode, &a.Location, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ==================== ActivityMemberRepo MySQL实现 ====================

// mysqlActivityMemberRepo ActivityMemberRepo MySQL实现
type mysqlActivityMemberRepo struct {
	db DBExecutor
}

var _ ActivityMemberRepo = (*mysqlActivityMemberRepo)(nil)

func (r *mysqlActivityMemberRepo) AddMember(ctx context.Context, activityID, userID int64, role string, guestID *int64) error {
	query := `INSERT INTO activity_members (activity_id, user_id, role, guest_id) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE role = VALUES(role), guest_id = VALUES(guest_id)`
	_, err := r.db.ExecContext(ctx, query, activityID, userID, role, guestID)
	return err
}

func (r *mysqlActivityMemberRepo) GetRole(ctx context.Context, activityID, userID int64) (string, error) {
	query := `SELECT role FROM activity_members WHERE activity_id = ? AND user_id = ?`
	var role string
	err := r.db.QueryRowContext(ctx, query, activityID, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return "", err
	}
	return role, err
}

func (r *mysqlActivityMemberRepo) GetMembers(ctx context.Context, activityID int64) ([]*ActivityMemberRow, error) {
	query := `SELECT id, activity_id, user_id, role, guest_id FROM activity_members WHERE activity_id = ?`
	rows, err := r.db.QueryContext(ctx, query, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ActivityMemberRow
	for rows.Next() {
		var m ActivityMemberRow
		if err := rows.Scan(&m.ID, &m.ActivityID, &m.UserID, &m.Role, &m.GuestID); err != nil {
			return nil, err
		}
		results = append(results, &m)
	}
	return results, rows.Err()
}

func (r *mysqlActivityMemberRepo) GetUserActivities(ctx context.Context, userID int64) ([]*ActivityMemberWithActivity, error) {
	query := `SELECT am.id, am.activity_id, am.user_id, am.role, am.guest_id,
		a.id, a.activity_type, a.title, a.organizers, a.activity_date, a.venue, a.cover_url,
		a.description, a.status, a.invite_code, a.creator_id, a.is_public, a.shake_config,
		a.extra_config, a.city_code, a.location, a.created_at, a.updated_at
		FROM activity_members am
		JOIN activities a ON am.activity_id = a.id
		WHERE am.user_id = ? AND a.deleted_at IS NULL
		ORDER BY a.created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ActivityMemberWithActivity
	for rows.Next() {
		var m ActivityMemberRow
		var a ActivityRow
		err := rows.Scan(
			&m.ID, &m.ActivityID, &m.UserID, &m.Role, &m.GuestID,
			&a.ID, &a.ActivityType, &a.Title, &a.Organizers, &a.ActivityDate,
			&a.Venue, &a.CoverURL, &a.Description, &a.Status, &a.InviteCode,
			&a.CreatorID, &a.IsPublic, &a.ShakeConfig, &a.ExtraConfig,
			&a.CityCode, &a.Location, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, &ActivityMemberWithActivity{
			ActivityMemberRow: m,
			ActivityRow:       a,
		})
	}
	return results, rows.Err()
}

func (r *mysqlActivityMemberRepo) RemoveMember(ctx context.Context, activityID, userID int64) error {
	query := `DELETE FROM activity_members WHERE activity_id = ? AND user_id = ?`
	_, err := r.db.ExecContext(ctx, query, activityID, userID)
	return err
}

func (r *mysqlActivityMemberRepo) IsMember(ctx context.Context, activityID, userID int64) (bool, error) {
	query := `SELECT COUNT(*) FROM activity_members WHERE activity_id = ? AND user_id = ?`
	var count int
	err := r.db.QueryRowContext(ctx, query, activityID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
