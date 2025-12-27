# Quickstart: 多模态资产数据收集与整理

**Date**: 2025-12-27
**Purpose**: 本地开发环境快速启动指南

## 前置要求

### 后端开发环境
- **Go**: 1.21+
- **SQLite**: 3.x (macOS/Linux自带)
- **Git**: 用于版本控制
- **可选**:
  - Docker Desktop(用于容器化部署)
  - PostgreSQL 14+(生产环境)

### 前端开发环境
- **Node.js**: 18.x+
- **npm**: 9.x+ 或 **pnpm**: 8.x+(推荐,更快)

### 第三方服务
- **Claude API Key**: 注册https://console.anthropic.com获取
- **阿里云OCR**(可选): MVP阶段可仅使用Tesseract

---

## 快速启动(5分钟)

### 1. 克隆项目并切换分支

```bash
git clone <repository-url>
cd finance_analysis
git checkout 001-asset-collection
```

### 2. 后端setup

#### 安装依赖

```bash
cd backend

# 初始化Go模块(如果go.mod不存在)
go mod init github.com/yourorg/finance-backend

# 安装核心依赖
go get github.com/gin-gonic/gin@v1.9.1
go get gorm.io/gorm@v1.25.5
go get gorm.io/driver/sqlite@v1.5.4
go get github.com/golang-jwt/jwt/v5@v5.2.0
go get github.com/anthropics/anthropic-sdk-go@latest
go get github.com/xuri/excelize/v2@v2.8.0
go get github.com/otiai10/gosseract/v2@v2.4.1
go get github.com/spf13/viper@v1.17.0
go get github.com/joho/godotenv@v1.5.1
go get go.uber.org/zap@v1.26.0
```

#### 配置环境变量

创建`.env`文件:

```bash
cat > .env << 'EOF'
# 服务器配置
SERVER_PORT=8080
GIN_MODE=debug

# 数据库配置
DATABASE_TYPE=sqlite
SQLITE_PATH=./data/finance.db

# 加密配置(重要:生产环境必须使用强随机密钥)
ENCRYPTION_MASTER_KEY=changeme_32bytes_random_key!!

# JWT配置
JWT_SECRET=changeme_jwt_secret_at_least_32_bytes_long
JWT_EXPIRES_IN=24h
JWT_REFRESH_EXPIRES_IN=168h

# Claude API
ANTHROPIC_API_KEY=sk-ant-api03-xxxxxxxxxxxxxxxx

# OCR配置(可选)
OCR_PROVIDER=tesseract # 或 aliyun
# ALIYUN_ACCESS_KEY_ID=your_access_key
# ALIYUN_ACCESS_KEY_SECRET=your_secret

# 日志配置
LOG_LEVEL=debug
LOG_FILE=./logs/app.log
EOF
```

**安全提示**:
- 生成强随机密钥: `openssl rand -base64 32`
- `.env`文件已加入`.gitignore`,切勿提交到版本控制

#### 安装Tesseract OCR

```bash
# macOS
brew install tesseract tesseract-lang

# Ubuntu/Debian
sudo apt-get install tesseract-ocr tesseract-ocr-chi-sim

# 验证安装
tesseract --version
tesseract --list-langs | grep chi_sim
```

#### 创建配置文件

创建`config.yaml`:

```yaml
server:
  port: ${SERVER_PORT}
  mode: ${GIN_MODE}
  cors:
    allowed_origins:
      - "http://localhost:5173"  # Vite默认端口
      - "http://localhost:3000"  # 备用
    allowed_methods:
      - GET
      - POST
      - PUT
      - DELETE
      - OPTIONS
    allowed_headers:
      - Content-Type
      - Authorization

database:
  type: ${DATABASE_TYPE}
  sqlite_path: ${SQLITE_PATH}

encryption:
  master_key: ${ENCRYPTION_MASTER_KEY}

jwt:
  secret: ${JWT_SECRET}
  expires_in: ${JWT_EXPIRES_IN}
  refresh_expires_in: ${JWT_REFRESH_EXPIRES_IN}

llm:
  provider: claude
  api_key: ${ANTHROPIC_API_KEY}
  model: claude-3-5-sonnet-20241022
  max_tokens: 4096
  timeout: 30s

ocr:
  provider: ${OCR_PROVIDER}
  tesseract:
    lang: chi_sim
    psm: 6  # Assume uniform block of text
  aliyun:
    access_key_id: ${ALIYUN_ACCESS_KEY_ID}
    access_key_secret: ${ALIYUN_ACCESS_KEY_SECRET}
    region: cn-shanghai

logging:
  level: ${LOG_LEVEL}
  file: ${LOG_FILE}
  max_size: 100  # MB
  max_backups: 5
  max_age: 30  # days
```

