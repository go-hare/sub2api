package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ReputationHandler struct {
	reputationService *service.ReputationService
}

func NewReputationHandler(reputationService *service.ReputationService) *ReputationHandler {
	return &ReputationHandler{reputationService: reputationService}
}

type ReputationSettingsResponse struct {
	service.ReputationSettings
	Stats *service.ReputationAccountStats `json:"stats,omitempty"`
}

func (h *ReputationHandler) GetSettings(c *gin.Context) {
	if h == nil || h.reputationService == nil {
		response.InternalError(c, "Reputation service unavailable")
		return
	}
	settings := h.reputationService.GetSettings(c.Request.Context())
	stats, _ := h.reputationService.GetAccountStats(c.Request.Context())
	response.Success(c, ReputationSettingsResponse{
		ReputationSettings: settings,
		Stats:              stats,
	})
}

func (h *ReputationHandler) UpdateSettings(c *gin.Context) {
	if h == nil || h.reputationService == nil {
		response.InternalError(c, "Reputation service unavailable")
		return
	}
	var req service.ReputationSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.reputationService.UpdateSettings(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	stats, _ := h.reputationService.GetAccountStats(c.Request.Context())
	response.Success(c, ReputationSettingsResponse{
		ReputationSettings: updated,
		Stats:              stats,
	})
}

type UpdateUserReputationRequest struct {
	Score  *int   `json:"score" binding:"required"`
	Reason string `json:"reason"`
}

func (h *ReputationHandler) UpdateUserScore(c *gin.Context) {
	if h == nil || h.reputationService == nil {
		response.InternalError(c, "Reputation service unavailable")
		return
	}
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || userID <= 0 {
		response.BadRequest(c, "Invalid user ID")
		return
	}
	var req UpdateUserReputationRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Score == nil {
		response.BadRequest(c, "Invalid request")
		return
	}
	if *req.Score < service.ReputationMinScore || *req.Score > service.ReputationMaxScore {
		response.BadRequest(c, "Score must be between 0 and 100")
		return
	}
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	savedScore, err := h.reputationService.AdminSetScore(c.Request.Context(), userID, subject.UserID, *req.Score, req.Reason)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	var tierDTO *dto.ReputationTier
	if tier := h.reputationService.CurrentTier(c.Request.Context(), savedScore); tier != nil {
		tierDTO = &dto.ReputationTier{ID: tier.ID, Name: tier.Name, Score: tier.Score}
	}
	response.Success(c, gin.H{
		"reputation_score": savedScore,
		"reputation_tier":  tierDTO,
	})
}

func (h *ReputationHandler) ListLogs(c *gin.Context) {
	if h == nil || h.reputationService == nil {
		response.InternalError(c, "Reputation service unavailable")
		return
	}
	page, pageSize := response.ParsePagination(c)
	filter := service.ReputationScoreLogFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		Event:    strings.TrimSpace(c.Query("event")),
		Page:     page,
		PageSize: pageSize,
	}
	if rawUserID := strings.TrimSpace(c.Query("user_id")); rawUserID != "" {
		uid, err := strconv.ParseInt(rawUserID, 10, 64)
		if err != nil || uid <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		filter.UserID = &uid
	}
	res, err := h.reputationService.ListLogs(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, res.Items, res.Total, res.Page, pageSize)
}
