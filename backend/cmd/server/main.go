package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"perizinan-backend/internal/config"
	"perizinan-backend/internal/database"
	"perizinan-backend/internal/handler"
	"perizinan-backend/internal/middleware"
	"perizinan-backend/internal/repository"
	"perizinan-backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewConnection(cfg.DB.DSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Pool.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	verificationTokenRepo := repository.NewVerificationTokenRepository(db)
	passwordResetRepo := repository.NewPasswordResetRepository(db)
	layerRepo := repository.NewLayerRepository(db)

	// Initialize services
	authService := service.NewAuthService(
		userRepo,
		refreshTokenRepo,
		verificationTokenRepo,
		passwordResetRepo,
		cfg.JWT.Secret,
		cfg.JWT.AccessExpiration,
		cfg.JWT.RefreshExpiration,
	)

	layerService := service.NewLayerService(layerRepo)

	spatialService := service.NewSpatialService(
		layerRepo,
		cfg.Upload.TempDir,
		cfg.DB.DSN,
	)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	layerHandler := handler.NewLayerHandler(layerService)
	spatialHandler := handler.NewSpatialHandler(spatialService)

	// Initialize middleware
	authMiddleware := middleware.AuthMiddleware(cfg)
	authRateLimiter := middleware.AuthRateLimiter(cfg)
	uploadRateLimiter := middleware.UploadRateLimiter(cfg)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Server is running",
		})
	})

	// Setup routes
	setupRoutes(app, authHandler, layerHandler, spatialHandler, authMiddleware, authRateLimiter, uploadRateLimiter)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down server...")
		app.Shutdown()
	}()

	// Start server
	log.Printf("Server starting on :%s", cfg.App.Port)
	if err := app.Listen(":" + cfg.App.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupRoutes configures all application routes
func setupRoutes(
	app *fiber.App,
	authHandler *handler.AuthHandler,
	layerHandler *handler.LayerHandler,
	spatialHandler *handler.SpatialHandler,
	authMiddleware fiber.Handler,
	authRateLimiter *middleware.RateLimiter,
	uploadRateLimiter *middleware.RateLimiter,
) {
	// API v1
	v1 := app.Group("/api/v1")

	// Auth routes (public)
	auth := v1.Group("/auth")
	auth.Use(middleware.RateLimitMiddleware(authRateLimiter))
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/reset-password", authHandler.ResetPassword)
	auth.Post("/verify-email", authHandler.VerifyEmail)

	// Protected auth routes
	authProtected := auth.Group("/")
	authProtected.Use(authMiddleware)
	authProtected.Get("/me", authHandler.GetMe)

	// Layer routes (protected)
	layers := v1.Group("/layers")
	layers.Use(authMiddleware)
	layers.Get("/", layerHandler.ListLayers)
	layers.Post("/", layerHandler.CreateLayer)
	layers.Get("/:id", layerHandler.GetLayer)
	layers.Put("/:id", layerHandler.UpdateLayer)
	layers.Delete("/:id", layerHandler.DeleteLayer)
	layers.Post("/:id/publish", layerHandler.PublishLayer)

	// Spatial upload routes (protected)
	spatial := v1.Group("/spatial")
	spatial.Use(authMiddleware)
	spatial.Use(middleware.RateLimitMiddleware(uploadRateLimiter))
	spatial.Post("/upload/:layerId", spatialHandler.UploadSpatialData)
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}
