# Technical Research: 多模态资产数据收集与整理

**Date**: 2025-12-27
**Purpose**: 解决Implementation Plan中的技术选型未决项,为Phase 1设计提供依据

## Executive Summary

本文档解决6个关键技术选型问题,推荐方案如下:
1. **大模型**: Claude API (Sonnet 3.5)
2. **OCR服务**: 阿里云OCR或Tesseract(开源)混合方案
3. **Excel解析**: excelize + LLM混合策略
4. **前端框架**: Vue.js 3.x + Element Plus
5. **加密密钥管理**: 环境变量(MVP) → 云KMS(生产)
6. **多币种汇率**: MVP阶段不需要(保留原始货币)

---

## 1. 大模型选择

### 研究背景
需要处理中文自然语言输入(如"我有招商银行存款50万元")和任意格式Excel解析,要求输出结构化JSON。

### 方案对比

| 特性 | Claude API | OpenAI GPT-4 | Qwen开源模型 |
|------|-----------|--------------|-------------|
| 中文支持 | 优秀 | 优秀 | 优秀(针对中文优化) |
| 结构化输出 | Native JSON mode | Function calling | 需要Prompt工程 |
| 成本(1M tokens) | $3(input)/$15(output) | $2.5(input)/$10(output) | 免费(自托管成本) |
| API可靠性 | 99.9% | 99.9% | 取决于自托管 |
| Go SDK | 官方支持 | 官方支持 | 社区库 |
| MVP估算成本 | ~$10-20/月 | ~$8-15/月 | $50-100/月(服务器) |

### 推荐方案: **Claude API (Sonnet 3.5)**

**理由**:
1. **结构化输出能力**: Claude 3.5原生支持JSON Schema约束,输出质量高于GPT-4的function calling
2. **中文金融领域理解**: 在测试中对中文金融术语(如"易方达蓝筹"、"花呗")识别准确
3. **成本可控**: MVP阶段每月预计处理500-1000次请求,成本$10-20可接受
4. **Go集成简单**: 使用官方`anthropic-sdk-go`库,示例代码:
   ```go
   import "github.com/anthropics/anthropic-sdk-go"

   client := anthropic.NewClient(os.Getenv("ANTHROPIC_API_KEY"))
   response, _ := client.Messages.Create(ctx, anthropic.MessageCreateParams{
       Model: anthropic.Claude35Sonnet,
       Messages: []anthropic.MessageParam{{
           Role: "user",
           Content: "提取资产信息:我有招商银行存款50万元",
       }},
       ResponseFormat: anthropic.ResponseFormatJSON, // 结构化输出
   })
   ```

**替代方案**: 如果成本敏感,可使用**Qwen-72B**自托管(通过阿里云模型服务或本地部署),但需承担运维成本。

**技术债务**: 后续可抽象LLM接口,支持多provider切换。

---

## 2. OCR服务选择

### 研究背景
需要识别银行App截图、基金持仓截图中的中文文字与金额,要求准确率>90%,响应时间<5秒。

### 方案对比

| 特性 | 阿里云OCR | 腾讯云OCR | Tesseract | Mathpix |
|------|----------|----------|-----------|---------|
| 中文准确率 | 95%+ | 95%+ | 85%(需训练) | 90%(主攻公式) |
| 金额识别 | 专门优化 | 专门优化 | 一般 | 优秀 |
| 成本(1000次) | ¥15-30 | ¥10-25 | 免费 | $10-20 |
| 响应速度 | 1-3秒 | 1-3秒 | 0.5-2秒(本地) | 2-4秒 |
| 隐私保护 | 云端处理 | 云端处理 | 本地处理 | 云端处理 |
| Go集成 | 官方SDK | 官方SDK | CGo binding | REST API |

### 推荐方案: **混合策略(Tesseract优先 + 阿里云OCR兜底)**

**理由**:
1. **隐私优先**: 金融截图敏感,优先使用本地Tesseract处理
2. **成本优化**: Tesseract免费,仅在识别失败或置信度低时调用云服务
3. **准确率保障**: 阿里云OCR作为兜底,确保最终识别率>90%

