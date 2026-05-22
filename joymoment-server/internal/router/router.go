package router

import (
	"github.com/gin-gonic/gin"
	"joymoment-server/internal/handler"
	"joymoment-server/internal/middleware"
)

// Setup 注册所有路由
func Setup(r *gin.Engine, h *handler.Handlers) {
	// ============================================================
	// API v1 路由组
	// ============================================================
	v1 := r.Group("/v1")

	// 公开接口 (无需登录)
	public := v1.Group("")
	{
		// 认证
		public.POST("/auth/wx-login", h.Auth.Login)
		public.POST("/auth/refresh", h.Auth.RefreshToken)

		// 访客 (可选登录)
		visitor := public.Group("/visitor")
		visitor.Use(middleware.OptionalJWT())
		{
			visitor.POST("/track-visit", h.Visitor.TrackVisit)
			visitor.POST("/track-like", h.Visitor.TrackLike)
			visitor.POST("/track-collect", h.Visitor.TrackCollect)
			visitor.GET("/photos", h.Visitor.Photos)
			visitor.GET("/wishes", h.Visitor.Wishes)
			visitor.POST("/photos/:id/like", h.Visitor.LikePhoto)
			visitor.POST("/photos/:id/collect", h.Visitor.CollectPhoto)
			visitor.POST("/wishes/:id/like", h.Visitor.LikeWish)
			visitor.GET("/stats", h.Visitor.Stats)
			visitor.GET("/public-activities", h.Visitor.PublicActivities)
		}

		// 活动信息 (可选登录, 访客也能查看)
		activity := public.Group("/activity")
		activity.Use(middleware.OptionalJWT())
		{
			activity.GET("/info", h.Activity.GetInfo)
			activity.GET("/stats", h.Activity.GetStats)
			// 祝福墙
			activity.GET("/:id/wishes/recent", h.WishWall.GetRecentWishes)
			activity.GET("/:id/wish-wall/info", h.WishWall.GetConnectionInfo)
			// 天气预报
			activity.GET("/:id/weather", h.Weather.GetWeather)
			activity.GET("/:id/weather/now", h.Weather.GetNowWeather)
		}

		// 天气（独立端点）
		weather := public.Group("/weather")
		{
			weather.GET("/cities", h.Weather.CitySearch)
		}

		// 来宾查询
		guest := public.Group("/guest")
		guest.Use(middleware.OptionalJWT())
		{
			guest.GET("/info", h.Guest.GetInfo)
			guest.GET("/search", h.Guest.Search)
		}
	}

	// 需要登录的接口
	auth := v1.Group("")
	auth.Use(middleware.JWTAuth())
	{
		// 用户
		user := auth.Group("/user")
		{
			user.GET("/profile", h.User.GetProfile)
			user.PUT("/update-nickname", h.User.UpdateNickname)
			user.POST("/sync-avatar", h.User.SyncAvatar)
			user.POST("/bind-phone", h.User.BindPhone)
			user.GET("/my-stats", h.User.GetMyStats)
			user.GET("/my-activities", h.User.GetMyActivities)
			user.GET("/collections", h.User.GetCollections)
			user.POST("/remove-collection", h.User.RemoveCollection)
			user.GET("/browse-history", h.User.GetBrowseHistory)
			user.POST("/clear-browse-history", h.User.ClearBrowseHistory)
		}

		// 签到
		checkin := auth.Group("/checkin")
		{
			checkin.POST("", h.Checkin.Create)
			checkin.GET("/stats", h.Checkin.GetStats)
			checkin.GET("/list", h.Checkin.GetList)
		}

		// 祝福
		wishes := auth.Group("/wishes")
		{
			wishes.POST("", h.Wish.Create)
			wishes.GET("", h.Wish.List)
			wishes.POST("/:id/like", h.Wish.Like)
		}

		// 照片
		photos := auth.Group("/photos")
		{
			photos.GET("", h.Photo.List)
			photos.POST("/:id/like", h.Photo.Like)
			photos.GET("/stats", h.Photo.GetStats)
		}

		// 上传
		auth.POST("/upload/image", h.Photo.Upload)

		// 摇一摇
		shake := auth.Group("/shake")
		{
			shake.POST("/join", h.Shake.Join)
			shake.POST("/:id/score", h.Shake.SubmitScore)
			shake.GET("/:id/ranking", h.Shake.GetRanking)
			shake.GET("/status", h.Shake.GetStatus)
			shake.GET("/my-best", h.Shake.GetMyBest)
		}

		// 管理员
		admin := auth.Group("/admin")
		{
			admin.GET("/overview", h.Admin.Overview)
			admin.GET("/online-count", h.Admin.OnlineCount)

			// 活动管理
			admin.PUT("/activities/:id", h.Admin.UpdateActivity)

			// 签到管理
			admin.GET("/checkin/list", h.Admin.GetCheckinList)
			admin.GET("/checkin/detail", h.Admin.GetCheckinDetail)
			admin.POST("/checkin/manual", h.Admin.ManualCheckin)
			admin.POST("/checkin/cancel", h.Admin.CancelCheckin)

			// 祝福管理
			admin.GET("/wishes/list", h.Admin.GetWishList)
			admin.POST("/wishes/:id/review", h.Admin.ReviewWish)
			admin.DELETE("/wishes/:id", h.Admin.DeleteWish)
			admin.POST("/wishes/batch-review", h.Admin.BatchReviewWishes)

			// 照片管理
			admin.GET("/photos/list", h.Admin.GetPhotoList)
			admin.POST("/photos/:id/review", h.Admin.ReviewPhoto)
			admin.DELETE("/photos/:id", h.Admin.DeletePhoto)
			admin.POST("/photos/:id/featured", h.Admin.SetFeatured)
			admin.POST("/photos/:id/unfeatured", h.Admin.UnsetFeatured)

			// 摇一摇管理
			admin.GET("/shake/status", h.Admin.GetShakeStatus)
			admin.POST("/shake/create", h.Admin.CreateGame)
			admin.POST("/shake/:id/countdown", h.Admin.StartCountdown)
			admin.POST("/shake/:id/start", h.Admin.StartGame)
			admin.POST("/shake/:id/end", h.Admin.EndGame)
			admin.GET("/shake/:id/ranking", h.Admin.GetGameRanking)
			admin.GET("/shake/history", h.Admin.GetGameHistory)
			admin.PUT("/shake/config", h.Admin.UpdateGameConfig)

			// 来宾管理
			admin.GET("/guests/list", h.Admin.GetGuestList)
			admin.GET("/guests/groups", h.Admin.GetGuestGroups)
			admin.POST("/guests/add", h.Admin.AddGuest)
			admin.PUT("/guests/:id", h.Admin.EditGuest)
			admin.DELETE("/guests/:id", h.Admin.DeleteGuest)
			admin.POST("/guests/import", h.Admin.ImportGuests)

			// 主持人流程控制
			admin.GET("/host/status", h.Admin.GetHostStatus)
			admin.POST("/host/switch-phase", h.Admin.SwitchPhase)
			admin.POST("/host/wish-display", h.Admin.SetWishDisplay)
			admin.POST("/host/photo-push", h.Admin.PushPhoto)
			admin.GET("/host/dashboard", h.Admin.LiveDashboard)
		}
	}
}
