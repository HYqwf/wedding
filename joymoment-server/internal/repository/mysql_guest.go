package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// mysqlGuestRepo GuestRepo MySQL实现
type mysqlGuestRepo struct {
	db DBExecutor
}

var _ GuestRepo = (*mysqlGuestRepo)(nil)

func (r *mysqlGuestRepo) Create(ctx context.Context, params *GuestCreateParams) (int64, error) {
	query := `INSERT INTO guests (activity_id, name, phone, seat_name, group_name, invited) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		params.ActivityID, params.Name, params.Phone, params.SeatName, params.GroupName, params.Invited)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlGuestRepo) GetByID(ctx context.Context, id int64) (*GuestRow, error) {
	query := `SELECT id, activity_id, name, phone, seat_name, group_name, checked_in, checked_in_at, invited
		FROM guests WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanGuestRow(row)
}

func (r *mysqlGuestRepo) GetByActivity(ctx context.Context, activityID int64, page, pageSize int) ([]*GuestRow, int64, error) {
	countQuery := `SELECT COUNT(*) FROM guests WHERE activity_id = ?`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, activityID).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `SELECT id, activity_id, name, phone, seat_name, group_name, checked_in, checked_in_at, invited
		FROM guests WHERE activity_id = ? ORDER BY id ASC LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, activityID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*GuestRow
	for rows.Next() {
		item, err := scanGuestRowFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, item)
	}
	return results, total, rows.Err()
}

func (r *mysqlGuestRepo) Search(ctx context.Context, activityID int64, keyword string) ([]*GuestRow, error) {
	pattern := "%" + keyword + "%"
	query := `SELECT id, activity_id, name, phone, seat_name, group_name, checked_in, checked_in_at, invited
		FROM guests WHERE activity_id = ? AND (name LIKE ? OR phone LIKE ?) ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query, activityID, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*GuestRow
	for rows.Next() {
		item, err := scanGuestRowFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *mysqlGuestRepo) Update(ctx context.Context, id int64, params *GuestUpdateParams) error {
	var sets []string
	var args []interface{}

	if params.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *params.Name)
	}
	if params.Phone != nil {
		sets = append(sets, "phone = ?")
		args = append(args, *params.Phone)
	}
	if params.SeatName != nil {
		sets = append(sets, "seat_name = ?")
		args = append(args, *params.SeatName)
	}
	if params.GroupName != nil {
		sets = append(sets, "group_name = ?")
		args = append(args, *params.GroupName)
	}
	if params.Invited != nil {
		sets = append(sets, "invited = ?")
		args = append(args, *params.Invited)
	}

	if len(sets) == 0 {
		return nil
	}

	query := fmt.Sprintf("UPDATE guests SET %s WHERE id = ?", strings.Join(sets, ", "))
	args = append(args, id)
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *mysqlGuestRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM guests WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mysqlGuestRepo) CheckIn(ctx context.Context, id int64) error {
	query := `UPDATE guests SET checked_in = 1, checked_in_at = NOW() WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mysqlGuestRepo) CancelCheckIn(ctx context.Context, id int64) error {
	query := `UPDATE guests SET checked_in = 0, checked_in_at = NULL WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mysqlGuestRepo) GetCheckinStats(ctx context.Context, activityID int64) (*CheckinStats, error) {
	stats := &CheckinStats{}

	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*), SUM(checked_in), SUM(1-checked_in) FROM guests WHERE activity_id = ?`,
		activityID).Scan(&stats.Total, &stats.CheckedIn, &stats.Unchecked); err != nil {
		return nil, err
	}

	query := `SELECT group_name, COUNT(*), SUM(checked_in) FROM guests
		WHERE activity_id = ? GROUP BY group_name ORDER BY group_name`
	rows, err := r.db.QueryContext(ctx, query, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var gs GroupStats
		if err := rows.Scan(&gs.GroupName, &gs.Total, &gs.CheckedIn); err != nil {
			return nil, err
		}
		stats.ByGroup = append(stats.ByGroup, gs)
	}
	return stats, rows.Err()
}

func (r *mysqlGuestRepo) GetGroups(ctx context.Context, activityID int64) ([]string, error) {
	query := `SELECT DISTINCT group_name FROM guests WHERE activity_id = ? AND group_name != '' ORDER BY group_name`
	rows, err := r.db.QueryContext(ctx, query, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []string
	for rows.Next() {
		var g string
		if err := rows.Scan(&g); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func (r *mysqlGuestRepo) BatchCreate(ctx context.Context, guests []*GuestCreateParams) (int64, error) {
	if len(guests) == 0 {
		return 0, nil
	}

	placeholders := make([]string, len(guests))
	args := make([]interface{}, 0, len(guests)*6)
	for i, g := range guests {
		placeholders[i] = "(?, ?, ?, ?, ?, ?)"
		args = append(args, g.ActivityID, g.Name, g.Phone, g.SeatName, g.GroupName, g.Invited)
	}

	query := fmt.Sprintf(`INSERT INTO guests (activity_id, name, phone, seat_name, group_name, invited) VALUES %s`,
		strings.Join(placeholders, ", "))

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

func scanGuestRow(row *sql.Row) (*GuestRow, error) {
	var g GuestRow
	err := row.Scan(&g.ID, &g.ActivityID, &g.Name, &g.Phone, &g.SeatName, &g.GroupName, &g.CheckedIn, &g.CheckedInAt, &g.Invited)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func scanGuestRowFromRows(rows *sql.Rows) (*GuestRow, error) {
	var g GuestRow
	err := rows.Scan(&g.ID, &g.ActivityID, &g.Name, &g.Phone, &g.SeatName, &g.GroupName, &g.CheckedIn, &g.CheckedInAt, &g.Invited)
	if err != nil {
		return nil, err
	}
	return &g, nil
}
