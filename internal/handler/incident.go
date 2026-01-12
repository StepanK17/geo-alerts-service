package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/handler/response"
	"github.com/StepanK17/geo-alerts-service/internal/service"
)

type IncidentHandler struct {
	service service.IncidentService
}

func NewIncidentHandler(service service.IncidentService) *IncidentHandler {
	return &IncidentHandler{service: service}
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var input domain.CreateIncidentInput

	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	incident, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Created(c, incident)
}

func (h *IncidentHandler) GetByID(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		response.BadRequest(c, "invalid incident id")
		return
	}

	incident, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, incident)
}

func (h *IncidentHandler) GetAll(c *gin.Context) {
	filter, err := h.parseFilter(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.GetAll(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *IncidentHandler) Update(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		response.BadRequest(c, "invalid incident id")
		return
	}

	var input domain.UpdateIncidentInput

	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	incident, err := h.service.Update(c.Request.Context(), id, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, incident)
}

func (h *IncidentHandler) Deactivate(c *gin.Context) {
	id, err := h.parseID(c)
	if err != nil {
		response.BadRequest(c, "invalid incident id")
		return
	}

	if err := h.service.Deactivate(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	response.NoContent(c)
}

func (h *IncidentHandler) parseID(c *gin.Context) (int64, error) {
	idStr := c.Param("id")
	if idStr == "" {
		return 0, errors.New("missing id")
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, err
	}

	if id <= 0 {
		return 0, errors.New("id must be positive")
	}

	return id, nil
}

func (h *IncidentHandler) parseFilter(c *gin.Context) (domain.IncidentFilter, error) {
	filter := domain.IncidentFilter{
		Limit:  20,
		Offset: 0,
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			return filter, errors.New("invalid limit parameter")
		}
		if limit < 1 || limit > 100 {
			return filter, errors.New("limit must be between 1 and 100")
		}
		filter.Limit = limit
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			return filter, errors.New("invalid offset parameter")
		}
		if offset < 0 {
			return filter, errors.New("offset must be non-negative")
		}
		filter.Offset = offset
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := domain.IncidentStatus(statusStr)
		if status != domain.IncidentStatusActive && status != domain.IncidentStatusInactive {
			return filter, errors.New("invalid status, must be 'active' or 'inactive'")
		}
		filter.Status = &status
	}

	return filter, nil
}

func (h *IncidentHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrIncidentNotFound):
		response.NotFound(c, "incident not found")
	case errors.Is(err, domain.ErrInvalidCoordinates):
		response.BadRequest(c, "invalid coordinates: latitude must be -90..90, longitude -180..180")
	case errors.Is(err, domain.ErrInvalidRadius):
		response.BadRequest(c, "radius must be positive")
	default:
		response.InternalError(c, "internal server error")
	}
}
