---
description: "Task list for implementing multi-modal asset data collection feature"
---

# Tasks: 多模态资产数据收集与整理

**Input**: Design documents from `/specs/001-asset-collection/`
**Prerequisites**: plan.md (required), spec.md (required), data-model.md, contracts/openapi.yaml

**Tests**: Per宪法Principle IV,集成测试(REQUIRED)用于所有API端点,单元测试(OPTIONAL)用于核心业务逻辑

**Organization**: Tasks organized by user story to enable independent implementation and testing

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Backend**: `backend/` at repository root
- **Frontend**: `frontend/` at repository root
- API契约: `/api/v1/` URL前缀

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: 项目初始化与基础结构搭建

- [ ] T001 Create backend directory structure (cmd/server, internal/asset, internal/recognition, internal/auth, internal/storage, internal/config, pkg, tests)
- [ ] T002 Create frontend directory structure (src/pages, src/components, src/store, src/api, src/utils, public)
- [ ] T003 [P] Initialize Go module in backend/go.mod with dependencies (Gin, GORM, JWT, Anthropic SDK, gosseract, excelize, Viper, zap)
- [ ] T004 [P] Initialize Vue.js project in frontend/ using Vite with dependencies (Vue 3, Element Plus, ECharts, Pinia, Axios)
- [ ] T005 [P] Create backend/.env.template file with required environment variables
- [ ] T006 [P] Create backend/config.yaml template file
- [ ] T007 [P] Create frontend/.env.development file with API_BASE_URL
- [ ] T008 [P] Add .gitignore files for backend (data/, logs/, .env) and frontend (node_modules/, dist/)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Database & Storage Foundation

- [ ] T009 Define User model struct in backend/internal/storage/models.go
- [ ] T010 Define Asset model struct in backend/internal/storage/models.go
- [ ] T011 Define AssetCategory model struct in backend/internal/storage/models.go
- [ ] T012 Define UserInput model struct in backend/internal/storage/models.go
- [ ] T013 Define RecognitionResult model struct in backend/internal/storage/models.go
- [ ] T014 Define Currency model struct in backend/internal/storage/models.go
- [ ] T015 Define AuditLog model struct in backend/internal/storage/models.go
- [ ] T016 Implement database initialization in backend/internal/storage/database.go (SQLite for MVP, GORM AutoMigrate)
- [ ] T017 Create seed data for currencies (CNY, USD, EUR, HKD, JPY, GBP) in backend/internal/storage/seed.go
- [ ] T018 Create seed data for asset categories (multi-level tree) in backend/internal/storage/seed.go

### Encryption & Security Foundation

- [ ] T019 Implement AES-256-GCM encryption functions in backend/internal/storage/encryption.go (Encrypt, Decrypt, DeriveKey)
- [ ] T020 Implement bcrypt password hashing in backend/internal/auth/password.go (HashPassword, ComparePassword)
- [ ] T021 Implement JWT generation and validation in backend/internal/auth/jwt.go (GenerateToken, ValidateToken, GenerateRefreshToken)
- [ ] T022 Implement JWT authentication middleware in backend/internal/auth/middleware.go
- [ ] T023 Implement audit logging utility in backend/pkg/logger/audit.go (log脱敏规则)

### Configuration & Logging Foundation

- [ ] T024 [P] Implement config loader using Viper in backend/internal/config/config.go (读取config.yaml + 环境变量)
- [ ] T025 [P] Implement structured logger using zap in backend/pkg/logger/logger.go

### AI Services Foundation

- [ ] T026 [P] Implement Claude API client wrapper in backend/internal/recognition/llm_client.go (text extraction, Excel analysis)
- [ ] T027 [P] Implement Tesseract OCR wrapper in backend/internal/recognition/ocr_client.go (with fallback to Aliyun OCR)
- [ ] T028 [P] Implement Excel parser in backend/internal/recognition/excel_parser.go (using excelize + LLM hybrid)

### Frontend Foundation

