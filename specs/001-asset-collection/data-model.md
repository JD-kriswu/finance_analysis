# Data Model: 多模态资产数据收集与整理

**Date**: 2025-12-27
**Purpose**: 定义系统核心实体、字段、关系与约束

## Entity Relationship Overview

```
User (用户)
  ├── 1:N → Asset (资产)
  ├── 1:N → UserInput (用户输入记录)
  └── 1:N → AuditLog (审计日志)

Asset (资产)
  ├── N:1 → AssetCategory (资产分类)
  ├── 1:1 → RecognitionResult (识别结果,可选)
  └── N:1 → Currency (货币)

AssetCategory (资产分类)
  └── Self-referencing (支持多级分类)

UserInput (用户输入)
  └── 1:1 → RecognitionResult (识别结果)
```

---

## Core Entities

### 1. User (用户)

**Purpose**: 管理用户账户与认证信息

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 用户唯一标识 |
| username | String(50) | UNIQUE, NOT NULL | 用户名 |
| password_hash | String(128) | NOT NULL | bcrypt哈希后的密码 |
| email | String(100) | UNIQUE, NULLABLE | 邮箱(可选) |
| encryption_key_hash | String(64) | NOT NULL | 用户数据加密密钥的Hash(用于验证) |
| created_at | Timestamp | NOT NULL | 创建时间 |
| updated_at | Timestamp | NOT NULL | 更新时间 |
| last_login_at | Timestamp | NULLABLE | 最后登录时间 |
| is_active | Boolean | DEFAULT TRUE | 账户是否激活 |

**索引**:
- `idx_users_username` (username)
- `idx_users_email` (email)

**安全性**:
- `password_hash`: 使用bcrypt算法(cost=12)
- `encryption_key_hash`: 用于验证用户主密钥完整性,不存储明文密钥

**验证规则**:
- username: 3-50字符,字母数字下划线
- email: 标准邮箱格式(RFC 5322)
- password: 最少8位,包含大小写字母+数字

---

### 2. Asset (资产)

**Purpose**: 存储用户的资产与负债信息

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 资产唯一标识 |
| user_id | UUID | FK, NOT NULL | 所属用户 |
| name | String(200) | NOT NULL | 资产名称(加密存储) |
| name_encrypted | Boolean | DEFAULT TRUE | 标记name是否加密 |
| asset_type | Enum | NOT NULL | 资产类型(见下表) |
| category_id | UUID | FK, NOT NULL | 所属分类 |
| amount | Decimal(20,2) | NOT NULL | 金额(加密存储) |
| amount_encrypted | Boolean | DEFAULT TRUE | 标记amount是否加密 |
| currency | String(3) | NOT NULL | 货币代码(ISO 4217,如CNY/USD) |
| liquidity | Enum | NOT NULL | 流动性(HIGH/MEDIUM/LOW/VERY_LOW) |
| risk_level | Enum | NOT NULL | 风险等级(NO_RISK/LOW/MEDIUM/HIGH) |
| institution | String(100) | NULLABLE | 所属机构(如"招商银行") |
| account_number_hint | String(20) | NULLABLE | 账号后4位(用于区分,不加密) |
| notes | Text | NULLABLE | 备注(加密存储) |
| recognition_result_id | UUID | FK, NULLABLE | 关联的识别结果ID |
| created_at | Timestamp | NOT NULL | 创建时间 |
| updated_at | Timestamp | NOT NULL | 更新时间 |
| is_liability | Boolean | DEFAULT FALSE | 是否为负债 |
| is_deleted | Boolean | DEFAULT FALSE | 软删除标记 |

**asset_type枚举值**:
- `CASH` - 现金及活期存款
- `FIXED_DEPOSIT` - 定期存款
- `MONEY_MARKET_FUND` - 货币基金
- `EQUITY_FUND` - 权益类基金
- `BOND_FUND` - 债券基金
- `STOCK` - 股票
- `BOND` - 债券
- `REAL_ESTATE` - 不动产
- `INSURANCE` - 保险产品
- `CRYPTO` - 加密货币
- `OTHER` - 其他资产
- `CREDIT_DEBT` - 信用卡/消费贷
- `MORTGAGE` - 房贷
- `OTHER_DEBT` - 其他负债

**索引**:
- `idx_assets_user_id` (user_id)
- `idx_assets_category_id` (category_id)
- `idx_assets_currency` (currency)
- `idx_assets_created_at` (created_at DESC)

**加密字段**: `name`, `amount`, `notes`使用AES-256-GCM加密,密钥派生自用户主密钥。

**验证规则**:
- amount: 必须>0(负债由is_liability标记,金额仍为正数)
- currency: 必须符合ISO 4217标准
- liquidity: HIGH(T+0), MEDIUM(T+1-T+7), LOW(T+8-T+30), VERY_LOW(>T+30或不可变现)

