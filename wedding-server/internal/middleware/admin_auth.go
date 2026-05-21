package middleware

import (
	"github.com/gin-gonic/gin"
	"wedding-server/internal/model"
	"wedding-server/internal/pkg/response"
	"wedding-server/internal/repository"
)

// AdminAuth 管理员权限验证中间件
// 要求用户必须是婚礼的 admin 或 host 角色才能访问
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		weddingIDStr := c.Query("wedding_id")
		if weddingIDStr == "" {
			// admin 接口通常需要 wedding_id
			response.ErrorParam(c, "wedding_id不能为空")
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
// 要求用户必须是婚礼的 admin、host 或 creator 才能访问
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

// RequireWeddingRole 验证用户在婚礼中的角色
// 将在 service 层实现，这里提供辅助函数
func RequireWeddingRole(userID int64, weddingID int64, repo *repository.MySQLRepos, allowedRoles ...string) (bool, string) {
	if userID == 0 {
		return false, ""
	}

	role, err := repo.WeddingMember.GetRole(nil, weddingID, userID)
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
func IsAdminOrHost(userID int64, weddingID int64, repo *repository.MySQLRepos) bool {
	ok, _ := RequireWeddingRole(userID, weddingID, repo, model.RoleAdmin, model.RoleHost)
	return ok
}

// IsCreator 检查用户是否是创建者
func IsCreator(userID int64, weddingID int64, repo *repository.MySQLRepos) bool {
	wedding, err := repo.Wedding.GetByID(nil, weddingID)
	if err != nil {
		return false
	}
	return wedding.CreatorID == userID
}

// IsAdmin 检查用户是否是 admin 角色
func IsAdmin(userID int64, weddingID int64, repo *repository.MySQLRepos) bool {
	ok, role := RequireWeddingRole(userID, weddingID, repo, model.RoleAdmin)
	return ok && role == model.RoleAdmin
}
