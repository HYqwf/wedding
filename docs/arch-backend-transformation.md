# JoyMoment 后端改造 — 系统架构设计与任务分解

> **版本**: v1.0  
> **关联 PRD**: `E:\AITest\wedding\docs\prd-backend-transformation.md`  
> **关联代码库**: `E:\AITest\wedding\wedding-server\` (Go 1.21+ / Gin / GORM / MySQL)  
> **架构师**: 高见远（Gao）

---

## 1. 实现方案概述

### 1.1 改造策略：渐进式迁移 + 路由别名兼容

**选择理由**：

| 方案 | 优点 | 缺点 | 决策 |
|------|------|------|------|
| 大爆炸重写 | 一步到位，干净 | 风险极高，停服时间长，回滚困难 | ❌ |
| **渐进式迁移** | 新旧并存，可回滚，零停机 | 过渡期维护两套路由 | ✅ 推荐 |
| 纯接口版本号 | 改动最小 | 不解决表结构问题 | ❌ |

**具体策略**：
1. **DB 层**：ALTER TABLE 新增字段（非破坏性），保留旧字段标记 deprecated
2. **Model 层**：新建 `activity.go`，保留 `wedding.go` 待二期清理
3. **Repository 层**：新建 `activity_repo.go`，旧 `wedding_repo.go` 保留为 thin wrapper
4. **Handler 层**：新建 `activity_handler.go`，旧 handler 保留但内部委托给新 handler
5. **Router 层**：新路径注册到 `/activity/`，旧路径 `/wedding/` 注册为 alias（带 deprecation warning）

### 1.2 技术风险评估

| 风险 | 等级 | 缓解措施 |
|------|------|---------|
| 数据库迁移导致数据丢失 | 🔴 高 | 迁移前全量备份，每步 DDL 有对应回滚 SQL |
| 旧版前端兼容性 | 🟡 中 | 路由别名 + 参数双识别 + 2 周过渡期 |
| organizers JSON vs groom_name 同步不一致 | 🟡 中 | service 层统一写入逻辑：写 organizers 时自动同步旧字段 |
| 状态枚举迁移不完整 | 🟢 低 | 状态迁移为确定性 CASE WHEN，支持回滚 |
| 已有前端调用中断 | 🟡 中 | 所有旧路径保留 alias，旧参数兼容 |

### 1.3 关键决策 ADR

#### ADR-1: organizers 使用 JSON 字段而非独立的 organizer 表

**背景**：需要替代 `groom_name VARCHAR(32) NOT NULL` + `bride_name VARCHAR(32) NOT NULL`

**方案 A**：新建 `organizers` 表（标准化）  
**方案 B**：使用 `organizers JSON` 字段  

**决策**：✅ 方案 B（JSON 字段）

**理由**：
- 4 种活动类型的 organizer 结构差异大（生日有 age，升学宴有 school_from/to，纪念日有 anniversary_years）
- JSON 天然支持 schema 差异，避免 EAV 模式或大量 NULL 列
- MySQL 8.0+ JSON 支持完善（索引虚拟列、JSON_EXTRACT）
- 主办方查询需求低（主要在活动详情页展示），不需要 JOIN 查询

**后果**：
- 正面：灵活、迁移简单、4 种类型的差异化字段无需 ALTER TABLE
- 负面：无法对 organizers 内部字段建索引（如按寿星名字搜索）→ 通过 `title` 字段解决搜索需求

#### ADR-2: 活动状态机使用通用四态，废弃婚礼专属流程状态

**决策**：`draft → upcoming → ongoing → ended`

旧状态映射：
```
preparing → upcoming  （婚礼筹备=预告）
ceremony  → ongoing   （典礼=进行中）
banquet   → ongoing   （婚宴=进行中）
ended     → ended     （一→一映射）
```

#### ADR-3: 新旧路由并存 4 周后移除旧路由

| 阶段 | 时间窗口 | 操作 |
|------|---------|------|
| Phase 1 | 上线后 0-2 周 | 新旧路由并存，旧路径加 deprecation log |
| Phase 2 | 上线后 2-4 周 | 监控旧路径调用量，确认前端迁移完成 |
| Phase 3 | 上线后 4-6 周 | 旧路径返回 301 永久重定向 |
| Phase 4 | 上线后 8 周 | 移除旧路由代码 |

---

## 2. 精确文件改动清单

### 2.1 数据库层（SQL）

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| SQL-1 | `scripts/init.sql` | **重写** | 全部 DDL：`weddings` → `activities`，新增 `activity_type`/`title`/`organizers`/`extra_config`，字段重命名，索引重建 | 高 |
| SQL-2 | `migrations/003_activity_pivot.sql` | **新建** | 迁移脚本（9步）：备份→RENAME→ADD COLUMN→CHANGE COLUMN→UPDATE数据→MODIFY deprecated→ADD INDEX→子表外键重命名→索引重命名 | 高 |
| SQL-3 | `migrations/003_rollback.sql` | **新建** | 回滚脚本 | 中 |

### 2.2 Model 层（Go Struct）

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| M-1 | `internal/model/wedding.go` | **重构** | `Wedding` → `Activity`，`WeddingMember` → `ActivityMember`，新增 `activity_type`/`title`/`organizers`/`extra_config` 字段，保留 `groom_name`/`bride_name`(deprecated) | 高 |
| M-2 | `internal/model/activity.go` | **新建** | 新的 Activity 模型文件，含完整 GORM 标签、TableName()、常量定义 | 中 |
| M-3 | `internal/model/guest.go` | 改动 | `wedding_id` → `activity_id`（GORM column tag） | 低 |
| M-4 | `internal/model/wish.go` | 改动 | `wedding_id` → `activity_id`；新增 `TargetTypeMessage` 常量 | 低 |
| M-5 | `internal/model/photo.go` | 改动 | `wedding_id` → `activity_id` | 低 |
| M-6 | `internal/model/shake_game.go` | 改动 | `wedding_id` → `activity_id`；`ShakeGame.TableName()` 含旧字段名引用如在即 | 低 |
| M-7 | `internal/model/browse_history.go` | 改动 | `wedding_id` → `activity_id`；新增 `BrowseTypeActivity = "activity"` | 低 |
| M-8 | `internal/model/like.go` | 改动 | 新增 `TargetTypeMessage = "message"`，保留 `TargetTypeWish` 兼容 | 低 |
| M-9 | `internal/model/collection.go` | 改动 | 同上，新增 `message` target type | 低 |

### 2.3 Repository 层

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| R-1 | `internal/repository/wedding_repo.go` | **重写为** `activity_repo.go` | `WeddingRepo` → `ActivityRepo`，接口方法名不变但参数结构体重大变更 | 高 |
| R-2 | `internal/repository/activity_repo.go` | **新建** | 含 `ActivityCreateParams`（新增 activity_type/title/organizers）、`ActivityUpdateParams`（新增 organizers/extra_config）、`ActivityRow`（新增全部新字段）、`ActivityStats` | 中 |
| R-3 | `internal/repository/mysql_wedding.go` | **重写为** `mysql_activity.go` | 所有 SQL 查询：`weddings`→`activities`，`groom_name/bride_name`→`organizers`，`wedding_date`→`activity_date`，scan 函数变更 | 高 |
| R-4 | `internal/repository/mysql_activity.go` | **新建** | 同上 | 中 |
| R-5 | `internal/repository/repos.go` | 改动 | `MySQLRepos` 中新增 `Activity`/`ActivityMember` 字段，保留 `Wedding`/`WeddingMember` 向后兼容 | 中 |

### 2.4 Service 层

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| S-1 | `internal/service/wedding_svc.go` | **重构** | `WeddingService` → `ActivityService`；CreateWedding→CreateActivity（新增 activity_type/title/organizers 处理）；GroomName/BrideName → Organizers JSON 生成逻辑 | 高 |
| S-2 | `internal/service/activity_svc.go` | **新建** | 含 CreateActivity、GetActivityInfo、GetActivityStats、UpdateActivity、GetPublicActivities | 中 |
| S-3 | `internal/service/services.go` | 改动 | `Services.Wedding` → `Services.Activity`；`Services.Wish` → `Services.Message`；新增 ActivityRepo 依赖注入 | 中 |
| S-4 | `internal/service/wish_svc.go` | 改动 | 内部改为使用 activity_id 参数名 | 低 |
| S-5 | `internal/service/admin_svc.go` | 改动 | UpdateWedding → UpdateActivity（参数结构体变更） | 中 |

### 2.5 Handler 层

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| H-1 | `internal/handler/wedding_handler.go` | **重构** | `WeddingHandler` → `ActivityHandler`；GetInfo/GetStats 参数 `wedding_id`→`activity_id`；响应结构体变更 | 高 |
| H-2 | `internal/handler/activity_handler.go` | **新建** | 含 CreateActivity、GetActivityInfo、GetActivityStats、GetPublicActivities、GetTypeConfig | 中 |
| H-3 | `internal/handler/admin_handler.go` | 改动 | UpdateWedding body: `groom_name/bride_name/wedding_date` → `title/organizers/activity_date`（65-75行）；requireAdmin 函数改名 requireActivityAdmin；全部 handler 方法中的 `weddingID` 变量 → `activityID` | 高 |
| H-4 | `internal/handler/wish_handler.go` | 改动 | body 中 `wedding_id` → `activity_id` | 低 |
| H-5 | `internal/handler/guest_handler.go` | 改动 | 查询参数 `wedding_id` → `activity_id` | 低 |
| H-6 | `internal/handler/photo_handler.go` | 改动 | 同上 | 低 |
| H-7 | `internal/handler/checkin_handler.go` | 改动 | 同上 | 低 |
| H-8 | `internal/handler/shake_handler.go` | 改动 | 同上 | 低 |
| H-9 | `internal/handler/visitor_handler.go` | 改动 | 同上 + PublicWeddings → PublicActivities (GET `/visitor/public-activities`) | 低 |
| H-10 | `internal/handler/user_handler.go` | 改动 | GetMyWeddings → GetMyActivities；参数 `wedding_id` → `activity_id` | 低 |
| H-11 | `internal/handler/handlers.go` | 改动 | `Handlers.Wedding` → `Handlers.Activity`；`Handlers.Wish` → `Handlers.Message`；NewHandlers 构造函数更新 | 中 |

### 2.6 Middleware 层

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| MW-1 | `internal/middleware/wedding_auth.go` | **重构** | 所有函数名：`WeddingAuth`→`ActivityAuth`，`WeddingMemberAuth`→`ActivityMemberAuth`，`GetWeddingID`→`GetActivityID`，`GetWeddingMember`→`GetActivityMember`；常量：`ContextWeddingID`→`ContextActivityID` 等；参数读取双兼容：先读 `activity_id`，fallback 到 `wedding_id` | 中 |
| MW-2 | `internal/middleware/activity_auth.go` | **新建** | 内容同上 | 中 |
| MW-3 | `internal/middleware/deprecated.go` | **新建** | DeprecatedWarning 中间件：记录旧路径调用 warn 日志 | 低 |

### 2.7 Router 层

| # | 文件路径 | 改动类型 | 具体改动 | 风险 |
|---|---------|---------|---------|------|
| RT-1 | `internal/router/router.go` | **重写** | 新路由：`/activity/` Group（11 个端点）+ `/messages/` Group（3 个端点）；旧路由保留为 alias 加 deprecation warning；共涉及约 35 行路由代码变更 | 高 |

---

## 3. 新建文件清单

| # | 完整路径 | 用途 | 行数估计 |
|---|---------|------|---------|
| F-1 | `migrations/003_activity_pivot.sql` | 数据库迁移脚本（9 步） | ~120 |
| F-2 | `migrations/003_rollback.sql` | 迁移回滚脚本 | ~80 |
| F-3 | `internal/model/activity.go` | Activity + ActivityMember 模型 + 常量 | ~120 |
| F-4 | `internal/repository/activity_repo.go` | ActivityRepo 接口 + Params/Row struct | ~120 |
| F-5 | `internal/repository/mysql_activity.go` | ActivityRepo MySQL 实现 | ~350 |
| F-6 | `internal/service/activity_svc.go` | ActivityService 业务逻辑 | ~300 |
| F-7 | `internal/handler/activity_handler.go` | ActivityHandler HTTP 处理 | ~200 |
| F-8 | `internal/middleware/activity_auth.go` | 活动权限中间件（复制自 wedding_auth.go 后修改） | ~140 |
| F-9 | `internal/middleware/deprecated.go` | 废弃路由警告中间件 | ~30 |

**总计新建约 9 个文件，~1460 行代码。**

---

## 4. API 接口映射表（关键变更）

### 4.1 路径变更的核心接口

| # | 旧路径 | 新路径 | 变更点 | Alias |
|---|--------|--------|--------|-------|
| 1 | `GET /v1/wedding/info` | `GET /v1/activity/info` | 路径+响应字段 | ✅ `/wedding/info` |
| 2 | `GET /v1/wedding/stats` | `GET /v1/activity/stats` | 路径+响应字段 | ✅ `/wedding/stats` |
| 3 | `GET /v1/wedding/:id/wishes/recent` | `GET /v1/activity/:id/messages/recent` | 路径 | ✅ `/wedding/:id/wishes/recent` |
| 4 | `GET /v1/wedding/:id/wish-wall/info` | `GET /v1/activity/:id/message-wall/info` | 路径 | ✅ 旧路径 |
| 5 | `GET /v1/wedding/:id/weather` | `GET /v1/activity/:id/weather` | 路径 | ✅ 旧路径 |
| 6 | `GET /v1/visitor/public-weddings` | `GET /v1/activity/public-list` | 路径 | ✅ 旧路径 |
| 7 | `GET /v1/user/my-weddings` | `GET /v1/user/my-activities` | 路径+响应字段 | ✅ 旧路径 |
| 8 | `POST /v1/wishes` | `POST /v1/messages` | 路径 | ✅ 旧路径 |
| 9 | `GET /v1/wishes` | `GET /v1/messages` | 路径 | ✅ 旧路径 |
| 10 | `POST /v1/wishes/:id/like` | `POST /v1/messages/:id/like` | 路径 | ✅ 旧路径 |
| 11 | `PUT /v1/admin/weddings/:id` | `PUT /v1/admin/activities/:id` | 路径+请求体 | ✅ `/admin/weddings/:id` |
| 12 | `GET /v1/admin/wishes/list` | `GET /v1/admin/messages/list` | 路径 | ✅ 旧路径 |
| 13 | `POST /v1/admin/wishes/:id/review` | `POST /v1/admin/messages/:id/review` | 路径 | ✅ 旧路径 |
| 14 | `DELETE /v1/admin/wishes/:id` | `DELETE /v1/admin/messages/:id` | 路径 | ✅ 旧路径 |
| 15 | `POST /v1/admin/wishes/batch-review` | `POST /v1/admin/messages/batch-review` | 路径 | ✅ 旧路径 |
| 16 | `POST /v1/admin/host/wish-display` | `POST /v1/admin/host/message-display` | 路径 | ✅ 旧路径 |

### 4.2 参数变更（不改路径）

以下接口路径不变，但 query/body 参数从 `wedding_id` 改为 `activity_id`：

checkin, photos, shake, visitor, admin 系列共 **~40 个接口**。Handler 层需要**同时识别两种参数名**。

### 4.3 新增接口

| 方法 | 路径 | 用途 | 优先级 |
|------|------|------|--------|
| `GET` | `/v1/activity/type-config` | 获取活动类型配置模板 | P0 |
| `GET` | `/v1/activity/types` | 获取支持的活动类型枚举 | P1 |
| `POST` | `/v1/activity/create` | 创建活动（支持4种类型） | P0 |

---

## 5. 有序任务分解列表

### Phase 0: 数据库迁移（前置条件）

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|--------|---------|
| T0.1 | 编写迁移 SQL | 创建 `migrations/003_activity_pivot.sql`，完整 9 步迁移 | 新建 migrations/003_activity_pivot.sql | 无 | L | SQL 语法正确，在测试数据库执行成功 |
| T0.2 | 编写回滚 SQL | 创建 `migrations/003_rollback.sql` | 新建 migrations/003_rollback.sql | T0.1 | S | 回滚后数据库结构与迁移前一致 |
| T0.3 | 重写 init.sql | `scripts/init.sql` 全面改为 activities/activity_members/messages 等 | scripts/init.sql | T0.1 | M | 新项目可直接执行建库 |
| T0.4 | 执行测试环境迁移 | 在本地 MySQL 执行迁移，验证数据完整性 | migrations/003_activity_pivot.sql | T0.1 | S | 已有 wedding 数据无损，activity_type='wedding'，organizers JSON 正确生成 |

### Phase 1: Model 层改造

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|--------|---------|
| T1.1 | 新建 Activity 模型 | 创建 `model/activity.go`：Activity（含 activity_type/title/organizers/activity_date/extra_config）、ActivityMember、常量 RoleOrganizer、4 种 ActivityType 常量、新状态常量 | 新建 model/activity.go | T0.4 | M | `go build` 通过，常量值正确 |
| T1.2 | 改造 model/guest.go | `WeddingID` 字段 tag 改为 `activity_id` column | model/guest.go | T0.4 | S | 编译通过，GORM 映射新列名 |
| T1.3 | 改造 model/wish.go | 同上 + 新增 `TargetTypeMessage`/`BrowseTypeActivity` 常量 | model/wish.go | T0.4 | S | 编译通过 |
| T1.4 | 改造 model/photo.go | `WeddingID` → `ActivityID` | model/photo.go | T0.4 | S | 编译通过 |
| T1.5 | 改造 model/shake_game.go | 同上 | model/shake_game.go | T0.4 | S | 编译通过 |
| T1.6 | 改造 model/browse_history.go | 同上 + 新增 `BrowseTypeActivity`，TargetType 注释含 `activity` | model/browse_history.go | T0.4 | S | 编译通过 |
| T1.7 | 改造 model/like.go | 新增 `TargetTypeMessage = "message"` | model/like.go | T0.4 | S | 编译通过 |
| T1.8 | 改造 model/collection.go | 同上 | model/collection.go | T0.4 | S | 编译通过 |

### Phase 2: Repository 层改造

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|--------|---------|
| T2.1 | 新建 ActivityRepo 接口 | 创建 `repository/activity_repo.go`：ActivityCreateParams（含 activity_type/title/organizers JSON/activity_date/extra_config）、ActivityUpdateParams、ActivityRow、ActivityStats（TotalMessages 代替 TotalWishes） | 新建 repository/activity_repo.go | T1.1-T1.8 | M | 接口定义完整，编译通过 |
| T2.2 | 新建 MySQL 实现 | 创建 `repository/mysql_activity.go`：所有 SQL 查 `activities` 表、SELECT 新字段、scan 新函数、Update 动态拼接（organizers/extra_config/title 等新字段） | 新建 repository/mysql_activity.go | T2.1 | L | 所有 CRUD SQL 语法正确，scan 字段对应正确 |
| T2.3 | 更新 repos.go 注入 | 在 `MySQLRepos` 和工厂函数中新增 `Activity`、`ActivityMember` 字段 | repository/repos.go (如有) | T2.2 | S | 编译通过 |

### Phase 3: Service 层改造

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|------|--------|
| T3.1 | 新建 ActivityService | 创建 `service/activity_svc.go`：CreateActivity（校验 activity_type、构建 organizers JSON、调用 ActivityRepo.Create）、GetActivityInfo（附加 stats 和 user_role）、GetActivityStats、UpdateActivity、GetPublicActivities（支持 activity_type 筛选） | 新建 service/activity_svc.go | T2.3 | L | 逻辑完整，编译通过 |
| T3.2 | 更新 services.go DI | `Services.Wedding` → `Services.Activity`，NewServices 注入 | service/services.go | T3.1 | S | 编译通过 |
| T3.3 | 改造 admin_svc.go | UpdateWedding → UpdateActivity，参数使用 ActivityUpdateParams | service/admin_svc.go | T3.1 | M | 编译通过 |

### Phase 4: Handler & Middleware 改造

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|------|--------|
| T4.1 | 新建 ActivityHandler | 创建 `handler/activity_handler.go`：CreateActivity（POST /activity/create）、GetActivityInfo、GetActivityStats、GetPublicActivities、GetTypeConfig | 新建 handler/activity_handler.go | T3.3 | L | 所有输入校验正确，返回 JSON 格式正确 |
| T4.2 | 重构 admin_handler.go | UpdateWedding（56-80 行）：body 改为 `title/organizers/activity_date/extra_config`；requireAdmin 函数改为 requireActivityAdmin（读 `activity_id` query 参数，fallback 到 `wedding_id`）；全部 handler 方法中局部变量 `weddingID` → `activityID` | handler/admin_handler.go | T4.1 | L | 所有 body 字段映射正确，双参数兼容性生效 |
| T4.3 | 改造其余 handler | guest_handler（wedding_id→activity_id）、wish_handler（同）、photo_handler（同）、checkin_handler（同）、shake_handler（同）、visitor_handler（PublicWeddings→PublicActivities，wedding_id→activity_id）、user_handler（GetMyWeddings→GetMyActivities） | handler/*.go (7个文件) | T4.1 | M | 编译通过，参数双兼容 |
| T4.4 | 重构 wedding_auth.go | 所有函数/常量重命名：`WeddingAuth`→`ActivityAuth`，`ContextWeddingID`→`ContextActivityID`，`GetWeddingID`→`GetActivityID`；参数读取：先 `activity_id` 后 `wedding_id`（带 warn log） | middleware/wedding_auth.go | T4.1 | M | 编译通过，参数双兼容可用 |
| T4.5 | 新建 deprecated.go | DeprecatedWarning 中间件：读请求 path 匹配 `/wedding/` 或 `/wishes/` 则 `log.Warn("deprecated API: %s, use /activity/ or /messages/", path)` | 新建 middleware/deprecated.go | 无 | S | 编译通过 |

### Phase 5: Router 层重写

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|------|--------|
| T5.1 | 重写路由注册 | 新 `/activity/` 组（info/stats/public-list/create/type-config）、新 `/messages/` 组（替代 `/wishes/`）；旧路由注册为 alias 组并加 DeprecatedWarning 中间件 | router/router.go | T4.1-T4.5 | L | 所有路由注册成功，新路径收到请求，旧路径收到请求且打印 warn 日志 |
| T5.2 | 更新 handlers.go | `Handlers.Wedding`→`Handlers.Activity`，`Handlers.Wish`→`Handlers.Message`，NewHandlers 更新 | handler/handlers.go | T5.1 | S | 编译通过 |

### Phase 6: 编译验证 + Bug 修复

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|------|--------|
| T6.1 | 全局编译验证 | `cd wedding-server && go build ./...` | -- | T5.2 | S | 零错误编译通过 |
| T6.2 | 修复前后端参数 Bug | 修复 user-service.js 中 `{id,type}`→`{target_id,target_type}`；修复 admin.js 中 `action`→`status`、`wishIds`→`ids`；修复 request.js 中 `refreshToken`→`refresh_token` | wedding-miniapp/utils/request.js, services/admin.js, services/user-service.js | T5.2 | S | 前端调用不再因参数名不匹配报错 |
| T6.3 | 更新 init.sql | 同步 `scripts/init.sql` 为最终 DDL（与迁移后结构一致） | scripts/init.sql | T0.3 | S | 新环境可直接 init.sql 建库 |

### Phase 7: 测试

| ID | 任务名 | 详细描述 | 文件 | 依赖 | 复杂度 | 验收标准 |
|----|--------|---------|------|------|------|--------|
| T7.1 | 新路径功能测试 | 用 curl 测试所有新 `/activity/` 和 `/messages/` 路径 | -- | T6.1 | M | 所有新路径返回 200 + 正确 JSON |
| T7.2 | 旧路径兼容测试 | 用 curl 测试所有 `/wedding/` 和 `/wishes/` 旧路径 | -- | T6.1 | M | 旧路径正常工作（可能带 warn log） |
| T7.3 | 4 种类型创建测试 | 分别创建 birthday/anniversary/graduation/wedding 活动，验证 organizers JSON 结构正确 | -- | T7.1 | M | 每种类型创建成功，JSON 格式符合 schema |
| T7.4 | 状态迁移验证 | 验证旧数据状态值已正确映射（preparing→upcoming, ceremony/banquet→ongoing） | -- | T0.4 | S | 数据库 UPDATE 后的状态值符合预期 |

---

## 6. 共享约定

### 6.1 命名规范

| 层面 | 旧命名 | 新命名 | 说明 |
|------|--------|--------|------|
| 表名 | `weddings` | `activities` | MySQL table |
| 表名 | `wedding_members` | `activity_members` | MySQL table |
| 表名 | `wishes` | `messages`（可延后） | MySQL table |
| Go 模型 | `Wedding` | `Activity` | struct |
| Go 模型 | `WeddingMember` | `ActivityMember` | struct |
| Go 模型 | `Wish` | `Message`（P2） | struct |
| Go 接口 | `WeddingRepo` | `ActivityRepo` | interface |
| Go 实现 | `mysqlWeddingRepo` | `mysqlActivityRepo` | struct |
| Go 服务 | `WeddingService` | `ActivityService` | struct |
| Go Handler | `WeddingHandler` | `ActivityHandler` | struct |
| Go Handler | `WishHandler` | `MessageHandler`（P2） | struct |
| 中间件 | `WeddingAuth()` | `ActivityAuth()` | func |
| 中间件 | `GetWeddingID()` | `GetActivityID()` | func |
| 上下文键 | `"wedding_id"` | `"activity_id"` | context key |
| API 路径 | `/wedding/` | `/activity/` | route prefix |
| API 路径 | `/wishes/` | `/messages/` | route prefix |
| JSON tag | `groom_name` | `organizers[].name` | JSON field |
| JSON tag | `wedding_id` | `activity_id` | JSON field |
| JSON tag | `wedding_date` | `activity_date` | JSON field |

### 6.2 JSON Tag 规范

- Go struct JSON tag 使用 **snake_case**
- `activity_id`、`activity_type`、`activity_date`、`organizers` 等新字段统一 snake_case
- 向后兼容：旧字段 `groom_name`/`bride_name`/`wedding_date` 保留 JSON tag，标记 `omitempty`

### 6.3 错误码规划

| 错误码 | 含义 | 使用场景 |
|--------|------|---------|
| 400 | 参数错误 | activity_type 不合法、organizers 格式错误 |
| 401 | 未登录 | JWT 缺失或过期 |
| 403 | 无权限 | 非管理员/非成员访问受限接口 |
| 404 | 活动不存在 | activity_id 查不到 |
| 409 | 冲突 | invite_code 重复 |
| 422 | 业务校验失败 | draft 状态不能开始签到等 |
| 500 | 服务端错误 | DB 异常等 |

### 6.4 日志格式

- deprecation warning: `log.Warn("deprecated API called: %s %s, use %s instead", method, oldPath, newPath)`
- 参数兼容 warning: `log.Warn("deprecated param: %s, use %s instead", oldParam, newParam)`
- 状态迁移 log: `log.Info("migrated wedding %d status: %s -> %s", id, oldStatus, newStatus)`

---

## 7. 待明确技术问题

| # | 问题 | 影响范围 | 建议 |
|---|------|---------|------|
| Q1 | `handler/admin_handler.go:644` 的 `phase` 参数绑定 `preparing/ceremony/banquet/ended`，迁移后是否自动映射旧值？ | SwitchPhase 接口 | 建议 Handler 层做映射：接收到旧 phase 时自动转为新值并记录 warn |
| Q2 | WebSocket channel 命名 `wish:{id}` 改为 `message:{id}` 是否影响在线的旧前端？ | WebSocket | 建议分阶段：先创建新 channel，旧 channel 保留 2 周后废弃 |
| Q3 | MySQL JSON 字段需要 MySQL 5.7.8+ / 8.0+，当前生产环境版本？ | 数据库 | 确认生产 MySQL 版本支持 JSON 类型 |
| Q4 | `organizers` JSON 中的 avatars URL 需要通过现有上传接口上传吗？ | 上传模块 | 建议复用 `/v1/upload/image`，返回 CDN URL 后填入 JSON |
| Q5 | 迁移脚本中 `RENAME TABLE weddings TO activities` 是否需要考虑自增 ID 重置？ | 数据库 | RENAME 不改变自增值，无需重置 |
| Q6 | 回滚脚本 `RENAME TABLE activities TO weddings` 后，新增字段（activity_type/title/organizers）如何处理？ | 回滚 | 保留字段，只做表名回滚。字段回滚（DROP COLUMN）需单独确认 |

---

## 附录：依赖关系图

```
T0.1 迁移SQL ──→ T0.2 回滚SQL
      ├──→ T0.3 init.sql重写
      └──→ T0.4 测试环境执行
                │
    ┌───────────┴───────────────┐
    ↓                           ↓