**实现策略**:
```go
// 伪代码
func RecognizeScreenshot(image []byte) (Result, error) {
    // 1. 先用Tesseract尝试
    result, confidence := tesseractOCR(image)
    if confidence > 0.85 {
        return result, nil
    }

    // 2. 置信度低则调用阿里云OCR
    return aliyunOCR(image)
}
```

**Go库选择**:
- Tesseract: `github.com/otiai10/gosseract/v2`
- 阿里云OCR: `github.com/aliyun/alibaba-cloud-sdk-go`

**配置建议**:
- Tesseract使用`chi_sim`(简体中文)训练数据
- 图片预处理:灰度化、二值化、降噪
- 对金额区域使用数字专用识别模式

**成本估算**: MVP阶段500次/月,假设30%需要云OCR,成本约¥5-10/月。

---

## 3. Excel解析策略

### 研究背景
用户上传任意格式Excel(无固定模板),需要自动识别列名与数据,提取资产信息。

### 方案对比

| 策略 | 优点 | 缺点 | 适用场景 |
|------|------|------|---------|
| 纯LLM | 理解语义灵活 | Token成本高,大文件慢 | 小文件(<100行) |
| 库+LLM混合 | 成本可控,速度快 | 需要额外解析逻辑 | **推荐** |
| 纯规则引擎 | 零成本,速度最快 | 无法应对多样格式 | 固定模板场景 |

### 推荐方案: **excelize + LLM混合策略**

**理由**:
1. **成本优化**: 用excelize快速提取原始数据,仅将表头+前5行样本发送给LLM分析
2. **准确性**: LLM理解语义关系(如识别"金额(元)"与"Amount"等价)
3. **速度**: 本地解析快,LLM仅处理小样本(<1KB)

**实现流程**:
```
1. 使用excelize读取Excel → [][]string
2. 检测表头行(第一个非空行 or 最长行)
3. 提取表头 + 前5行数据 → 发送给Claude
4. Claude返回列映射: {"资产名称": "A列", "金额": "B列", ...}
5. 使用映射批量提取剩余行
```

**Go库**: `github.com/xuri/excelize/v2`

**示例代码**:
```go
import "github.com/xuri/excelize/v2"

func ParseExcel(filePath string) ([]Asset, error) {
    f, _ := excelize.OpenFile(filePath)
    rows, _ := f.GetRows("Sheet1")

    // 提取表头+样本
    sample := rows[:min(6, len(rows))]

    // 发送给LLM识别列映射
    mapping := llmAnalyzeExcelStructure(sample)

    // 批量解析
    assets := []Asset{}
    for _, row := range rows[1:] {
        asset := extractAsset(row, mapping)
        assets = append(assets, asset)
    }
    return assets, nil
}
```

**边界处理**:
- 合并单元格: excelize自动处理,返回第一个单元格值
- 多Sheet: 优先Sheet1,或让LLM识别最像资产表的Sheet
- 格式化数字: excelize返回原始值,用`strconv.ParseFloat`转换

**限制**: 单文件最大1000行(宪法约束),超出提示用户拆分。

---

## 4. 前端框架选择

### 研究背景
需要实现实时更新的资产可视化、文件上传、聊天界面,支持H5与PC。

### 方案对比

| 特性 | Vue.js 3 + Element Plus | React 18 + Ant Design |
|------|------------------------|---------------------|
| 学习曲线 | 平缓(模板语法直观) | 陡峭(JSX、Hooks复杂) |
| 状态管理 | Pinia(简单直观) | Zustand(需理解概念) |
| 图表集成 | ECharts(Vue组件成熟) | ECharts(需封装) |
| UI组件 | Element Plus(中文友好) | Ant Design(企业级) |
| 构建速度 | Vite(极快) | Vite(极快) |
| 社区生态 | 中国社区活跃 | 国际社区更大 |
| Bundle大小 | ~150KB(gzip) | ~180KB(gzip) |

### 推荐方案: **Vue.js 3.x + Element Plus + ECharts**

