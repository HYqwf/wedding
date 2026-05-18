package service

import (
	"context"

	"wedding-server/internal/repository"
)

// Services 业务服务层聚合结构
type Services struct {
	Auth     *AuthService
	User     *UserService
	Wedding  *WeddingService
	Guest    *GuestService
	Wish     *WishService
	Photo    *PhotoService
	Checkin  *CheckinService
	Shake    *ShakeService
	Visitor  *VisitorService
	Admin    *AdminService
}

// NewServices 创建服务层实例
func NewServices(repos *repository.MySQLRepos, redisClient interface{}) *Services {
	return &Services{
		Auth:    NewAuthService(repos),
		User:    NewUserService(repos),
		Wedding: NewWeddingService(repos),
		Guest:   NewGuestService(repos),
		Wish:    NewWishService(repos),
		Photo:   NewPhotoService(repos),
		Checkin: NewCheckinService(repos),
		Shake:   NewShakeService(repos),
		Visitor: NewVisitorService(repos, redisClient),
		Admin:   NewAdminService(repos, redisClient),
	}
}

// ContextKey 上下文键值类型
type ContextKey string

const (
	// UserIDKey 用户ID上下文键
	UserIDKey ContextKey = "user_id"
	// OpenIDKey OpenID上下文键
	OpenIDKey ContextKey = "openid"
	// IsVisitorKey 是否访客上下文键
	IsVisitorKey ContextKey = "is_visitor"
	// VisitorIDKey 访客ID上下文键
	VisitorIDKey ContextKey = "visitor_id"
)

// GetUserID 从context获取用户ID
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}

// GetOpenID 从context获取OpenID
func GetOpenID(ctx context.Context) (string, bool) {
	openID, ok := ctx.Value(OpenIDKey).(string)
	return openID, ok
}

// IsVisitor 从context判断是否访客
func IsVisitor(ctx context.Context) bool {
	isVisitor, _ := ctx.Value(IsVisitorKey).(bool)
	return isVisitor
}

// GetVisitorID 从context获取访客ID
func GetVisitorID(ctx context.Context) (string, bool) {
	visitorID, ok := ctx.Value(VisitorIDKey).(string)
	return visitorID, ok
}
