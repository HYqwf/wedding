# JoyMoment 欢聚时刻 — 后端数据模型 & API 改造 PRD

> **版本**: v1.0  
> **状态**: 待评审  
> **关联项目**: WeddingJoy → JoyMoment 品牌转型  
> **影响范围**: Go+Gin 后端 12 张表 / 81 个 API / 11 个 Handler / 5 个 Middleware  

---

## 第1章 产品目标与范围

### 1.1 改造目标

| 维度 | 现状 | 目标 |
|------|------|------|
| 活动范围 | 仅支持婚礼 | 支持 4 种活动类型（生日/纪念日/升学宴/婚礼） |
| 主办方建模 | `groom_name` + `bride_name` 硬编码 | 通用 `organizers` JSON 字段，按类型动态解析 |
| 活动状态 | `preparing/ceremony/banquet/ended` 婚礼专属 | 通用状态机 `draft/upcoming/ongoing/ended` |
| 外键命名 | 全部子表使用 `wedding_id` | 统一改为 `activity_id` |
| API 路径 | 含 `/wedding/` 硬编码 | 改为 `/activity/` |
| 中间件上下文 | `ContextWeddingID` / `ContextWeddingMember` 等 | 改为 `ContextActivityID` / `ContextActivityMember` |

### 1.2 改造边界

**本次改造范围：**
- ✅ 数据库表结构：新增 `activity_type` 字段，重命名外键，改造字段
- ✅ 数据迁移：已有婚礼数据无损迁移
- ✅ API 路径：`/wedding/` → `/activity/`
- ✅ 请求/响应参数：`wedding_id` → `activity_id`，`groom_name/bride_name` → `organizers`
- ✅ 中间件上下文键重命名
- ✅ Go Model 层 & Service 层 & Handler 层改造
- ✅ 活动状态枚举重新定义

**不改范围：**
- ❌ 前端 miniapp 代码（由前端团队同步改造）
- ❌ WebSocket 推送逻辑结构（只改 channel 命名）
- ❌ 微信登录/支付集成
- ❌ COS 上传 / CDN 配置
- ❌ 运维基础设施（docker-compose、Nginx）

### 1.3 向后兼容策略

**已有婚礼数据的无损迁移方案：**

1. **数据库层面**：使用 `ALTER TABLE` + `UPDATE` 迁移脚本，不删表不删字段
2. **API 兼容**：改造后的 `/v1/activity/*` 同时保留 `/v1/wedding/*` 作为别名路由（通过 Gin RouteGroup 注册 alias），返回统一格式
3. **字段兼容**：`groom_name` / `bride_name` 旧字段保留但标记为 deprecated，写入时自动同步到 `organizers` JSON
4. **参数兼容**：Handler 层同时识别 `wedding_id` 和 `activity_id` 参数，`wedding_id` 优先匹配但记录 warning 日志
5. **回滚方案**：所有 DDL 均有对应的反向 SQL，`activity_type` 默认为 `wedding` 确保回滚无感知
6. **客户端过渡期**：旧版前端继续调用 `/wedding/` 路径不中断，新版前端调用 `/activity/`

---

## 第2章 数据模型设计

### 2.1 activities 核心表 DDL

当前 `weddings` 表改造为 `activities` 表。完整 DDL：

```sql
CREATE TABLE IF NOT EXISTS activities (
  id              BIGINT       PRIMARY KEY AUTO_INCREMENT,
  activity_type   VARCHAR(20)  NOT NULL COMMENT 'birthday/anniversary/graduation/wedding',
  title           VARCHAR(128) NOT NULL DEFAULT '' COMMENT '活动标题(如"小明的18岁生日")',
  organizers      JSON         NOT NULL COMMENT '主办方信息JSON,按activity_type结构不同',
  activity_date   DATE         NOT NULL COMMENT '活动日期',
  venue           VARCHAR(128) DEFAULT '' COMMENT '场地',
  cover_url       VARCHAR(512) DEFAULT '' COMMENT '封面图',
  description     TEXT         COMMENT '活动简介',
  status          VARCHAR(20)  DEFAULT 'draft' COMMENT 'draft/upcoming/ongoing/ended',
  invite_code     VARCHAR(16)  DEFAULT NULL COMMENT '邀请码',
  creator_id      BIGINT       NOT NULL COMMENT '创建者user_id',
  is_public       TINYINT      DEFAULT 0 COMMENT '是否公开',
  shake_config    JSON         DEFAULT NULL COMMENT '摇一摇配置',
  extra_config    JSON         DEFAULT NULL COMMENT '活动类型特化配置(如升学宴谢师宴详情)',
  created_at      DATETIME     DEFAULT CURRENT_TIMESTAMP,
  updated_at      DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at      DATETIME     DEFAULT NULL COMMENT '软删除',
  INDEX idx_creator (creator_id),
  INDEX idx_type (activity_type),
  INDEX idx_date (activity_date),
  INDEX idx_status (status),
  INDEX idx_deleted (deleted_at),
  UNIQUE INDEX uk_invite_code (invite_code),
  CONSTRAINT fk_activity_creator FOREIGN KEY (creator_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动表(原weddings)';
```

**新增字段说明：**

| 新字段 | 类型 | 说明 |
|--------|------|------|
| `activity_type` | VARCHAR(20) | 必填，枚举值 `birthday/anniversary/graduation/wedding` |
| `title` | VARCHAR(128) | 活动标题，替代从 groom_name+bride_name 拼接的逻辑 |
| `organizers` | JSON | 通用主办方信息，按类型结构不同，替代 groom_name/bride_name |
| `extra_config` | JSON | 活动类型特化配置，预留扩展 |

**删除/废弃字段（保留但标记 deprecated）：**

| 旧字段 | 处理方式 |
|--------|---------|
| `groom_name` | 保留，标记 `DEPRECATED`，数据写入 organizers |
| `bride_name` | 保留，标记 `DEPRECATED`，数据写入 organizers |
| `wedding_date` | 重命名为 `activity_date` |

### 2.2 organizers JSON 字段设计

替代原有的 `groom_name` + `bride_name` 硬编码字段，使用统一的 JSON 格式按活动类型动态解析。

#### 结构定义

```json
{
  "__schema": "v1",
  "primary": [
    // 主办人数组，1～2 人
  ],
  "tag": "寿星 / 恋人 / 学子 / 新郎"
}
```

#### 4 种类型示例

**🎂 生日 (birthday)**
```json
{
  "__schema": "v1",
  "primary": [
    {
      "role": "star",
      "label": "寿星",
      "name": "小明",
      "avatar": "https://cdn.example.com/avatars/xiaoming.jpg",
      "age": 18,
      "relation": null
    }
  ],
  "tag": "寿星",
  "planner": {
    "name": "小明妈妈",
    "relation": "母亲",
    "phone": "138****1234"
  }
}
```

**💑 纪念日 (anniversary)**
```json
{
  "__schema": "v1",
  "primary": [
    {
      "role": "partner",
      "label": "男方",
      "name": "大伟",
      "avatar": "https://cdn.example.com/avatars/dawei.jpg"
    },
    {
      "role": "partner",
      "label": "女方",
      "name": "小芳",
      "avatar": "https://cdn.example.com/avatars/xiaofang.jpg"
    }
  ],
  "tag": "恋人",
  "anniversary_type": "marriage",
  "anniversary_years": 5
}
```

