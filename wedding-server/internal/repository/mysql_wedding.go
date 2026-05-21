package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// mysqlWeddingRepo WeddingRepo MySQL实现
type mysqlWeddingRepo struct {
	db DBExecutor
}

var _ WeddingRepo = (*mysqlWeddingRepo)(nil)

func (r *mysqlWeddingRepo) Create(ctx context.Context, params *WeddingCreateParams) (int64, error) {
	query := `INSERT INTO weddings (groom_name, bride_name, wedding_date, venue, cover_url, description, invite_code, creator_id, is_public, shake_config)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		params.GroomName, params.BrideName, params.WeddingDate, params.Venue,
		params.CoverURL, params.Description, params.InviteCode, params.CreatorID,
		params.IsPublic, params.ShakeConfig)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlWeddingRepo) GetByID(ctx context.Context, id int64) (*WeddingRow, error) {
	query := `SELECT id, groom_name, bride_name, wedding_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, city_code, location
		FROM weddings WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanWeddingRow(row)
}

func (r *mysqlWeddingRepo) GetByInviteCode(ctx context.Context, code string) (*WeddingRow, error) {
	query := `SELECT id, groom_name, bride_name, wedding_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, city_code, location
		FROM weddings WHERE invite_code = ?`
	row := r.db.QueryRowContext(ctx, query, code)
	return scanWeddingRow(row)
}