- [ ] T029 [P] Setup Axios client with interceptors in frontend/src/api/client.js (JWT injection, 401 refresh handling)
- [ ] T030 [P] Setup Vue Router in frontend/src/router/index.js
- [ ] T031 [P] Setup Pinia stores structure in frontend/src/store/index.js
- [ ] T032 [P] Create global error handler in frontend/src/utils/errorHandler.js
- [ ] T033 [P] Import Element Plus styles and configure in frontend/src/main.js

### API Server Foundation

- [ ] T034 Setup Gin router and middleware in backend/cmd/server/main.go (CORS, logging, error handling)
- [ ] T035 Implement health check endpoint GET /api/v1/health in backend/cmd/server/main.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - 首次使用引导与信任建立 (Priority: P1) 🎯 MVP

**Goal**: 用户首次打开应用看到隐私说明和Demo演示,建立信任并引导进入数据收集流程

**Independent Test**: 打开应用,看到隐私弹窗→点击"我知道了"→看到Demo演示(自动轮播)→点击"开始整理资产"进入数据收集界面

### Integration Tests for User Story 1 (REQUIRED)

- [ ] T036 [P] [US1] Contract test for GET /api/v1/health in backend/tests/integration/health_test.go
- [ ] T037 [P] [US1] Contract test for POST /api/v1/auth/register in backend/tests/integration/auth_test.go
- [ ] T038 [P] [US1] Contract test for POST /api/v1/auth/login in backend/tests/integration/auth_test.go

### Frontend Implementation for User Story 1

- [ ] T039 [P] [US1] Create Onboarding page component in frontend/src/pages/Onboarding.vue (privacy dialog + value proposition)
- [ ] T040 [P] [US1] Create Demo carousel component in frontend/src/components/DemoCarousel.vue (asset dashboard preview, pie chart preview)
- [ ] T041 [P] [US1] Create demo data fixtures in frontend/public/demo-data/sample-assets.json
- [ ] T042 [US1] Integrate Onboarding page into router (default landing page for new users) in frontend/src/router/index.js
- [ ] T043 [US1] Implement localStorage check to skip onboarding for returning users in frontend/src/pages/Onboarding.vue

### Backend Implementation for User Story 1

- [ ] T044 [P] [US1] Implement POST /auth/register handler in backend/internal/auth/handler.go (username validation, password hashing, user creation)
- [ ] T045 [P] [US1] Implement POST /auth/login handler in backend/internal/auth/handler.go (credential verification, JWT generation)
- [ ] T046 [US1] Implement POST /auth/refresh handler in backend/internal/auth/handler.go (refresh token validation, new access token)
- [ ] T047 [US1] Register auth routes in backend/cmd/server/main.go (/api/v1/auth/register, /api/v1/auth/login, /api/v1/auth/refresh)
- [ ] T048 [US1] Create user Pinia store in frontend/src/store/user.js (login, register, token management)

**Checkpoint**: At this point, users can register/login and see onboarding - US1 independently testable

---

## Phase 4: User Story 2 - 多模态数据输入 (Priority: P1)

**Goal**: 用户可通过对话、Excel、截图三种方式录入资产数据,系统返回识别结果

**Independent Test**: 在数据收集界面任选一种输入方式(文本/Excel/图片),提交后看到识别结果

### Integration Tests for User Story 2 (REQUIRED)

- [ ] T049 [P] [US2] Contract test for POST /api/v1/recognition/text in backend/tests/integration/recognition_test.go
- [ ] T050 [P] [US2] Contract test for POST /api/v1/recognition/excel in backend/tests/integration/recognition_test.go
- [ ] T051 [P] [US2] Contract test for POST /api/v1/recognition/image in backend/tests/integration/recognition_test.go

### Backend Implementation for User Story 2