**🎓 升学宴 (graduation)**
```json
{
  "__schema": "v1",
  "primary": [
    {
      "role": "graduate",
      "label": "学子",
      "name": "张华",
      "avatar": "https://cdn.example.com/avatars/zhanghua.jpg",
      "school_from": "市第一中学",
      "school_to": "清华大学",
      "major": "计算机科学与技术"
    }
  ],
  "tag": "学子",
  "parents": [
    {"name": "张爸爸", "relation": "父亲"},
    {"name": "张妈妈", "relation": "母亲"}
  ],
  "has_teacher_banquet": true
}
```

**💒 婚礼 (wedding)**
```json
{
  "__schema": "v1",
  "primary": [
    {
      "role": "groom",
      "label": "新郎",
      "name": "新郎名",
      "avatar": "https://cdn.example.com/avatars/groom.jpg"
    },
    {
      "role": "bride",
      "label": "新娘",
      "name": "新娘名",
      "avatar": "https://cdn.example.com/avatars/bride.jpg"
    }
  ],
  "tag": "新婚",
  "wedding_style": "中式",
  "master_of_ceremonies": "王主持"
}
```

#### 数据迁移逻辑

对于已有婚礼数据，迁移时自动将 `groom_name` / `bride_name` 转换为 organizers JSON：

```sql
UPDATE activities SET organizers = JSON_OBJECT(
  '__schema', 'v1',
  'primary', JSON_ARRAY(
    JSON_OBJECT('role', 'groom', 'label', '新郎', 'name', groom_name),
    JSON_OBJECT('role', 'bride', 'label', '新娘', 'name', bride_name)
  ),
  'tag', '新婚'
);
```

### 2.3 全部 10 张业务表改造字段对照表

| 表名 | 旧字段 | 新字段 | 改造原因 |
|------|--------|--------|---------|
| `weddings` | - | `activities` | 表名泛化 |
| `weddings` | - | `activity_type VARCHAR(20)` | 新增活动类型区分 |
| `weddings` | - | `title VARCHAR(128)` | 新增活动标题 |
| `weddings` | - | `organizers JSON` | 替代 groom_name+bride_name |
| `weddings` | `groom_name` | 保留但 deprecated | 兼容旧数据 |
| `weddings` | `bride_name` | 保留但 deprecated | 兼容旧数据 |
| `weddings` | `wedding_date` | `activity_date` | 泛化日期字段名 |
| `weddings` | `status` | `status`（值集变更） | 枚举值改为通用状态 |
| `weddings` | - | `extra_config JSON` | 新增类型特化配置 |
| `wedding_members` | `wedding_id` | `activity_id` | 外键泛化 |
| `wedding_members` | `role` | `role`（值集扩展） | 新增 organizer 角色 |
| `guests` | `wedding_id` | `activity_id` | 外键泛化 |
| `wishes` | `wedding_id` | `activity_id` | 外键泛化 |
| `photos` | `wedding_id` | `activity_id` | 外键泛化 |
| `likes` | `target_type = 'wish/photo'` | 不变 | TargetType 已独立通用 |
| `shake_games` | `wedding_id` | `activity_id` | 外键泛化 |
| `shake_scores` | - | 不变（通过 game_id 关联） | 无需改动 |
| `collections` | `target_type = 'photo/wish'` | 不变 | 已有泛化设计 |
| `browse_history` | `wedding_id` | `activity_id` | 外键泛化 |
| `browse_history` | `target_type = 'wedding'` | 新增 `'activity'` | 类型泛化 |

### 2.4 枚举值重新定义

#### 2.4.1 ActivityType（活动类型）

```go
const (
    ActivityTypeBirthday    = "birthday"    // 🎂 生日派对、成人礼
    ActivityTypeAnniversary = "anniversary" // 💑 结婚纪念日
    ActivityTypeGraduation  = "graduation"  // 🎓 升学宴、谢师宴、毕业聚会
    ActivityTypeWedding     = "wedding"     // 💒 婚礼庆典
)
```

#### 2.4.2 通用活动状态机

```
                     ┌─────────┐
                     │  draft  │  ← 创建时默认状态
                     │  草稿   │
                     └────┬────┘
                          │ 发布
                          ▼
                     ┌─────────┐
              ┌─────→│upcoming │←─────┐
              │      │  预告   │      │ (取消发布)
              │      └────┬────┘      │
              │           │ 活动开始   │
              │           ▼           │
              │      ┌─────────┐      │
              │      │ ongoing │      │
              │      │ 进行中  │      │
              │      └────┬────┘      │
              │           │ 活动结束   │
              │           ▼           │
              │      ┌─────────┐      │
              └─────→│  ended  │──────┘
                     │  已结束  │
                     └─────────┘
```

```go
const (
    ActivityStatusDraft    = "draft"    // 草稿（未发布）
    ActivityStatusUpcoming = "upcoming" // 预告（已发布，活动未开始）
    ActivityStatusOngoing  = "ongoing"  // 进行中
    ActivityStatusEnded    = "ended"    // 已结束
)
```

**旧状态映射：**

| 旧状态（婚礼） | 新状态（通用） | 迁移逻辑 |
|---------------|---------------|---------|
| `preparing` | `upcoming` | 已发布但尚未到活动日期 → upcoming |
| `ceremony` | `ongoing` | 进行中的婚礼活动 → ongoing |
| `banquet` | `ongoing` | 婚宴环节也属于进行中 → ongoing |
| `ended` | `ended` | 直接映射 |

```sql
UPDATE activities SET status = CASE
  WHEN status = 'preparing' THEN 'upcoming'
  WHEN status IN ('ceremony', 'banquet') THEN 'ongoing'
  WHEN status = 'ended' THEN 'ended'
  ELSE 'draft'
END;
```

#### 2.4.3 角色体系

```go
const (
    RoleAdmin     = "admin"     // 管理员（创建者自动获得，可转让）
    RoleOrganizer = "organizer" // 主办方（生日寿星/纪念日双方/升学宴学子及家长/婚礼新人）
    RoleHost      = "host"      // 主持人（活动流程控制，可选）
    RoleGuest     = "guest"     // 来宾
)
```

**角色按活动类型的动态化规则：**

| 活动类型 | admin 是谁 | organizer 是谁 | host 是谁 |
|---------|-----------|---------------|----------|
| birthday | 创建者（通常是策划人/家长） | 寿星本人（来自 organizers.primary[0]） | 可选指定 |
| anniversary | 创建者（通常是伴侣之一） | 双方伴侣（来自 organizers.primary[0] 和 [1]） | 可选指定 |
| graduation | 创建者（通常是家长） | 学子本人（来自 organizers.primary[0]） | 可选指定 |
| wedding | 创建者（通常是新人之一） | 新郎+新娘（来自 organizers.primary） | 可选指定 |

创建活动时，自动将 organizers 中的主办人加入 `activity_members` 并赋予 `organizer` 角色。

#### 2.4.4 TargetType 泛化

目前的 TargetType 已经较为通用，仅做小幅度扩展：

