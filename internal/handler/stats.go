package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/handler/response"
	"github.com/StepanK17/geo-alerts-service/internal/service"
)

type StatsHandler struct {
	service service.StatsService
}

func NewStatsHandler(service service.StatsService) *StatsHandler {
	return &StatsHandler{service: service}
}

type StatsResponse struct {
	Stats []IncidentStatItem `json:"stats"`
}

type IncidentStatItem struct {
	IncidentID int64 `json:"incident_id"`
	UserCount  int   `json:"user_count"`
}

func (h *StatsHandler) GetStats(c *gin.Context) {
	stats, err := h.service.GetIncidentStats(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to get stats")
		return
	}

	items := make([]IncidentStatItem, len(stats))
	for i, s := range stats {
		items[i] = IncidentStatItem{
			IncidentID: s.IncidentID,
			UserCount:  s.UserCount,
		}
	}

	response.Success(c, StatsResponse{Stats: items})
}
