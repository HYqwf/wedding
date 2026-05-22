package model

// ==================== 活动类型常量 ====================
const (
	ActivityTypeBirthday    = "birthday"    // 🎂 生日 - #FF6B6B
	ActivityTypeAnniversary = "anniversary" // 💑 纪念日 - #E056FD
	ActivityTypeGraduation  = "graduation"  // 🎓 升学宴 - #185FA5
	ActivityTypeWedding     = "wedding"     // 💒 婚礼 - #D4537E
)

// ActivityTypeList 全部支持的活动类型
var ActivityTypeList = []string{
	ActivityTypeBirthday,
	ActivityTypeAnniversary,
	ActivityTypeGraduation,
	ActivityTypeWedding,
}

// ActivityTypeColors 活动类型对应的主题色
var ActivityTypeColors = map[string]string{
	ActivityTypeBirthday:    "#FF6B6B",
	ActivityTypeAnniversary: "#E056FD",
	ActivityTypeGraduation:  "#185FA5",
	ActivityTypeWedding:     "#D4537E",
}

// ActivityTypeLabels 活动类型对应的中文名
var ActivityTypeLabels = map[string]string{
	ActivityTypeBirthday:    "生日",
	ActivityTypeAnniversary: "纪念日",
	ActivityTypeGraduation:  "升学宴",
	ActivityTypeWedding:     "婚礼",
}

// ==================== 活动状态常量（通用四态） ====================
const (
	ActivityStatusDraft    = "draft"    // 草稿
	ActivityStatusUpcoming = "upcoming" // 即将开始
	ActivityStatusOngoing  = "ongoing"  // 进行中
	ActivityStatusEnded    = "ended"    // 已结束
)

// WeddingStatusMap 旧婚礼状态到新通用状态的映射（用于数据迁移和兼容）
var WeddingStatusMap = map[string]string{
	"preparing": ActivityStatusUpcoming,
	"ceremony":  ActivityStatusOngoing,
	"banquet":   ActivityStatusOngoing,
	"ended":     ActivityStatusEnded,
}

// ==================== 成员角色常量 ====================
const (
	RoleAdmin     = "admin"     // 管理员（创建者）
	RoleHost      = "host"      // 主办方
	RoleGuest     = "guest"     // 来宾
	RoleOrganizer = "organizer" // 协办人（新增，用于多主办方场景）
)

// 注意：BrowseType* 常量定义在 browse_history.go
// 注意：TargetType* 常量定义在 like.go
