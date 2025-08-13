package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/casino/backend/internal/config"
	"github.com/casino/backend/internal/database"
	"github.com/casino/backend/internal/handlers"
	"github.com/casino/backend/internal/services"
	"github.com/casino/backend/internal/vector"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file for local development
	_ = godotenv.Load()

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient := database.NewRedisClient(cfg.Redis)
	defer redisClient.Close()

	// Initialize Qdrant client
	qdrantClient, err := vector.NewQdrantClient(cfg.Qdrant)
	if err != nil {
		log.Fatalf("Failed to initialize Qdrant client: %v", err)
	}

	// Initialize services
	profileService := services.NewProfileService(db, redisClient, qdrantClient)
	recommendService := services.NewRecommendationService(qdrantClient, profileService)
	eventService := services.NewEventService(db, profileService)

	// Initialize Gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-RG-Self-Excluded")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize handlers
	h := handlers.NewHandlers(profileService, recommendService, eventService, db, qdrantClient)

	// Register routes
	router.GET("/healthz", h.HealthCheck)
	router.POST("/prefs/:userID", h.SetPreferences)
	router.POST("/event", h.IngestEvent)
	router.POST("/recommend/home", h.RecommendHome)
	router.POST("/recommend/similar", h.RecommendSimilar)
	router.GET("/games/:id", h.GetGame)
	router.GET("/debug/profile/:userID", h.DebugProfile)
	router.POST("/admin/reindex", h.Reindex)

	// Start server
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.Server.Port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