```go
const (
    TargetTypeMessage = "message" // 祝福留言（原 wishes 改名，兼容旧值 'wish'）
    TargetTypePhoto   = "photo"   // 照片（不变）
)

// browse_history 中扩展
const (
    BrowseTypeMessage = "message" // 祝福留言页
    BrowseTypePhoto   = "photo"   // 照片页
    BrowseTypeShake   = "shake"   // 摇一摇
    BrowseTypeCheckin = "checkin" // 签到
    BrowseTypeActivity = "activity" // 活动详情（原 wedding）
)
```

### 2.5 字段差异矩阵

下面列出按活动类型在数据模型中必填/可选/无意义的字段差异：

| 字段 | birthday 生日 | anniversary 纪念日 | graduation 升学宴 | wedding 婚礼 |
|------|:---:|:---:|:---:|:---:|
| `activity_type` | ✅ 必填 `birthday` | ✅ 必填 `anniversary` | ✅ 必填 `graduation` | ✅ 必填 `wedding` |
| `title` | ✅ 必填 | ✅ 必填 | ✅ 必填 | ✅ 必填 |
| `organizers.primary[0].name` | ✅ 寿星名 | ✅ 伴侣男方 | ✅ 学子名 | ✅ 新郎名 |
| `organizers.primary[1].name` | ❌ 无 | ✅ 伴侣女方 | ❌ 无 | ✅ 新娘名 |
| `organizers.primary[0].age` | ✅ 必填(年龄) | ⬜ 可选 | ⬜ 可选 | ❌ 无 |
| `organizers.anniversary_type` | ❌ 无 | ✅ 必填 | ❌ 无 | ❌ 无 |
| `organizers.anniversary_years` | ❌ 无 | ✅ 必填 | ❌ 无 | ❌ 无 |
| `organizers.primary[0].school_from` | ❌ 无 | ❌ 无 | ✅ 必填 | ❌ 无 |
| `organizers.primary[0].school_to` | ❌ 无 | ❌ 无 | ✅ 必填 | ❌ 无 |
| `organizers.parents` | ❌ 无 | ❌ 无 | ⬜ 可选 | ❌ 无 |
| `activity_date` | ✅ 生日日期 | ✅ 纪念日日期 | ✅ 宴请日期 | ✅ 婚礼日期 |
| `venue` | ⬜ 可选 | ⬜ 可选 | ✅ 必填(酒店/学校) | ✅ 必填 |
| `cover_url` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `description` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `status` | ✅ 默认 `draft` | ✅ 默认 `draft` | ✅ 默认 `draft` | ✅ 默认 `draft` |
| `invite_code` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `shake_config` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `extra_config` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `is_public` | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 |
| `guests.table_name` | ❌ 无意义 | ⬜ 可选 | ⬜ 可选(桌号) | ✅ 常用(桌号) |

图例：✅ 必填  ⬜ 可选/按需  ❌ 无意义（字段保留但不推荐）

### 2.6 数据库迁移 SQL 脚本

```sql
-- ============================================================
-- JoyMoment 数据迁移脚本 v1
-- 执行前务必备份数据库！
-- 建议在维护窗口期执行
-- ============================================================

-- Step 0: 备份
CREATE TABLE activities_backup_20250521 AS SELECT * FROM weddings;

-- Step 1: 重命名主表
RENAME TABLE weddings TO activities;

-- Step 2: 新增字段
ALTER TABLE activities
  ADD COLUMN activity_type VARCHAR(20) NOT NULL DEFAULT 'wedding' COMMENT '活动类型' AFTER id,
  ADD COLUMN title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '活动标题' AFTER activity_type,
  ADD COLUMN organizers JSON NOT NULL COMMENT '主办方信息JSON' AFTER title,
  ADD COLUMN extra_config JSON DEFAULT NULL COMMENT '活动类型特化配置' AFTER shake_config,
  ADD COLUMN deleted_at DATETIME DEFAULT NULL COMMENT '软删除' AFTER updated_at;

-- Step 3: 重命名 wedding_date → activity_date
ALTER TABLE activities
  CHANGE COLUMN wedding_date activity_date DATE NOT NULL COMMENT '活动日期';

-- Step 4: 数据迁移 — 填充 activity_type、title、organizers
UPDATE activities SET
  activity_type = 'wedding',
  title = CONCAT(groom_name, ' & ', bride_name, ' 的婚礼'),
  organizers = JSON_OBJECT(
    '__schema', 'v1',
    'primary', JSON_ARRAY(
      JSON_OBJECT('role', 'groom', 'label', '新郎', 'name', IFNULL(groom_name, '')),
      JSON_OBJECT('role', 'bride', 'label', '新娘', 'name', IFNULL(bride_name, ''))
    ),
    'tag', '新婚'
  );

-- Step 5: 状态迁移
UPDATE activities SET status = CASE
  WHEN status = 'preparing' THEN 'upcoming'
  WHEN status IN ('ceremony', 'banquet') THEN 'ongoing'
  WHEN status = 'ended' THEN 'ended'
  ELSE 'draft'
END;

-- Step 6: 为旧字段添加 deprecated 注释
ALTER TABLE activities
  MODIFY COLUMN groom_name VARCHAR(32) DEFAULT NULL COMMENT 'DEPRECATED: 新郎名(新字段:organizers)',
  MODIFY COLUMN bride_name VARCHAR(32) DEFAULT NULL COMMENT 'DEPRECATED: 新娘名(新字段:organizers)';

-- Step 7: 新增索引
ALTER TABLE activities ADD INDEX idx_type (activity_type);
ALTER TABLE activities ADD INDEX idx_deleted (deleted_at);

-- ============================================================
-- Step 8: 重命名子表外键 (按表执行)
-- ============================================================

-- 8.1 wedding_members → activity_members
RENAME TABLE wedding_members TO activity_members;
ALTER TABLE activity_members
  CHANGE COLUMN wedding_id activity_id BIGINT NOT NULL;
ALTER TABLE activity_members
  DROP FOREIGN KEY fk_member_wedding,
  DROP INDEX uk_wedding_user,
  ADD CONSTRAINT fk_member_activity FOREIGN KEY (activity_id) REFERENCES activities(id),
  ADD UNIQUE INDEX uk_activity_user (activity_id, user_id);

-- 8.2 guests
ALTER TABLE guests
  CHANGE COLUMN wedding_id activity_id BIGINT NOT NULL;
ALTER TABLE guests
  DROP FOREIGN KEY fk_guest_wedding,
  ADD CONSTRAINT fk_guest_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 8.3 wishes
ALTER TABLE wishes
  CHANGE COLUMN wedding_id activity_id BIGINT NOT NULL;
ALTER TABLE wishes
  DROP FOREIGN KEY fk_wish_wedding,
  ADD CONSTRAINT fk_wish_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 8.4 photos
ALTER TABLE photos
  CHANGE COLUMN wedding_id activity_id BIGINT NOT NULL;
ALTER TABLE photos
  DROP FOREIGN KEY fk_photo_wedding,
  ADD CONSTRAINT fk_photo_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 8.5 shake_games
ALTER TABLE shake_games
  CHANGE COLUMN wedding_id activity_id BIGINT NOT NULL;
ALTER TABLE shake_games
  DROP FOREIGN KEY fk_shake_wedding,
  ADD CONSTRAINT fk_shake_activity FOREIGN KEY (activity_id) REFERENCES activities(id);

-- 8.6 browse_history
ALTER TABLE browse_history
  CHANGE COLUMN wedding_id activity_id BIGINT DEFAULT NULL;
-- 更新 target_type 中 'wedding' → 'activity'
UPDATE browse_history SET target_type = 'activity' WHERE target_type = 'wedding';

-- ============================================================
-- Step 9: 更新索引名称（重命名含 wedding 的索引）
-- ============================================================

ALTER TABLE wishes DROP INDEX idx_wedding_status_time;
ALTER TABLE wishes ADD INDEX idx_activity_status_time (activity_id, status, created_at);

ALTER TABLE photos DROP INDEX idx_wedding_status_time;
ALTER TABLE photos ADD INDEX idx_activity_status_time (activity_id, status, created_at);
ALTER TABLE photos DROP INDEX idx_featured;
ALTER TABLE photos ADD INDEX idx_featured (activity_id, is_featured);

ALTER TABLE shake_games DROP INDEX idx_wedding_created;
ALTER TABLE shake_games ADD INDEX idx_activity_created (activity_id, created_at DESC);

ALTER TABLE guests DROP INDEX idx_wedding_checked;
ALTER TABLE guests ADD INDEX idx_activity_checked (activity_id, checked_in);

-- ============================================================
-- 回滚脚本（如需要）
-- ============================================================
-- RENAME TABLE activities TO weddings;
-- RENAME TABLE activity_members TO wedding_members;
-- ALTER TABLE weddings CHANGE COLUMN activity_date wedding_date DATE NOT NULL;
-- ALTER TABLE weddings DROP COLUMN activity_type, DROP COLUMN title, DROP COLUMN organizers, DROP COLUMN extra_config;
-- ... 各子表外键回滚类似
```

