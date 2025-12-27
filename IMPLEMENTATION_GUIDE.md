# Implementation Patterns & Guide

This document captures the implementation patterns demonstrated in the initial backend foundation (Phases 1-2) and authentication (Phase 3 partial). Use these patterns to complete the remaining 96 tasks efficiently.

## Table of Contents
1. [Project Structure](#project-structure)
2. [Core Patterns](#core-patterns)
3. [Backend Patterns](#backend-patterns)
4. [Frontend Patterns](#frontend-patterns)
5. [Remaining Work](#remaining-work)

---

## Project Structure

```
finance_analysis/
├── backend/
│   ├── cmd/server/main.go          # Application entry point
│   ├── internal/
│   │   ├── api/                    # HTTP handlers & routing
│   │   │   ├── router.go           # Route definitions
│   │   │   └── auth_handler.go     # Auth endpoints
│   │   ├── auth/                   # Authentication logic
│   │   │   ├── jwt.go              # JWT generation/validation
│   │   │   ├── password.go         # Password hashing
│   │   │   └── middleware.go       # Auth middleware
│   │   ├── config/                 # Configuration management
│   │   │   └── config.go           # Viper-based config
│   │   └── storage/                # Data layer
│   │       ├── database.go         # DB initialization
│   │       ├── models.go           # GORM models
│   │       ├── seed.go             # Initial data
│   │       └── encryption.go       # AES-256-GCM encryption
│   ├── pkg/logger/                 # Shared utilities
│   │   ├── logger.go               # Zap logger
│   │   └── audit.go                # Audit logging
│   ├── go.mod
│   ├── config.yaml                 # Configuration template
│   └── .env.template               # Environment variables
└── frontend/
    ├── src/
    │   ├── views/                  # Page components
    │   ├── components/             # Reusable components
    │   ├── api/                    # API client
    │   ├── store/                  # Pinia stores
    │   ├── router/                 # Vue Router
    │   └── utils/                  # Utilities
    └── package.json
```

---

## Core Patterns

### 1. Configuration Management

**File:** `backend/internal/config/config.go`

**Pattern:**
- Use Viper for YAML config + environment variable override
- Load `.env` file with godotenv
- Struct-based configuration with nested types
- Global config singleton (`AppConfig`)

```go
// Define config structure
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    // ...
}

// Load with Viper
viper.SetConfigName("config")
viper.SetConfigType("yaml")
viper.AddConfigPath(".")
viper.AutomaticEnv()
viper.ReadInConfig()

// Override with env vars
if port := os.Getenv("SERVER_PORT"); port != "" {
    config.Server.Port = port
}
```

**Apply to:** All services requiring configuration (AI clients, OCR, etc.)

---

### 2. Structured Logging

**File:** `backend/pkg/logger/logger.go`

**Pattern:**
- Zap logger with configurable levels
- Dual output: console (human-readable) + file (JSON)
- Structured fields with `zap.Field` types

```go
logger.Log.Info("message",
    zap.String("key", "value"),
    zap.Error(err))
```

**Apply to:** All logging throughout the application

---

### 3. Database Models (GORM)

**File:** `backend/internal/storage/models.go`

**Pattern:**
- UUID primary keys with `BeforeCreate` hooks
- Soft deletes with `gorm.DeletedAt`
- Tags for JSON serialization, DB constraints, indexes
- Separate encrypted fields with `*Encrypted` boolean flags

```go
type Asset struct {
    ID          uuid.UUID      `gorm:"type:uuid;primary_key"`
    UserID      uuid.UUID      `gorm:"not null;index"`
    Name        string         `gorm:"not null;size:200"` // Encrypted
    NameEncrypted bool         `gorm:"default:true"`
    // Relations
    Category    *AssetCategory `gorm:"foreignKey:CategoryID"`
}

func (a *Asset) BeforeCreate(tx *gorm.DB) error {
    if a.ID == uuid.Nil {
        a.ID = uuid.New()
    }
    return nil
}
```

**Apply to:** All database entity definitions

---

### 4. Encryption

**File:** `backend/internal/storage/encryption.go`

**Pattern:**
- AES-256-GCM encryption/decryption
- User-specific key derivation with PBKDF2 (100k iterations)
- Base64 encoding for storage
- Nonce prepended to ciphertext

```go
// Derive key from master key + user salt
key := pbkdf2.Key([]byte(masterKey), salt, 100000, 32, sha256.New)

// Encrypt sensitive data
encrypted, _ := Encrypt(plaintext, key)

// Decrypt when needed
plaintext, _ := Decrypt(encrypted, key)
```

**Apply to:** Asset amounts, names, notes; User PII

---

### 5. Authentication Flow

**Files:**
- `backend/internal/auth/jwt.go`
- `backend/internal/auth/middleware.go`
- `backend/internal/api/auth_handler.go`

**Pattern:**
- JWT with HS256 signing
- Separate access (24h) and refresh (7d) tokens
- bcrypt password hashing (cost=12)
- Bearer token in Authorization header
- Middleware extracts claims to Gin context

```go
// Generate tokens
tokenPair, _ := auth.GenerateTokenPair(userID, username, secret, 24*time.Hour, 7*24*time.Hour)

// Middleware validates and sets context
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
    // Extract "Bearer <token>"
    // Validate token
    // Set user_id and username in context
}

// Handler retrieves user
userID, _ := auth.GetUserID(c)
```

**Apply to:** All protected routes

---

### 6. API Handlers

**File:** `backend/internal/api/auth_handler.go`

**Pattern:**
- Request/response structs with binding tags
- `ShouldBindJSON` for validation
- HTTP status codes (201 Created, 400 Bad Request, 401 Unauthorized, etc.)
- Structured error responses `gin.H{"error": "message"}`
- Audit logging for sensitive operations

```go
type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=3,max=50"`
    Password string `json:"password" binding:"required,min=8"`
}

func Register(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Business logic
    // ...

    c.JSON(http.StatusCreated, response)
}
```

**Apply to:** All API endpoints

---

### 7. Router Setup

**File:** `backend/internal/api/router.go`

**Pattern:**
- Gin router with middleware stack
- CORS configuration from config
- Request ID middleware
- Route groups: public (`/api/v1/auth`) and protected (with auth middleware)

```go
func SetupRouter(allowedOrigins []string, jwtSecret string) *gin.Engine {
    r := gin.Default()
    r.Use(cors.New(corsConfig))
    r.Use(RequestIDMiddleware())

    v1 := r.Group("/api/v1")

    // Public routes
    v1.POST("/auth/register", Register)

    // Protected routes
    protected := v1.Group("").Use(auth.AuthMiddleware(jwtSecret))
    protected.GET("/assets", ListAssets)

    return r
}
```

**Apply to:** Adding new endpoints

---

### 8. Audit Logging

**File:** `backend/pkg/logger/audit.go`

**Pattern:**
- Structured audit entries with user, action, resource, IP, timestamp
- Automatic sensitive field redaction
- Log to structured logger (can also save to DB)

```go
auditEntry := logger.AuditEntry{
    UserID:       user.ID,
    Action:       logger.ActionCreate,
    ResourceType: "Asset",
    ResourceID:   &asset.ID,
    IPAddress:    c.ClientIP(),
    Details:      logger.SanitizeDetails(details),
    Timestamp:    time.Now(),
}
logger.LogAudit(auditEntry)
```

**Apply to:** All CRUD operations, login/logout

---

## Backend Patterns

### Adding a New API Endpoint

**Example:** `POST /api/v1/assets` to create an asset

1. **Define request/response structs** in handler file:
```go
// backend/internal/api/asset_handler.go
type CreateAssetRequest struct {
    Name       string  `json:"name" binding:"required"`
    Amount     float64 `json:"amount" binding:"required"`
    CategoryID uuid.UUID `json:"category_id" binding:"required"`
    Currency   string  `json:"currency" binding:"required,len=3"`
    // ...
}

type AssetResponse struct {
    ID         uuid.UUID `json:"id"`
    Name       string    `json:"name"`
    // ... (decrypted fields)
}
```

2. **Implement handler function:**
```go
func CreateAsset(c *gin.Context) {
    var req CreateAssetRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    userID, _ := auth.GetUserID(c)

    // Get user's encryption key
    // Encrypt sensitive fields (Name, Amount)
    encrypted, _ := storage.Encrypt(req.Name, userKey)

    // Create database record
    asset := storage.Asset{
        UserID:          userID,
        Name:            encrypted,
        NameEncrypted:   true,
        // ...
    }

    db := storage.GetDB()
    if err := db.Create(&asset).Error; err != nil {
        logger.Log.Error("Failed to create asset", zap.Error(err))
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }

    // Audit log
    logger.LogAuditFromContext(c, logger.ActionCreate, "Asset", &asset.ID, nil)

    // Decrypt for response
    decryptedName, _ := storage.Decrypt(asset.Name, userKey)

    c.JSON(http.StatusCreated, AssetResponse{
        ID:   asset.ID,
        Name: decryptedName,
        // ...
    })
}
```

3. **Register route:**
```go
// backend/internal/api/router.go
protected.POST("/assets", CreateAsset)
```

---

### Adding a New Service Client

**Example:** Claude AI client for NLP extraction

1. **Create service package:**
```go
// backend/internal/services/claude_client.go
package services

import (
    "context"
    "github.com/anthropics/anthropic-sdk-go"
    "github.com/yourorg/finance-backend/internal/config"
)

type ClaudeClient struct {
    client *anthropic.Client
    model  string
}

func NewClaudeClient(cfg *config.Config) *ClaudeClient {
    client := anthropic.NewClient(
        anthropic.WithAPIKey(cfg.LLM.APIKey),
    )
    return &ClaudeClient{
        client: client,
        model:  cfg.LLM.Model,
    }
}

func (c *ClaudeClient) ExtractAssets(text string) ([]ExtractedAsset, error) {
    // Build prompt
    prompt := buildExtractionPrompt(text)

    // Call API
    resp, err := c.client.Messages.Create(context.Background(), anthropic.MessageCreateParams{
        Model:     c.model,
        MaxTokens: 2000,
        Messages: []anthropic.Message{
            {Role: "user", Content: prompt},
        },
    })

    // Parse response
    return parseExtractedAssets(resp.Content[0].Text)
}
```

2. **Initialize in main.go:**
```go
claudeClient := services.NewClaudeClient(cfg)
```

3. **Pass to handlers via dependency injection or global variable**

---

## Frontend Patterns

### 1. API Client Setup

**File:** `frontend/src/api/client.js`

```javascript
import axios from 'axios'

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  }
})

// Request interceptor - add auth token
apiClient.interceptors.request.use(
  config => {
    const token = localStorage.getItem('access_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => Promise.reject(error)
)

// Response interceptor - handle token refresh
apiClient.interceptors.response.use(
  response => response,
  async error => {
    if (error.response?.status === 401) {
      // Try refresh token
      // If refresh fails, redirect to login
    }
    return Promise.reject(error)
  }
)

export default apiClient
```

---

### 2. Pinia Store

**File:** `frontend/src/store/auth.js`

```javascript
import { defineStore } from 'pinia'
import apiClient from '@/api/client'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    accessToken: localStorage.getItem('access_token'),
    refreshToken: localStorage.getItem('refresh_token'),
  }),

  getters: {
    isAuthenticated: (state) => !!state.accessToken,
  },

  actions: {
    async login(username, password) {
      const response = await apiClient.post('/auth/login', { username, password })
      this.setTokens(response.data)
      this.user = response.data.user
    },

    setTokens({ access_token, refresh_token }) {
      this.accessToken = access_token
      this.refreshToken = refresh_token
      localStorage.setItem('access_token', access_token)
      localStorage.setItem('refresh_token', refresh_token)
    },

    logout() {
      this.user = null
      this.accessToken = null
      this.refreshToken = null
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
    }
  }
})
```

---

### 3. Vue Router with Auth Guard

**File:** `frontend/src/router/index.js`

```javascript
import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/store/auth'

