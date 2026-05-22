package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"joymoment-server/internal/pkg/wechat"
	"joymoment-server/internal/pkg/weather"
	"joymoment-server/internal/repository"
)

// WeatherService 天气服务
type WeatherService struct {
	wxClient *wechat.Client
	weather  *weather.Client
	repos    *repository.MySQLRepos
	redis    interface{}
}

// NewWeatherService 创建天气服务
func NewWeatherService(wxClient *wechat.Client, weatherClient *weather.Client, repos *repository.MySQLRepos, redisClient interface{}) *WeatherService {
	return &WeatherService{
		wxClient: wxClient,
		weather:  weatherClient,
		repos:    repos,
		redis:    redisClient,
	}
}

// WeatherForecast 天气预报数据
type WeatherForecast struct {
	Date          string `json:"date"`
	TempMax       string `json:"temp_max"`
	TempMin       string `json:"temp_min"`
	WeatherDay    string `json:"weather_day"`
	WeatherNight  string `json:"weather_night"`
	IconDay       string `json:"icon_day"`
	IconNight     string `json:"icon_night"`
	WindDay       string `json:"wind_day"`
	WindNight     string `json:"wind_night"`
	Humidity      string `json:"humidity"`
	Rainfall      string `json:"rainfall"`
	UVIndex       string `json:"uv_index"`
}

// ActivityWeather 活动天气信息（原 WeddingWeather，已迁移至 activity）
type ActivityWeather struct {
	ActivityID int64               `json:"activity_id"`
	CityName   string              `json:"city_name"`
	LocationID string              `json:"location_id"`
	Forecast   []*WeatherForecast  `json:"forecast"`
	UpdatedAt  string              `json:"updated_at"`
}

// GetWeather 获取活动天气预报
func (s *WeatherService) GetWeather(ctx context.Context, activityID int64) (*ActivityWeather, error) {
	// 获取活动信息
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("获取活动信息失败: %w", err)
	}

	// 检查是否有城市代码
	cityCode := activity.CityCode
	if cityCode == "" {
		return nil, fmt.Errorf("请先设置活动城市")
	}

	// 尝试从 Redis 获取缓存
	if s.redis != nil {
		cacheKey := fmt.Sprintf("weather:%d", activityID)
		if cached, ok := s.getCache(cacheKey); ok {
			return cached, nil
		}
	}

	// 获取天气预报 (未来7天)
	resp, err := s.weather.GetWeatherForecast(ctx, cityCode, 7)
	if err != nil {
		return nil, fmt.Errorf("获取天气预报失败: %w", err)
	}

	result := &ActivityWeather{
		ActivityID: activityID,
		CityName:   cityCode,
		Forecast:   make([]*WeatherForecast, 0, len(resp.Daily)),
		UpdatedAt:  time.Now().Format("2006-01-02 15:04:05"),
	}

	for _, d := range resp.Daily {
		result.Forecast = append(result.Forecast, &WeatherForecast{
			Date:         d.FXDate,
			TempMax:      d.TempMax + "°C",
			TempMin:      d.TempMin + "°C",
			WeatherDay:   d.TextDay,
			WeatherNight: d.TextNight,
			IconDay:      d.IconDay,
			IconNight:    d.IconNight,
			WindDay:      d.WindDirDay + " " + d.WindScaleDay + "级",
			WindNight:    d.WindDirNight + " " + d.WindScaleNight + "级",
			Humidity:     d.Humidity + "%",
			Rainfall:     d.Precip + "mm",
			UVIndex:      d.UVIndex,
		})
	}

	// 缓存结果 (1小时)
	if s.redis != nil {
		cacheKey := fmt.Sprintf("weather:%d", activityID)
		s.setCache(cacheKey, result, 60*time.Minute)
	}

	return result, nil
}