- [ ] T052 [P] [US2] Implement POST /recognition/text handler in backend/internal/recognition/handler.go (call Claude API, extract asset info, save UserInput record)
- [ ] T053 [P] [US2] Implement POST /recognition/excel handler in backend/internal/recognition/handler.go (parse Excel with excelize, analyze structure with LLM, extract assets)
- [ ] T054 [P] [US2] Implement POST /recognition/image handler in backend/internal/recognition/handler.go (OCR with Tesseract, fallback to Aliyun OCR, extract asset info)
- [ ] T055 [US2] Register recognition routes in backend/cmd/server/main.go (/api/v1/recognition/text, /api/v1/recognition/excel, /api/v1/recognition/image)
- [ ] T056 [US2] Implement recognition service layer in backend/internal/recognition/service.go (unified asset extraction logic, UserInput + RecognitionResult creation)

### Frontend Implementation for User Story 2

- [ ] T057 [P] [US2] Create DataCollection page component in frontend/src/pages/DataCollection.vue (tabs for text/excel/image input)
- [ ] T058 [P] [US2] Create ChatInput component in frontend/src/components/ChatInput.vue (text input box with submit button)
- [ ] T059 [P] [US2] Create FileUploader component in frontend/src/components/FileUploader.vue (using Element Plus el-upload for Excel/Image)
- [ ] T060 [US2] Implement text recognition API call in frontend/src/api/recognition.js (recognizeText function)
- [ ] T061 [US2] Implement Excel recognition API call in frontend/src/api/recognition.js (recognizeExcel function with file upload)
- [ ] T062 [US2] Implement image recognition API call in frontend/src/api/recognition.js (recognizeImage function with file upload)
- [ ] T063 [US2] Create recognition results display component in frontend/src/components/RecognitionResults.vue (show identified assets in card format)
- [ ] T064 [US2] Create recognition Pinia store in frontend/src/store/recognition.js (submit input, fetch results, loading states)
- [ ] T065 [US2] Integrate DataCollection page into router in frontend/src/router/index.js

**Checkpoint**: At this point, users can submit text/Excel/image and receive recognition results - US2 independently testable

---

## Phase 5: User Story 3 - 数据自动分类与清洗 (Priority: P1)

**Goal**: 系统自动对识别的资产进行分类(股票/基金/存款等)并标注流动性、风险等级

**Independent Test**: 输入"易方达蓝筹基金3万元",验证系统自动归类为"权益类基金",流动性"中等",风险"高"

### Backend Implementation for User Story 3

- [ ] T066 [P] [US3] Implement asset classification logic in backend/internal/recognition/classifier.go (rule-based + LLM-assisted classification)
- [ ] T067 [P] [US3] Implement liquidity calculation logic in backend/internal/recognition/classifier.go (based on asset type: CASH=HIGH, STOCK=HIGH, FUND=MEDIUM, REAL_ESTATE=VERY_LOW)
- [ ] T068 [P] [US3] Implement risk level calculation logic in backend/internal/recognition/classifier.go (CASH=NO_RISK, BOND=LOW, EQUITY=HIGH)
- [ ] T069 [US3] Enhance recognition service to apply classifier in backend/internal/recognition/service.go (enrich RecognitionResult with category, liquidity, risk_level)
- [ ] T070 [US3] Implement category matching logic in backend/internal/recognition/classifier.go (map text like "易方达蓝筹" to category_id for "权益类基金")

### Integration Tests for User Story 3 (REQUIRED)

- [ ] T071 [P] [US3] Contract test for GET /api/v1/categories in backend/tests/integration/category_test.go

### API Implementation for User Story 3

- [ ] T072 [US3] Implement GET /categories handler in backend/internal/asset/category_handler.go (return category tree)
- [ ] T073 [US3] Register category routes in backend/cmd/server/main.go (/api/v1/categories)

### Frontend Implementation for User Story 3

- [ ] T074 [P] [US3] Enhance RecognitionResults component to display category, liquidity, risk_level in frontend/src/components/RecognitionResults.vue
- [ ] T075 [P] [US3] Create CategoryBadge component in frontend/src/components/CategoryBadge.vue (color-coded badges for asset types)
- [ ] T076 [US3] Fetch categories from API in frontend/src/api/categories.js (getCategories function)
- [ ] T077 [US3] Create category Pinia store in frontend/src/store/category.js (cache category tree)

