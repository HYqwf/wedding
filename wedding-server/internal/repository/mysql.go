package repository

import (
	"context"
	"database/sql"
)

// DBExecutor 数据库执行器接口, *sql.DB 和 *sql.Tx 都实现此接口
type DBExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

// MySQLRepos MySQL仓储集合
type MySQLRepos struct {
	db DBExecutor

	User           UserRepo
	Activity       ActivityRepo       // 新增：活动仓储（替代 Wedding）
	ActivityMember ActivityMemberRepo // 新增：活动成员仓储（替代 WeddingMember）
	Wedding        WeddingRepo        // Deprecated: 保留向后兼容，迁移完成后移除
	WeddingMember  WeddingMemberRepo  // Deprecated: 保留向后兼容，迁移完成后移除
	Guest          GuestRepo
	Wish           WishRepo
	Photo          PhotoRepo
	Like           LikeRepo
	Collection     CollectionRepo
	Shake          ShakeRepo
	Browse         BrowseRepo
	UserStats      UserStatsRepo
}

// DB 获取底层 *sql.DB (用于事务等)
func (r *MySQLRepos) DB() *sql.DB {
	if v, ok := r.db.(*sql.DB); ok {
		return v
	}
	return nil
}

// NewMySQLRepos 创建MySQL仓储实例
func NewMySQLRepos(db *sql.DB) *MySQLRepos {
	repos := &MySQLRepos{db: db}

	repos.User = &mysqlUserRepo{db: db}
	repos.Activity = &mysqlActivityRepo{db: db}
	repos.ActivityMember = &mysqlActivityMemberRepo{db: db}
	repos.Wedding = &mysqlWeddingRepo{db: db}
	repos.WeddingMember = &mysqlWeddingMemberRepo{db: db}
	repos.Guest = &mysqlGuestRepo{db: db}
	repos.Wish = &mysqlWishRepo{db: db}
	repos.Photo = &mysqlPhotoRepo{db: db}
	repos.Like = &mysqlLikeRepo{db: db}
	repos.Collection = &mysqlCollectionRepo{db: db}
	repos.Shake = &mysqlShakeRepo{db: db}
	repos.Browse = &mysqlBrowseRepo{db: db}
	repos.UserStats = &mysqlUserStatsRepo{db: db}

	return repos
}

// WithTx 返回一个带事务的仓储副本
func (r *MySQLRepos) WithTx(tx *sql.Tx) *MySQLRepos {
	repos := *r
	repos.db = tx
	repos.User = &mysqlUserRepo{db: tx}
	repos.Activity = &mysqlActivityRepo{db: tx}
	repos.ActivityMember = &mysqlActivityMemberRepo{db: tx}
	repos.Wedding = &mysqlWeddingRepo{db: tx}
	repos.WeddingMember = &mysqlWeddingMemberRepo{db: tx}
	repos.Guest = &mysqlGuestRepo{db: tx}
	repos.Wish = &mysqlWishRepo{db: tx}
	repos.Photo = &mysqlPhotoRepo{db: tx}
	repos.Like = &mysqlLikeRepo{db: tx}
	repos.Collection = &mysqlCollectionRepo{db: tx}
	repos.Shake = &mysqlShakeRepo{db: tx}
	repos.Browse = &mysqlBrowseRepo{db: tx}
	repos.UserStats = &mysqlUserStatsRepo{db: tx}
	return &repos
}

// BeginTx 开启事务
func (r *MySQLRepos) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.DB().BeginTx(ctx, nil)
}
