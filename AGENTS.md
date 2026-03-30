# workspace/AGENTS.md — AI Agent 协作指南

本文件定义 AI Agent 在本项目中的工作规范、知识索引和任务分工策略。适用于 Claude Code、Cursor、Copilot Workspace 等 AI 辅助开发工具。

---

## 1. 项目一句话描述

中公教育采集系统：面向教育行业的**内容采集-审核-发布全流程管理平台**，从招考网站自动采集公告 → 人工审核编辑 → 发布 CMS → AI 大模型结构化解析 → 入库 ERP。

---

## 2. 技术栈速查

| 层 | 技术 | 版本 |
|----|------|------|
| 后端 | Go + Gin + GORM + Casbin + Zap + Viper | Go 1.18, Gin 1.7.0, GORM 1.23.4 |
| 前端 | Vue 3 + Vite + Element Plus + Pinia | Vue 3.2.25, Vite 3.0.1, Element Plus 2.2.30 |
| 数据库 | MySQL (主) + MongoDB + Redis | MySQL 5.7+, Redis 6+ |
| 存储 | Aliyun OSS + FTP | — |
| 部署 | Docker + Nginx + Supervisor + K8s | 多环境 |

---

## 3. workspace 目录结构

```
workspace/
├── AGENTS.md                  ← 本文件: AI Agent 协作指南
├── CLAUDE.quick.md            ← 编码规范速查 (~140行)
├── WORK_MANUAL.md             ← 项目工作手册 (~900行)
├── WORK_MANUAL_QUICK.md       ← 工作手册速查 (~130行)
├── backend/                   ← 后端源码 (复制自 server/)
│   ├── CLAUDE.md              ← 后端深度开发指南 (20 章)
│   ├── main.go                ← 入口
│   ├── config.yaml            ← 生产配置
│   ├── global/                ← 全局单例 (GVA_DB, GVA_REDIS, GVA_LOG)
│   ├── api/v1/                ← HTTP Handler (按域名分组)
│   ├── router/                ← Gin 路由注册
│   ├── service/               ← 业务逻辑层
│   ├── model/                 ← GORM 模型 + request/response
│   ├── middleware/            ← JWT, Casbin, CORS, 操作记录
│   └── utils/                 ← 工具函数 (唯一有测试)
├── frontend/                  ← 前端源码 (复制自 web/)
│   ├── CLAUDE.md              ← 前端深度开发指南 (20 章)
│   └── src/
│       ├── api/               ← 31 个 API 文件
│       ├── view/              ← 74 页面视图
│       ├── components/        ← 可复用组件
│       ├── pinia/modules/     ← 状态管理
│       └── utils/             ← 请求封装 (3 个 Axios 实例)
└── docs/                      ← 文档体系
    ├── CLAUDE.md              ← 文档导航 + 项目概览
    ├── schema/                ← 数据库 Schema 文档 (4 文件)
    └── api/                   ← API 接口文档 (5 文件)
```

---

## 4. 知识索引 — 按任务查文档

### 4.1 开发任务

| 任务 | 必读文档 | 补充参考 |
|------|----------|----------|
| 后端新增接口 | `backend/CLAUDE.md` | `docs/api/routes-overview.md` |
| 前端新增页面 | `frontend/CLAUDE.md` | `docs/api/frontend-api-map.md` |
| 新增完整模块 (前后端) | 根 `CLAUDE.md` 第 9 节 | `backend/CLAUDE.md` + `frontend/CLAUDE.md` |
| 修改数据库表结构 | `docs/schema/business-models.md` 或 `system-models.md` | `docs/schema/tables-overview.md` |
| 编写 API 请求/响应 | `docs/schema/request-response.md` | `docs/api/` 对应模块文件 |
| 查某个接口的完整链路 | `docs/api/frontend-api-map.md` → 对应 API 文档 → Handler → Service | — |

### 4.2 调研任务

| 任务 | 查阅文档 |
|------|----------|
| 了解全部 API 路由 | `docs/api/routes-overview.md` (120 条路由) |
| 了解数据库所有表 | `docs/schema/tables-overview.md` (30+ 表) |
| 查前端某个 API 文件调了哪些后端接口 | `docs/api/frontend-api-map.md` (31 文件, ~168 函数) |
| 了解业务流程 | 根 `docs/项目工作手册.md` 第 5 章 |
| 了解部署架构 | 根 `docs/项目工作手册.md` 第 8 章 |

### 4.3 规范查询

| 需求 | 查阅文档 |
|------|----------|
| 快速规范速查 (节省 token) | 根 `CLAUDE.quick.md` (~150 行) |
| 完整编码规范 | 根 `CLAUDE.md` (~750 行) |
| 后端深度规范 | `backend/CLAUDE.md` (20 章) |
| 前端深度规范 | `frontend/CLAUDE.md` (20 章) |

---

## 5. Agent 工作规范

### 5.1 读代码优先原则