// GetNowWeather 获取当前天气
func (s *WeatherService) GetNowWeather(ctx context.Context, activityID int64) (interface{}, error) {
	// 获取活动信息
	activity, err := s.repos.Activity.GetByID(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("获取活动信息失败: %w", err)
	}

	cityCode := activity.CityCode
	if cityCode == "" {
		return nil, fmt.Errorf("请先设置活动城市")
	}

	resp, err := s.weather.GetNowWeather(ctx, cityCode)
	if err != nil {
		return nil, fmt.Errorf("获取当前天气失败: %w", err)
	}

	return map[string]interface{}{
		"temp":        resp.Now.Temp + "°C",
		"feels_like":  resp.Now.FeelsLike + "°C",
		"weather":     resp.Now.Text,
		"icon":        resp.Now.Icon,
		"wind":        resp.Now.WindDir + " " + resp.Now.WindScale + "级",
		"humidity":    resp.Now.Humidity + "%",
		"rainfall":    resp.Now.Precip + "mm",
		"visibility":  resp.Now.Vis + "km",
		"updated_at":  resp.UpdateTime,
	}, nil
}

// UpdateCityCode 更新活动城市（优先使用本地映射表）
func (s *WeatherService) UpdateCityCode(ctx context.Context, activityID int64, cityName string) (string, error) {
	// 清除旧缓存
	if s.redis != nil {
		cacheKey := fmt.Sprintf("weather:%d", activityID)
		s.deleteCache(cacheKey)
	}

	if cityName == "" {
		return "", nil
	}

	// 1. 尝试本地映射表
	cityCode := weather.GetCityCode(cityName)
	if cityCode != "" {
		params := &repository.ActivityUpdateParams{
			CityCode: &cityCode,
			Location: &cityName,
		}
		if err := s.repos.Activity.Update(ctx, activityID, params); err != nil {
			return "", fmt.Errorf("更新城市失败: %w", err)
		}
		return cityCode, nil
	}

	// 2. 本地没有则调用和风API
	geoResp, err := s.weather.GeoLookup(ctx, cityName)
	if err != nil {
		return "", fmt.Errorf("城市查询失败: %w", err)
	}

	if len(geoResp.Location) == 0 {
		return "", fmt.Errorf("未找到城市: %s", cityName)
	}

	// 使用第一个匹配结果
	locationID := geoResp.Location[0].ID

	// 更新活动的城市代码
	params := &repository.ActivityUpdateParams{
		CityCode: &locationID,
	}
	if err := s.repos.Activity.Update(ctx, activityID, params); err != nil {
		return "", fmt.Errorf("更新城市失败: %w", err)
	}

	// 同时更新 Location 字段为城市名称
	locationStr := geoResp.Location[0].Name + ", " + geoResp.Location[0].Adm2 + ", " + geoResp.Location[0].Adm1
	params2 := &repository.ActivityUpdateParams{
		Location: &locationStr,
	}
	_ = s.repos.Activity.Update(ctx, activityID, params2)

	return locationID, nil
}

// GetCityInfo 获取城市信息（优先使用本地映射表）
func (s *WeatherService) GetCityInfo(ctx context.Context, cityName string) ([]CityInfo, error) {
	// 1. 先尝试本地映射表（不依赖外部API，速度快）
	localResults := weather.SearchCities(cityName)
	if len(localResults) > 0 {
		result := make([]CityInfo, 0, len(localResults))
		for _, loc := range localResults {
			result = append(result, CityInfo{
				ID:       loc.Code,
				Name:     loc.Name,
				Province: "",
				City:     loc.Name,
			})
		}
		return result, nil
	}

	// 2. 本地没有则调用和风API
	geoResp, err := s.weather.GeoLookup(ctx, cityName)
	if err != nil {
		return nil, fmt.Errorf("城市查询失败: %w", err)
	}

	result := make([]CityInfo, 0, len(geoResp.Location))
	for _, loc := range geoResp.Location {
		result = append(result, CityInfo{
			ID:       loc.ID,
			Name:     loc.Name,
			Province: loc.Adm1,
			City:     loc.Adm2,
		})
	}

	return result, nil
}

// CityInfo 城市信息
type CityInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Province string `json:"province"`
	City     string `json:"city"`
}

// Redis 缓存操作 (需要实现具体接口)
func (s *WeatherService) getCache(key string) (*ActivityWeather, bool) {
	// TODO: 根据实际 Redis 客户端实现
	return nil, false
}

