# JoyMoment 🎉

> 通用活动互动平台 — 让每一场活动都充满欢乐时刻

JoyMoment 是一个通用活动互动平台，支持婚礼、生日、年会、毕业典礼等多种活动类型。提供签到、许愿墙、照片墙、摇一摇游戏等丰富的互动功能，让活动参与者沉浸其中。

## 项目架构

```
JoyMoment
├── joymoment-server/     # 后端服务 (Go + Gin + GORM + MySQL + WebSocket)
└── wedding-miniapp/      # 微信小程序前端（即将更名为 joy-miniapp）
    ├── pages/            # 主包页面
    └── subpackages/      # 分包页面（管理端、主持端等）
```

## 后端技术栈

| 组件 | 技术选型 |
|------|----------|
| 语言 | Go 1.21+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL 5.7+ |
| 缓存 | Redis |
| 实时通信 | WebSocket |
| 认证 | JWT (joymoment / joymoment-refresh) |

### 后端模块结构

```
joymoment-server/
├── cmd/server/           # 入口
├── configs/              # 配置文件
├── internal/
│   ├── config/           # 配置加载 (env prefix: JOYMOMENT)
│   ├── database/         # 数据库初始化
│   ├── handler/          # HTTP 处理器 (13 个)
│   ├── middleware/        # 中间件 (7 个: 认证/权限/CORS/限流/日志/恢复)
│   ├── model/            # 数据模型 (11 个: Activity/Guest/Wish/Photo/Shake...)
│   ├── pkg/jwt/          # JWT 工具
│   ├── repository/       # 数据访问层 (17 个文件)
│   ├── router/           # 路由注册
│   ├── service/          # 业务逻辑层 (13 个)
│   └── ws/               # WebSocket 实时通信
├── migrations/           # 数据库迁移脚本
└── scripts/              # 辅助脚本
```

### 核心 API 路由

| 模块 | 路由前缀 | 功能 |
|------|----------|------|
| 活动 | `/v1/activity/` | 活动信息、加入、角色 |
| 认证 | `/v1/auth/` | 微信登录、手机号绑定 |
| 签到 | `/v1/checkin/` | 来宾签到、统计 |
| 许愿 | `/v1/wishes/` | 许愿墙 CRUD |
| 照片 | `/v1/photos/` | 照片墙上传/审核 |
| 摇一摇 | `/v1/shake/` | 游戏加入/状态/排行 |
| 管理端 | `/v1/admin/` | 管理员操作（概览/嘉宾/签到/照片/摇一摇/主持） |
| 用户 | `/v1/user/` | 个人信息、我的活动 |
| 访客 | `/v1/visitor/` | 访客浏览、公开活动 |

## 小程序端

三端分离架构：
- **宾客端** — 签到、许愿、照片墙、摇一摇
- **管理端** — 活动管理、嘉宾管理、签到管理、互动管理
- **主持端** — 流程控制、大屏互动、许愿墙/照片推送

## 快速开始

### 后端

```bash
cd joymoment-server

# 配置
cp configs/config.yaml configs/config.local.yaml
# 编辑 config.local.yaml 填入数据库、Redis、微信等配置

# 启动
go run cmd/server/main.go

# 或使用 Makefile
make run
```

### 环境变量

环境变量前缀为 `JOYMOMENT_`，例如：
- `JOYMOMENT_DB_HOST`
- `JOYMOMENT_DB_PORT`
- `JOYMOMENT_REDIS_HOST`
- `JOYMOMENT_WX_APPID`

## 数据模型

### 核心模型：Activity

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 主键 |
| title | varchar(128) | 活动标题 |
| organizers | json | 组织者信息 `[{"name":"张三","role":"主办人"}]` |
| activity_type | varchar(20) | 活动类型 (wedding/birthday/anniversary/graduation/custom) |
| event_date | date | 活动日期 |
| venue | varchar(128) | 场地 |
| status | varchar(20) | 状态 (draft/preparing/ongoing/ended) |
| invite_code | varchar(16) | 邀请码 |
| creator_id | int64 | 创建者 |

### 活动类型

支持的活动类型：婚礼(wedding)、生日(birthday)、纪念日(anniversary)、毕业(graduation)、自定义(custom)

## 开发说明

- 模块名：`joymoment-server`
- Go 版本：1.21+
- 代码规范：`go vet` 零警告
- 数据库迁移脚本位于 `migrations/` 目录

## License

Private - All Rights Reserved
