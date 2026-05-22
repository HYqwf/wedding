package handler

import "joymoment-server/internal/service"

// Handlers 聚合所有 Handler
type Handlers struct {
	Auth      *AuthHandler
	User      *UserHandler
	Activity  *ActivityHandler
	Guest     *GuestHandler
	Wish      *WishHandler
	Photo     *PhotoHandler
	Checkin   *CheckinHandler
	Shake     *ShakeHandler
	Visitor   *VisitorHandler
	Admin     *AdminHandler
	WishWall  *WishWallHandler
	Weather   *WeatherHandler
}

// NewHandlers 创建所有 Handler 实例
func NewHandlers(services *service.Services) *Handlers {
	return &Handlers{
		Auth:      NewAuthHandler(services.Auth),
		User:      NewUserHandler(services.User),
		Activity:  NewActivityHandler(services.Activity),
		Guest:     NewGuestHandler(services.Guest),
		Wish:      NewWishHandler(services.Wish),
		Photo:     NewPhotoHandler(services.Photo),
		Checkin:   NewCheckinHandler(services.Checkin),
		Shake:     NewShakeHandler(services.Shake),
		Visitor:   NewVisitorHandler(services.Visitor),
		Admin:     NewAdminHandler(services.Admin),
		WishWall:  NewWishWallHandler(services.WishWall),
		Weather:   NewWeatherHandler(services.Weather),
	}
}
