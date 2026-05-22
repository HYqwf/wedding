package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/config"
	"joymoment-server/internal/database"
	"joymoment-server/internal/handler"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/pkg/wechat"
	"joymoment-server/internal/pkg/weather"
	"joymoment-server/internal/repository"
	"joymoment-server/internal/router"
	"joymoment-server/internal/service"
	"joymoment-server/internal/ws"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "configs/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化数据库连接
	db, err := database.NewMySQL(&cfg.MySQL)
	if err != nil {
		log.Fatalf("MySQL 连接失败: %v", err)
	}
	defer db.Close()

	// 初始化 Redis
	var redisClient interface{}
	if rc, err := database.NewRedis(&cfg.Redis); err != nil {
		log.Printf("[WARN] Redis 连接失败: %v, 将以无缓存模式运行", err)
	} else {
		defer rc.Close()
		redisClient = rc
	}

	// 初始化微信客户端
	wxClient := wechat.NewClient(cfg.WeChat.AppID, cfg.WeChat.AppSecret)

	// 初始化天气客户端
	var weatherClient *weather.Client
	if cfg.Weather.Enabled && cfg.Weather.APIKey != "" {
		weatherClient = weather.NewClient(cfg.Weather.APIKey, cfg.Weather.Host)
		log.Printf("[INFO] 天气服务已启用 (API: %s)", cfg.Weather.Host)
	} else {
		log.Printf("[INFO] 天气服务未启用，请在配置中设置 weather.api_key")
	}

	// 初始化自定义验证器
	validator.Setup()

	// 初始化 Repository 层
	repos := repository.NewMySQLRepos(db)

	// 初始化 WebSocket Hub（需要先初始化，因为服务层依赖它）
	hub := ws.NewHub()
	go hub.Run()

	// 初始化 Service 层
	services := service.NewServices(repos, redisClient, wxClient, hub, weatherClient)

	// 启动天气定时任务
	if services.Weather != nil {
		scheduler := service.NewWeatherScheduler(services.Weather, wxClient, repos)
		go scheduler.Start(context.Background())
	}

	// 初始化 Handler 层
	handlers := handler.NewHandlers(services)

	// 创建 Gin 引擎
	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RateLimit())
	r.Use(middleware.CORS())

	// 注册路由
	router.Setup(r, handlers)

	// 注册 WebSocket 路由
	r.GET("/ws", func(c *gin.Context) {
		ws.ServeWs(hub, c.Writer, c.Request)
	})

	// 404 处理
	r.NoRoute(middleware.NotFound())

	// 创建必要的目录
	os.MkdirAll("uploads", 0755)

	// 启动服务
	addr := ":" + flag.Lookup("port").Value.String()
	if addr == ":0" {
		addr = ":8080"
	}
	_ = cfg.Server.Port // 确保端口正确

	log.Printf("========================================")
	log.Printf("  JoyMoment Server starting...")
	log.Printf("  Mode:  %s", cfg.Server.Mode)
	log.Printf("  Port:  %d", cfg.Server.Port)
	log.Printf("  MySQL: %s", cfg.MySQL.Host)
	log.Printf("  Redis: %s", cfg.Redis.Addr())
	if cfg.Weather.Enabled {
		log.Printf("  Weather: enabled (%s)", cfg.Weather.Host)
	} else {
		log.Printf("  Weather: disabled")
	}
	log.Printf("========================================")

	// 确保端口格式正确
	listenAddr := getListenAddr(cfg.Server.Port)
	if err := r.Run(listenAddr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// getListenAddr 获取监听地址
func getListenAddr(port int) string {
	if port <= 0 {
		return ":8080"
	}
	return ":" + itoa(port)
}

// itoa 整数转字符串 (简单实现避免 import strconv)
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

// init 确保当前工作目录正确
func init() {
	// 如果配置文件不存在于当前目录, 尝试可执行文件所在目录
	ex, err := os.Executable()
	if err == nil {
		exDir := filepath.Dir(ex)
		if _, err := os.Stat(exDir + "/configs/config.yaml"); err == nil {
			os.Chdir(exDir)
		}
	}
}