---

## 第3章 API 接口改造规范

### 3.1 URL 命名新规范

核心变更：`/wedding/` → `/activity/`，`wedding_id` 参数 → `activity_id`

#### 3.1.1 公开接口路径映射 (public)

| 序号 | 方法 | 旧路径 | 新路径 | Handler |
|------|------|--------|--------|---------|
| 1 | GET | `/wedding/info` | `/activity/info` | WeddingHandler.GetInfo |
| 2 | GET | `/wedding/stats` | `/activity/stats` | WeddingHandler.GetStats |
| 3 | GET | `/wedding/:id/wishes/recent` | `/activity/:id/messages/recent` | WishWallHandler.GetRecentWishes |
| 4 | GET | `/wedding/:id/wish-wall/info` | `/activity/:id/message-wall/info` | WishWallHandler.GetConnectionInfo |
| 5 | GET | `/wedding/:id/weather` | `/activity/:id/weather` | WeatherHandler.GetWeather |
| 6 | GET | `/wedding/:id/weather/now` | `/activity/:id/weather/now` | WeatherHandler.GetNowWeather |
| 7 | GET | `/visitor/public-weddings` | `/activity/public-list` | WeddingHandler.GetPublicList |

#### 3.1.2 需要登录接口 (authenticated)

| 序号 | 方法 | 旧路径 | 新路径 | Handler |
|------|------|--------|--------|---------|
| 8 | GET | `/user/my-weddings` | `/user/my-activities` | UserHandler.GetMyActivities |
| 9 | POST | `/wishes` | `/messages` | WishHandler.Create |
| 10 | GET | `/wishes` | `/messages` | WishHandler.List |
| 11 | POST | `/wishes/:id/like` | `/messages/:id/like` | WishHandler.Like |
| 12 | POST | `/checkin` | `/checkin`（不变，但参数 activity_id） | CheckinHandler.Create |

#### 3.1.3 管理员接口 (admin)

| 序号 | 方法 | 旧路径 | 新路径 |
|------|------|--------|--------|
| 13 | PUT | `/admin/weddings/:id` | `/admin/activities/:id` |
| 14-39 | * | 其他 admin 路径不变 | 仅参数 `wedding_id` → `activity_id` |

#### 3.1.4 完整接口清单（81 个端点映射表）

<details>
<summary>点击展开全部 81 个接口映射</summary>