#### 初始化数据库

```bash
# 创建数据目录
mkdir -p data logs

# 运行数据库迁移(GORM AutoMigrate)
go run cmd/server/main.go migrate
```

#### 启动后端服务

```bash
go run cmd/server/main.go

# 或编译后运行
go build -o bin/server cmd/server/main.go
./bin/server
```

看到以下输出表示启动成功:
```
[GIN-debug] Listening and serving HTTP on :8080
```

#### 验证后端API

```bash
# 健康检查
curl http://localhost:8080/api/v1/health

# 预期响应: {"status":"ok","timestamp":"2025-12-27T..."}
```

---

### 3. 前端setup

#### 安装依赖

```bash
cd frontend

# 初始化项目(如果package.json不存在)
npm create vite@latest . -- --template vue

# 安装依赖
npm install

# 安装核心库
npm install vue@3.4.15 vue-router@4.2.5 pinia@2.1.7
npm install element-plus@2.5.4
npm install echarts@5.4.3 vue-echarts@6.6.8
npm install axios@1.6.5
npm install @vueuse/core@10.7.1  # Vue组合式API工具库
```

#### 配置环境变量

创建`.env.development`:

```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_UPLOAD_MAX_SIZE=10485760  # 10MB
```

#### 创建基础代码结构

```bash
mkdir -p src/{pages,components,store,api,utils}
```

#### 配置API客户端

创建`src/api/client.js`:

```javascript
import axios from 'axios'

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: 30000,
})

// 请求拦截器:添加JWT Token
client.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('access_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器:处理401自动刷新Token
client.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 401) {
      // Token过期,尝试刷新
      const refreshToken = localStorage.getItem('refresh_token')
      if (refreshToken) {
        try {
          const { data } = await axios.post(
            `${import.meta.env.VITE_API_BASE_URL}/auth/refresh`,
            { refresh_token: refreshToken }
          )
          localStorage.setItem('access_token', data.access_token)
          // 重试原请求
          error.config.headers.Authorization = `Bearer ${data.access_token}`
          return axios.request(error.config)
        } catch (refreshError) {
          // 刷新失败,跳转登录
          localStorage.clear()
          window.location.href = '/login'
        }
      }
    }
    return Promise.reject(error)
  }
)

export default client
```

#### 启动前端开发服务器

```bash
npm run dev
```

看到以下输出表示启动成功:
```
  VITE v5.0.10  ready in 500 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
```

---

## 开发工作流

### 后端开发

#### 1. 添加新API端点

```bash
# 在internal/<module>/handler.go添加handler
# 在cmd/server/main.go注册路由
```

#### 2. 数据库迁移

```go
// 修改model后,重启服务器自动迁移(开发环境)
// 或手动触发:
go run cmd/server/main.go migrate
```

#### 3. 运行测试

```bash
# 单元测试
go test ./internal/...

# 集成测试
go test ./tests/integration/...

# 查看覆盖率
go test -cover ./...
```

### 前端开发

#### 1. 添加新页面

```bash
# 创建页面组件: src/pages/NewPage.vue
# 在src/router/index.js注册路由
```

#### 2. 调用API

```javascript
// src/api/<module>.js
import client from './client'

export const getAssets = (params) => {
  return client.get('/assets', { params })
}

export const createAsset = (data) => {
  return client.post('/assets', data)
}
```

#### 3. 状态管理(Pinia)

```javascript
// src/store/asset.js
import { defineStore } from 'pinia'
import { getAssets } from '@/api/assets'

export const useAssetStore = defineStore('asset', {
  state: () => ({
    assets: [],
    loading: false,
  }),
  actions: {
    async fetchAssets() {
      this.loading = true
      try {
        const { data } = await getAssets()
        this.assets = data
      } finally {
        this.loading = false
      }
    },
  },
})
```

