package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/middleware"
	"joymoment-server/internal/pkg/response"
	"joymoment-server/internal/pkg/validator"
	"joymoment-server/internal/service"
)

// WishHandler 祝福处理器
type WishHandler struct {
	svc *service.WishService
}

// NewWishHandler 创建祝福处理器
func NewWishHandler(svc *service.WishService) *WishHandler {
	return &WishHandler{svc: svc}
}

// CreateWishRequest 创建祝福请求
type CreateWishRequest struct {
	ActivityID int64  `json:"activity_id" binding:"required"`
	Content    string `json:"content" binding:"required,min=1,max=500"`
	ImageURL   string `json:"image_url" binding:"omitempty,max=512"`
}

// WishListRequest 祝福列表请求
type WishListRequest struct {
	ActivityID int64 `form:"activity_id" binding:"required"`
	response.PageParams
}

// Create 创建祝福 POST /wishes
func (h *WishHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	var req CreateWishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	params := &service.CreateWishParams{
		ActivityID: req.ActivityID,
		Content:    req.Content,
		ImageURL:   req.ImageURL,
	}

	wishID, err := h.svc.Create(c.Request.Context(), userID, params)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, map[string]interface{}{"id": wishID})
}

// List 祝福列表 GET /wishes
func (h *WishHandler) List(c *gin.Context) {
	var req WishListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.List(c.Request.Context(), req.ActivityID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}

// Like 点赞祝福 POST /wishes/:id/like
func (h *WishHandler) Like(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	wishIDStr := c.Param("id")
	wishID, err := strconv.ParseInt(wishIDStr, 10, 64)
	if err != nil || wishID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	result, err := h.svc.ToggleLike(c.Request.Context(), userID, wishID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, map[string]interface{}{"liked": result})
}
