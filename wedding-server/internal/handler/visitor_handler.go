package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"wedding-server/internal/pkg/response"
	"wedding-server/internal/pkg/validator"
	"wedding-server/internal/service"
)

// VisitorHandler 访客处理器
type VisitorHandler struct {
	svc *service.VisitorService
}

// NewVisitorHandler 创建访客处理器
func NewVisitorHandler(svc *service.VisitorService) *VisitorHandler {
	return &VisitorHandler{svc: svc}
}

// TrackVisitRequest 记录访问请求
type TrackVisitRequest struct {
	WeddingID int64  `json:"wedding_id" binding:"required"`
	Page      string `json:"page" binding:"required"`
}

// TrackLikeRequest 记录点赞请求
type TrackLikeRequest struct {
	WeddingID int64  `json:"wedding_id" binding:"required"`
	TargetID  int64  `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=photo wish"`
}

// TrackCollectRequest 记录收藏请求
type TrackCollectRequest struct {
	WeddingID  int64  `json:"wedding_id" binding:"required"`
	TargetID   int64  `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=photo wish"`
}

// VisitorPhotoListRequest 访客照片列表请求
type VisitorPhotoListRequest struct {
	WeddingID int64 `form:"wedding_id" binding:"required"`
	response.PageParams
}

// VisitorWishListRequest 访客祝福列表请求
type VisitorWishListRequest struct {
	WeddingID int64 `form:"wedding_id" binding:"required"`
	response.PageParams
}

// TrackVisit 记录访客访问 POST /visitor/track-visit
func (h *VisitorHandler) TrackVisit(c *gin.Context) {
	var req TrackVisitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	visitorID := c.GetHeader("X-Visitor-ID")

	err := h.svc.TrackVisit(c.Request.Context(), req.WeddingID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// TrackLike 记录访客点赞 POST /visitor/track-like
func (h *VisitorHandler) TrackLike(c *gin.Context) {
	var req TrackLikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	visitorID := c.GetHeader("X-Visitor-ID")

	err := h.svc.TrackLike(c.Request.Context(), req.WeddingID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// TrackCollect 记录访客收藏 POST /visitor/track-collect
func (h *VisitorHandler) TrackCollect(c *gin.Context) {
	var req TrackCollectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}

	visitorID := c.GetHeader("X-Visitor-ID")

	err := h.svc.TrackCollect(c.Request.Context(), req.WeddingID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// Photos 访客照片列表 GET /visitor/photos
func (h *VisitorHandler) Photos(c *gin.Context) {
	var req VisitorPhotoListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.GetPhotos(c.Request.Context(), req.WeddingID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}

// Wishes 访客祝福列表 GET /visitor/wishes
func (h *VisitorHandler) Wishes(c *gin.Context) {
	var req VisitorWishListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	req.PageParams.Normalize()

	list, total, err := h.svc.GetWishes(c.Request.Context(), req.WeddingID, req.Page, req.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, req.Page, req.PageSize)
}

// LikePhoto 访客点赞照片 POST /visitor/photos/:id/like
func (h *VisitorHandler) LikePhoto(c *gin.Context) {
	visitorID := c.GetHeader("X-Visitor-ID")

	photoIDStr := c.Param("id")
	photoID, err := strconv.ParseInt(photoIDStr, 10, 64)
	if err != nil || photoID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	weddingIDStr := c.Query("wedding_id")
	weddingID, _ := strconv.ParseInt(weddingIDStr, 10, 64)

	err = h.svc.LikePhoto(c.Request.Context(), weddingID, photoID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// CollectPhoto 访客收藏照片 POST /visitor/photos/:id/collect
func (h *VisitorHandler) CollectPhoto(c *gin.Context) {
	visitorID := c.GetHeader("X-Visitor-ID")

	photoIDStr := c.Param("id")
	photoID, err := strconv.ParseInt(photoIDStr, 10, 64)
	if err != nil || photoID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	weddingIDStr := c.Query("wedding_id")
	weddingID, _ := strconv.ParseInt(weddingIDStr, 10, 64)

	err = h.svc.CollectPhoto(c.Request.Context(), weddingID, photoID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// LikeWish 访客点赞祝福 POST /visitor/wishes/:id/like
func (h *VisitorHandler) LikeWish(c *gin.Context) {
	visitorID := c.GetHeader("X-Visitor-ID")

	wishIDStr := c.Param("id")
	wishID, err := strconv.ParseInt(wishIDStr, 10, 64)
	if err != nil || wishID <= 0 {
		response.ErrorParam(c, "id格式不正确")
		return
	}

	weddingIDStr := c.Query("wedding_id")
	weddingID, _ := strconv.ParseInt(weddingIDStr, 10, 64)

	err = h.svc.LikeWish(c.Request.Context(), weddingID, wishID, visitorID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, nil)
}

// Stats 访客统计 GET /visitor/stats
func (h *VisitorHandler) Stats(c *gin.Context) {
	weddingIDStr := c.Query("wedding_id")
	if weddingIDStr == "" {
		response.ErrorParam(c, "wedding_id不能为空")
		return
	}

	weddingID, err := strconv.ParseInt(weddingIDStr, 10, 64)
	if err != nil || weddingID <= 0 {
		response.ErrorParam(c, "wedding_id格式不正确")
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), weddingID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, stats)
}

// PublicWeddings 公开婚礼列表 GET /visitor/public-weddings
func (h *VisitorHandler) PublicWeddings(c *gin.Context) {
	var pageReq response.PageParams
	if err := c.ShouldBindQuery(&pageReq); err != nil {
		response.ErrorParam(c, validator.GetErrorMsg(err))
		return
	}
	pageReq.Normalize()

	list, total, err := h.svc.GetPublicWeddings(c.Request.Context(), pageReq.Page, pageReq.PageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.SuccessPage(c, list, total, pageReq.Page, pageReq.PageSize)
}