| # | Method | 旧URL | 新URL | 变更类型 |
|---|--------|-------|-------|---------|
| 1 | POST | `/v1/auth/wx-login` | `/v1/auth/wx-login` | 不变 |
| 2 | POST | `/v1/auth/refresh` | `/v1/auth/refresh` | 不变 |
| 3 | POST | `/v1/visitor/track-visit` | `/v1/visitor/track-visit` | 参数wedding_id→activity_id |
| 4 | POST | `/v1/visitor/track-like` | `/v1/visitor/track-like` | 不变 |
| 5 | POST | `/v1/visitor/track-collect` | `/v1/visitor/track-collect` | 不变 |
| 6 | GET | `/v1/visitor/photos` | `/v1/visitor/photos` | 参数wedding_id→activity_id |
| 7 | GET | `/v1/visitor/wishes` | `/v1/visitor/messages` | 路径+参数变更 |
| 8 | POST | `/v1/visitor/photos/:id/like` | `/v1/visitor/photos/:id/like` | 不变 |
| 9 | POST | `/v1/visitor/photos/:id/collect` | `/v1/visitor/photos/:id/collect` | 不变 |
| 10 | POST | `/v1/visitor/wishes/:id/like` | `/v1/visitor/messages/:id/like` | 路径变更 |
| 11 | GET | `/v1/visitor/stats` | `/v1/visitor/stats` | 参数wedding_id→activity_id |
| 12 | GET | `/v1/visitor/public-weddings` | `/v1/activity/public-list` | 路径变更+参数变更 |
| 13 | GET | `/v1/wedding/info` | `/v1/activity/info` | 路径+参数变更 |
| 14 | GET | `/v1/wedding/stats` | `/v1/activity/stats` | 路径+参数变更 |
| 15 | GET | `/v1/wedding/:id/wishes/recent` | `/v1/activity/:id/messages/recent` | 路径变更 |
| 16 | GET | `/v1/wedding/:id/wish-wall/info` | `/v1/activity/:id/message-wall/info` | 路径变更 |
| 17 | GET | `/v1/wedding/:id/weather` | `/v1/activity/:id/weather` | 路径变更 |
| 18 | GET | `/v1/wedding/:id/weather/now` | `/v1/activity/:id/weather/now` | 路径变更 |
| 19 | GET | `/v1/weather/cities` | `/v1/weather/cities` | 不变 |
| 20 | GET | `/v1/guest/info` | `/v1/guest/info` | guest_id参数不变 |
| 21 | GET | `/v1/guest/search` | `/v1/guest/search` | 参数wedding_id→activity_id |
| 22 | GET | `/v1/user/profile` | `/v1/user/profile` | 不变 |
| 23 | PUT | `/v1/user/update-nickname` | `/v1/user/update-nickname` | 不变 |
| 24 | POST | `/v1/user/sync-avatar` | `/v1/user/sync-avatar` | 不变 |
| 25 | POST | `/v1/user/bind-phone` | `/v1/user/bind-phone` | 不变 |
| 26 | GET | `/v1/user/my-stats` | `/v1/user/my-stats` | 不变 |
| 27 | GET | `/v1/user/my-weddings` | `/v1/user/my-activities` | 路径变更+返回结构变更 |
| 28 | GET | `/v1/user/collections` | `/v1/user/collections` | 不变 |
| 29 | POST | `/v1/user/remove-collection` | `/v1/user/remove-collection` | 不变 |
| 30 | GET | `/v1/user/browse-history` | `/v1/user/browse-history` | 不变 |
| 31 | POST | `/v1/user/clear-browse-history` | `/v1/user/clear-browse-history` | 不变 |
| 32 | POST | `/v1/checkin` | `/v1/checkin` | guest_id参数不变 |
| 33 | GET | `/v1/checkin/stats` | `/v1/checkin/stats` | 参数wedding_id→activity_id |
| 34 | GET | `/v1/checkin/list` | `/v1/checkin/list` | 参数wedding_id→activity_id |
| 35 | POST | `/v1/wishes` | `/v1/messages` | 路径+参数变更 |
| 36 | GET | `/v1/wishes` | `/v1/messages` | 路径+参数变更 |
| 37 | POST | `/v1/wishes/:id/like` | `/v1/messages/:id/like` | 路径变更 |
| 38 | GET | `/v1/photos` | `/v1/photos` | 参数wedding_id→activity_id |
| 39 | POST | `/v1/photos/:id/like` | `/v1/photos/:id/like` | 不变 |
| 40 | GET | `/v1/photos/stats` | `/v1/photos/stats` | 参数wedding_id→activity_id |
| 41 | POST | `/v1/upload/image` | `/v1/upload/image` | 不变 |
| 42 | POST | `/v1/shake/join` | `/v1/shake/join` | 参数wedding_id→activity_id |
| 43 | POST | `/v1/shake/:id/score` | `/v1/shake/:id/score` | 不变 |
| 44 | GET | `/v1/shake/:id/ranking` | `/v1/shake/:id/ranking` | 不变 |
| 45 | GET | `/v1/shake/status` | `/v1/shake/status` | 参数wedding_id→activity_id |
| 46 | GET | `/v1/shake/my-best` | `/v1/shake/my-best` | 参数wedding_id→activity_id |
| 47 | GET | `/v1/admin/overview` | `/v1/admin/overview` | 参数wedding_id→activity_id |
| 48 | GET | `/v1/admin/online-count` | `/v1/admin/online-count` | 参数wedding_id→activity_id |
| 49 | PUT | `/v1/admin/weddings/:id` | `/v1/admin/activities/:id` | 路径+请求体变更 |
| 50 | GET | `/v1/admin/checkin/list` | `/v1/admin/checkin/list` | 参数wedding_id→activity_id |
| 51 | GET | `/v1/admin/checkin/detail` | `/v1/admin/checkin/detail` | 参数wedding_id→activity_id |
| 52 | POST | `/v1/admin/checkin/manual` | `/v1/admin/checkin/manual` | guest_id不变 |
| 53 | POST | `/v1/admin/checkin/cancel` | `/v1/admin/checkin/cancel` | guest_id不变 |
| 54 | GET | `/v1/admin/wishes/list` | `/v1/admin/messages/list` | 路径+参数变更 |
| 55 | POST | `/v1/admin/wishes/:id/review` | `/v1/admin/messages/:id/review` | 路径变更 |
| 56 | DELETE | `/v1/admin/wishes/:id` | `/v1/admin/messages/:id` | 路径变更 |
| 57 | POST | `/v1/admin/wishes/batch-review` | `/v1/admin/messages/batch-review` | 路径变更 |
| 58 | GET | `/v1/admin/photos/list` | `/v1/admin/photos/list` | 参数wedding_id→activity_id |
| 59 | POST | `/v1/admin/photos/:id/review` | `/v1/admin/photos/:id/review` | 不变 |
| 60 | DELETE | `/v1/admin/photos/:id` | `/v1/admin/photos/:id` | 不变 |
| 61 | POST | `/v1/admin/photos/:id/featured` | `/v1/admin/photos/:id/featured` | 不变 |
| 62 | POST | `/v1/admin/photos/:id/unfeatured` | `/v1/admin/photos/:id/unfeatured` | 不变 |
| 63 | GET | `/v1/admin/shake/status` | `/v1/admin/shake/status` | 参数wedding_id→activity_id |
| 64 | POST | `/v1/admin/shake/create` | `/v1/admin/shake/create` | 请求体wedding_id→activity_id |
| 65 | POST | `/v1/admin/shake/:id/countdown` | `/v1/admin/shake/:id/countdown` | 不变 |
| 66 | POST | `/v1/admin/shake/:id/start` | `/v1/admin/shake/:id/start` | 不变 |
| 67 | POST | `/v1/admin/shake/:id/end` | `/v1/admin/shake/:id/end` | 不变 |
| 68 | GET | `/v1/admin/shake/:id/ranking` | `/v1/admin/shake/:id/ranking` | 不变 |
| 69 | GET | `/v1/admin/shake/history` | `/v1/admin/shake/history` | 参数wedding_id→activity_id |
| 70 | PUT | `/v1/admin/shake/config` | `/v1/admin/shake/config` | 请求体wedding_id→activity_id |
| 71 | GET | `/v1/admin/guests/list` | `/v1/admin/guests/list` | 参数wedding_id→activity_id |
| 72 | GET | `/v1/admin/guests/groups` | `/v1/admin/guests/groups` | 参数wedding_id→activity_id |
| 73 | POST | `/v1/admin/guests/add` | `/v1/admin/guests/add` | 请求体wedding_id→activity_id |
| 74 | PUT | `/v1/admin/guests/:id` | `/v1/admin/guests/:id` | 不变 |
| 75 | DELETE | `/v1/admin/guests/:id` | `/v1/admin/guests/:id` | 不变 |
| 76 | POST | `/v1/admin/guests/import` | `/v1/admin/guests/import` | 请求体wedding_id→activity_id |
| 77 | GET | `/v1/admin/host/status` | `/v1/admin/host/status` | 参数wedding_id→activity_id |
| 78 | POST | `/v1/admin/host/switch-phase` | `/v1/admin/host/switch-phase` | 请求体wedding_id→activity_id |
| 79 | POST | `/v1/admin/host/wish-display` | `/v1/admin/host/message-display` | 路径+参数变更 |
| 80 | POST | `/v1/admin/host/photo-push` | `/v1/admin/host/photo-push` | 请求体wedding_id→activity_id |
| 81 | GET | `/v1/admin/host/dashboard` | `/v1/admin/host/dashboard` | 参数wedding_id→activity_id |

</details>

### 3.2 核心接口请求/响应变更详情

#### 3.2.1 创建活动 POST /v1/activity/create

**旧请求体：**
```json
{
  "groom_name": "新郎名",
  "bride_name": "新娘名",
  "wedding_date": "2026-06-15",
  "venue": "XX酒店",
  "description": "欢迎来参加我们的婚礼"
}
```

