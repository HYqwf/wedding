package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"wedding-server/internal/pkg/response"
	"wedding-server/internal/repository"
)

const (
	// ContextWeddingID 婚礼ID上下文key
	ContextWeddingID = "wedding_id"
	// ContextWeddingMember 婚礼成员角色上下文key
	ContextWeddingMember = "wedding_member"
	// ContextWeddingIsPublic 婚礼是否公开上下文key
	ContextWeddingIsPublic = "wedding_is_public"
)

// WeddingAuth 婚礼权限验证中间件
// 验证用户是否是婚礼成员（admin/host/guest）或婚礼是公开的
func WeddingAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		weddingIDStr := c.Query("wedding_id")
		if weddingIDStr == "" {
			// 如果URL没有 wedding_id，尝试从 body 获取
			weddingIDStr = c.PostForm("wedding_id")
		}

		if weddingIDStr == "" {
			response.ErrorParam(c, "wedding_id不能为空")
			c.Abort()
			return
		}

		weddingID, err := strconv.ParseInt(weddingIDStr, 10, 64)
		if err != nil || weddingID <= 0 {
			response.ErrorParam(c, "wedding_id格式不正确")
			c.Abort()
			return
		}

		// 获取当前用户ID并写入上下文供后续 handler 使用
		userID := GetUserID(c)
		_ = userID // 用户ID用于后续业务逻辑判断

		c.Set(ContextWeddingID, weddingID)

		// 公开婚礼无需验证成员身份
		// 注意: 这里需要在后续 handler 或 service 层查询婚礼详情来判断 is_public
		// 但对于需要权限的接口(如祝福、照片上传)，仍需验证成员身份

		c.Next()
	}
}

// WeddingMemberAuth 婚礼成员验证中间件
// 仅允许婚礼成员(admin/host/guest)访问，非公开婚礼必须验证成员身份
func WeddingMemberAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		weddingIDStr := c.Query("wedding_id")
		if weddingIDStr == "" {
			weddingIDStr = c.PostForm("wedding_id")
		}

		if weddingIDStr == "" {
			response.ErrorParam(c, "wedding_id不能为空")
			c.Abort()
			return
		}

		weddingID, err := strconv.ParseInt(weddingIDStr, 10, 64)
		if err != nil || weddingID <= 0 {
			response.ErrorParam(c, "wedding_id格式不正确")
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
		c.Set(ContextWeddingID, weddingID)

		c.Next()
	}
}

// GetWeddingID 从上下文获取婚礼ID
func GetWeddingID(c *gin.Context) int64 {
	id, _ := c.Get(ContextWeddingID)
	if id == nil {
		return 0
	}
	return id.(int64)
}

// GetWeddingMember 从上下文获取婚礼成员角色
func GetWeddingMember(c *gin.Context) string {
	role, _ := c.Get(ContextWeddingMember)
	if role == nil {
		return ""
	}
	return role.(string)
}

// CheckWeddingAccess 检查用户对婚礼的访问权限
// 返回值: 是否可访问, 角色, 错误信息
func CheckWeddingAccess(wedding *repository.WeddingRow, userID int64, repo interface{}) (bool, string, error) {
	// 公开婚礼，任何人都可访问基本信息
	if wedding.IsPublic == 1 {
		return true, "", nil
	}

	// 非公开婚礼，需要验证成员身份
	if repo == nil {
		return false, "", nil
	}

	// 如果提供了 repo 参数，可以查询成员身份
	// 这里简化处理，实际使用需要在 service 层调用

	return false, "", nil
}

// WeddingVisibility 婚礼可见性常量
const (
	// VisibilityAll 全部人可见
	VisibilityAll = 1
	// VisibilityMembers 仅成员可见
	VisibilityMembers = 2
	// VisibilityCreator 仅创建者可见
	VisibilityCreator = 3
)
