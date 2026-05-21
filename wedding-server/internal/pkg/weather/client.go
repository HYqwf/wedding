package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client 和风天气 API 客户端
type Client struct {
	apiKey string
	host   string
	client *http.Client
}

// NewClient 创建天气客户端
func NewClient(apiKey, host string) *Client {
	if host == "" {
		host = "devapi.qweather.com"
	}
	return &Client{
		apiKey: apiKey,
		host:   host,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// WeatherResponse 天气预报响应
type WeatherResponse struct {
	Code       string        `json:"code"`
	UpdateTime string        `json:"updateTime"`
	FxLink     string        `json:"fxLink"`
	Daily      []DailyWeather `json:"daily"`
	Refer      Refer         `json:"refer"`
}

// DailyWeather 每日天气
type DailyWeather struct {
	FXDate     string `json:"fxDate"`     // 日期
	Sunrise    string `json:"sunrise"`   // 日出
	Sunset     string `json:"sunset"`    // 日落
	Moonrise   string `json:"moonrise"`  // 月升
	Moonset    string `json:"moonset"`   // 月落
	MoonPhase  string `json:"moonPhase"` // 月相
	TempMax    string `json:"tempMax"`   // 最高温度
	TempMin    string `json:"tempMin"`   // 最低温度
	IconDay    string `json:"iconDay"`   // 白天天气图标
	TextDay    string `json:"textDay"`   // 白天天气文字
	IconNight  string `json:"iconNight"` // 夜间天气图标
	TextNight  string `json:"textNight"` // 夜间天气文字
	WindDirDay string `json:"windDirDay"` // 白天风向
	WindScaleDay string `json:"windScaleDay"` // 白天风力等级
	WindDirNight string `json:"windDirNight"` // 夜间风向
	WindScaleNight string `json:"windScaleNight"` // 夜间风力等级
	Humidity   string `json:"humidity"`   // 湿度
	Precip     string `json:"precip"`    // 降水量
	UVIndex    string `json:"uvIndex"`   // 紫外线指数
	Vis        string `json:"vis"`       // 能见度
	Cloud      string `json:"cloud"`     // 云量
}

// NowWeatherResponse 当前天气响应
type NowWeatherResponse struct {
	Code       string      `json:"code"`
	UpdateTime string      `json:"updateTime"`
	FxLink     string      `json:"fxLink"`
	Now        NowWeather  `json:"now"`
	Refer      Refer       `json:"refer"`
}

// NowWeather 当前天气
type NowWeather struct {
	ObsTime    string `json:"obsTime"`    // 观测时间
	Temp       string `json:"temp"`       // 温度
	FeelsLike  string `json:"feelsLike"`  // 体感温度
	Icon       string `json:"icon"`       // 天气图标
	Text       string `json:"text"`        // 天气文字
	WindDir    string `json:"windDir"`    // 风向
	WindScale  string `json:"windScale"`  // 风力等级
	WindSpeed  string `json:"windSpeed"`  // 风速
	Humidity   string `json:"humidity"`   // 湿度
	Precip     string `json:"precip"`     // 降水量
	Pressure   string `json:"pressure"`   // 气压
	Cloud      string `json:"cloud"`      // 云量
	Vis        string `json:"vis"`        // 能见度
}

// GeoResponse 地理位置响应
type GeoResponse struct {
	Code   string     `json:"code"`
	Refer  Refer      `json:"refer"`
	Location []Location `json:"location"`
}

// Location 地理位置
type Location struct {
	Name       string `json:"name"`       // 名称
	ID         string `json:"id"`         // 地区ID
	Lat        string `json:"lat"`        // 纬度
	Lon        string `json:"lon"`        // 经度
	Adm2       string `json:"adm2"`       // 上级城市
	Adm1       string `json:"adm1"`       // 上级省份
	Country    string `json:"country"`    // 国家
	Tz         string `json:"tz"`         // 时区
	UTCOffset  string `json:"utcOffset"`  // UTC偏移
	IsDST      string `json:"isDST"`      // 是否夏令时
	Type       string `json:"type"`       // 类型
	Rank       string `json:"rank"`       // 评分
	FxLink     string `json:"fxLink"`     // 链接
}

// Refer 来源引用
type Refer struct {
	Sources []string `json:"sources"`
	License []string `json:"license"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// GetWeatherForecast 获取天气预报 (未来3-7天)
func (c *Client) GetWeatherForecast(ctx context.Context, location string, days int) (*WeatherResponse, error) {
	if days <= 0 {
		days = 7
	}
	if days > 15 {
		days = 15
	}

	params := url.Values{}
	params.Set("location", location)
	params.Set("key", c.apiKey)

	apiURL := fmt.Sprintf("https://%s/v7/weather/%dd", c.host, days)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查错误响应
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Code != "200" {
		return nil, fmt.Errorf("天气API错误: %s (code: %s)", errResp.Message, errResp.Code)
	}

	var result WeatherResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &result, nil
}

// GetNowWeather 获取当前天气
func (c *Client) GetNowWeather(ctx context.Context, location string) (*NowWeatherResponse, error) {
	params := url.Values{}
	params.Set("location", location)
	params.Set("key", c.apiKey)

	apiURL := fmt.Sprintf("https://%s/v7/weather/now", c.host)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查错误响应
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Code != "200" {
		return nil, fmt.Errorf("天气API错误: %s (code: %s)", errResp.Message, errResp.Code)
	}

	var result NowWeatherResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &result, nil
}

// GeoLookup 地理位置查询
func (c *Client) GeoLookup(ctx context.Context, cityName string) (*GeoResponse, error) {
	params := url.Values{}
	params.Set("location", cityName)
	params.Set("key", c.apiKey)
	params.Set("range", "cn") // 仅搜索中国地区

	apiURL := fmt.Sprintf("https://%s/v2/city/lookup", c.host)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查错误响应
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Code != "200" {
		return nil, fmt.Errorf("地理位置API错误: %s (code: %s)", errResp.Message, errResp.Code)
	}

	var result GeoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &result, nil
}