> **文档是索引，不是代码替代品。** 执行任何代码修改前，必须先读取实际源文件。

1. 先查文档定位目标文件路径
2. 读取实际源码确认当前实现
3. 理解上下文后再动手修改

### 5.2 四层架构必须遵守

后端采用严格的四层分离，**禁止跨层调用**：

```
Router (路由注册)  →  API Handler (参数绑定/响应)  →  Service (业务逻辑)  →  Model (数据定义)
     ↓                      ↓                           ↓                    ↓
 router/xxx/           api/v1/xxx/                 service/xxx/          model/xxx/
 enter.go              enter.go                    enter.go              request/ response/
```

- Handler **禁止**直接操作数据库，必须调用 Service
- Service 通过 `global.GVA_DB` 操作数据库
- 每层通过 `enter.go` 注册到父级 Group

### 5.3 代码风格强制规则

**后端**：
- 统一响应: `response.OkWithDetailed()` / `response.FailWithMessage()`
- 日志: `global.GVA_LOG.Error("...", zap.Error(err))`，**禁止** `fmt.Println`
- 路由: POST + 动作名 (`/article/publish`)，**不用** RESTful
- 写操作加 `middleware.OperationRecord()`，查询不加
- 业务时间戳用 `int` (Unix 秒)，不用 `time.Time`
- JSON 标签: 系统模型 camelCase，业务模型 snake_case

**前端**：
- 双 script 模式: `<script>name</script>` + `<script setup>`
- API 封装: 每个模块一个 JS 文件，导出纯函数
- 响应处理: `r.data.list || []` null 安全
- 时间: 后端 Unix 秒 × 1000 后格式化
- ESLint: 无分号、单引号、2 空格缩进

### 5.4 新增模块操作清单

**后端 5 步**：
1. `model/xxx/` — GORM 模型 + request/ + response/
2. `service/xxx/` — 业务逻辑 + enter.go → `service/enter.go`
3. `api/v1/xxx/` — Handler + enter.go → `api/v1/enter.go`
4. `router/xxx/` — 路由注册 + enter.go → `router/enter.go`
5. `initialize/router.go` — 接入 PrivateGroup 或 PublicGroup

**前端 3 步**：
1. `src/api/xxx.js` — API 请求函数
2. `src/view/xxx/index.vue` — 页面视图
3. 后台系统菜单管理添加菜单

---

## 6. 任务分解策略

### 6.1 单一职责任务

对于简单、明确的任务，Agent 直接执行：

```
用户: "给文章列表接口增加按公告类型筛选"

Agent 执行:
1. 读 docs/api/business-api.md → 定位 POST /article/list
2. 读 docs/api/frontend-api-map.md → 定位 article.js
3. 读 model/articles/request/ → 确认 ArticleList 结构
4. 修改 request 结构体 (加字段)
5. 修改 service 查询逻辑 (加 Where 条件)
6. 前端搜索表单加筛选项
```

### 6.2 复杂任务分解

对于跨模块的大任务，分解为多个独立子任务并行执行：

```
用户: "新增一个公告模板管理模块"

分解为:
[Agent A - 后端模型]  model/template/ → 表结构 + request/response
[Agent B - 后端逻辑]  service/template/ + api/v1/template/ + router/template/
[Agent C - 前端页面]  api/template.js + view/template/index.vue
[Agent D - 注册接入]  enter.go 链 + initialize/router.go + 菜单配置
```

### 6.3 调研型任务

当需要理解现有实现时，使用 Explore 型 Agent：

```
"分析采集流程中认领到发布的完整数据流"

Agent 路径:
1. docs/api/caiji-api.md → 找 caijiAdopt 接口
2. service/system/ → 读认领逻辑
3. docs/api/business-api.md → 找 publish 接口
4. service/articles/ → 读发布逻辑 (分月表 + CMS 推送)
5. 输出: 完整数据流图
```

---

## 7. 关键路径速查

### 7.1 后端核心文件

| 文件 | 用途 |
|------|------|
| `backend/main.go` | 入口 + 初始化序列 |
| `backend/global/global.go` | 全局单例 (DB/Redis/Log/Config) |
| `backend/initialize/router.go` | 路由注册总入口 |
| `backend/model/common/response/response.go` | 统一响应函数 |
| `backend/model/common/request/common.go` | PageInfo 分页结构 |
| `backend/model/db/structs.go` | 自定义 DB 类型 (JSON/Datetime/BitBool) |
| `backend/middleware/jwt.go` | JWT 认证 |
| `backend/middleware/operation.go` | 操作审计日志 |
| `backend/router/enter.go` | 路由组注册 + ERP 转发 |
| `backend/config.yaml` | 主配置文件 |

### 7.2 前端核心文件