---

## 常见问题排查

### 后端问题

#### Q1: `panic: dial sqlite: unable to open database file`
**解决**:
```bash
mkdir -p data
chmod 755 data
```

#### Q2: `tesseract: command not found`
**解决**: 重新安装Tesseract并配置PATH
```bash
which tesseract  # 确认安装路径
export PATH=$PATH:/usr/local/bin
```

#### Q3: Claude API返回429 Rate Limit
**解决**:
- 检查API Key配额
- 实现请求队列与重试机制
- 考虑使用本地模型降级方案

### 前端问题

#### Q1: CORS错误 `Access-Control-Allow-Origin`
**解决**: 确认后端`config.yaml`中CORS配置包含前端地址
```yaml
cors:
  allowed_origins:
    - "http://localhost:5173"
```

#### Q2: `Uncaught ReferenceError: process is not defined`
**解决**: Vite配置添加:
```javascript
// vite.config.js
export default {
  define: {
    'process.env': {}
  }
}
```

#### Q3: Element Plus样式不生效
**解决**:
```javascript
// main.js
import 'element-plus/dist/index.css'
```

---

## API测试示例

### 1. 用户注册与登录

```bash
# 注册
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "Test1234",
    "email": "test@example.com"
  }'

# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "Test1234"
  }'

# 保存返回的access_token
export TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### 2. 文本识别

```bash
curl -X POST http://localhost:8080/api/v1/recognition/text \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "我有招商银行存款50万元"
  }'
```

### 3. 创建资产

```bash
curl -X POST http://localhost:8080/api/v1/assets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "招商银行活期存款",
    "asset_type": "CASH",
    "category_id": "<分类ID>",
    "amount": 500000.00,
    "currency": "CNY",
    "liquidity": "HIGH",
    "risk_level": "NO_RISK",
    "institution": "招商银行"
  }'
```

### 4. 获取资产总览

```bash
curl http://localhost:8080/api/v1/statistics/overview \
  -H "Authorization: Bearer $TOKEN"
```

---

## Docker快速启动(可选)

### 1. 构建镜像

```bash
# 后端
docker build -t finance-backend:latest -f backend/Dockerfile backend/

# 前端
docker build -t finance-frontend:latest -f frontend/Dockerfile frontend/
```

### 2. 使用docker-compose启动

```yaml
# docker-compose.yml
version: '3.8'

services:
  backend:
    image: finance-backend:latest
    ports:
      - "8080:8080"
    environment:
      - DATABASE_TYPE=sqlite
      - SQLITE_PATH=/data/finance.db
      - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
    volumes:
      - ./data:/data
      - ./logs:/logs
    restart: unless-stopped

  frontend:
    image: finance-frontend:latest
    ports:
      - "80:80"
    depends_on:
      - backend
    restart: unless-stopped
```

```bash
docker-compose up -d
```

---

## 生产环境部署

### 1. 后端部署

```bash
# 编译
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o bin/server cmd/server/main.go

# 使用systemd管理服务
sudo nano /etc/systemd/system/finance-backend.service

# 启动服务
sudo systemctl start finance-backend
sudo systemctl enable finance-backend
```

### 2. 前端部署

```bash
# 构建生产版本
npm run build

# 部署到Nginx
sudo cp -r dist/* /var/www/html/
```

### 3. 使用PostgreSQL

修改`.env`:
```bash
DATABASE_TYPE=postgresql
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=finance
POSTGRES_USER=finance_user
POSTGRES_PASSWORD=strong_password
```

---

## 下一步

1. **实现用户故事1**: 首次引导页面(Onboarding)
2. **实现用户故事2**: 多模态数据收集界面
3. **实现用户故事3**: 资产自动分类逻辑
4. **实现用户故事4**: 识别结果确认交互
5. **实现用户故事5**: 资产总览与可视化

参考`/speckit.tasks`命令生成的任务列表逐步实施。

---

## 相关文档

- [Implementation Plan](./plan.md)
- [Data Model](./data-model.md)
- [API Contract](./contracts/openapi.yaml)
- [Feature Specification](./spec.md)
- [Technical Research](./research.md)

---

**维护者**: 项目团队
**最后更新**: 2025-12-27
