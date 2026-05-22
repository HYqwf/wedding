# JoyMoment 后端改造 — Batch 4 & 5 完成报告

> **执行时间**: 2026-05-19
> **状态**: ✅ 全部完成，`go build ./...` 编译通过（零错误）

---

## 一、Batch 4: Handler + Middleware 层改造

### 4.1 Handler 层 (10 个文件)

| # | 文件 | 核心改动 |
|---|------|---------|
| 1 | `admin_handler.go` | `UpdateWedding→UpdateActivity`, `getWeddingID→getActivityID`, SwitchPhase 枚举通用化 |
| 2 | `visitor_handler.go` | `WeddingID→ActivityID`, target_type 增加 `"message"`, `PublicWeddings→PublicActivities` |
| 3 | **`activity_handler.go`** (新建) | 替代原 `wedding_handler.go`: `ActivityHandler` + `*service.ActivityService` |
| 4 | `guest_handler.go` | `GuestSearchRequest.WeddingID→ActivityID` (form tag) |
| 5 | `wish_handler.go` | `CreateWishRequest.WeddingID→ActivityID`, svc 参数同步 |
| 6 | `photo_handler.go` | `PhotoListRequest.WeddingID→ActivityID`, `PostForm("wedding_id")→PostForm("activity_id")` |
| 7 | `shake_handler.go` | `ShakeJoinRequest.WeddingID→ActivityID` |
| 8 | `checkin_handler.go` | `CheckinListRequest.WeddingID→ActivityID` |
| 9 | `wishwall_handler.go` | 路径参数 `weddingID→activityID`, URL 注释更新 |
| 10 | `user_handler.go` | `GetMyWeddings→GetMyActivities`, collection 增加 message 类型 |

### 4.2 Middleware 层 (1 个文件)

**`wedding_auth.go` → `activity_auth.go`** (新建 + 删除旧文件)

| 旧符号 | 新符号 | 说明 |
|--------|--------|------|
| `ContextWeddingID` | `ContextActivityID` | Context key |
| `ContextWeddingMember` | `ContextActivityMember` | 成员角色 key |
| `ContextWeddingIsPublic` | `ContextActivityIsPublic` | 公开状态 key |
| `WeddingAuth()` | `ActivityAuth()` | 权限中间件 |
| `WeddingMemberAuth()` | `ActivityMemberAuth()` | 成员验证中间件 |
| `GetWeddingID()` | `GetActivityID()` | 辅助函数 |
| `GetWeddingMember()` | `GetActivityMember()` | 辅助函数 |
| `CheckWeddingAccess(*WeddingRow)` | `CheckActivityAccess(*ActivityRow)` | 权限检查 |

---

## 二、Batch 5: Router 层 + 编译验证

### 5.1 Router 路径变更 (`router.go`)

| 旧路径 | 新路径 | 说明 |
|--------|--------|------|
| `/v1/wedding/info` | `/v1/activity/info` | 活动详情 |
| `/v1/wedding/stats` | `/v1/activity/stats` | 活动统计 |
| `/v1/wedding/:id/wishes/...` | `/v1/activity/:id/wishes/...` | 祝福墙 |
| `/v1/wedding/:id/weather` | `/v1/activity/:id/weather` | 天气 |
| `/admin/weddings/:id` | `/admin/activities/:id` | 活动管理 |
| `/user/my-weddings` | `/user/my-activities` | 我的活动 |
| `/visitor/public-weddings` | `/visitor/public-activities` | 公开活动列表 |

### 5.2 Handlers 聚合结构体 (`handlers.go`)

```
旧: Wedding *WeddingHandler + NewWeddingHandler(services.Wedding)
新: Activity *ActivityHandler + NewActivityHandler(services.Activity)
```

### 5.3 编译调试过程 (4 轮)

| 轮次 | 错误数 | 问题类型 | 修复方式 |
|------|--------|---------|---------|
| 1 | 12 个 | 常量重复声明 (model 包) | activity_constants.go 移除与 browse_history/like/wish/wedding 重复的常量；wedding.go 移除 Role 常量；wish.go 移除 TargetTypeMessage |
| 2 | 2 个 | 字段名不匹配 | admin_handler.go `EventDate→ActivityDate` |
| 3 | 2 个 | 函数参数不匹配 | visitor_handler.go GetPublicActivities 补传空 activityType |
| 4 | 2 个 | router 笔误 | shake.GetStatus→h.Shake.GetStatus |

**最终: `go build ./...` → 0 error ✅**

---

## 三、累计改造进度

| 批次 | 内容 | 状态 |
|------|------|------|
| **Batch 1** | Model 层 (activity_model + activity_constants) | ✅ 完成 |
| **Batch 2** | Repository 层 (ActivityRepo + 子表外键) | ✅ 完成 |
| **Batch 3** | Service 层 (ActivitySvc + 子表Svc + DI) | ✅ 完成 |
| **Batch 4** | Handler 层 (10文件) + Middleware层 (1文件) | ✅ 完成 |
| **Batch 5** | Router 层 + 编译验证 | ✅ 完成 |
| **Phase 4** | QA 测试验证 | ⏳ 待执行 |

## 四、后续步骤

1. **数据库迁移脚本**: 编写 SQL 将 `weddings` 表数据迁移到 `activities` 表（字段映射 + 数据转换）
2. **小程序前端对齐**: 更新小程序 API 路径和参数名（服务层已在前序批次改造）
3. **向后兼容路由**: 可选——添加旧路径 alias 重定向到新路径
4. **集成测试**: 启动服务器对各端点进行冒烟测试
