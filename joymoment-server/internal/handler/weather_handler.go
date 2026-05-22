package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/service"
)

// WeatherHandler 天气处理器
type WeatherHandler struct {
	svc *service.WeatherService
}

// NewWeatherHandler 创建天气处理器
func NewWeatherHandler(svc *service.WeatherService) *WeatherHandler {
	return &WeatherHandler{svc: svc}
}

// GetWeather 获取天气预报 GET /v1/activity/:id/weather
func (h *WeatherHandler) GetWeather(c *gin.Context) {
	idStr := c.Param("id")
	activityID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	// 可选登录
	_ = middleware.GetUserID(c)

	weather, err := h.svc.GetWeather(c.Request.Context(), activityID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, weather)
}

// GetNowWeather 获取当前天气 GET /v1/activity/:id/weather/now
func (h *WeatherHandler) GetNowWeather(c *gin.Context) {
	idStr := c.Param("id")
	activityID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || activityID <= 0 {
		response.ErrorParam(c, "activity_id格式不正确")
		return
	}

	_ = middleware.GetUserID(c)

	weather, err := h.svc.GetNowWeather(c.Request.Context(), activityID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, weather)
}

// CitySearchRequest 城市搜索请求
type CitySearchRequest struct {
	Name string `form:"name" binding:"required,min=2"`
}

// CitySearch 城市搜索 GET /v1/weather/cities
func (h *WeatherHandler) CitySearch(c *gin.Context) {
	var req CitySearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, "请输入城市名称（至少2个字符）")
		return
	}

	cities, err := h.svc.GetCityInfo(c.Request.Context(), req.Name)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, cities)
}