**Checkpoint**: At this point, recognition results include auto-classification with liquidity/risk - US3 independently testable

---

## Phase 6: User Story 4 - 识别结果人工确认 (Priority: P2)

**Goal**: 用户可以确认或修改识别结果,确认后创建正式资产记录

**Independent Test**: 识别结果展示卡片→点击"修改"→编辑金额→点击"确认"→资产保存成功

### Integration Tests for User Story 4 (REQUIRED)

- [ ] T078 [P] [US4] Contract test for POST /api/v1/recognition/{id}/confirm in backend/tests/integration/recognition_test.go
- [ ] T079 [P] [US4] Contract test for POST /api/v1/assets in backend/tests/integration/asset_test.go
- [ ] T080 [P] [US4] Contract test for GET /api/v1/assets in backend/tests/integration/asset_test.go
- [ ] T081 [P] [US4] Contract test for PUT /api/v1/assets/{id} in backend/tests/integration/asset_test.go

### Backend Implementation for User Story 4

- [ ] T082 [P] [US4] Implement asset repository in backend/internal/asset/repository.go (Create, List, GetByID, Update, Delete with encryption)
- [ ] T083 [P] [US4] Implement asset service layer in backend/internal/asset/service.go (business logic, validation, audit logging)
- [ ] T084 [US4] Implement POST /recognition/{id}/confirm handler in backend/internal/recognition/handler.go (mark RecognitionResult as confirmed, create Asset records)
- [ ] T085 [US4] Implement POST /assets handler in backend/internal/asset/handler.go (create asset with encryption)
- [ ] T086 [US4] Implement GET /assets handler in backend/internal/asset/handler.go (list assets with filters, decrypt sensitive fields)
- [ ] T087 [US4] Implement GET /assets/{id} handler in backend/internal/asset/handler.go (get single asset, decrypt)
- [ ] T088 [US4] Implement PUT /assets/{id} handler in backend/internal/asset/handler.go (update asset, re-encrypt)
- [ ] T089 [US4] Register asset routes in backend/cmd/server/main.go (/api/v1/assets, /api/v1/assets/{id})

### Frontend Implementation for User Story 4

- [ ] T090 [P] [US4] Enhance RecognitionResults component with "确认"/"修改" buttons in frontend/src/components/RecognitionResults.vue
- [ ] T091 [P] [US4] Create AssetEditDialog component in frontend/src/components/AssetEditDialog.vue (Element Plus dialog for editing asset fields)
- [ ] T092 [US4] Implement confirm recognition API call in frontend/src/api/recognition.js (confirmRecognition function)
- [ ] T093 [US4] Implement asset CRUD API calls in frontend/src/api/assets.js (createAsset, getAssets, getAsset, updateAsset, deleteAsset)
- [ ] T094 [US4] Create asset Pinia store in frontend/src/store/asset.js (manage asset list, CRUD operations)
- [ ] T095 [US4] Handle confirmation workflow in DataCollection page: confirm → create assets → navigate to overview in frontend/src/pages/DataCollection.vue

**Checkpoint**: At this point, users can confirm/edit recognition results and create asset records - US4 independently testable

---

## Phase 7: User Story 5 - 资产总览实时反馈 (Priority: P2)

**Goal**: 用户确认资产后,资产总览(按币种小计)和饼图实时更新

**Independent Test**: 确认一条资产→资产总览显示币种小计更新→饼图更新分类占比

### Integration Tests for User Story 5 (REQUIRED)

- [ ] T096 [P] [US5] Contract test for GET /api/v1/statistics/overview in backend/tests/integration/statistics_test.go
- [ ] T097 [P] [US5] Contract test for GET /api/v1/statistics/distribution in backend/tests/integration/statistics_test.go

### Backend Implementation for User Story 5