**新请求体：**
```json
{
  "activity_type": "wedding",
  "title": "新郎名 & 新娘名 的婚礼",
  "organizers": {
    "primary": [
      {"role": "groom", "label": "新郎", "name": "新郎名"},
      {"role": "bride", "label": "新娘", "name": "新娘名"}
    ],
    "tag": "新婚"
  },
  "activity_date": "2026-06-15",
  "venue": "XX酒店",
  "description": "欢迎来参加我们的婚礼",
  "is_public": false
}
```

#### 3.2.2 活动详情响应 GET /v1/activity/info

**新响应体：**
```json
{
  "code": 0,
  "data": {
    "id": 1001,
    "activity_type": "birthday",
    "title": "小明的18岁成人礼",
    "organizers": {
      "__schema": "v1",
      "primary": [
        {
          "role": "star",
          "label": "寿星",
          "name": "小明",
          "avatar": "https://cdn.example.com/xm.jpg",
          "age": 18
        }
      ],
      "tag": "寿星",
      "planner": {
        "name": "小明妈妈",
        "relation": "母亲"
      }
    },
    "activity_date": "2026-07-20",
    "venue": "XXX宴会厅",
    "cover_url": "https://cdn.example.com/cover.jpg",
    "description": "小明的18岁生日派对",
    "status": "upcoming",
    "invite_code": "ABC123",
    "creator_id": 102,
    "is_public": true,
    "user_role": "organizer",
    "stats": {
      "total_guests": 50,
      "checked_in_count": 15,
      "total_messages": 32,
      "total_photos": 8,
      "total_likes": 120
    }
  }
}
```

#### 3.2.3 更新活动 PUT /v1/admin/activities/:id

**旧请求体（admin_handler.go:65-75）：**
```json
{
  "groom_name": "...",
  "bride_name": "...",
  "wedding_date": "...",
  "venue": "...",
  "cover_url": "...",
  "description": "...",
  "status": "ceremony",
  "is_public": true,
  "shake_config": "..."
}
```

**新请求体：**
```json
{
  "title": "...",
  "organizers": { ... },
  "activity_date": "2026-07-20",
  "venue": "...",
  "cover_url": "...",
  "description": "...",
  "status": "ongoing",
  "is_public": true,
  "shake_config": "...",
  "extra_config": { ... }
}
```

#### 3.2.4 活动列表查询 GET /v1/activity/public-list

**新增查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `activity_type` | string | 否 | 筛选活动类型 `birthday/anniversary/graduation/wedding` |
| `status` | string | 否 | 筛选状态 `upcoming/ongoing/ended` |
| `keyword` | string | 否 | 搜索标题/organizers中的名字 |
| `page` | int | 否 | 分页页码，默认 1 |
| `page_size` | int | 否 | 每页数量，默认 20，最大 50 |

**响应体列表项：**
```json
{
  "id": 1001,
  "activity_type": "birthday",
  "title": "小明的18岁成人礼",
  "organizers": { "tag": "寿星", "primary": [{"name": "小明"}] },
  "activity_date": "2026-07-20",
  "venue": "XXX宴会厅",
  "cover_url": "https://...",
  "status": "upcoming"
}
```

### 3.3 新增接口清单

| 序号 | 方法 | 路径 | 说明 | 优先级 |
|------|------|------|------|--------|
| N1 | GET | `/v1/activity/type-config` | 获取各活动类型的配置模板（organizers结构、默认字段等） | P0 |
| N2 | GET | `/v1/activity/types` | 获取支持的活动类型枚举列表 | P1 |
| N3 | GET | `/v1/activity/:id/role-check` | 检查当前用户在此活动中的角色 | P2 |

**N1 活动类型配置模板接口示例响应：**
```json
{
  "code": 0,
  "data": {
    "types": [
      {
        "type": "birthday",
        "label": "生日派对",
        "icon": "🎂",
        "organizer_schema": {
          "primary_count": {"min": 1, "max": 1},
          "primary_role": "star",
          "primary_label": "寿星",
          "required_fields": ["name", "age"],
          "optional_fields": ["avatar", "nickname"],
          "has_planner": true,
          "has_parents": false
        }
      },
      {
        "type": "graduation",
        "label": "升学宴",
        "icon": "🎓",
        "organizer_schema": {
          "primary_count": {"min": 1, "max": 1},
          "primary_role": "graduate",
          "primary_label": "学子",
          "required_fields": ["name", "school_from", "school_to"],
          "optional_fields": ["avatar", "major", "award"],
          "has_planner": false,
          "has_parents": true
        }
      }
    ]
  }
}
```

### 3.4 向后兼容方案

#### 3.4.1 路由别名策略

在 `router.go` 中同时注册新旧路由，旧路径标记为 deprecated：

```go
// 新路径
activity := v1.Group("/activity")
activity.Use(middleware.OptionalJWT())
{
    activity.GET("/info", h.Activity.GetInfo)
    activity.GET("/stats", h.Activity.GetStats)
    // ...
}

// 旧路径别名（兼容旧版前端，计划 v2.0 移除）
wedding := v1.Group("/wedding")
wedding.Use(middleware.OptionalJWT())
wedding.Use(middleware.DeprecatedWarning()) // 添加警告日志中间件
{
    wedding.GET("/info", h.Activity.GetInfo)
    wedding.GET("/stats", h.Activity.GetStats)
    // ...
}
```

#### 3.4.2 参数兼容

Handler 层同时识别 `wedding_id` 和 `activity_id`：

```go
func getActivityID(c *gin.Context) int64 {
    // 优先读取新参数
    if id := c.Query("activity_id"); id != "" {
        return parseInt64(id)
    }
    // 兼容旧参数
    if id := c.Query("wedding_id"); id != "" {
        log.Warn("deprecated param: wedding_id, use activity_id instead")
        return parseInt64(id)
    }
    return 0
}
```

#### 3.4.3 废弃时间线

| 阶段 | 时间 | 说明 |
|------|------|------|
| Phase 1 | 上线后 0-2 周 | 新旧路径并存，旧路径加 deprecation warning |
| Phase 2 | 上线后 2-4 周 | 监控旧路径调用量，通知前端团队迁移完毕 |
| Phase 3 | 上线后 4-6 周 | 旧路径返回 301 Moved Permanently |
| Phase 4 | 上线后 8 周 | 移除旧路径路由注册 |

---

## 第4章 权限 & 业务规则矩阵

### 4.1 不同活动类型的角色权限差异表

| 操作 | admin 创建者 | organizer 主办方 | host 主持人 | guest 来宾 | visitor 访客 |
|------|:---:|:---:|:---:|:---:|:---:|
| 查看活动信息 | ✅ | ✅ | ✅ | ✅ | ✅(公开活动) |
| 编辑活动信息 | ✅ | ⬜(仅自己的信息) | ❌ | ❌ | ❌ |
| 删除活动 | ✅ | ❌ | ❌ | ❌ | ❌ |
| 切换活动状态 | ✅ | ✅(仅 organizer) | ✅(仅 host) | ❌ | ❌ |
| 管理来宾列表 | ✅ | ✅ | ❌ | ❌ | ❌ |
| 签到操作 | ✅ | ✅ | ✅(操作来宾) | ❌ | ❌ |
| 审核祝福/照片 | ✅ | ✅ | ⬜(可设) | ❌ | ❌ |
| 摇一摇控制 | ✅ | ✅ | ✅ | ❌ | ❌ |
| 发表祝福留言 | ✅ | ✅ | ✅ | ✅ | ❌(需登录) |
| 上传照片 | ✅ | ✅ | ✅ | ✅ | ❌(需登录) |
| 点赞/收藏 | ✅ | ✅ | ✅ | ✅ | ⬜(仅浏览) |
| 参与摇一摇 | ✅ | ✅ | ✅ | ✅ | ❌(需登录) |
| 大屏投屏控制 | ✅ | ✅ | ✅ | ❌ | ❌ |
| 邀请码生成 | ✅ | ✅ | ❌ | ❌ | ❌ |