| 文件 | 用途 |
|------|------|
| `frontend/src/main.js` | 入口 |
| `frontend/src/permission.js` | 路由守卫 + 动态路由 |
| `frontend/src/utils/request.js` | 主 Axios 实例 (/api, 带 token) |
| `frontend/src/utils/requestCaiji.js` | 采集微服务 Axios (/caiji) |
| `frontend/src/utils/requestCms.js` | CMS Axios |
| `frontend/src/pinia/modules/user.js` | 用户状态管理 |
| `frontend/src/pinia/modules/router.js` | 动态路由状态 |
| `frontend/src/directive/auth.js` | v-auth 按钮权限指令 |

### 7.3 服务端口

| 服务 | 端口 |
|------|------|
| 后端 API (Gin) | 8888 |
| 前端开发 (Vite) | 8889 |
| 采集微服务 (爬虫) | 8181 |
| MySQL | 3306 |
| Redis | 6379 |
| MongoDB | 27017 |

---

## 8. 数据模型要点

### 8.1 动态分表

文章按月分表，查询时必须指定 year + month：

```go
// 表名: coll_news_2024_03, coll_news_data_2024_03
global.GVA_DB.Table(articles.Article{}.GetTableName(year, month))
```

### 8.2 自定义数据类型 (model/db/structs.go)

| 类型 | 用途 | MySQL 类型 |
|------|------|-----------|
| `db.JSON` | JSON 列 (如附件 URL 数组) | JSON |
| `db.Datetime` | 格式化时间 (yyyy-MM-dd HH:mm:ss) | datetime |
| `db.BitBool` | 布尔值 | bit(1) |
| `db.StringArray` | 字符串数组 | JSON |

### 8.3 基础模型

- **系统模型**: 继承 `GVA_MODEL` (ID, CreatedAt, UpdatedAt, DeletedAt 软删除)
- **业务模型**: 自定义主键 + Unix 时间戳 (`int` 类型)

---

## 9. 外部服务依赖

| 服务 | 地址 | 用途 |
|------|------|------|
| CMS | `cms.offcn.com:88` | 文章发布推送 webhook |
| ERP | `erp.eoffcn.com` | 职位/解析数据入库, Prompt 转发 |
| Mall API | `api.eoffcn.com` | OSS 上传令牌 |
| FTP | `103.10.85.41:1021` | 附件文件存储 |
| Aliyun OSS | — | 文章附件/图片上传 |
| 爬虫微服务 | `:8181` | 数据采集引擎 |

---

## 10. 已知问题与注意事项

### 10.1 代码问题

- **认证中间件已注释**: `initialize/router.go` 中 `//TODO add auth`，开发阶段不强制鉴权
- **Content 模型拼写错误**: `Maxcharperpage` 字段的 tag 是 `gorn:` 而非 `gorm:`
- **Article 模型 GORM tag 格式错误**: `Receive_name` 字段 gorm tag 缺少 `type:` 前缀 (`gorm:"char(60)..."` 应为 `gorm:"type:char(60)..."`)
- **Fenxiao/TimeStat/CountStat 模型无 JSON 标签**: 所有字段缺少 `json:` tag，API 序列化时字段名可能不符合预期
- **大量业务模型未注册 AutoMigrate**: `initialize/gorm.go` 的 `RegisterTables()` 仅注册了系统核心表和文章表，Prompt/Attachment/AnnouncementDetail/Area/Cat 等业务表均未注册
- **AnnouncementDetail 字段不一致**: DB 列名 `update_at` vs JSON `updated_at`
- **PromptExeRecord 无 JSON 标签**: 所有字段缺少 `json:` tag
- **PromptExeRecord.Mouth 拼写错误**: 应为 `Month`
- **article.js 重复 URL**: `uploadArticleAttachment` 和 `getAliToken` 指向同一路由
- **entityAttrs.js 空 URL**: 三个函数的 URL 为空字符串 (占位文件)
- **api.js 孤立路由**: `setAuthApi` 在后端无对应路由注册

### 10.2 Agent 操作注意

- **不要**修改 `config.yaml` 中的数据库连接信息
- **不要**删除或修改 GVA 框架核心文件 (middleware/jwt.go, middleware/casbin.go 等)
- **分月表操作**必须带 year + month 参数，否则会查到错误的表
- **ERP 转发路由**不要修改 URL 路径，它们必须与 ERP 端精确匹配
- **FTP 操作**涉及文件删除时要特别小心，生产环境不可逆

---

## 11. 文档维护规则

| 文档 | 产生方式 | 更新时机 |
|------|----------|----------|
| `AGENTS.md` | AI 生成 | workspace 结构变更时 |
| `backend/CLAUDE.md` | AI 扫描源码生成 | 后端架构/模块变更时 |
| `frontend/CLAUDE.md` | AI 扫描源码生成 | 前端架构/模块变更时 |
| `docs/CLAUDE.md` | AI 生成 | 文档体系变更时 |
| `docs/schema/*.md` | AI 扫描 model/ 生成 | 数据库表结构变更时 |
| `docs/api/*.md` | AI 扫描 router/ + api/ 生成 | API 接口变更时 |

> **所有 AI 生成文档必须经人工审核确认后方可采用。**