- [ ] T098 [P] [US5] Implement statistics service in backend/internal/asset/statistics_service.go (calculate currency summaries, category distribution)
- [ ] T099 [US5] Implement GET /statistics/overview handler in backend/internal/asset/statistics_handler.go (aggregate by currency with total_assets, total_liabilities, net_worth)
- [ ] T100 [US5] Implement GET /statistics/distribution handler in backend/internal/asset/statistics_handler.go (aggregate by category with percentage)
- [ ] T101 [US5] Register statistics routes in backend/cmd/server/main.go (/api/v1/statistics/overview, /api/v1/statistics/distribution)

### Frontend Implementation for User Story 5

- [ ] T102 [P] [US5] Create AssetOverview page component in frontend/src/pages/AssetOverview.vue (currency summaries + pie chart + asset list)
- [ ] T103 [P] [US5] Create CurrencySummaryCard component in frontend/src/components/CurrencySummaryCard.vue (display CNY: ¥530,000 | USD: $5,000)
- [ ] T104 [P] [US5] Create PieChart component in frontend/src/components/PieChart.vue (using vue-echarts, clickable slices to drill down)
- [ ] T105 [P] [US5] Create AssetListTable component in frontend/src/components/AssetListTable.vue (Element Plus table with category filters)
- [ ] T106 [US5] Implement statistics API calls in frontend/src/api/statistics.js (getOverview, getDistribution)
- [ ] T107 [US5] Create statistics Pinia store in frontend/src/store/statistics.js (fetch overview, fetch distribution, auto-refresh)
- [ ] T108 [US5] Integrate AssetOverview page into router in frontend/src/router/index.js (set as home page after login)
- [ ] T109 [US5] Implement auto-refresh logic in asset store: after confirm/create/update → refetch statistics in frontend/src/store/asset.js

**Checkpoint**: All user stories now complete and independently functional - full MVP ready

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: 优化、错误处理、边缘情况处理、文档