### 4.2 内容审核策略差异

| 活动类型 | 祝福留言审核 | 照片审核 | 审核方式 | 原因 |
|---------|:---:|:---:|:---:|------|
| birthday 生日 | ⬜ 默认自动通过 | ⬜ 默认自动通过 | 事后抽查 | 熟人聚会，内容风险低 |
| anniversary 纪念日 | ⬜ 默认自动通过 | ⬜ 默认自动通过 | 事后抽查 | 小范围活动 |
| graduation 升学宴 | ✅ 人工审核可选 | ✅ 人工审核可选 | 可配置 | 可能有学校/教师信息 |
| wedding 婚礼 | ✅ 建议人工审核 | ✅ 建议人工审核 | 大屏投屏前审核 | 大屏展示风险高，需过滤内容 |

**审核策略配置：**

在 `extra_config` 中增加审核模式字段：

```json
{
  "review_mode": "auto|manual|hybrid",
  "review_after": 10,
  "review_keywords": ["敏感词1", "敏感词2"]
}
```

- `auto`：全部自动通过
- `manual`：全部人工审核才能展示
- `hybrid`：默认自动通过，超过 `review_after` 条后开启人工审核

### 4.3 功能可用性差异表

| 功能模块 | birthday 生日 | anniversary 纪念日 | graduation 升学宴 | wedding 婚礼 | 备注 |
|---------|:---:|:---:|:---:|:---:|------|
| 📝 祝福留言墙 | ✅ | ✅ | ✅ | ✅ | 通用核心功能 |
| 📸 照片墙 | ✅ | ✅ | ✅ | ✅ | 通用核心功能 |
| 🖊 签到 | ✅ | ✅ | ✅ | ✅ | 通用核心功能 |
| 📊 来宾管理 | ⬜ 可选 | ⬜ 可选 | ✅ 推荐 | ✅ 推荐 | 大型升学宴/婚礼需要 |
| 🎮 摇一摇互动 | ✅ | ⬜ 可选 | ⬜ 可选 | ✅ | 适合活跃气氛的场合 |
| 🎤 主持人流程控制 | ❌ | ❌ | ⬜ 可选 | ✅ | 婚礼标配，其他可扩展 |
| 🌤 天气预报 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ✅ | 户外婚礼需要 |
| 🪑 桌号管理 | ❌ | ❌ | ⬜ 可选 | ✅ | 大型宴会需要 |
| 🔗 邀请码分享 | ✅ | ✅ | ✅ | ✅ | 通用功能 |
| 📱 大屏投屏 | ⬜ 可选 | ⬜ 可选 | ⬜ 可选 | ✅ | 婚礼标配 |

---

## 第5章 需求优先级

### P0 — 阻塞多活动上线（必须首期完成）

| 编号 | 需求项 | 说明 |
|------|--------|------|
| P0-1 | 新增 `activity_type` 字段 | 数据库 + Model + API，支持 4 种类型 |
| P0-2 | 实现 `organizers` JSON 字段 | 替代 groom_name/bride_name，4 种类型的 JSON 结构 |
| P0-3 | 活动状态枚举重构 | `preparing/ceremony/banquet/ended` → `draft/upcoming/ongoing/ended` |
| P0-4 | 数据迁移脚本 | 已有婚礼数据无损迁移，SQL 可执行 |
| P0-5 | API 参数重命名 | `wedding_id` → `activity_id`（全量 81 个接口） |
| P0-6 | API 路径改造 | `/wedding/` → `/activity/`（含别名兼容） |
| P0-7 | 创建活动接口改造 | 支持 4 种类型的 organizers 校验 |
| P0-8 | 活动列表/详情接口改造 | 返回 type + organizers，按类型筛选 |
| P0-9 | 权限验证适配 | admin/organizer/host/guest 按类型动态分配 |

### P1 — 重要优化（首期或二期）

| 编号 | 需求项 | 说明 |
|------|--------|------|
| P1-1 | 表名重命名 | `weddings`→`activities`，`wedding_members`→`activity_members` |
| P1-2 | 子表外键重命名 | 全部 `wedding_id` → `activity_id` |
| P1-3 | 中间件上下文键重命名 | `ContextWeddingXxx` → `ContextActivityXxx` |
| P1-4 | Go Model 重命名 | `Wedding` → `Activity`，`WeddingMember` → `ActivityMember` |
| P1-5 | Handler 重命名 | `WeddingHandler` → `ActivityHandler` |
| P1-6 | Service 重命名 | `WeddingService` → `ActivityService` |
| P1-7 | `wishes` 表/模块 → `messages` | 祝福墙泛化为留言墙 |
| P1-8 | 活动类型配置接口 | `GET /v1/activity/type-config` |

### P2 — 锦上添花（可延后）

| 编号 | 需求项 | 说明 |
|------|--------|------|
| P2-1 | Repository 层重构 | 拆分 activity_repo，提升模块内聚 |
| P2-2 | `browse_history` 扩展 | `target_type` 新增 `activity`，移除 `wedding` |
| P2-3 | 审核策略按类型可配置 | `extra_config.review_mode` |
| P2-4 | 功能开关按类型可配置 | 摇一摇/主持人等功能按类型开关 |
| P2-5 | WebSocket channel 命名更新 | `wish:{id}` → `message:{id}` |

---

## 第6章 待确认问题

以下问题需要业务方 / 产品方 / 用户决策后确定：

### 6.1 功能边界

| # | 问题 | 影响范围 | 建议 |
|---|------|---------|------|
| Q1 | 摇一摇游戏是否对所有 4 种类型开放？还是仅婚礼可用？ | shake_games 表 + 前端功能入口 | 默认全开放，通过 `extra_config` 可关闭 |
| Q2 | 签到功能在生日派对中也使用签到来宾吗？还是简化处理？ | checkin 模块 + guests 表 | 保留但前端按类型隐藏/显示 |
| Q3 | 主持人流程控制在非婚礼场景是否保留？ | host-panel + SwitchPhase API | 婚礼默认开启，其他按需开启 |
| Q4 | 桌号(tabe_name)在生日/升学宴是否需要？ | guests 表 `table_name` 字段 | 保留字段，前端按类型显示/隐藏 |
| Q5 | 大屏投屏在生日/升学宴场景是否存在需求？ | wish-wall → message-wall 模块 | 问卷调研后决定 |

### 6.2 数据模型