const routes = [
  { path: '/login', component: () => import('@/views/LoginView.vue') },
  {
    path: '/dashboard',
    component: () => import('@/views/DashboardView.vue'),
    meta: { requiresAuth: true }
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login')
  } else {
    next()
  }
})

export default router
```

---

### 4. Component Pattern (Element Plus)

**File:** `frontend/src/views/LoginView.vue`

```vue
<template>
  <el-card class="login-card">
    <h2>用户登录</h2>
    <el-form :model="form" :rules="rules" ref="formRef">
      <el-form-item prop="username">
        <el-input v-model="form.username" placeholder="用户名" />
      </el-form-item>
      <el-form-item prop="password">
        <el-input v-model="form.password" type="password" placeholder="密码" />
      </el-form-item>
      <el-button type="primary" @click="handleLogin" :loading="loading">
        登录
      </el-button>
    </el-form>
  </el-card>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/auth'
import { ElMessage } from 'element-plus'

const router = useRouter()
const authStore = useAuthStore()
const formRef = ref()
const loading = ref(false)

const form = ref({
  username: '',
  password: ''
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

const handleLogin = async () => {
  await formRef.value.validate()
  loading.value = true

  try {
    await authStore.login(form.value.username, form.value.password)
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>
```

---

## Remaining Work

### Phase 3: User Story 1 - Authentication & Onboarding (8 remaining tasks)

**Backend (1 task):**
- ✅ T036-T038: Auth endpoints (register, login, refresh) - **COMPLETE**

**Frontend (7 tasks):**
- T039: Setup Axios client with interceptors
- T040: Create auth Pinia store
- T041: Configure Vue Router with auth guard
- T042: Create Login page component
- T043: Create Register page component
- T044: Create Onboarding welcome page with privacy notice
- T045: Create demo video/tour component
- T046-T048: Integration test for auth flow

---

### Phase 4: User Story 2 - Multi-Modal Input (25 tasks)

**Backend (15 tasks):**
- T049-T051: UserInput repository CRUD
- T052-T054: Claude client for text NLP
- T055-T057: OCR client (Tesseract)
- T058-T060: Excel parser service
- T061-T063: Recognition processing service
- T064-T066: Input submission API endpoints (text, Excel, image)

**Frontend (10 tasks):**
- T067-T069: Input Pinia store
- T070-T072: Text input form component
- T073-T075: Excel upload component with validation
- T076-T078: Screenshot upload with preview
- T079-T081: Processing status indicator

---

### Phase 5: User Story 3 - Asset Classification (20 tasks)

**Backend (12 tasks):**
- T082-T084: Asset repository with encryption/decryption
- T085-T087: Category API endpoints
- T088-T090: Asset CRUD API endpoints
- T091-T093: Classification logic with liquidity/risk auto-assignment

**Frontend (8 tasks):**
- T094-T096: Asset Pinia store
- T097-T099: Asset list component with filtering
- T100-T102: Asset detail/edit form
- T103-T105: Category tree selector component

---

### Phase 6: User Story 4 - Confirmation Flow (12 tasks)

**Backend (6 tasks):**
- T106-T108: RecognitionResult repository
- T109-T111: Confirmation/modification API endpoints

**Frontend (6 tasks):**
- T112-T114: Recognition result review component
- T115-T117: Batch confirmation UI

---

### Phase 7: User Story 5 - Asset Overview (15 tasks)

**Backend (7 tasks):**
- T118-T120: Statistics service (aggregations by currency)
- T121-T123: Asset statistics API endpoints

**Frontend (8 tasks):**
- T124-T126: Dashboard Pinia store
- T127-T129: Multi-currency summary cards
- T130-T132: Asset distribution charts (ECharts)
- T133-T135: Asset list table with sorting/filtering

---

### Phase 8: Polish & Testing (12 tasks)

- T136-T138: Error handling improvement
- T139-T141: Loading states and optimistic UI
- T142-T144: Integration tests for key flows
- T145-T147: Documentation (API docs, deployment guide)

---

## Development Workflow

### Running Backend
```bash
cd backend

# Install dependencies
go mod download

# Copy environment template
cp .env.template .env
# Edit .env with your secrets

# Run server
go run cmd/server/main.go
```

### Running Frontend
```bash
cd frontend

# Install dependencies
npm install

# Create .env.local
echo "VITE_API_BASE_URL=http://localhost:8080/api/v1" > .env.local

# Run dev server
npm run dev
```

### Testing

**Backend:**
```bash
go test ./internal/... -v
```

**Frontend:**
```bash
npm run test:unit
```

---

## Key Implementation Tips

1. **Encryption:** Always encrypt sensitive fields before DB save, decrypt before API response
2. **Error Handling:** Use structured errors, log details, return sanitized messages to client
3. **Validation:** Backend validates all inputs (don't trust frontend)
4. **Audit Logging:** Log all CRUD operations with user context
5. **Transaction Handling:** Use GORM transactions for multi-table operations
6. **Frontend State:** Pinia stores for shared state, local `ref()` for component state
7. **API Design:** RESTful conventions, consistent error format, pagination for lists
8. **Security:** Rate limiting, CSRF protection (if using cookies), input sanitization

---

## Next Steps

To complete the remaining ~96 tasks:

1. **Frontend Foundation** (T039-T045): Setup Axios, Pinia, Router, Login/Register UI
2. **User Story 2** (T049-T081): Multi-modal input with AI/OCR services
3. **User Story 3** (T082-T105): Asset management with encryption
4. **User Story 4** (T106-T117): Confirmation flow
5. **User Story 5** (T118-T135): Dashboard with visualization
6. **Polish** (T136-T147): Testing, error handling, docs

Follow the demonstrated patterns above for consistency. Each new feature should follow the same structure: models → repository → service → API handler → route → frontend store → frontend component.

---

**Generated:** 2024-12-27
**Status:** Foundation Complete (Phases 1-2), Auth Backend Complete (Phase 3 partial)
**Remaining:** 96 tasks across frontend and remaining backend features