- [ ] T110 [P] Add error handling for "图片模糊OCR识别失败" in backend/internal/recognition/ocr_client.go (return user-friendly error message)
- [ ] T111 [P] Add error handling for "Excel格式复杂无法解析" in backend/internal/recognition/excel_parser.go (prompt user to upload standard format)
- [ ] T112 [P] Add duplicate asset detection logic in backend/internal/asset/service.go (check similar name + amount before create)
- [ ] T113 [P] Implement rate limiting middleware for AI endpoints in backend/internal/auth/middleware.go (prevent abuse)
- [ ] T114 [P] Add loading states and skeleton screens in frontend components
- [ ] T115 [P] Add toast notifications for success/error feedback using Element Plus in frontend/src/utils/notification.js
- [ ] T116 [P] Implement responsive design for mobile H5 in frontend/src/pages/ (media queries or Vant UI for mobile)
- [ ] T117 [P] Generate Swagger UI from OpenAPI spec in backend/ (integrate swaggo/gin-swagger)
- [ ] T118 [P] Update README.md with setup instructions, API documentation link, architecture diagram
- [ ] T119 [P] Create CHANGELOG.md documenting v1.0.0 MVP release
- [ ] T120 Run full integration test suite: backend tests/integration/*_test.go
- [ ] T121 Run frontend E2E test for complete user journey: onboarding → data input → confirm → overview (optional, if E2E framework like Cypress setup)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-7)**: All depend on Foundational phase completion
  - User stories can proceed in parallel after Phase 2 (if team capacity allows)
  - Or sequentially in priority order: US1 → US2 → US3 → US4 → US5
- **Polish (Phase 8)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 3 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories, but logically enhances US2
- **User Story 4 (P2)**: Depends on US2 (需要识别结果才能确认) and US3 (确认时显示分类信息)
- **User Story 5 (P2)**: Depends on US4 (需要已确认的资产数据才能统计)

### Within Each User Story

- Tests (REQUIRED for API contracts) SHOULD be written FIRST before implementation
- Backend models/repositories before services
- Backend services before handlers
- Frontend API clients before store
- Frontend store before components
- Components before page integration

### Parallel Opportunities

- **Setup (Phase 1)**: Tasks T003-T008 can run in parallel
- **Foundational (Phase 2)**:
  - Database models T009-T015 can run in parallel
  - T024-T028 (config, logger, AI services) can run in parallel
  - T029-T033 (frontend foundation) can run in parallel
- **Within User Stories**:
  - Integration tests marked [P] can run in parallel
  - Backend handlers marked [P] can run in parallel (different files)
  - Frontend components marked [P] can run in parallel
- **Between User Stories**: US1, US2, US3 can be developed in parallel by different team members after Phase 2

---

## Parallel Example: Foundational Phase

```bash
# Launch database model tasks in parallel:
Task T009: Define User model
Task T010: Define Asset model
Task T011: Define AssetCategory model
Task T012: Define UserInput model
Task T013: Define RecognitionResult model

# Launch AI service tasks in parallel:
Task T026: Implement Claude API client
Task T027: Implement Tesseract OCR wrapper
Task T028: Implement Excel parser
```

---

## Implementation Strategy

### MVP First (User Stories 1-3 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (onboarding)
4. Complete Phase 4: User Story 2 (multi-modal input)
5. Complete Phase 5: User Story 3 (auto-classification)
6. **STOP and VALIDATE**: Test US1-3 independently - this is minimal viable product
7. Deploy/demo if ready

### Incremental Delivery (Add US4-5)

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (onboarding works)
3. Add User Story 2 → Test independently → Deploy/Demo (data input works)
4. Add User Story 3 → Test independently → Deploy/Demo (classification works, MVP!)
5. Add User Story 4 → Test independently → Deploy/Demo (confirmation works)
6. Add User Story 5 → Test independently → Deploy/Demo (visualization works, full feature!)
7. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (onboarding)
   - Developer B: User Story 2 (multi-modal input) + User Story 3 (classification)
   - Developer C: User Story 4 (confirmation) [starts after B finishes US2]
   - Developer D: User Story 5 (visualization) [starts after C finishes US4]
3. Stories integrate through shared API contracts

---

## Notes

- **[P] marker**: Tasks in different files with no dependencies on incomplete work
- **[Story] label**: Maps task to specific user story for traceability (US1-US5)
- Each user story is independently testable and deployable
- Integration tests (REQUIRED per宪法) verify API contracts
- Single unit tests (OPTIONAL) for complex business logic (encryption, classification)
- Commit after each completed task or logical group
- Stop at any checkpoint to validate story independently
- **MVP = US1 + US2 + US3** (onboarding + input + classification)
- **Full Feature = US1-5** (adds confirmation + visualization)
- Avoid: vague tasks, file conflicts, cross-story hard dependencies

---

## Task Summary

**Total Tasks**: 121
**Setup Tasks**: 8 (T001-T008)
**Foundational Tasks**: 27 (T009-T035)
**User Story 1 Tasks**: 13 (T036-T048)
**User Story 2 Tasks**: 17 (T049-T065)
**User Story 3 Tasks**: 12 (T066-T077)
**User Story 4 Tasks**: 17 (T078-T095)
**User Story 5 Tasks**: 14 (T096-T109)
**Polish Tasks**: 12 (T110-T121)

**Parallel Opportunities**: 45+ tasks marked [P]
**Integration Tests**: 14 tasks (REQUIRED per宪法)
**Independent Test Criteria**: Defined for each user story phase

**Suggested MVP Scope**: Phase 1 + Phase 2 + Phase 3 + Phase 4 + Phase 5 (US1-3)
**Estimated MVP Task Count**: 8 + 27 + 13 + 17 + 12 = 77 tasks

---

**Ready to implement**: Each task specifies exact file path and clear acceptance criteria. Start with Phase 1, complete Phase 2, then implement user stories in priority order or parallel if team capacity allows.
