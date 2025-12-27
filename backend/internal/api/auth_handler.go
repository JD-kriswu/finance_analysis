package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/finance-backend/internal/auth"
	"github.com/yourorg/finance-backend/internal/config"
	"github.com/yourorg/finance-backend/internal/storage"
	"github.com/yourorg/finance-backend/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RegisterRequest represents user registration payload
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Email    string `json:"email" binding:"omitempty,email"`
}

// LoginRequest represents login payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RefreshTokenRequest represents refresh token payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	User         UserInfo          `json:"user"`
	AccessToken  string            `json:"access_token"`
	RefreshToken string            `json:"refresh_token"`
	ExpiresIn    int64             `json:"expires_in"`
}

// UserInfo represents user information in response
type UserInfo struct {
	ID        uuid.UUID  `json:"id"`
	Username  string     `json:"username"`
	Email     string     `json:"email,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// Register handles user registration
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := storage.GetDB()

	// Check if username already exists
	var existingUser storage.User
	result := db.Where("username = ?", req.Username).First(&existingUser)
	if result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	} else if result.Error != gorm.ErrRecordNotFound {
		logger.Log.Error("Database error during registration", zap.Error(result.Error))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		logger.Log.Error("Failed to hash password", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Generate encryption key salt for user
	salt, err := storage.GenerateSalt()
	if err != nil {
		logger.Log.Error("Failed to generate salt", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Derive and hash user encryption key
	encryptionKeyHash := storage.HashUserKey(req.Password, salt)

	// Create user
	user := storage.User{
		Username:          req.Username,
		PasswordHash:      passwordHash,
		Email:             req.Email,
		EncryptionKeyHash: encryptionKeyHash,
		IsActive:          true,
	}

	if err := db.Create(&user).Error; err != nil {
		logger.Log.Error("Failed to create user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Generate JWT tokens
	cfg := config.GetConfig()
	accessExpiry, _ := time.ParseDuration(cfg.JWT.ExpiresIn)
	refreshExpiry, _ := time.ParseDuration(cfg.JWT.RefreshExpiresIn)

	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, cfg.JWT.Secret, accessExpiry, refreshExpiry)
	if err != nil {
		logger.Log.Error("Failed to generate tokens", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Log audit
	auditEntry := logger.AuditEntry{
		UserID:       user.ID,
		Action:       logger.ActionCreate,
		ResourceType: "User",
		ResourceID:   &user.ID,
		IPAddress:    c.ClientIP(),
		UserAgent:    c.GetHeader("User-Agent"),
		Details:      map[string]interface{}{"username": user.Username},
		Timestamp:    time.Now(),
	}
	logger.LogAudit(auditEntry)

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	db.Save(&user)

	logger.Log.Info("User registered successfully", zap.String("username", user.Username))

	c.JSON(http.StatusCreated, AuthResponse{
		User: UserInfo{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	})
}

// Login handles user login
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := storage.GetDB()

	// Find user by username
	var user storage.User
	result := db.Where("username = ?", req.Username).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		} else {
			logger.Log.Error("Database error during login", zap.Error(result.Error))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "account is inactive"})
		return
	}

	// Verify password
	if err := auth.ComparePassword(user.PasswordHash, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	// Generate JWT tokens
	cfg := config.GetConfig()
	accessExpiry, _ := time.ParseDuration(cfg.JWT.ExpiresIn)
	refreshExpiry, _ := time.ParseDuration(cfg.JWT.RefreshExpiresIn)

	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, cfg.JWT.Secret, accessExpiry, refreshExpiry)
	if err != nil {
		logger.Log.Error("Failed to generate tokens", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Log audit
	auditEntry := logger.AuditEntry{
		UserID:       user.ID,
		Action:       logger.ActionLogin,
		ResourceType: "User",
		ResourceID:   &user.ID,
		IPAddress:    c.ClientIP(),
		UserAgent:    c.GetHeader("User-Agent"),
		Details:      map[string]interface{}{"username": user.Username},
		Timestamp:    time.Now(),
	}
	logger.LogAudit(auditEntry)

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	db.Save(&user)

	logger.Log.Info("User logged in successfully", zap.String("username", user.Username))

	c.JSON(http.StatusOK, AuthResponse{
		User: UserInfo{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	})
}

// RefreshToken handles token refresh
func RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg := config.GetConfig()

	// Validate refresh token
	claims, err := auth.ValidateToken(req.RefreshToken, cfg.JWT.Secret)
	if err != nil {
		if err == auth.ErrExpiredToken {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token expired"})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		}
		return
	}

	db := storage.GetDB()

	// Verify user still exists and is active
	var user storage.User
	if err := db.Where("id = ? AND is_active = ?", claims.UserID, true).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found or inactive"})
		return
	}

	// Generate new token pair
	accessExpiry, _ := time.ParseDuration(cfg.JWT.ExpiresIn)
	refreshExpiry, _ := time.ParseDuration(cfg.JWT.RefreshExpiresIn)

	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, cfg.JWT.Secret, accessExpiry, refreshExpiry)
	if err != nil {
		logger.Log.Error("Failed to generate tokens", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	logger.Log.Info("Token refreshed successfully", zap.String("username", user.Username))

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
	})
}

// GetCurrentUser returns the current authenticated user info
func GetCurrentUser(c *gin.Context) {
	userID, _ := auth.GetUserID(c)

	db := storage.GetDB()
	var user storage.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, UserInfo{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	})
}