| # | 问题 | 影响范围 | 建议 |
|---|------|---------|------|
| Q6 | `organizers` JSON 是否需要独立的 organizer 头像上传接口？ | organizers.primary[].avatar 字段 | 复用现有上传接口 |
| Q7 | 纪念日的"相识多少天"、"结婚多少年"是否需要记录在 organizers 中？ | `anniversary_years` / `anniversary_type` 字段 | 已预留，前端按需展示 |
| Q8 | 是否需要"活动模板"概念，允许用户从模板快速创建？ | 新增 `activity_templates` 表 | 一期不做，二期评估 |

### 6.3 业务逻辑

| # | 问题 | 影响范围 | 建议 |
|---|------|---------|------|
| Q9 | 一个用户能否同时拥有多个不同活动类型的 organizer 角色？ | activity_members 表 role | 允许，一个用户可以是 A 婚礼的 admin，B 生日派对的 organizer |
| Q10 | 活动结束后多久自动归档/锁定？ | status 字段 + 定时任务 | 活动日期后 7 天自动 `ended`（可配置） |
| Q11 | 是否需要"活动回顾"页面（结束后生成汇总）？ | 新增接口或前端页面 | 二期评估 |

### 6.4 迁移策略

| # | 问题 | 影响范围 | 建议 |
|---|------|---------|------|
| Q12 | 迁移期间（DB 结构变更+代码部署）的停机窗口多长可接受？ | 运维方案 | 建议分批：先 DB 迁移（凌晨）→ 后端上线 → 前端上线 |
| Q13 | 旧版前端是否需要在微信公众平台声明为"体验版"过渡？ | 微信小程序 | 建议：新版前端先发体验版，后端别名路由并存 2 周 |
| Q14 | 是否需要做 A/B 测试（部分用户用新版）？ | 灰度策略 | 通过 activity_type 字段中台分流，逐步放量 |

---

## 附录 A：中间件上下文键重命名表

| 旧常量 | 新常量 | 所在文件 |
|--------|--------|---------|
| `ContextWeddingID = "wedding_id"` | `ContextActivityID = "activity_id"` | middleware/wedding_auth.go |
| `ContextWeddingMember = "wedding_member"` | `ContextActivityMember = "activity_member"` | middleware/wedding_auth.go |
| `ContextWeddingIsPublic = "wedding_is_public"` | `ContextActivityIsPublic = "activity_is_public"` | middleware/wedding_auth.go |

## 附录 B：Go Model 重命名表

| 旧类型名 | 新类型名 | 所在文件 |
|---------|---------|---------|
| `Wedding` | `Activity` | model/wedding.go → model/activity.go |
| `WeddingMember` | `ActivityMember` | model/wedding.go → model/activity.go |
| `WeddingInfo` | `ActivityInfo` | service/wedding_svc.go → service/activity_svc.go |
| `PublicWedding` | `PublicActivity` | service/wedding_svc.go → service/activity_svc.go |
| `WeddingHandler` | `ActivityHandler` | handler/wedding_handler.go → handler/activity_handler.go |
| `WeddingService` | `ActivityService` | service/wedding_svc.go → service/activity_svc.go |
| `WishHandler` | `MessageHandler` | handler/wish_handler.go → handler/message_handler.go |
| `WishService` | `MessageService` | service/wish_svc.go → service/message_svc.go |
| `WishWallHandler` | `MessageWallHandler` | handler/wishwall_handler.go → handler/messagewall_handler.go |
| `WishWallService` | `MessageWallService` | service/wishwall_svc.go → service/messagewall_svc.go |
| `WeddingStatsResult` | `ActivityStatsResult` | service/wedding_svc.go → service/activity_svc.go |
| `CursorWedding` | `Activity` | repository/wedding_repo.go → repository/activity_repo.go |
| `WeddingUpdateParams` | `ActivityUpdateParams` | repository/wedding_repo.go → repository/activity_repo.go |
| `RoleAdmin/RoleHost/RoleGuest` | 新增 `RoleOrganizer = "organizer"` | model/wedding.go → model/activity.go |

## 附录 C：前后端参数名不匹配 Bug 修复清单

在代码审查中发现以下 4 处前后端参数名不匹配问题，一并在此次改造中修复：

| # | 文件 | 行号 | 问题 | 修复 |
|---|------|------|------|------|
| B1 | `handler/admin_handler.go:529` | `TableName` JSON tag | 前端传 `table_name`，后端 struct tag 也是 `table_name`，但字段名是 `TableName` — 实际正常工作，但建议统一命名为 `SeatName` | 保持 |
| B2 | `model/guest.go:11` | `table_name` column | 数据库列名 `table_name`，JSON 输出 `table_name`，但 Go 字段名 `SeatName` — 不一致 | 统一为 `seat_name`（在迁移时同步修改） |
| B3 | `handler/admin_handler.go:644` | `phase`绑定为`preparing ceremony banquet ended` | 迁移后应改为 `draft upcoming ongoing ended` | 改为新枚举值 |
| B4 | `handler/wish_handler.go:25` | 请求体参数 `wedding_id` | 应改为 `activity_id` | 改为 `activity_id` |

---

## 附录 D：影响文件清单

本次改造预计影响以下文件：

```
wedding-server/
├── scripts/init.sql                          # DDL 重写
├── migrations/                               # 新增迁移脚本
├── internal/
│   ├── model/
│   │   ├── wedding.go        → activity.go   # 重命名+字段改造
│   │   ├── guest.go                          # wedding_id → activity_id
│   │   ├── wish.go                           # 同上
│   │   ├── photo.go                          # 同上
│   │   ├── shake_game.go                     # 同上
│   │   ├── browse_history.go                 # 同上 + target_type 扩展
│   │   ├── like.go                           # TargetType 扩展
│   │   └── collection.go                     # 不变
│   ├── handler/
│   │   ├── wedding_handler.go → activity_handler.go
│   │   ├── wish_handler.go    → message_handler.go
│   │   ├── wishwall_handler.go → messagewall_handler.go
│   │   ├── admin_handler.go                  # 大量参数重命名
│   │   ├── guest_handler.go                  # wedding_id → activity_id
│   │   ├── checkin_handler.go                # 同上
│   │   ├── photo_handler.go                  # 同上
│   │   ├── shake_handler.go                  # 同上
│   │   ├── user_handler.go                   # my-weddings → my-activities
│   │   ├── visitor_handler.go                # 参数重命名
│   │   └── weather_handler.go                # 不变
│   ├── service/
│   │   ├── wedding_svc.go   → activity_svc.go
│   │   ├── wish_svc.go       → message_svc.go
│   │   ├── wishwall_svc.go   → messagewall_svc.go
│   │   ├── admin_svc.go                      # 参数重命名
│   │   ├── guest_svc.go                      # 同上
│   │   └── ...
│   ├── repository/
│   │   ├── wedding_repo.go   → activity_repo.go
│   │   ├── mysql_wedding.go  → mysql_activity.go
│   │   └── ...
│   ├── middleware/
│   │   ├── wedding_auth.go                   # ContextXxx 重命名
│   │   └── admin_auth.go                     # wedding_id → activity_id
│   └── router/
│       └── router.go                         # 路由重命名+别名
```

---

> **文档维护人**: AI/开发团队  
> **最后更新**: 2026-05-21  
> **关联文档**: 前端 mockups PRD、JoyMoment 品牌手册  