func (s *WeatherService) setCache(key string, value *ActivityWeather, ttl time.Duration) {
	// TODO: 根据实际 Redis 客户端实现
}

func (s *WeatherService) deleteCache(key string) {
	// TODO: 根据实际 Redis 客户端实现
}

// WeatherScheduler 天气定时任务
type WeatherScheduler struct {
	weatherSvc *WeatherService
	wxClient   *wechat.Client
	repos      *repository.MySQLRepos
}

// NewWeatherScheduler 创建天气定时任务
func NewWeatherScheduler(weatherSvc *WeatherService, wxClient *wechat.Client, repos *repository.MySQLRepos) *WeatherScheduler {
	return &WeatherScheduler{
		weatherSvc: weatherSvc,
		wxClient:   wxClient,
		repos:      repos,
	}
}

// Start 启动定时任务
func (s *WeatherScheduler) Start(ctx context.Context) {
	// 每天早上8点检查
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	// 先立即执行一次
	s.checkAndNotify(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			// 只在 8:00-9:00 之间执行
			if now.Hour() >= 8 && now.Hour() < 9 {
				s.checkAndNotify(ctx)
			}
		}
	}
}

// checkAndNotify 检查并发送天气通知
func (s *WeatherScheduler) checkAndNotify(ctx context.Context) {
	// 计算目标日期 (3天后)
	targetDate := time.Now().AddDate(0, 0, 3).Format("2006-01-02")

	// 查询所有在目标日期的活动
	activities, err := s.repos.Activity.GetByDateRange(ctx, targetDate, targetDate)
	if err != nil {
		fmt.Printf("[Weather] 查询活动失败: %v\n", err)
		return
	}

	for _, activity := range activities {
		// 检查是否有城市代码
		if activity.CityCode == "" {
			continue
		}

		// 获取天气预报
		weatherData, err := s.weatherSvc.GetWeather(ctx, activity.ID)
		if err != nil {
			fmt.Printf("[Weather] 获取活动%d天气失败: %v\n", activity.ID, err)
			continue
		}

		// 查找活动当天的天气
		var targetDayWeather *WeatherForecast
		for _, f := range weatherData.Forecast {
			if f.Date == targetDate {
				targetDayWeather = f
				break
			}
		}

		if targetDayWeather == nil {
			continue
		}

		// 发送微信模板消息
		if s.wxClient != nil {
			s.sendWeatherNotification(ctx, activity, targetDayWeather)
		}
	}
}

// WeatherTemplateData 天气模板数据
type WeatherTemplateData struct {
	Date      string // 日期
	TempRange string // 温度范围
	Weather   string // 天气状况
	Wind      string // 风力
	Tips      string // 温馨提示
}

// sendWeatherNotification 发送天气通知
func (s *WeatherScheduler) sendWeatherNotification(ctx context.Context, activity *repository.ActivityRow, forecast *WeatherForecast) {
	// 生成温馨提示
	tips := "温馨提示："
	if forecast.Rainfall != "0mm" && forecast.Rainfall != "" {
		tips += fmt.Sprintf("活动当天有降水，请准备好雨具。")
	}
	if forecast.UVIndex >= "5" {
		tips += "紫外线较强，请注意防晒。"
	}
	if forecast.TempMax != "" {
		tips += fmt.Sprintf("最高气温%s，注意增减衣物。", forecast.TempMax)
	}

	data := &WeatherTemplateData{
		Date:      forecast.Date,
		TempRange: fmt.Sprintf("%s ~ %s", forecast.TempMin, forecast.TempMax),
		Weather:   fmt.Sprintf("%s转%s", forecast.WeatherDay, forecast.WeatherNight),
		Wind:      forecast.WindDay,
		Tips:      tips,
	}

	// TODO: 使用微信模板消息 API 发送通知
	// 需要用户的 openid 或 unionid
	fmt.Printf("[Weather] 准备发送天气通知: 活动%d, %s\n", activity.ID, data.Tips)

	// 序列化数据用于日志
	jsonData, _ := json.Marshal(data)
	fmt.Printf("[Weather] 通知数据: %s\n", string(jsonData))
}
