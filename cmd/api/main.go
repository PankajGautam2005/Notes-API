package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"notes-api/internal/config"
	"notes-api/internal/database"
	"notes-api/internal/handler"
	"notes-api/internal/middleware"
	"notes-api/internal/model"
	"notes-api/internal/platform/apperror"
	"notes-api/internal/repository"
	"notes-api/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal("Migration failed:", err)
	}

	router, err := newRouter(cfg, db)
	if err != nil {
		log.Fatal("Router setup failed:", err)
	}

	log.Println("Server starting on port:", cfg.AppPort)

	// Timeouts stop slow clients from holding connections open for ever.
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed:", err)
	}
}

// newRouter connects the layers and registers every route. Tests use it too,
// so they exercise the same setup as the real server.
func newRouter(cfg *config.Config, db *gorm.DB) (*gin.Engine, error) {
	// Dependency injection
	notesRepo := repository.NewGormNoteRepository(db)
	notesService := service.NewNoteService(notesRepo)
	notesHandler := handler.NewNoteHandler(notesService)

	authRepo := repository.NewGormUserRepository(db)
	authService := service.NewAuthService(authRepo, repository.NewGormRefreshTokenRepository(db), cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)

	// Gin router
	router := gin.New()

	// By default Gin believes the X-Forwarded-For header from anyone, which
	// would let a client fake its IP and dodge the rate limits. If you put a
	// reverse proxy in front of the API, list its address here instead.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}

	// Middleware runs in this order.
	router.Use(gin.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.ErrorMiddleware())
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	router.Use(middleware.RateLimit(100, time.Minute))
	router.Use(middleware.LimitBody(1 << 20)) // 1 MiB

	// Unknown URLs use the same error format as everything else.
	router.NoRoute(func(c *gin.Context) {
		c.Error(apperror.New(http.StatusNotFound, "ROUTE_NOT_FOUND", "Route not found"))
	})

	api := router.Group("/api/v1")

	// Public routes
	authHandler.RegisterRoutes(api, middleware.RateLimit(5, time.Minute))

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthRequired(cfg.JWTSecret))

	authHandler.RegisterProtectedRoutes(protected)

	notesHandler.RegisterRoutes(protected)

	adminHandler := handler.NewAdminHandler(authService)

	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole(model.RoleAdmin))

	adminHandler.RegisterRoutes(admin)

	return router, nil
}
