package repository

import (
	"context"
	"database/sql"
)

// mysqlUserRepo UserRepo MySQL实现
type mysqlUserRepo struct {
	db DBExecutor
}

var _ UserRepo = (*mysqlUserRepo)(nil)

func (r *mysqlUserRepo) Create(ctx context.Context, user *UserCreateParams) (int64, error) {
	query := `INSERT INTO users (openid, union_id, nick_name, avatar_url) VALUES (?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, user.OpenID, nullString(user.UnionID), user.NickName, user.AvatarURL)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *mysqlUserRepo) GetByOpenID(ctx context.Context, openID string) (*UserRow, error) {
	query := `SELECT id, openid, union_id, nick_name, avatar_url, phone, status FROM users WHERE openid = ?`
	row := r.db.QueryRowContext(ctx, query, openID)
	return scanUserRow(row)
}

func (r *mysqlUserRepo) GetByID(ctx context.Context, id int64) (*UserRow, error) {
	query := `SELECT id, openid, union_id, nick_name, avatar_url, phone, status FROM users WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	return scanUserRow(row)
}

func (r *mysqlUserRepo) GetByPhone(ctx context.Context, phone string) (*UserRow, error) {
	query := `SELECT id, openid, union_id, nick_name, avatar_url, phone, status FROM users WHERE phone = ?`
	row := r.db.QueryRowContext(ctx, query, phone)
	return scanUserRow(row)
}

func (r *mysqlUserRepo) UpdateNickname(ctx context.Context, id int64, nickname string) error {
	query := `UPDATE users SET nick_name = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, nickname, id)
	return err
}

func (r *mysqlUserRepo) UpdateAvatar(ctx context.Context, id int64, avatarURL string) error {
	query := `UPDATE users SET avatar_url = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, avatarURL, id)
	return err
}

func (r *mysqlUserRepo) UpdatePhone(ctx context.Context, id int64, phone string) error {
	query := `UPDATE users SET phone = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, phone, id)
	return err
}

func (r *mysqlUserRepo) UpdateStatus(ctx context.Context, id int64, status int8) error {
	query := `UPDATE users SET status = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, id)
	return err
}

func (r *mysqlUserRepo) UpdateUnionID(ctx context.Context, id int64, unionID string) error {
	query := `UPDATE users SET union_id = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, nullString(unionID), id)
	return err
}

func scanUserRow(row *sql.Row) (*UserRow, error) {
	var u UserRow
	err := row.Scan(&u.ID, &u.OpenID, &u.UnionID, &u.NickName, &u.AvatarURL, &u.Phone, &u.Status)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