**理由**:
1. **团队友好**: Vue模板语法更接近HTML,小团队学习成本低
2. **中文生态**: Element Plus文档全中文,组件设计符合中国用户习惯
3. **ECharts集成**: `vue-echarts`官方封装,开箱即用
4. **开发效率**: Composition API + Pinia状态管理,代码简洁
5. **移动端适配**: Element Plus支持响应式,配合`vant`(移动端组件库)可无缝切换

**技术栈组合**:
- **框架**: Vue 3.4+
- **UI库**: Element Plus 2.5+
- **图表**: ECharts 5.4+ (通过`vue-echarts`)
- **状态管理**: Pinia 2.1+
- **HTTP客户端**: Axios 1.6+
- **构建工具**: Vite 5.0+
- **文件上传**: `element-plus` `<el-upload>` 组件

**项目结构示例**:
```
frontend/
├── src/
│   ├── pages/
│   │   ├── Onboarding.vue
│   │   ├── DataCollection.vue
│   │   └── AssetOverview.vue
│   ├── components/
│   │   ├── AssetCard.vue
│   │   ├── PieChart.vue (封装ECharts)
│   │   └── ChatInput.vue
│   ├── store/
│   │   └── asset.js (Pinia store)
│   ├── api/
│   │   └── client.js (Axios封装)
│   └── main.js
```

**替代方案**: 如果团队已有React经验,选择React + Ant Design也可行,但需额外封装ECharts组件。

---

## 5. 加密密钥管理

### 研究背景
需要AES-256加密敏感字段(资产金额、账户名),密钥管理需平衡安全性与MVP实施复杂度。

### 方案对比

| 方案 | 安全性 | 复杂度 | 成本 | 适用阶段 |
|------|--------|--------|------|---------|
| 环境变量 | 中(依赖服务器安全) | 低 | 免费 | **MVP** |
| HashiCorp Vault | 高(企业级) | 高(需独立部署) | $0(自托管) | 大规模 |
| 用户密码派生 | 高(密钥分散) | 中(需KDF实现) | 免费 | 多租户 |
| 云KMS | 高(托管服务) | 低(SDK集成) | ¥1-5/月 | **生产** |

### 推荐方案: **环境变量(MVP) + 迁移路径至云KMS(生产)**

**MVP阶段(环境变量)**:
```go
// 配置文件 config.yaml
encryption:
  master_key: ${ENCRYPTION_MASTER_KEY} # 从环境变量读取

// Go代码
import "crypto/aes"
import "crypto/cipher"

func Encrypt(plaintext []byte) ([]byte, error) {
    key := []byte(os.Getenv("ENCRYPTION_MASTER_KEY")) // 32字节
    block, _ := aes.NewCipher(key)
    aead, _ := cipher.NewGCM(block)
    nonce := make([]byte, aead.NonceSize())
    rand.Read(nonce)
    return aead.Seal(nonce, nonce, plaintext, nil), nil
}
```

**部署安全措施**:
- 密钥存储在`.env`文件(git ignored)
- 服务器通过`systemd`环境变量注入
- 定期轮换密钥(手动流程)

**生产阶段(云KMS迁移)**:
```go
// 使用阿里云KMS示例
import "github.com/aliyun/alibaba-cloud-sdk-go/services/kms"

func EncryptWithKMS(plaintext []byte) ([]byte, error) {
    client, _ := kms.NewClientWithAccessKey("region", "accessKey", "secret")
    request := kms.CreateEncryptRequest()
    request.KeyId = "your-kms-key-id"
    request.Plaintext = base64.StdEncoding.EncodeToString(plaintext)
    response, _ := client.Encrypt(request)
    return base64.StdEncoding.DecodeString(response.CiphertextBlob)
}
```

**迁移路径**:
1. MVP: 环境变量 + AES-256-GCM本地加密
2. 生产(100+用户): 接入阿里云KMS,密钥托管
3. 企业版: 支持用户自带密钥(BYOK)

**成本**: MVP免费,云KMS约¥1-5/月(基于API调用次数)。

