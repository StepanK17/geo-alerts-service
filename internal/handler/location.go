package handler

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/handler/response"
	"github.com/StepanK17/geo-alerts-service/internal/service"
)

type LocationHandler struct {
	service service.LocationService
}

func NewLocationHandler(service service.LocationService) *LocationHandler {
	return &LocationHandler{service: service}
}

func (h *LocationHandler) CheckLocation(c *gin.Context) {
	var input domain.CheckLocationInput

	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	if err := h.validateInput(input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, matches, err := h.service.CheckLocation(c.Request.Context(), input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, result)

	inputCopy := input
	matchesCopy := make([]domain.IncidentWithDistance, len(matches))
	copy(matchesCopy, matches)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := h.service.PersistCheck(ctx, inputCopy, matchesCopy); err != nil {
			log.Printf("failed to persist location check: %v", err)
		}
	}()
}

func (h *LocationHandler) validateInput(input domain.CheckLocationInput) error {
	if input.UserID == "" {
		return errors.New("user_id is required")
	}

	if input.Latitude < -90 || input.Latitude > 90 {
		return errors.New("latitude must be between -90 and 90")
	}

	if input.Longitude < -180 || input.Longitude > 180 {
		return errors.New("longitude must be between -180 and 180")
	}

	return nil
}

func (h *LocationHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCoordinates):
		response.BadRequest(c, "invalid coordinates")
	default:
		response.InternalError(c, "internal server error")
	}
}
