package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/satya-platform/satya-backend/internal/config"
	"github.com/satya-platform/satya-backend/internal/handler/middleware"
)

type Router struct {
	cfg          *config.Config
	authHandler  *AuthHandler
	eventHandler *EventHandler
	scanHandler  *ScanHandler
}

func NewRouter(cfg *config.Config, authH *AuthHandler, eventH *EventHandler, scanH *ScanHandler) *Router {
	return &Router{
		cfg:          cfg,
		authHandler:  authH,
		eventHandler: eventH,
		scanHandler:  scanH,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	if r.cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Health Check
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP", "service": "satya-core-backend"})
	})

	v1 := router.Group("/api/v1")
	{
		// Public Auth
		v1.POST("/auth/login", r.authHandler.Login)

		// Public Event Registration Portal
		v1.GET("/events", r.eventHandler.ListEvents)
		v1.POST("/register", r.eventHandler.RegisterTicket)

		// Protected Event Management Endpoints (Admin & Event Admin)
		eventGroup := v1.Group("/events")
		eventGroup.Use(middleware.AuthMiddleware(r.cfg.JWTSecret, "SYSTEM_ADMIN", "EVENT_ADMIN"))
		{
			eventGroup.POST("", r.eventHandler.CreateEvent)
			eventGroup.POST("/:id/tiers", r.eventHandler.AddTier)
		}

		// Protected High-Speed Gate Scan Engine (Field Officer, Event Admin, System Admin)
		scanGroup := v1.Group("/scan")
		scanGroup.Use(middleware.AuthMiddleware(r.cfg.JWTSecret, "FIELD_OFFICER", "EVENT_ADMIN", "SYSTEM_ADMIN"))
		{
			scanGroup.POST("/verify", r.scanHandler.VerifyScan)
		}
	}

	return router
}
