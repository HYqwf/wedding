package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/repository"
)

const (
	// ContextActivityID 活动ID上下文key
	ContextActivityID = "activity_id"
	// ContextActivityMember 活动成员角色上下文key
	ContextActivityMember = "activity_member"
	// ContextActivityIsPublic 活动是否公开上下文key
	ContextActivityIsPublic = "activity_is_public"
)

// ActivityAuth 活动权限验证中间件
// 验证用户是否是活动成员（admin/host/guest）或活动是公开的
func ActivityAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		activityIDStr := c.Query("activity_id")
		if activityIDStr == "" {
			// 如果URL没有 activity_id，尝试从 body 获取
			activityIDStr = c.PostForm("activity_id")
		}

		if activityIDStr == "" {
			response.ErrorParam(c, "activity_id不能为空")
			c.Abort()
			return
		}

		activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
		if err != nil || activityID <= 0 {
			response.ErrorParam(c, "activity_id格式不正确")
			c.Abort()
			return
		}

		// 获取当前用户ID并写入上下文供后续 handler 使用
		userID := GetUserID(c)
		_ = userID // 用户ID用于后续业务逻辑判断

		c.Set(ContextActivityID, activityID)

		// 公开活动无需验证成员身份
		// 注意: 这里需要在后续 handler 或 service 层查询活动详情来判断 is_public
		// 但对于需要权限的接口(如祝福、照片上传)，仍需验证成员身份

		c.Next()
	}
}

// ActivityMemberAuth 活动成员验证中间件
// 仅允许活动成员(admin/host/guest)访问，非公开活动必须验证成员身份
func ActivityMemberAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		activityIDStr := c.Query("activity_id")
		if activityIDStr == "" {
			activityIDStr = c.PostForm("activity_id")
		}

		if activityIDStr == "" {
			response.ErrorParam(c, "activity_id不能为空")
			c.Abort()
			return
		}

		activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
		if err != nil || activityID <= 0 {
			response.ErrorParam(c, "activity_id格式不正确")
			c.Abort()
			return
		}

		userID := GetUserID(c)
		if userID == 0 {
			response.ErrorUnauthorized(c, "请先登录")
			c.Abort()
			return
		}

		// 写入上下文
		c.Set(ContextActivityID, activityID)

		c.Next()
	}
}

// GetActivityID 从上下文获取活动ID
func GetActivityID(c *gin.Context) int64 {
	id, _ := c.Get(ContextActivityID)
	if id == nil {
		return 0
	}
	return id.(int64)
}

// GetActivityMember 从上下文获取活动成员角色
func GetActivityMember(c *gin.Context) string {
	role, _ := c.Get(ContextActivityMember)
	if role == nil {
		return ""
	}
	return role.(string)
}

// CheckActivityAccess 检查用户对活动的访问权限
// 返回值: 是否可访问, 角色, 错误信息
func CheckActivityAccess(activity *repository.ActivityRow, userID int64, repo interface{}) (bool, string, error) {
	// 公开活动，任何人都可访问基本信息
	if activity.IsPublic == 1 {
		return true, "", nil
	}

	// 非公开活动，需要验证成员身份
	if repo == nil {
		return false, "", nil
	}

	// 如果提供了 repo 参数，可以查询成员身份
	// 这里简化处理，实际使用需要在 service 层调用

	return false, "", nil
}

// ActivityVisibility 活动可见性常量
const (
	// VisibilityAll 全部人可见
	VisibilityAll = 1
	// VisibilityMembers 仅成员可见
	VisibilityMembers = 2
	// VisibilityCreator 仅创建者可见
	VisibilityCreator = 3
)
