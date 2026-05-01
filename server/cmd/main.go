package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/squall-chua/pulsemesh/server/internal/auth"
	"github.com/squall-chua/pulsemesh/server/internal/config"
	"github.com/squall-chua/pulsemesh/server/internal/handlers"
	"github.com/squall-chua/pulsemesh/server/internal/hub"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// CORS Middleware
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	var store hub.RoomStore
	if cfg.DBType == "sqlite" {
		db, err := gorm.Open(sqlite.Open(cfg.DBDSN), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		store = hub.NewGormStore(db)
		log.Printf("Using SQLite persistence with DSN: %s", cfg.DBDSN)
	} else {
		store = hub.NewMemoryStore()
		log.Println("Using In-Memory persistence")
	}

	h := hub.NewHub(store)

	// Public routes
	router.POST("/auth/register", handlers.RegisterHandler(cfg))
	router.GET("/ws", handlers.WSHandler(h, cfg))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"version": "1.0.0",
		})
	})

	// Protected routes
	protected := router.Group("/")
	protected.Use(auth.AuthMiddleware(cfg))
	{
		protected.GET("/auth/me", func(c *gin.Context) {
			userID := c.GetString("userID")
			username := c.GetString("username")
			c.JSON(200, gin.H{
				"user_id":  userID,
				"username": username,
			})
		})

		// Room routes
		protected.GET("/rooms", handlers.ListRoomsHandler(h))
		protected.POST("/rooms", handlers.CreateRoomHandler(h))
		protected.GET("/rooms/:id", handlers.GetRoomHandler(h))
	}

	fmt.Printf("PulseMesh Signaling Server starting on port %s...\n", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