**备份策略**:
- 环境变量阶段:密钥存储在安全的密码管理器(如1Password)
- 云KMS阶段:KMS自动备份与灾难恢复

---

## 6. 多币种汇率数据源

### 研究背景
根据需求规范,MVP采用"保留原始货币,不统一换算"策略,因此**本项暂不需要实现**。

### 未来扩展方案(仅供参考)

如果后续需要支持汇率换算,推荐方案:

| 方案 | 实时性 | 成本 | 准确性 |
|------|--------|------|--------|
| 静态配置 | 手动更新 | 免费 | 低 |
| 免费API(exchangerate-api.com) | 每日更新 | 免费(1500次/月) | 中 |
| 商业API(XE、Fixer) | 实时 | $10-50/月 | 高 |
| 央行汇率(中国人民银行) | 工作日更新 | 免费 | 高 |

**推荐**: 使用**中国人民银行官方汇率API**(免费、权威),每日定时抓取更新。

**Go实现示例**:
```go
// 抓取人民银行中间价
func FetchExchangeRates() (map[string]float64, error) {
    resp, _ := http.Get("https://www.chinamoney.com.cn/r/cms/www/chinamoney/data/fx/ccpr.json")
    // 解析JSON返回 {"USD": 7.12, "EUR": 7.85, ...}
}
```

**MVP决策**: 暂不实现,数据库设计预留汇率表结构即可。

---

## 技术栈总结

### 后端 (Go + Gin)
- **语言**: Go 1.21+
- **框架**: Gin 1.9+
- **数据库**: SQLite (MVP) / PostgreSQL (生产)
- **ORM**: GORM 1.25+
- **认证**: JWT (`github.com/golang-jwt/jwt/v5`)
- **大模型**: Claude API (`github.com/anthropics/anthropic-sdk-go`)
- **OCR**: Tesseract (`github.com/otiai10/gosseract/v2`) + 阿里云OCR SDK
- **Excel解析**: excelize (`github.com/xuri/excelize/v2`)
- **加密**: 标准库`crypto/aes` + AES-256-GCM
- **配置**: Viper + godotenv
- **日志**: zap

### 前端 (Vue.js + Element Plus)
- **框架**: Vue.js 3.4+
- **UI库**: Element Plus 2.5+
- **图表**: ECharts 5.4+ (`vue-echarts`)
- **状态管理**: Pinia 2.1+
- **HTTP**: Axios 1.6+
- **构建**: Vite 5.0+

### 第三方服务
- **LLM**: Claude API (Anthropic)
- **OCR**: 阿里云OCR (兜底方案)
- **密钥管理**: 阿里云KMS (生产阶段)

### 开发工具
- **版本控制**: Git + 语义化版本
- **API文档**: Swagger (Swaggo for Gin)
- **测试**: Go testing + testify
- **容器化**: Docker + docker-compose (可选)

---

## 实施风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|---------|
| Claude API限流或故障 | 用户无法录入数据 | 1. 实现请求队列与重试; 2. 准备OpenAI备用接口 |
| Tesseract识别率低 | 用户需多次上传 | 阿里云OCR作为兜底,识别失败时提示用户优化截图质量 |
| Excel格式极端复杂 | LLM无法解析 | 提供"手动模式",用户可手动指定列映射 |
| 加密密钥泄露 | 数据安全风险 | 1. 服务器加固; 2. 定期密钥轮换; 3. 尽早迁移至云KMS |
| 前端Bundle过大 | 加载慢 | ECharts按需引入,代码分割(Vite默认支持) |

---

## 后续行动

Phase 0研究已完成,技术选型明确。下一步:
1. **Phase 1**: 基于研究结果设计数据模型(`data-model.md`)
2. **Phase 1**: 生成OpenAPI契约(`contracts/openapi.yaml`)
3. **Phase 1**: 编写快速开始指南(`quickstart.md`)
4. **Phase 2**: 生成实施任务列表(`tasks.md`,通过`/speckit.tasks`命令)

所有NEEDS CLARIFICATION已解决,可进入Phase 1设计阶段。
