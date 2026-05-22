package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 全局配置结构
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	WeChat    WeChatConfig    `mapstructure:"wechat"`
	COS       COSConfig       `mapstructure:"cos"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
	CORS      CORSConfig      `mapstructure:"cors"`
	Weather   WeatherConfig    `mapstructure:"weather"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type MySQLConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// DSN 生成 MySQL 连接字符串
func (c *MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.DBName)
}

// ConnMaxLifetimeDuration 连接最大存活时间
func (c *MySQLConfig) ConnMaxLifetimeDuration() time.Duration {
	return time.Duration(c.ConnMaxLifetime) * time.Second
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Addr Redis 连接地址
func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type JWTConfig struct {
	Secret       string `mapstructure:"secret"`
	ExpireHours  int    `mapstructure:"expire_hours"`
	RefreshHours int    `mapstructure:"refresh_hours"`
}

// AccessTokenTTL Access Token 有效期
func (c *JWTConfig) AccessTokenTTL() time.Duration {
	return time.Duration(c.ExpireHours) * time.Hour
}

// RefreshTokenTTL Refresh Token 有效期
func (c *JWTConfig) RefreshTokenTTL() time.Duration {
	return time.Duration(c.RefreshHours) * time.Hour
}

type WeChatConfig struct {
	AppID        string `mapstructure:"app_id"`
	AppSecret    string `mapstructure:"app_secret"`
	TokenCacheTTL int  `mapstructure:"token_cache_ttl"`
}

type COSConfig struct {
	Bucket    string `mapstructure:"bucket"`
	Region    string `mapstructure:"region"`
	SecretID  string `mapstructure:"secret_id"`
	SecretKey string `mapstructure:"secret_key"`
	CDNDomain string `mapstructure:"cdn_domain"`
}

// BaseURL COS 基础URL
func (c *COSConfig) BaseURL() string {
	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com", c.Bucket, c.Region)
}

type RateLimitConfig struct {
	RPS   int `mapstructure:"rps"`
	IPRPS int `mapstructure:"ip_rps"`
}

type CORSConfig struct {
	AllowOrigins []string `mapstructure:"allow_origins"`
}

type WeatherConfig struct {
	APIKey   string `mapstructure:"api_key"`    // 和风天气 API Key
	Host     string `mapstructure:"host"`       // API 域名
	CacheTTL int    `mapstructure:"cache_ttl"`  // 缓存时间(分钟)
	Enabled  bool   `mapstructure:"enabled"`    // 是否启用天气功能
}

// GetCacheTTLDuration 获取缓存时长
func (c *WeatherConfig) GetCacheTTLDuration() time.Duration {
	if c.CacheTTL <= 0 {
		return 60 * time.Minute
	}
	return time.Duration(c.CacheTTL) * time.Minute
}

// C 全局配置实例
var C *Config

// Load 加载配置文件
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 支持环境变量覆盖, 如 JOYMOMENT_MYSQL_HOST
	viper.SetEnvPrefix("JOYMOMENT")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	C = &cfg
	return &cfg, nil
}