func (r *mysqlWeddingRepo) GetByCreator(ctx context.Context, creatorID int64) ([]*WeddingRow, error) {
	query := `SELECT id, groom_name, bride_name, wedding_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, city_code, location
		FROM weddings WHERE creator_id = ? ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, creatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*WeddingRow
	for rows.Next() {
		item, err := scanWeddingRowFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *mysqlWeddingRepo) Update(ctx context.Context, id int64, params *WeddingUpdateParams) error {
	var sets []string
	var args []interface{}

	if params.GroomName != nil {
		sets = append(sets, "groom_name = ?")
		args = append(args, *params.GroomName)
	}
	if params.BrideName != nil {
		sets = append(sets, "bride_name = ?")
		args = append(args, *params.BrideName)
	}
	if params.WeddingDate != nil {
		sets = append(sets, "wedding_date = ?")
		args = append(args, *params.WeddingDate)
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

	query := fmt.Sprintf("UPDATE weddings SET %s WHERE id = ?", strings.Join(sets, ", "))
	args = append(args, id)
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *mysqlWeddingRepo) GetPublicWeddings(ctx context.Context, page, pageSize int) ([]*WeddingRow, int64, error) {
	countQuery := `SELECT COUNT(*) FROM weddings WHERE is_public = 1`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `SELECT id, groom_name, bride_name, wedding_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, city_code, location
		FROM weddings WHERE is_public = 1 ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*WeddingRow
	for rows.Next() {
		item, err := scanWeddingRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlWeddingRepo) GetWeddingStats(ctx context.Context, weddingID int64) (*WeddingStats, error) {
	stats := &WeddingStats{}

	queries := []struct {
		sql  string
		dest *int64
	}{
		{`SELECT COUNT(*) FROM guests WHERE wedding_id = ?`, &stats.TotalGuests},
		{`SELECT COUNT(*) FROM guests WHERE wedding_id = ? AND checked_in = 1`, &stats.CheckedInCount},
		{`SELECT COUNT(*) FROM wishes WHERE wedding_id = ? AND status = 'approved'`, &stats.TotalWishes},
		{`SELECT COUNT(*) FROM photos WHERE wedding_id = ? AND status = 'approved'`, &stats.TotalPhotos},
		{`SELECT COUNT(*) FROM likes WHERE target_type = 'photo' AND target_id IN (SELECT id FROM photos WHERE wedding_id = ?)`, &stats.TotalLikes},
		{`SELECT COUNT(*) FROM shake_games WHERE wedding_id = ?`, &stats.TotalGames},
	}

	for _, q := range queries {
		if err := r.db.QueryRowContext(ctx, q.sql, weddingID).Scan(q.dest); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	return stats, nil
}

func scanWeddingRow(row *sql.Row) (*WeddingRow, error) {
	var w WeddingRow
	err := row.Scan(&w.ID, &w.GroomName, &w.BrideName, &w.WeddingDate, &w.Venue,
		&w.CoverURL, &w.Description, &w.Status, &w.InviteCode, &w.CreatorID, &w.IsPublic,
		&w.ShakeConfig, &w.CityCode, &w.Location)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func scanWeddingRowFromRows(rows *sql.Rows) (*WeddingRow, error) {
	var w WeddingRow
	err := rows.Scan(&w.ID, &w.GroomName, &w.BrideName, &w.WeddingDate, &w.Venue,
		&w.CoverURL, &w.Description, &w.Status, &w.InviteCode, &w.CreatorID, &w.IsPublic,
		&w.ShakeConfig, &w.CityCode, &w.Location)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// GetByDateRange 按日期范围查询婚礼
func (r *mysqlWeddingRepo) GetByDateRange(ctx context.Context, startDate, endDate string) ([]*WeddingRow, error) {
	query := `SELECT id, groom_name, bride_name, wedding_date, venue, cover_url, description, status, invite_code, creator_id, is_public, shake_config, city_code, location
		FROM weddings WHERE wedding_date >= ? AND wedding_date <= ?`
	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*WeddingRow
	for rows.Next() {
		item, err := scanWeddingRowFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

// mysqlWeddingMemberRepo WeddingMemberRepo MySQL实现
type mysqlWeddingMemberRepo struct {
	db DBExecutor
}

var _ WeddingMemberRepo = (*mysqlWeddingMemberRepo)(nil)

func (r *mysqlWeddingMemberRepo) AddMember(ctx context.Context, weddingID, userID int64, role string, guestID *int64) error {
	query := `INSERT INTO wedding_members (wedding_id, user_id, role, guest_id) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE role = VALUES(role), guest_id = VALUES(guest_id)`
	_, err := r.db.ExecContext(ctx, query, weddingID, userID, role, guestID)
	return err
}

func (r *mysqlWeddingMemberRepo) GetRole(ctx context.Context, weddingID, userID int64) (string, error) {
	query := `SELECT role FROM wedding_members WHERE wedding_id = ? AND user_id = ?`
	var role string
	err := r.db.QueryRowContext(ctx, query, weddingID, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return "", err
	}
	return role, err
}

func (r *mysqlWeddingMemberRepo) GetMembers(ctx context.Context, weddingID int64) ([]*WeddingMemberRow, error) {
	query := `SELECT id, wedding_id, user_id, role, guest_id FROM wedding_members WHERE wedding_id = ?`
	rows, err := r.db.QueryContext(ctx, query, weddingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*WeddingMemberRow
	for rows.Next() {
		var m WeddingMemberRow
		if err := rows.Scan(&m.ID, &m.WeddingID, &m.UserID, &m.Role, &m.GuestID); err != nil {
			return nil, err
		}
		results = append(results, &m)
	}
	return results, rows.Err()
}

func (r *mysqlWeddingMemberRepo) GetUserWeddings(ctx context.Context, userID int64) ([]*WeddingMemberWithWedding, error) {
	query := `SELECT wm.id, wm.wedding_id, wm.user_id, wm.role, wm.guest_id,
		w.id, w.groom_name, w.bride_name, w.wedding_date, w.venue, w.cover_url,
		w.description, w.status, w.invite_code, w.creator_id, w.is_public, w.shake_config, w.city_code, w.location
		FROM wedding_members wm
		JOIN weddings w ON wm.wedding_id = w.id
		WHERE wm.user_id = ?
		ORDER BY w.created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*WeddingMemberWithWedding
	for rows.Next() {
		var m WeddingMemberRow
		var w WeddingRow
		err := rows.Scan(
			&m.ID, &m.WeddingID, &m.UserID, &m.Role, &m.GuestID,
			&w.ID, &w.GroomName, &w.BrideName, &w.WeddingDate, &w.Venue,
			&w.CoverURL, &w.Description, &w.Status, &w.InviteCode,
			&w.CreatorID, &w.IsPublic, &w.ShakeConfig, &w.CityCode, &w.Location,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, &WeddingMemberWithWedding{
			WeddingMemberRow: m,
			WeddingRow:       w,
		})
	}
	return results, rows.Err()
}

func (r *mysqlWeddingMemberRepo) RemoveMember(ctx context.Context, weddingID, userID int64) error {
	query := `DELETE FROM wedding_members WHERE wedding_id = ? AND user_id = ?`
	_, err := r.db.ExecContext(ctx, query, weddingID, userID)
	return err
}

func (r *mysqlWeddingMemberRepo) IsMember(ctx context.Context, weddingID, userID int64) (bool, error) {
	query := `SELECT COUNT(*) FROM wedding_members WHERE wedding_id = ? AND user_id = ?`
	var count int
	err := r.db.QueryRowContext(ctx, query, weddingID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
