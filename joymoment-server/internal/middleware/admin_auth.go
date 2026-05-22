package middleware

import (
	"github.com/gin-gonic/gin"
	"joymoment-server/internal/model"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/repository"
)

// AdminAuth 管理员权限验证中间件
// 要求用户必须是活动的 admin 或 host 角色才能访问
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		activityIDStr := c.Query("activity_id")
		if activityIDStr == "" {
			response.ErrorParam(c, "activity_id不能为空")
			c.Abort()
			return
		}

		userID := GetUserID(c)
		if userID == 0 {
			response.ErrorUnauthorized(c, "请先登录")
			c.Abort()
			return
		}

		// 将 userID 传递给后续处理
		c.Set(ContextUserID, userID)
		c.Next()
	}
}

// HostAuth 主持人权限验证中间件
// 要求用户必须是活动的 admin、host 或 creator 才能访问
func HostAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == 0 {
			response.ErrorUnauthorized(c, "请先登录")
			c.Abort()
			return
		}

		c.Set(ContextUserID, userID)
		c.Next()
	}
}

// RequireActivityRole 验证用户在活动中的角色（原 RequireWeddingRole，已迁移至 activity）
// 将在 service 层实现，这里提供辅助函数
func RequireActivityRole(userID int64, activityID int64, repo *repository.MySQLRepos, allowedRoles ...string) (bool, string) {
	if userID == 0 {
		return false, ""
	}

	role, err := repo.ActivityMember.GetRole(nil, activityID, userID)
	if err != nil {
		return false, ""
	}

	for _, allowed := range allowedRoles {
		if role == allowed {
			return true, role
		}
	}

	return false, role
}

// IsAdminOrHost 检查用户是否是 admin 或 host 角色
func IsAdminOrHost(userID int64, activityID int64, repo *repository.MySQLRepos) bool {
	ok, _ := RequireActivityRole(userID, activityID, repo, model.RoleAdmin, model.RoleHost)
	return ok
}

// IsCreator 检查用户是否是创建者
func IsCreator(userID int64, activityID int64, repo *repository.MySQLRepos) bool {
	activity, err := repo.Activity.GetByID(nil, activityID)
	if err != nil {
		return false
	}
	return activity.CreatorID == userID
}

// IsAdmin 检查用户是否是 admin 角色
func IsAdmin(userID int64, activityID int64, repo *repository.MySQLRepos) bool {
	ok, role := RequireActivityRole(userID, activityID, repo, model.RoleAdmin)
	return ok && role == model.RoleAdmin
}
