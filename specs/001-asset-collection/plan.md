# Implementation Plan: 多模态资产数据收集与整理

**Branch**: `001-asset-collection` | **Date**: 2025-12-27 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-asset-collection/spec.md`

## Summary

实现一个多模态资产数据收集与整理系统,支持用户通过对话、Excel文件上传、截图识别等方式录入资产数据。系统自动识别并分类资产(股票、基金、存款、房产等),标注流动性与风险属性,实时展示资产总览与分布可视化。核心价值在于降低用户数据录入门槛,通过AI智能化处理将"乱账变清晰",并在隐私安全前提下提供银行级加密存储。

技术路线采用前后端分离架构,后端使用Go+Gin框架提供RESTful API,前端使用H5/PC网页展示。集成大模型(如Claude/GPT)进行对话理解与Excel解析,使用OCR服务(如Tesseract/云服务)进行截图识别。

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Gin 1.9+ (HTTP框架), GORM 1.25+ (ORM), github.com/golang-jwt/jwt/v5 (JWT认证)
**Storage**: SQLite (MVP阶段本地开发) → PostgreSQL (生产环境)
**Testing**: Go标准库testing + testify/assert (单元测试), contract testing (API集成测试)
**Target Platform**: Linux/macOS server (后端), Modern browsers (Chrome/Safari/Edge, 前端H5/PC)
**Project Type**: Web application (frontend + backend 分离)
**Performance Goals**:
  - 对话识别响应时间 <3秒
  - OCR图片识别响应时间 <5秒
  - Excel解析(100行内) <10秒
  - API响应p95 <200ms(非AI调用)
  - 支持100+并发用户
**Constraints**:
  - 敏感数据必须AES-256加密存储
  - 所有API需JWT认证
  - 图片上传限制10MB
  - Excel文件限制5MB/1000行
**Scale/Scope**:
  - MVP阶段支持单用户本地部署或小规模(10-100用户)云部署
  - 数据库设计支持扩展至1万+用户、10万+资产条目

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### ✅ Principle I: 前后端分离架构 (Frontend-Backend Separation)
- **Status**: PASS
- **Compliance**:
  - 后端提供RESTful API (`/api/v1/*`)
  - 前端通过HTTP请求调用API,不直接访问数据库
  - CORS配置支持跨域(开发环境localhost,生产环境配置域名白名单)
- **Evidence**: 架构设计明确前后端独立部署,API作为唯一通信接口

### ✅ Principle II: API优先设计 (API-First Design)
- **Status**: PASS
- **Compliance**:
  - Phase 1生成OpenAPI 3.0规范(`/contracts/openapi.yaml`)
  - API版本化:`/api/v1/`前缀
  - 契约定义先于实现,支持前后端并行开发
- **Evidence**: 计划在Phase 1生成完整API契约文档

### ✅ Principle III: 数据安全与隐私保护 (Security & Privacy First)
- **Status**: PASS
- **Compliance**:
  - 敏感字段(资产金额、账户名)使用AES-256-GCM加密存储
  - JWT认证(HS256签名,过期时间24小时,Refresh Token 7天)
  - 日志脱敏:禁止记录Token、明文金额
  - 审计日志:记录资产创建/修改/删除操作
  - 第三方API调用(大模型、OCR)使用用户隔离的API Key或session
- **Evidence**: 数据模型设计包含加密字段,API设计包含认证中间件

### ✅ Principle IV: 测试策略 (Test Strategy)
- **Status**: PASS
- **Compliance**:
  - **集成测试(REQUIRED)**: 所有API端点编写契约测试(请求/响应格式验证)
  - **单元测试(OPTIONAL)**: 核心业务逻辑(资产分类算法、加密解密)编写单元测试
  - **E2E测试(RECOMMENDED)**: 关键流程(对话录入→识别→确认→可视化)编写E2E测试
- **Evidence**: tasks.md将包含集成测试任务,单元测试根据实现复杂度可选添加

### ✅ Principle V: 简洁优先 (Simplicity First)
- **Status**: PASS
- **Compliance**:
  - 使用成熟框架:Gin(HTTP)、GORM(ORM)、Vue.js/React(前端)
  - 代码结构按功能模块组织:`backend/asset/`(资产管理)、`backend/recognition/`(识别服务)
  - 避免过度抽象:直接使用GORM而非自定义Repository层
  - 配置管理:Viper读取`config.yaml` + 环境变量覆盖
- **Evidence**: 项目结构设计遵循功能模块化,无不必要的中间层

### 🟡 Complexity Justification

| Item | Justification | Simpler Alternative Rejected |
|------|---------------|------------------------------|
| 集成大模型API | 多模态输入(对话、任意格式Excel)需要自然语言理解与结构化数据推理能力,规则引擎无法覆盖 | 规则引擎(正则+关键词匹配):无法处理用户自然语言多样性与Excel格式多样性 |
| 集成OCR服务 | 截图识别需要OCR能力,自建成本高且准确率低 | 自建OCR模型:训练成本高,维护复杂,准确率不及商业服务 |
| 前后端分离 | 符合宪法要求,支持未来移动端接入,前后端独立部署与扩展 | 单体MVC(如Gin模板渲染):无法支持多客户端,扩展性差 |

**结论**: 所有复杂度引入均有明确需求驱动,符合宪法简洁原则。

## Project Structure

### Documentation (this feature)

```text
specs/001-asset-collection/
├── plan.md              # 本文件(Implementation Plan)
├── spec.md              # Feature Specification(已完成)
├── research.md          # Phase 0 技术调研输出
├── data-model.md        # Phase 1 数据模型设计
├── quickstart.md        # Phase 1 快速开始指南
├── contracts/           # Phase 1 API契约
│   └── openapi.yaml     # OpenAPI 3.0规范
└── checklists/
    └── requirements.md  # 需求质量检查清单(已完成)
```

### Source Code (repository root)

```text
# Web application structure (frontend + backend separation)

backend/
├── cmd/
│   └── server/
│       └── main.go                 # 应用入口
├── internal/
│   ├── asset/                      # 资产管理模块
│   │   ├── handler.go              # HTTP handlers
│   │   ├── service.go              # 业务逻辑
│   │   ├── repository.go           # 数据访问
│   │   └── model.go                # 资产相关模型
│   ├── recognition/                # 识别服务模块
│   │   ├── llm_client.go           # 大模型客户端
│   │   ├── ocr_client.go           # OCR客户端
│   │   ├── excel_parser.go         # Excel解析器
│   │   └── classifier.go           # 资产分类器
│   ├── auth/                       # 认证授权模块
│   │   ├── jwt.go                  # JWT生成/验证
│   │   └── middleware.go           # 认证中间件
│   ├── storage/                    # 存储模块
│   │   ├── database.go             # 数据库初始化
│   │   ├── encryption.go           # 加密/解密工具
│   │   └── migrations/             # 数据库迁移脚本
│   └── config/
│       └── config.go               # 配置加载
├── pkg/                            # 可复用公共库
│   ├── logger/                     # 日志工具
│   └── validator/                  # 输入验证
├── tests/
│   ├── integration/                # API集成测试
│   └── unit/                       # 单元测试(可选)
├── config.yaml                     # 配置文件模板
├── go.mod
└── go.sum

frontend/
├── src/
│   ├── pages/                      # 页面组件
│   │   ├── Onboarding.vue/jsx      # 首次引导页
│   │   ├── DataCollection.vue/jsx  # 数据收集页
│   │   └── AssetOverview.vue/jsx   # 资产总览页
│   ├── components/                 # 可复用组件
│   │   ├── AssetCard.vue/jsx       # 资产卡片
│   │   ├── PieChart.vue/jsx        # 饼图组件
│   │   └── FileUploader.vue/jsx    # 文件上传组件
│   ├── services/                   # API调用服务
│   │   └── api.js/ts               # Axios封装
│   ├── store/                      # 状态管理(Pinia/Zustand)
│   └── App.vue/jsx                 # 根组件
├── public/
│   └── demo-data/                  # Demo演示数据
├── package.json
└── vite.config.js/ts

docs/                               # 项目文档(非feature专属)
└── api/                            # API文档(Swagger UI部署位置)
```

**Structure Decision**: 采用Web应用的前后端分离结构。后端按功能模块组织(`asset/`、`recognition/`、`auth/`),避免传统三层架构(`controllers/`、`services/`、`repositories/`)的过度分层。前端按页面(`pages/`)与组件(`components/`)组织,状态管理根据框架选择(Vue用Pinia,React用Zustand)。此结构符合宪法简洁原则,便于团队协作与独立部署。

## Complexity Tracking

> **无违反宪法的复杂度引入**,此表为空。所有复杂度已在Constitution Check章节说明合理性。

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       | N/A        | N/A                                 |

## Phase 0: Research & Technical Decisions

**Status**: ✅ COMPLETED (2025-12-27)

**Resolved Decisions**:
1. **大模型选择**: Claude API (Sonnet 3.5) - 原生JSON输出,中文理解优秀
2. **OCR服务选择**: Tesseract(本地优先) + 阿里云OCR(兜底) - 平衡隐私与准确率
3. **Excel解析策略**: excelize + LLM混合 - 成本优化,仅分析样本
4. **前端框架选择**: Vue.js 3.x + Element Plus + ECharts - 学习曲线低,中文生态好
5. **加密密钥管理**: 环境变量(MVP) → 云KMS(生产) - 分阶段实施
6. **多币种汇率数据源**: MVP不实现 - 保留原始货币,无需汇率转换

**Output**: ✅ `research.md` (完整技术调研报告)

## Phase 1: Data Model & API Contracts

**Status**: ✅ COMPLETED (2025-12-27)

**Prerequisites**: ✅ Phase 0 research.md完成

**Deliverables**:
- ✅ `data-model.md`: 7个核心实体,完整DDL,加密策略
- ✅ `contracts/openapi.yaml`: OpenAPI 3.0规范,22个API端点
- ✅ `quickstart.md`: 本地开发环境搭建指南,Docker部署方案
- ✅ `.specify/memory/claude-agent-context.md`: AI助手上下文文档

**Constitution Re-Check**: ✅ ALL PRINCIPLES PASS
- Principle I-V全部符合
- 无新增宪法违反
- 复杂度引入已充分论证

## Phase 2: Task Breakdown

**Status**: ⏳ PENDING (下一步执行)

**Prerequisites**: ✅ Phase 0-1完成

**Command**: `/speckit.tasks`

**Output**: `tasks.md` - 依赖排序的任务列表,按User Story优先级分组

---

**Phase 0-1 Summary**:
- 技术栈明确:Go/Gin + Vue.js + Claude API + Tesseract
- 数据模型设计完成:7个实体,PostgreSQL Schema
- API契约定义完成:22个端点,OpenAPI 3.0
- 开发环境配置文档完善
- ✅ 所有设计符合项目宪法

**Next Steps**: 执行`/speckit.tasks`生成实施任务列表,开始编码实现。
