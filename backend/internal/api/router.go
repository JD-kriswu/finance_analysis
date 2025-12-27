package api

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/yourorg/finance-backend/internal/auth"
)

// SetupRouter initializes the Gin router with middleware and routes
func SetupRouter(allowedOrigins []string, jwtSecret string) *gin.Engine {
	r := gin.Default()

	// CORS middleware
	corsConfig := cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	r.Use(cors.New(corsConfig))

	// Request ID middleware
	r.Use(RequestIDMiddleware())

	// Health check (no auth required)
	r.GET("/health", HealthCheck)

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Public routes (no auth)
		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/register", Register)
			authRoutes.POST("/login", Login)
			authRoutes.POST("/refresh", RefreshToken)
		}

		// Protected routes (auth required)
		protected := v1.Group("")
		protected.Use(auth.AuthMiddleware(jwtSecret))
		{
			protected.GET("/auth/me", GetCurrentUser)
			// TODO: Add more authenticated routes
		}
	}

	return r
}

// HealthCheck handles health check requests
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "finance-backend",
	})
}

// RequestIDMiddleware adds a request ID to each request
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// generateRequestID generates a simple request ID
func generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random alphanumeric string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
