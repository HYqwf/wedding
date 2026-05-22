package service

import (
	"context"

	"wedding-server/internal/pkg/wechat"
	"wedding-server/internal/pkg/weather"
	"wedding-server/internal/repository"
	"wedding-server/internal/ws"
)

// Services 业务服务层聚合结构
type Services struct {
	Auth      *AuthService
	User      *UserService
	Activity  *ActivityService  // 新增：活动服务（替代 Wedding）
	Wedding   *WeddingService   // Deprecated: 保留向后兼容，迁移完成后移除
	Guest     *GuestService
	Wish      *WishService
	Photo     *PhotoService
	Checkin   *CheckinService
	Shake     *ShakeService
	Visitor   *VisitorService
	Admin     *AdminService
	WishWall  *WishWallService
	Weather   *WeatherService
}

// NewServices 创建服务层实例
func NewServices(repos *repository.MySQLRepos, redisClient interface{}, wxClient *wechat.Client, hub *ws.Hub, weatherClient *weather.Client) *Services {
	svcs := &Services{
		Auth:     NewAuthService(repos, wxClient),
		User:     NewUserService(repos),
		Activity: NewActivityService(repos),
		Wedding:  NewWeddingService(repos),
		Guest:    NewGuestService(repos),
		Wish:     NewWishService(repos),
		Photo:    NewPhotoService(repos),
		Checkin:  NewCheckinService(repos),
		Shake:    NewShakeService(repos),
		Visitor:  NewVisitorService(repos, redisClient),
		Admin:    NewAdminService(repos, redisClient),
	}

	// 创建祝福墙服务
	svcs.WishWall = NewWishWallService(hub, repos)

	// 注入到 AdminService（解决循环依赖）
	svcs.Admin.SetWishWallService(svcs.WishWall)

	// 创建天气服务
	if weatherClient != nil {
		svcs.Weather = NewWeatherService(wxClient, weatherClient, repos, redisClient)
	}

	return svcs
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