---

### 3. AssetCategory (资产分类)

**Purpose**: 支持多级资产分类体系

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 分类唯一标识 |
| name | String(50) | NOT NULL | 分类名称 |
| parent_id | UUID | FK, NULLABLE | 父分类ID(NULL表示顶级分类) |
| level | Integer | NOT NULL | 层级(1=顶级,2=二级...) |
| display_order | Integer | DEFAULT 0 | 显示顺序 |
| icon | String(50) | NULLABLE | 图标名称(前端渲染用) |
| color | String(7) | NULLABLE | 显示颜色(Hex,如#FF5733) |
| is_system | Boolean | DEFAULT TRUE | 是否系统预定义(不可删除) |
| created_at | Timestamp | NOT NULL | 创建时间 |

**预定义分类层级**:
```
1. 现金与等价物 (CASH_EQUIVALENT)
   ├── 1.1 现金 (CASH)
   ├── 1.2 活期存款 (SAVINGS)
   └── 1.3 货币基金 (MONEY_MARKET)

2. 固定收益 (FIXED_INCOME)
   ├── 2.1 定期存款 (FIXED_DEPOSIT)
   └── 2.2 债券 (BOND)

3. 权益类 (EQUITY)
   ├── 3.1 股票 (STOCK)
   ├── 3.2 股票型基金 (EQUITY_FUND)
   └── 3.3 混合型基金 (HYBRID_FUND)

4. 不动产 (REAL_ESTATE)
   ├── 4.1 住宅 (RESIDENTIAL)
   └── 4.2 商业地产 (COMMERCIAL)

5. 负债 (LIABILITY)
   ├── 5.1 短期负债 (SHORT_TERM_DEBT)
   └── 5.2 长期负债 (LONG_TERM_DEBT)
```

**索引**:
- `idx_category_parent_id` (parent_id)
- `idx_category_level` (level)

**验证规则**:
- 最多支持3级分类
- 用户自定义分类(is_system=FALSE)不能作为顶级分类

---

### 4. UserInput (用户输入记录)

**Purpose**: 记录用户原始输入,用于追溯与审计

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 输入记录唯一标识 |
| user_id | UUID | FK, NOT NULL | 所属用户 |
| input_type | Enum | NOT NULL | 输入类型(TEXT/EXCEL/IMAGE) |
| raw_content | Text/Bytea | NOT NULL | 原始内容(文本直接存储,文件存储路径或Base64) |
| file_name | String(255) | NULLABLE | 原始文件名(如果是文件上传) |
| file_size | Integer | NULLABLE | 文件大小(字节) |
| processing_status | Enum | NOT NULL | 处理状态(PENDING/PROCESSING/SUCCESS/FAILED) |
| error_message | Text | NULLABLE | 错误信息(如果失败) |
| created_at | Timestamp | NOT NULL | 创建时间 |
| processed_at | Timestamp | NULLABLE | 处理完成时间 |

**input_type枚举值**:
- `TEXT` - 对话输入
- `EXCEL` - Excel文件
- `IMAGE` - 截图

**processing_status枚举值**:
- `PENDING` - 等待处理
- `PROCESSING` - 处理中
- `SUCCESS` - 处理成功
- `FAILED` - 处理失败

**索引**:
- `idx_input_user_id` (user_id)
- `idx_input_status` (processing_status)
- `idx_input_created_at` (created_at DESC)

**存储策略**:
- 文本输入: 直接存储在`raw_content`
- 文件: 存储在对象存储(如阿里云OSS)或本地文件系统,`raw_content`存储路径

---

### 5. RecognitionResult (识别结果)

**Purpose**: 存储AI识别的结构化结果,用于用户确认

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 识别结果唯一标识 |
| user_input_id | UUID | FK, NOT NULL | 关联的用户输入 |
| recognized_data | JSONB | NOT NULL | 识别的结构化数据 |
| confidence_score | Decimal(3,2) | NULLABLE | 置信度(0.00-1.00) |
| model_version | String(50) | NOT NULL | 使用的模型版本(如"claude-3.5-sonnet") |
| is_confirmed | Boolean | DEFAULT FALSE | 用户是否已确认 |
| confirmed_at | Timestamp | NULLABLE | 确认时间 |
| user_modifications | JSONB | NULLABLE | 用户修改的字段记录 |
| created_at | Timestamp | NOT NULL | 创建时间 |

**recognized_data示例**:
```json
{
  "assets": [
    {
      "name": "招商银行活期存款",
      "amount": 500000.00,
      "currency": "CNY",
      "asset_type": "CASH",
      "institution": "招商银行",
      "inferred_category": "现金与等价物",
      "liquidity": "HIGH",
      "risk_level": "NO_RISK"
    }
  ]
}
```

**索引**:
- `idx_recognition_input_id` (user_input_id)
- `idx_recognition_confirmed` (is_confirmed)

**验证规则**:
- recognized_data必须符合预定义JSON Schema
- confidence_score范围0.00-1.00

---

### 6. Currency (货币)

**Purpose**: 存储支持的货币类型与元数据

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| code | String(3) | PK, NOT NULL | ISO 4217货币代码(如CNY) |
| name_zh | String(50) | NOT NULL | 中文名称(如"人民币") |
| name_en | String(50) | NOT NULL | 英文名称(如"Chinese Yuan") |
| symbol | String(10) | NOT NULL | 货币符号(如"¥") |
| decimal_places | Integer | DEFAULT 2 | 小数位数 |
| is_active | Boolean | DEFAULT TRUE | 是否启用 |

**预置数据**:
```
CNY | 人民币 | Chinese Yuan | ¥ | 2
USD | 美元 | US Dollar | $ | 2
EUR | 欧元 | Euro | € | 2
HKD | 港币 | Hong Kong Dollar | HK$ | 2
JPY | 日元 | Japanese Yen | ¥ | 0
GBP | 英镑 | British Pound | £ | 2
```

---

### 7. AuditLog (审计日志)

**Purpose**: 记录敏感操作,满足安全合规要求

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PK, NOT NULL | 日志唯一标识 |
| user_id | UUID | FK, NOT NULL | 操作用户 |
| action | Enum | NOT NULL | 操作类型(见下表) |
| resource_type | String(50) | NOT NULL | 资源类型(如"Asset") |
| resource_id | UUID | NULLABLE | 资源ID |
| ip_address | String(45) | NULLABLE | 客户端IP(支持IPv6) |
| user_agent | String(255) | NULLABLE | 浏览器User-Agent |
| request_id | UUID | NULLABLE | 请求追踪ID |
| details | JSONB | NULLABLE | 操作详情(不包含敏感数据) |
| created_at | Timestamp | NOT NULL | 操作时间 |

**action枚举值**:
- `CREATE` - 创建资产
- `UPDATE` - 更新资产
- `DELETE` - 删除资产
- `VIEW` - 查看敏感数据
- `EXPORT` - 导出数据
- `LOGIN` - 登录
- `LOGOUT` - 登出

**索引**:
- `idx_audit_user_id` (user_id)
- `idx_audit_action` (action)
- `idx_audit_created_at` (created_at DESC)

**保留策略**: 审计日志保留365天,超期归档至冷存储。

---

## Database Schema (SQL DDL)

### PostgreSQL Schema

```sql
-- 启用UUID扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 用户表
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(128) NOT NULL,
    email VARCHAR(100) UNIQUE,
    encryption_key_hash VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_login_at TIMESTAMP,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- 货币表
CREATE TABLE currencies (
    code VARCHAR(3) PRIMARY KEY,
    name_zh VARCHAR(50) NOT NULL,
    name_en VARCHAR(50) NOT NULL,
    symbol VARCHAR(10) NOT NULL,
    decimal_places INTEGER NOT NULL DEFAULT 2,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

-- 资产分类表
CREATE TABLE asset_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) NOT NULL,
    parent_id UUID REFERENCES asset_categories(id),
    level INTEGER NOT NULL,
    display_order INTEGER DEFAULT 0,
    icon VARCHAR(50),
    color VARCHAR(7),
    is_system BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_category_parent_id ON asset_categories(parent_id);
CREATE INDEX idx_category_level ON asset_categories(level);

-- 用户输入表
CREATE TABLE user_inputs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    input_type VARCHAR(20) NOT NULL CHECK (input_type IN ('TEXT', 'EXCEL', 'IMAGE')),
    raw_content TEXT NOT NULL,
    file_name VARCHAR(255),
    file_size INTEGER,
    processing_status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (processing_status IN ('PENDING', 'PROCESSING', 'SUCCESS', 'FAILED')),
    error_message TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMP
);

CREATE INDEX idx_input_user_id ON user_inputs(user_id);
CREATE INDEX idx_input_status ON user_inputs(processing_status);
CREATE INDEX idx_input_created_at ON user_inputs(created_at DESC);

-- 识别结果表
CREATE TABLE recognition_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_input_id UUID NOT NULL REFERENCES user_inputs(id),
    recognized_data JSONB NOT NULL,
    confidence_score DECIMAL(3,2) CHECK (confidence_score >= 0 AND confidence_score <= 1),
    model_version VARCHAR(50) NOT NULL,
    is_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    confirmed_at TIMESTAMP,
    user_modifications JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_recognition_input_id ON recognition_results(user_input_id);
CREATE INDEX idx_recognition_confirmed ON recognition_results(is_confirmed);

-- 资产表
CREATE TABLE assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    name VARCHAR(200) NOT NULL,
    name_encrypted BOOLEAN NOT NULL DEFAULT TRUE,
    asset_type VARCHAR(30) NOT NULL,
    category_id UUID NOT NULL REFERENCES asset_categories(id),
    amount DECIMAL(20,2) NOT NULL,
    amount_encrypted BOOLEAN NOT NULL DEFAULT TRUE,
    currency VARCHAR(3) NOT NULL REFERENCES currencies(code),
    liquidity VARCHAR(20) NOT NULL CHECK (liquidity IN ('HIGH', 'MEDIUM', 'LOW', 'VERY_LOW')),
    risk_level VARCHAR(20) NOT NULL CHECK (risk_level IN ('NO_RISK', 'LOW', 'MEDIUM', 'HIGH')),
    institution VARCHAR(100),
    account_number_hint VARCHAR(20),
    notes TEXT,
    recognition_result_id UUID REFERENCES recognition_results(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    is_liability BOOLEAN NOT NULL DEFAULT FALSE,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_assets_user_id ON assets(user_id);
CREATE INDEX idx_assets_category_id ON assets(category_id);
CREATE INDEX idx_assets_currency ON assets(currency);
CREATE INDEX idx_assets_created_at ON assets(created_at DESC);

-- 审计日志表
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    action VARCHAR(20) NOT NULL CHECK (action IN ('CREATE', 'UPDATE', 'DELETE', 'VIEW', 'EXPORT', 'LOGIN', 'LOGOUT')),
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    ip_address VARCHAR(45),
    user_agent VARCHAR(255),
    request_id UUID,
    details JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
CREATE INDEX idx_audit_created_at ON audit_logs(created_at DESC);

-- 更新时间触发器
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_assets_updated_at BEFORE UPDATE ON assets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

---

## Data Migration Strategy

### Phase 1: MVP (SQLite)
- 使用GORM AutoMigrate自动创建表结构
- 初始化预置数据(currencies, asset_categories)
- 单用户本地部署

### Phase 2: Production (PostgreSQL)
- 使用`golang-migrate`工具管理迁移脚本
- 从SQLite导出数据,转换后导入PostgreSQL
- 加密字段重新加密(使用新的云KMS密钥)

### Phase 3: Scaling
- 分区策略: `assets`表按`user_id`哈希分区
- 归档策略: `audit_logs`按时间范围分区,旧数据归档

---

## Security Considerations

### 加密字段处理流程

```go
// 伪代码:加密流程
func EncryptAsset(asset *Asset, userKey []byte) error {
    // 1. 派生字段级加密密钥
    fieldKey := DeriveKey(userKey, asset.ID)

    // 2. 加密敏感字段
    asset.Name = AESEncrypt(asset.Name, fieldKey)
    asset.Amount = AESEncrypt(FormatAmount(asset.Amount), fieldKey)
    asset.Notes = AESEncrypt(asset.Notes, fieldKey)

    // 3. 标记已加密
    asset.NameEncrypted = true
    asset.AmountEncrypted = true

    return nil
}

// 解密流程
func DecryptAsset(asset *Asset, userKey []byte) error {
    if !asset.NameEncrypted {
        return nil // 未加密,跳过
    }

    fieldKey := DeriveKey(userKey, asset.ID)
    asset.Name = AESDecrypt(asset.Name, fieldKey)
    asset.Amount = ParseAmount(AESDecrypt(asset.Amount, fieldKey))
    asset.Notes = AESDecrypt(asset.Notes, fieldKey)

    return nil
}
```

### 审计日志脱敏规则

```json
// 正确示例:不记录敏感数据
{
  "action": "CREATE",
  "resource_type": "Asset",
  "resource_id": "uuid",
  "details": {
    "asset_type": "CASH",
    "currency": "CNY",
    "category_changed": false
  }
}

// 错误示例:禁止记录
{
  "details": {
    "name": "招商银行存款", // 禁止
    "amount": 500000,      // 禁止
    "account_number": "6214***1234" // 禁止
  }
}
```

---

## Validation Rules Summary

| Entity | Field | Rule |
|--------|-------|------|
| User | username | 3-50字符,字母数字下划线 |
| User | password | ≥8字符,含大小写+数字 |
| Asset | amount | >0 (正数) |
| Asset | currency | 必须存在于currencies表 |
| Asset | liquidity | 枚举值之一 |
| RecognitionResult | confidence_score | 0.00-1.00 |
| AssetCategory | level | 1-3 |

---

## Next Steps

数据模型设计已完成,下一步:
1. 生成OpenAPI契约(`contracts/openapi.yaml`)
2. 编写快速开始指南(`quickstart.md`)
3. 更新agent context文件
