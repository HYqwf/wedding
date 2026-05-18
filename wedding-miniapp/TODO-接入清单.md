# WeddingJoy 小程序 - 后端接入待办清单

> 本文档记录小程序对接真实后端前需要处理的所有事项。
> 按优先级排列，P0 为阻塞项，必须最先完成。

---

## P0 - 阻塞项（必须最先处理）

### 1. 替换 AppID

- **文件**: `project.config.json`
- **当前值**: `"appid": "wx0000000000000000"`
- **操作**: 替换为微信公众平台注册的真实 AppID
- **获取方式**: 登录 [微信公众平台](https://mp.weixin.qq.com/) → 开发管理 → 开发设置 → AppID

### 2. 替换 REST API 地址

- **文件**: `utils/request.js` 第 9 行
- **当前值**: `const BASE_URL = 'https://api.weddingjoy.com/v1';`
- **操作**: 替换为真实后端 API 地址
- **注意**: 必须是 HTTPS，微信小程序不支持 HTTP 请求

### 3. 替换 WebSocket 地址

- **文件**: `utils/websocket.js` 第 6 行
- **当前值**: `const WS_BASE = 'wss://ws.weddingjoy.com';`
- **操作**: 替换为真实 WebSocket 服务地址
- **注意**: 必须是 WSS（加密 WebSocket），微信不支持 WS

### 4. 配置微信后台域名白名单

登录微信公众平台 → 开发管理 → 开发设置 → 服务器域名，添加：

| 类型 | 域名 | 说明 |
|------|------|------|
| request 合法域名 | `https://你的API域名` | REST 接口 |
| socket 合法域名 | `wss://你的WS域名` | WebSocket |
| uploadFile 合法域名 | `https://你的API域名` | 图片上传 |
| downloadFile 合法域名 | `https://你的CDN域名` | 图片下载（可选） |

> 注意：域名必须通过 ICP 备案，且配置了有效的 SSL 证书。

### 5. 替换 picsum.photos 占位图片

- **文件**: `subpackages/admin/photos-manage/photos-manage.js` 第 107-108 行
- **当前值**: `https://picsum.photos/400/400?random=${i + 100}`
- **操作**: 替换为真实图片 CDN 地址或删除 mock 数据

---

## P1 - 后端接口开发（小程序侧已就绪）

> 以下接口小程序前端已全部封装好（`services/` 目录），后端需要实现对应接口。
> 所有接口前缀为 `BASE_URL`（即 `/v1`）。

### 5.1 认证模块 `/auth`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/auth/wx-login` | 微信登录（code 换 token） | `utils/auth.js` |
| POST | `/auth/refresh` | 刷新 token | `utils/request.js` |

**请求参数** (wx-login):
```json
{
  "code": "微信 wx.login 返回的 code",
  "weddingId": "婚礼 ID（可选，扫码进入时携带）"
}
```

**返回参数**:
```json
{
  "accessToken": "jwt token",
  "refreshToken": "refresh token",
  "expiresIn": 7200
}
```

### 5.2 来宾模块 `/guest`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| GET | `/guest/info` | 获取当前来宾信息 | `utils/auth.js` |
| GET | `/guest/search` | 搜索来宾 | `services/guest.js` |

### 5.3 签到模块 `/checkin`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/checkin` | 来宾签到 | `services/checkin.js` |
| GET | `/checkin/stats` | 签到统计 | `services/checkin.js` |
| GET | `/checkin/list` | 签到列表 | `services/checkin.js` |

### 5.4 祝福模块 `/wishes`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/wishes` | 发送祝福 | `services/wish.js` |
| GET | `/wishes` | 祝福列表（瀑布流） | `services/wish.js` |
| POST | `/wishes/{id}/like` | 点赞祝福 | `services/wish.js` |

### 5.5 照片模块 `/photos`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| GET | `/photos` | 照片列表 | `services/photo.js` |
| POST | `/photos/{id}/like` | 点赞照片 | `services/photo.js` |
| GET | `/photos/stats` | 照片统计 | `services/photo.js` |

### 5.6 摇一摇模块 `/shake`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/shake/join` | 加入游戏 | `services/shake.js` |
| POST | `/shake/{id}/score` | 提交分数 | `services/shake.js` |
| GET | `/shake/{id}/ranking` | 排行榜 | `services/shake.js` |
| GET | `/shake/status` | 当前游戏状态 | `services/shake.js` |
| GET | `/shake/my-best` | 个人最高分 | `services/shake.js` |

### 5.7 管理员模块 `/admin`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| GET | `/admin/verify` | 验证管理员身份 | `services/admin.js` |
| GET | `/admin/overview` | 婚礼概览统计 | `services/admin.js` |
| GET | `/admin/online-count` | 在线人数 | `services/admin.js` |
| PUT | `/admin/weddings/{id}` | 更新婚礼信息 | `services/admin.js` |
| GET | `/admin/host/status` | 获取婚礼状态 | `services/admin.js` |
| PUT | `/admin/host/phase` | 切换婚礼阶段 | `services/admin.js` |
| PUT | `/admin/host/wish-display` | 设置祝福展示模式 | `services/admin.js` |
| POST | `/admin/host/push-photo` | 推送照片到大屏 | `services/admin.js` |
| GET | `/admin/host/dashboard` | 实时仪表盘数据 | `services/admin.js` |
| GET/POST | `/admin/checkin/*` | 签到管理 | `services/admin.js` |
| GET/POST | `/admin/wishes/*` | 祝福管理 | `services/admin.js` |
| GET/POST | `/admin/photos/*` | 照片管理 | `services/admin.js` |
| GET/POST | `/admin/shake/*` | 摇一摇管理 | `services/admin.js` |
| GET/POST | `/admin/guests/*` | 来宾管理 | `services/admin.js` |

### 5.8 内容安全模块 `/content`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/content/check-text` | 文本安全检测 | `services/content.js` |
| POST | `/content/check-image` | 图片安全检测 | `services/content.js` |

> 建议对接微信内容安全 API (`msgSecCheck` / `imgSecCheck`) 或腾讯云天御。

### 5.9 上传模块 `/upload`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| POST | `/upload/image` | 图片上传 | `utils/request.js` |

**请求方式**: `multipart/form-data`，字段名 `file`

### 5.10 婚礼模块 `/wedding`

| 方法 | 路径 | 说明 | 调用位置 |
|------|------|------|----------|
| GET | `/wedding/stats` | 婚礼统计 | `services/wedding.js` |

---

## P2 - Mock 数据清理

接入真实后端后，需要移除以下文件中的 mock 数据回退逻辑：

| 文件 | Mock 位置 | 说明 |
|------|-----------|------|
| `pages/home/home.js` | 第 94-110 行 | 婚礼信息 mock |
| `pages/wishes/wishes.js` | 第 82-90、288-302 行 | 祝福列表 mock |
| `pages/shake-game/shake-game.js` | 第 326-343 行 | 排行榜 mock |
| `pages/checkin/checkin.js` | 第 67-73、90-97、132-139 行 | 签到相关 mock |
| `pages/profile/profile.js` | 第 44-52 行 | 用户统计 mock |
| `subpackages/admin/admin/admin.js` | 第 122-134 行 | 概览统计 mock |
| `subpackages/admin/checkin-manage/checkin-manage.js` | 第 98-129 行 | 签到列表 mock |
| `subpackages/admin/guest-manage/guest-manage.js` | 第 68-75、101-122、289 行 | 来宾分组/列表/导入 mock |
| `subpackages/admin/photos-manage/photos-manage.js` | 第 82-114 行 | 照片列表 mock |
| `subpackages/admin/wishes-manage/wishes-manage.js` | 第 78-121 行 | 祝福管理 mock |
| `subpackages/admin/shake-manage/shake-manage.js` | 第 151-158 行 | 历史记录 mock |
| `subpackages/admin/host-panel/host-panel.js` | 第 130-141 行 | 仪表盘/活动流 mock |

> 建议：不要一次性删除，逐个模块接入后端后对应清理。

---

## P3 - 建议优化项

### 1. 环境变量管理

当前没有 dev/prod 环境区分，建议在 `utils/config.js` 中增加环境切换：

```javascript
const ENV = 'development'; // 'development' | 'production'

const CONFIG = {
  development: {
    BASE_URL: 'https://dev-api.weddingjoy.com/v1',
    WS_BASE: 'wss://dev-ws.weddingjoy.com',
  },
  production: {
    BASE_URL: 'https://api.weddingjoy.com/v1',
    WS_BASE: 'wss://ws.weddingjoy.com',
  },
};

module.exports = CONFIG[ENV];
```

### 2. 图片存储方案

- 后端需要配置对象存储（推荐腾讯云 COS 或阿里云 OSS）
- 图片上传后返回 CDN 地址，前端直接使用
- 建议配置图片缩略图规则（列表用小图，详情用大图）

### 3. 批量导入来宾

- `guest-manage.js` 中的 `doImport()` 方法需要对接真实文件解析
- 建议后端提供 CSV/Excel 解析接口，前端只负责上传文件
- 需要定义标准导入模板格式

### 4. WebSocket 频道规划

当前 WebSocket 用于实时推送，建议按业务划分频道：

| 频道 | 用途 | 消息格式 |
|------|------|----------|
| `checkin:{weddingId}` | 签到实时通知 | `{type: 'checkin', data: {...}}` |
| `wish:{weddingId}` | 新祝福通知 | `{type: 'wish', data: {...}}` |
| `shake:{weddingId}` | 摇一摇状态同步 | `{type: 'shake', data: {...}}` |
| `photo:{weddingId}` | 新照片通知 | `{type: 'photo', data: {...}}` |

### 5. 隐私协议与用户授权

- 需要准备《用户服务协议》和《隐私政策》页面
- 微信登录前需要引导用户同意隐私协议
- 2023年9月起微信要求使用 `wx.requirePrivacyAuthorize`

### 6. 小程序审核要点

- 类目选择：社交 → 社区/论坛 或 生活服务 → 婚庆
- 需要提供：ICP 备案、隐私协议、信息安全管理承诺书
- 涉及用户生成内容（祝福、照片），需要内容安全机制说明

---

## 快速接入 Checklist

```
□ 1. 注册小程序并获取 AppID
□ 2. 替换 project.config.json 中的 appid
□ 3. 部署后端 API 服务
□ 4. 替换 utils/request.js 中的 BASE_URL
□ 5. 部署 WebSocket 服务
□ 6. 替换 utils/websocket.js 中的 WS_BASE
□ 7. 在微信后台配置服务器域名白名单
□ 8. 配置图片存储（COS/OSS）
□ 9. 按模块逐个清理 mock 数据
□ 10. 测试全流程
□ 11. 准备隐私协议页面
□ 12. 提交小程序审核
```

---

*最后更新: 2026-05-15*