T1.1 Activity模型            T1.2-T1.8 子模型改造
    │                           │
    └──────→ T2.1 ActivityRepo ←┘
                  │
                  ↓
              T2.2 mysql_activity.go
                  │
                  ↓
              T2.3 repos.go注入
                  │
                  ↓
    ┌───────── T3.1 ActivityService
    │              │
    ├──→ T3.2 services.go ──→ T3.3 admin_svc.go
    │                              │
    └──────────────────────────────┤
                                   ↓
    ┌────────────────────── T4.1 ActivityHandler
    │                              │
    ├──→ T4.2 admin_handler.go ←──┤
    ├──→ T4.3 其余handler改造 ←───┤
    ├──→ T4.4 wedding_auth重构 ←──┤
    └──→ T4.5 deprecated中间件 ←──┘
                                   │
                                   ↓
                         T5.1 router.go重写
                                   │
                                   ↓
                         T5.2 handlers.go更新
                                   │
                                   ↓
                         T6.1 全局编译
                                   │
                                   ↓
                    ┌── T6.2 Bug修复
                    └── T6.3 init.sql同步
                                   │
                                   ↓
                    ┌── T7.1 新路径测试
                    ├── T7.2 旧路径兼容测试
                    ├── T7.3 4种类型创建测试
                    └── T7.4 状态迁移验证
```

---

> **文档维护人**: AI/开发团队  
> **最后更新**: 2026-05-21  
> **关联文档**: `docs/prd-backend-transformation.md`、`mockups/index.html`
