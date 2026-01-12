package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/handler/middleware"
	"github.com/StepanK17/geo-alerts-service/internal/service"
)

type Router struct {
	incidentHandler *IncidentHandler
	locationHandler *LocationHandler
	statsHandler    *StatsHandler
	healthHandler   *HealthHandler
	authMiddleware  *middleware.AuthMiddleware
}

type Dependencies struct {
	IncidentService service.IncidentService
	LocationService service.LocationService
	StatsService    service.StatsService
	HealthChecker   HealthChecker
	APIKey          string
}

func NewRouter(deps Dependencies) *Router {
	return &Router{
		incidentHandler: NewIncidentHandler(deps.IncidentService),
		locationHandler: NewLocationHandler(deps.LocationService),
		statsHandler:    NewStatsHandler(deps.StatsService),
		healthHandler:   NewHealthHandler(deps.HealthChecker),
		authMiddleware:  middleware.NewAuthMiddleware(deps.APIKey),
	}
}

func (r *Router) Setup() *gin.Engine {
	engine := gin.New()

	engine.Use(middleware.CORS())
	engine.Use(middleware.RequestID())
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logging())

	engine.GET("/api/v1/system/health", r.healthHandler.Health)

	engine.POST("/api/v1/location/check", r.locationHandler.CheckLocation)

	engine.GET("/api/v1/incidents/stats", r.statsHandler.GetStats)

	engine.POST("/api/v1/incidents", r.authMiddleware.Wrap(r.incidentHandler.Create))
	engine.GET("/api/v1/incidents", r.authMiddleware.Wrap(r.incidentHandler.GetAll))
	engine.GET("/api/v1/incidents/:id", r.authMiddleware.Wrap(r.incidentHandler.GetByID))
	engine.PUT("/api/v1/incidents/:id", r.authMiddleware.Wrap(r.incidentHandler.Update))
	engine.DELETE("/api/v1/incidents/:id", r.authMiddleware.Wrap(r.incidentHandler.Deactivate))

	return engine
}
