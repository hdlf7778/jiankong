# 项目工作手册

> 中公教育采集系统 — 内容采集·审核·发布全流程管理平台

---

## 目录

- [第 1 章：项目全景](#第-1-章项目全景)
- [第 2 章：架构解析](#第-2-章架构解析)
- [第 3 章：数据字典](#第-3-章数据字典)
- [第 4 章：API 手册](#第-4-章api-手册)
- [第 5 章：核心业务流程](#第-5-章核心业务流程)
- [第 6 章：开发运维手册](#第-6-章开发运维手册)
- [第 7 章：测试与质量](#第-7-章测试与质量)
- [第 8 章：部署与运维](#第-8-章部署与运维)
- [第 9 章：已知问题与改进建议](#第-9-章已知问题与改进建议)
- [第 10 章：快速参考](#第-10-章快速参考)

---

## 第 1 章：项目全景

> **适合谁读**: 所有团队成员
> **何时读**: 入职第一天

### 1.1 一句话描述

中公教育采集系统是一个面向教育行业的**内容采集-审核-发布全流程管理平台**，从各招考网站自动采集公告信息，经人工审核编辑后发布到 CMS 系统，并通过 AI 大模型对公告内容进行结构化解析入库。

### 1.2 核心业务流程

```
爬虫采集 → 未认领列表 → 编辑认领/分类 → 文章编辑(富文本/附件/公告字段)
  → 发布(写入分月表 + 推送CMS) → AI Prompt解析 → 结构化数据入库ERP
```

### 1.3 核心角色

| 角色 | 职责 | 主要页面 |
|------|------|----------|
| 编辑人员 | 认领采集数据 → 编辑文章 → 发布 | 采集列表、文章编辑 |
| 运营人员 | 创建 Prompt → AI 解析公告 → 审核结果 → 入库 ERP | 提示词管理、数据解析 |
| 超级管理员 | 用户/角色/菜单/API 权限管理 | 超级管理员页面 |
| 采集设置管理员 | 维护分类树、地区、关键词等基础数据 | 采集设置页面 |

### 1.4 技术栈

| 层 | 技术 | 版本 |
|----|------|------|
| 后端 | Go + Gin + GORM + Casbin + Zap + Viper | Go 1.18, Gin 1.7.0, GORM 1.23.4 |
| 前端 | Vue 3 + Vite + Element Plus + Pinia | Vue 3.2.25, Vite 3.0.1, Element Plus 2.2.30 |
| 数据库 | MySQL (阿里云 RDS) + MongoDB + Redis | MySQL 5.7+, Redis 6+ |
| 存储 | 阿里云 OSS + FTP | — |
| 部署 | Docker + Nginx + Supervisor + K8s | 多环境支持 |

### 1.5 外部服务依赖

| 服务 | 地址 | 用途 | 交互方式 |
|------|------|------|----------|
| CMS | `cms.offcn.com:88` | 文章发布后推送 webhook | 同步 HTTP POST |
| ERP | `erp.eoffcn.com` | 职位/解析数据入库, Prompt 路由转发 | 同步 HTTP 转发 |
| Mall API | `api.eoffcn.com` | OSS 上传令牌获取 | HTTP GET |
| FTP | `103.10.85.41:1021` | 附件文件存储 | FTP 协议 |
| 阿里云 OSS | — | 文章内附件/图片上传 | OSS SDK |
| 爬虫微服务 | `:8181` | 数据采集引擎 | HTTP API |

### 1.6 服务端口

| 服务 | 端口 |
|------|------|
| 后端 API (Gin) | 8888 |
| 前端开发 (Vite) | 8889 |
| 采集微服务 (爬虫) | 8181 |
| MySQL | 3306 |
| Redis | 6379 |
| MongoDB | 27017 |

---

## 第 2 章：架构解析

> **适合谁读**: 开发者、架构师
> **何时读**: 理解系统如何运作时

### 2.1 整体架构

```mermaid
graph TB
    subgraph 客户端
        Browser[浏览器]
    end

    subgraph 前端 Vue3+Vite :8889
        SPA[SPA 单页应用]
        Pinia[Pinia 状态管理]
        Axios[Axios HTTP 客户端]
    end

    subgraph Nginx 反向代理
        Static[静态文件服务]
        Proxy[API 代理 /api → :8888]
    end

    subgraph 后端 Go+Gin :8888
        Router[Gin Router]
        MW[中间件: JWT + Casbin + CORS]
        API[API Handler 层]
        Service[Service 业务层]
    end

    subgraph 数据层
        MySQL[(MySQL 主库)]
        MongoDB[(MongoDB)]
        Redis[(Redis)]
    end

    subgraph 外部服务
        CMS[CMS cms.offcn.com:88]
        ERP[ERP erp.eoffcn.com]
        OSS[阿里云 OSS]
        FTP[FTP 附件服务器]
        Spider[爬虫微服务 :8181]
    end

    Browser --> Nginx
    Nginx --> Static
    Nginx --> Proxy
    Proxy --> Router
    Router --> MW --> API --> Service
    Service --> MySQL
    Service --> MongoDB
    Service --> Redis
    Service --> CMS
    Service --> ERP
    Service --> OSS
    Service --> FTP
    Spider --> Redis
    Spider --> MySQL
```

### 2.2 后端四层架构

项目采用严格的四层分离，**禁止跨层调用**：

```
Router (路由注册)  →  API Handler (参数绑定/响应)  →  Service (业务逻辑)  →  Model (数据定义)
     ↓                      ↓                           ↓                    ↓
 router/xxx/           api/v1/xxx/                 service/xxx/          model/xxx/
 enter.go              enter.go                    enter.go              request/ response/
```

- Router 层：注册路由路径、选择是否加审计中间件
- API Handler 层：参数绑定 (`ShouldBindJSON`)、调用 Service、统一响应
- Service 层：通过 `global.GVA_DB` 操作数据库、执行业务逻辑
- Model 层：GORM 结构体、请求/响应结构体定义

**enter.go 模块注册链**：每层子目录的 `enter.go` 注册到父级 `enter.go`，最终汇入 `initialize/router.go`。

### 2.3 认证与鉴权流程

```mermaid
sequenceDiagram
    participant C as 浏览器
    participant N as Nginx
    participant G as Gin Router
    participant J as JWT 中间件
    participant B as Casbin 中间件
    participant H as Handler

    C->>N: POST /api/base/login
    N->>G: POST /base/login (去掉 /api)
    G->>H: BaseApi.Login() [PublicGroup, 无中间件]
    H-->>C: {token, user, expiresAt}

    C->>N: POST /api/article/list (Header: x-token)
    N->>G: POST /article/list
    G->>J: JWT 校验
    J->>B: Casbin RBAC 校验 (role, path, method)
    B->>H: ArticleApi.List() [PrivateGroup]
    H-->>C: {code:0, data:{list, total}}
```

**当前状态**: JWT+Casbin 中间件已在 `initialize/router.go:58-59` 被注释 (`//TODO add auth`)，开发阶段不强制鉴权。**上线前必须恢复。**

### 2.4 数据流向

```mermaid
graph LR
    subgraph 采集阶段
        Spider[爬虫微服务] -->|写入| Redis[(Redis 队列)]
        Spider -->|写入| CaijiDB[(采集库 all_collection_content)]
    end

    subgraph 编辑阶段
        CaijiDB -->|认领| Editor[编辑人员]
        Editor -->|编辑| ArticleDB[(文章库 coll_news_YYYY_MM)]
        Editor -->|上传| FTP[FTP 附件]
        Editor -->|上传| OSS[阿里云 OSS]
    end

    subgraph 发布阶段
        ArticleDB -->|发布| CMS[CMS 系统]
        ArticleDB -->|AI解析| ERP[ERP 系统]
    end
```

### 2.5 关键设计决策

| 决策 | 选择 | 原因 |
|------|------|------|
| 文章按月分表 | `coll_news_YYYY_MM` | 文章量大，按月分散避免单表过大 |
| 统一 POST 方法 | 所有接口用 POST | 项目惯例，简化前端调用 |
| Unix 秒时间戳 | 业务时间用 `int` 存 Unix 秒 | 跨系统兼容，前端 ×1000 转毫秒 |
| 中文错误消息 | `response.FailWithMessage("xxx!", c)` | 面向内部运营人员 |
| 忽略 BindJSON 错误 | `ShouldBindJSON` 不检查 err | 项目惯例，后续手动校验 |
| ERP 透明转发 | 原样代理 HTTP 请求到 ERP | 避免重复实现 ERP 逻辑 |

### 2.6 技术债务概览

| 级别 | 数量 | 示例 |
|------|------|------|
| CRITICAL | 3 | nil WaitGroup panic, log.Fatal 终止进程, panic(undefined err) |
| HIGH | 4 | FTP Login 永远返回 nil, 鉴权被注释, HTTP Client 无超时, WriteTimeout 过短 |
| MEDIUM | 7+ | 无事务保护, 硬编码路径, N+1 查询, fmt.Println 日志 |
| LOW | 5+ | TODO 遗留, 日志规范违规, 拼写错误 |

详见 [第 9 章](#第-9-章已知问题与改进建议)。

---

## 第 3 章：数据字典

> **适合谁读**: 后端开发
> **何时读**: 涉及数据库操作时

### 3.1 表分组总览

#### 系统管理表 (GVA 框架)

| 表名 | 说明 | 主键 | 软删除 |
|------|------|------|--------|
| `sys_users` | 用户表 | ID (uint) | 是 |
| `sys_authorities` | 角色表 | authority_id (string) | 否 |
| `sys_base_menus` | 菜单表 | ID (uint) | 是 |
| `sys_apis` | API 路由表 | ID (uint) | 是 |
| `sys_user_authority` | 用户-角色关联 | — | 否 |
| `sys_authority_menus` | 角色-菜单关联 | — | 否 |
| `casbin_rule` | Casbin 权限规则 | ID | 否 |
| `sys_operation_records` | 操作审计日志 | ID (uint) | 是 |
| `jwt_blacklists` | JWT 黑名单 | ID (uint) | 是 |
| `sys_dictionaries` | 字典表 | ID (uint) | 是 |
| `sys_dictionary_details` | 字典详情表 | ID (uint) | 是 |
| `sys_auto_code_histories` | 代码生成历史 | ID (uint) | 是 |

#### 业务数据表

| 表名 | 说明 | 主键 | 分表策略 |
|------|------|------|----------|
| `coll_news_YYYY_MM` | 文章主表 (按月) | id (mediumint) | 按年月 |
| `coll_news_data_YYYY_MM` | 文章内容表 (按月) | id (mediumint) | 按年月 |
| `fujian` | 附件表 | id (int) | 不分表 |
| `prompt_management` | 提示词管理表 | id (int) | 不分表 |
| `prompt_exe_record` | 提示词执行记录表 | id (int) | 不分表 |
| `announcement_detail` | 公告详情表 | id (int) | 不分表 |
| `all_collection_content` | 采集文章列表表 | id (int) | 不分表 |
| `all_collection_content_data` | 采集文章内容表 | id (int) | 不分表 |

#### 基础数据表

| 表名 | 说明 | 主键 |
|------|------|------|
| `area` | 地区表 (省/市/区三级) | id (int) |
| `type_menu` | 栏目/分类表 (树形) | id (int) |
| `type_job` | 考试类型表 | id (int) |
| `keywordgl` | 关键词表 | id (int) |
| `years` | 年份表 | id (int) |

### 3.2 核心 ER 关系

#### 采集到发布流程

```mermaid
erDiagram
    all_collection_content ||--o{ coll_news : "认领后转入"
    coll_news ||--|| coll_news_data : "1:1 内容分离"
    coll_news ||--o{ fujian : "1:N 附件"
    coll_news }o--|| type_menu : "N:1 分类"
    coll_news }o--|| area : "N:1 地区"

    coll_news {
        int id PK
        string title "标题"
        int catid FK "分类ID"
        int area FK "地区ID"
        int inputtime "发布时间(Unix秒)"
        int status "状态"
        json attachment_url "附件URL列表"
    }

    coll_news_data {
        int id PK
        text content "文章正文HTML"
    }
```

#### 用户权限体系

```mermaid
erDiagram
    sys_users }o--o{ sys_authorities : "多对多"
    sys_authorities }o--o{ sys_base_menus : "多对多"
    sys_authorities ||--o{ casbin_rule : "1:N API权限"

    sys_users {
        uint ID PK
        string userName "用户名"
        string password "密码(bcrypt)"
        string authorityId "默认角色ID"
    }

    sys_authorities {
        string authorityId PK "角色ID"
        string authorityName "角色名"
    }
```

#### Prompt/AI 解析

```mermaid
erDiagram
    prompt_management ||--o{ prompt_exe_record : "1:N 执行记录"
    prompt_exe_record }o--|| coll_news : "关联文章"
    prompt_exe_record }o--o{ announcement_detail : "产出公告详情"

    prompt_management {
        int id PK
        string name "提示词名称"
        text prompt "提示词内容"
        int status "状态: 0草稿/1上线/2下线"
    }

    prompt_exe_record {
        int id PK
        int prompt_id FK "关联提示词"
        int article_id "关联文章"
        int status "执行状态"
        text result "AI返回结果"
    }
```

### 3.3 动态分表规则

文章按月分为两张表：

| 表名模式 | 示例 | 内容 |
|----------|------|------|
| `coll_news_YYYY_MM` | `coll_news_2024_03` | 文章元数据（标题、分类、地区、时间、附件URL等） |
| `coll_news_data_YYYY_MM` | `coll_news_data_2024_03` | 文章正文内容（HTML 富文本） |

**规则**：
- 两表通过 `id` 一一对应（同 ID 同文章）
- 发布时自动写入当前年月的表
- 查询时前端**必须传 year 和 month 参数**
- 跨月查询使用 UNION ALL 拼接

### 3.4 关键字段业务含义

#### 文章状态 (coll_news.status)

| 值 | 含义 | 来源操作 |
|----|------|----------|
| 0 | 草稿 | 新建/编辑 |
| 1 | 已发布 | 发布操作 |

#### 公告类型 (coll_news.ggtype)

| 值 | 含义 |
|----|------|
| 1 | 否 (非公告) |
| 2 | 一般公告 |
| 3 | 重要公告 |

#### 提示词状态 (prompt_management.status)

| 值 | 含义 |
|----|------|
| 0 | 草稿 |
| 1 | 上线 |
| 2 | 下线 |

#### 采集数据生命周期 (all_collection_content)

| 阶段 | 说明 |
|------|------|
| 待认领 | 爬虫写入后默认状态 |
| 已认领 | 编辑认领，锁定编辑权 |
| 已发布 | 文章发布到 coll_news |
| 废弃 | 编辑标记废弃 |
| 备份 | 移入备份区 |

### 3.5 时间戳约定

| 场景 | 存储类型 | 示例 |
|------|----------|------|
| 系统模型 (sys_*) | `time.Time` (GORM 自动管理) | `CreatedAt`, `UpdatedAt` |
| 业务模型 (coll_news) | `int` (Unix 秒) | `inputtime=1710000000` |
| 自定义格式 | `db.Datetime` (string yyyy-MM-dd HH:mm:ss) | `created_at="2024-03-10 12:00:00"` |

### 3.6 自定义 GORM 类型 (model/db/structs.go)

| 类型 | MySQL 类型 | Go 底层 | 用途 |
|------|-----------|---------|------|
| `db.JSON` | JSON | `[]byte` | JSON 列（如附件 URL 数组） |
| `db.Datetime` | datetime | `string` | 格式化时间显示 |
| `db.BitBool` | bit(1) | `bool` | 布尔值 |
| `db.StringArray` | JSON | `[]string` | 字符串数组 |

---

## 第 4 章：API 手册

> **适合谁读**: 全栈开发
> **何时读**: 对接接口时

### 4.1 统一约定

**请求格式**: 几乎全部 `POST`，Content-Type: `application/json`，少量 `GET` 用于详情查询。

**统一响应结构**:
```json
{
    "code": 0,       // 0=成功, 7=失败
    "data": {},      // 响应数据
    "msg": "操作成功" // 提示消息(中文)
}
```

**分页请求**:
```json
{
    "page": 1,
    "pageSize": 10,
    "orderKey": "id",
    "desc": true
}
```

**分页响应**:
```json
{
    "code": 0,
    "data": {
        "list": [],
        "total": 100,
        "page": 1,
        "pageSize": 10
    },
    "msg": "获取成功!"
}
```

**认证**: Header 传 `x-token` (JWT)。公共接口 (`/base/*`, `/init/*`) 无需认证。

### 4.2 API 分组总览

| 路由组 | 前缀 | 接口数 | 审计 | 说明 |
|--------|------|--------|------|------|
| 公共接口 | `/base` | 3 | 否 | 登录、验证码 |
| 用户管理 | `/user` | 10 | 写操作有 | 注册、密码、角色 |
| 角色管理 | `/authority` | 6 | 写操作有 | CRUD + 拷贝 |
| 菜单管理 | `/menu` | 9 | 写操作有 | 菜单树 + 权限 |
| API 管理 | `/api` | 7 | 写操作有 | API 路由管理 |
| Casbin | `/casbin` | 2 | 写操作有 | RBAC 策略 |
| JWT | `/jwt` | 1 | 否 | 登出(黑名单) |
| 系统配置 | `/system` | 4 | 全部有 | 配置读写 |
| 字典 | `/sysDictionary` | 5 | 写操作有 | 键值对管理 |
| 字典详情 | `/sysDictionaryDetail` | 5 | 写操作有 | 字典条目 |
| 操作记录 | `/sysOperationRecord` | 5 | 否 | 审计日志 |
| 自动代码 | `/autoCode` | 10 | 否 | 代码生成 |
| 按钮权限 | `/authorityBtn` | 3 | 否 | 按钮级权限 |
| DB 初始化 | `/init` | 2 | 否 | 首次安装 |
| 文章管理 | `/article` | 10+ | 写操作有 | 核心业务 |
| 附件管理 | `/attachment` | 5+ | 写操作有 | FTP/OSS |
| 提示词 | `/prompt` | 10+ | 写操作有 | AI 解析 |
| 公告详情 | `/announcementDetail` | 5+ | 写操作有 | 解析结果 |
| 采集管理 | `/caiji` | 20+ | 部分有 | 采集全流程 |
| 统计 | `/stat` | 3 | 否 | 数据统计 |

> 详细接口文档参见 `workspace/docs/api/` 目录下的各模块文件。

### 4.3 核心业务接口

#### 文章管理 (/article)

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/article/list` | 文章列表(分页+筛选) | 否 |
| POST | `/article/publish` | 发布文章(写分表+推CMS) | 是 |
| POST | `/article/delete` | 删除文章 | 是 |
| POST | `/article/edit` | 编辑文章 | 是 |
| GET | `/article/getArticleInfo` | 获取文章详情 | 否 |
| POST | `/article/uploadArticleAttachment` | 上传附件到OSS | 是 |
| POST | `/article/analysis` | AI分析文章 | 是 |

**关键参数**: `year` 和 `month` 是列表/详情的必传参数（动态分表）。

#### 采集管理 (/caiji)

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/caiji/getCaijiNodeList` | 采集列表(未认领) | 否 |
| POST | `/caiji/caijiAdopt` | 认领采集数据 | 是 |
| POST | `/caiji/caijiAbandon` | 废弃采集数据 | 是 |
| POST | `/caiji/caijiRecover` | 恢复废弃数据 | 是 |
| POST | `/caiji/getAdoptedList` | 已认领列表 | 否 |
| POST | `/caiji/getAbandonedList` | 废弃列表 | 否 |
| POST | `/caiji/backupList` | 备份列表 | 否 |
| POST | `/caiji/exportNodeList` | 导出采集数据 | 否 |

#### 提示词管理 (/prompt)

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/prompt/list` | 提示词列表 | 否 |
| POST | `/prompt/create` | 创建提示词 | 是 |
| POST | `/prompt/update` | 更新提示词 | 是 |
| POST | `/prompt/delete` | 删除提示词 | 是 |
| POST | `/prompt/execute` | 执行AI解析 | 是 |
| POST | `/prompt/getExeRecords` | 解析记录列表 | 否 |

### 4.4 ERP 转发接口

部分路由透明转发到 ERP 系统 (`erp.eoffcn.com`)，后端不做任何业务处理：

```go
// router/enter.go — ForwardERPRequest()
// 原样代理: 复制 Header + Body → 发到 ERP → 原样返回
```

**注意**: ERP 转发使用 `http.Client{}` 无超时配置，可能导致连接泄漏。

### 4.5 接口注意事项

| 接口 | 注意事项 |
|------|----------|
| `/article/list` | 必须传 year + month，否则查错表 |
| `/article/publish` | 同时写分表 + 推 CMS，CMS 失败仅记日志不回滚 |
| `/caiji/caijiAdopt` | 认领后锁定编辑权，其他人不可编辑 |
| `/prompt/execute` | 调用 AI 大模型，响应时间可能很长 |
| `/attachment/upload` | 走 FTP 上传，生产环境删除不可逆 |
| ERP 转发路由 | URL 路径必须与 ERP 端精确匹配，不可修改 |

---

## 第 5 章：核心业务流程

> **适合谁读**: 全栈开发
> **何时读**: 理解业务逻辑时

### 5.1 文章发布流程

```mermaid
sequenceDiagram
    participant E as 编辑人员
    participant FE as 前端
    participant BE as 后端 Handler
    participant SVC as Service 层
    participant DB as MySQL
    participant CMS as CMS 系统

    E->>FE: 点击发布按钮
    FE->>BE: POST /article/publish {year, month, data}
    BE->>SVC: Publish(data)

    SVC->>DB: 1. 写入 coll_news_YYYY_MM (文章元数据)
    SVC->>DB: 2. 写入 coll_news_data_YYYY_MM (文章内容)
    SVC->>DB: 3. 更新 all_collection_content 状态为已发布

    alt 有多个分类
        SVC->>DB: 4. 循环插入每个分类的文章(无事务!)
    end

    SVC->>CMS: 5. HTTP POST 推送到 CMS
    alt CMS 推送失败
        SVC->>SVC: 仅记录日志，不回滚数据库
    end

    SVC-->>BE: 返回结果
    BE-->>FE: {code: 0, msg: "发布成功"}
```

**风险点**：
- 多分类插入**无事务保护**，中途失败会导致部分分类写入
- CMS 推送是同步 HTTP，但失败仅记日志不影响发布结果
- 文章元数据和内容分两张表，需保持 ID 一致

### 5.2 数据采集生命周期

```mermaid
stateDiagram-v2
    [*] --> 待认领: 爬虫写入
    待认领 --> 已认领: 编辑认领 (caijiAdopt)
    已认领 --> 已发布: 发布文章 (publish)
    已认领 --> 废弃: 编辑废弃 (caijiAbandon)
    废弃 --> 待认领: 恢复 (caijiRecover)
    待认领 --> 备份: 移入备份 (backup)
    备份 --> 待认领: 恢复备份
```

**采集队列 (Redis)**：

爬虫微服务通过 Redis 有序集合管理抓取队列：

| Redis Key | 类型 | 说明 |
|-----------|------|------|
| `spider_url_A` | ZSET | A 类网站(最重要)，抓取频率最高 |
| `spider_url_B` | ZSET | B 类网站 |
| `spider_url_C` | ZSET | C 类网站 |
| `spider_url_D` | ZSET | D 类网站(最低优先级) |
| `spider_url_rule` | HASH | URL → 抓取规则映射 |

### 5.3 AI Prompt 解析流程

```mermaid
sequenceDiagram
    participant Op as 运营人员
    participant FE as 前端
    participant BE as 后端
    participant ERP as ERP 系统
    participant AI as AI 大模型

    Op->>FE: 选择文章 + 提示词，点击执行
    FE->>BE: POST /prompt/execute {promptId, articleIds}
    BE->>BE: 1. 查询提示词模板
    BE->>BE: 2. 查询文章内容
    BE->>BE: 3. 组装 Prompt (模板 + 文章内容)
    BE->>ERP: 4. 转发到 ERP (ERP 调 AI)
    ERP->>AI: 5. 调用大模型
    AI-->>ERP: 6. 返回结构化数据
    ERP-->>BE: 7. 返回解析结果
    BE->>BE: 8. 写入 prompt_exe_record
    BE-->>FE: 9. 返回结果
    Op->>FE: 审核结果 → 确认入库
    FE->>BE: POST /prompt/saveToErp
    BE->>ERP: 写入 ERP 数据库
```

**提示词状态机**：
- `0 草稿` → 可编辑，不可执行
- `1 上线` → 可执行解析
- `2 下线` → 停用，不可执行

### 5.4 CMS 推送流程

文章发布时同步推送到 CMS：

```
BE → HTTP POST → cms.offcn.com:88/api.php?op=caijiToPoolAsync
   请求体: {title, content, catid, area, ...}
   响应: {"code": 0} 或错误
```

**特点**：
- 同步 HTTP 调用，阻塞发布流程
- 失败仅记日志 (`global.GVA_LOG.Error("推送cms失败"...)`)，不回滚数据库写入
- 无重试机制

### 5.5 附件处理流程

```
附件下载: 原始URL → HTTP下载 → 临时文件 → FTP上传 → 返回FTP路径
附件上传: 前端上传 → 后端接收 → OSS上传(获取令牌) → 返回OSS URL
```

**超时配置**：
- 附件下载: `context.WithTimeout` 6 分钟
- 附件上传: `context.WithTimeout` 3 分钟

### 5.6 跨模块数据流总览

```mermaid
graph TB
    Spider[爬虫微服务] -->|采集数据| SpiderDB[all_collection_content]
    SpiderDB -->|认领| Editor[编辑操作]
    Editor -->|发布| NewsDB[coll_news_YYYY_MM]
    Editor -->|上传| FTP[FTP 附件]
    Editor -->|上传| OSS[阿里云 OSS]
    NewsDB -->|推送| CMS[CMS 系统]
    NewsDB -->|AI解析| Prompt[Prompt 模块]
    Prompt -->|转发| ERP[ERP 系统]
    ERP -->|入库| ERPDB[ERP 数据库]
```

---

## 第 6 章：开发运维手册

> **适合谁读**: 开发者
> **何时读**: 搭建环境、日常开发时

### 6.1 环境要求

| 工具 | 版本要求 | 用途 |
|------|----------|------|
| Go | 1.18+ | 后端编译运行 |
| Node.js | 14+ | 前端构建 |
| MySQL | 5.7+ | 主数据库 |
| Redis | 6+ | 缓存/队列 |
| MongoDB | 4+ | 文档存储 |

### 6.2 配置文件

| 文件 | 用途 | 路径 |
|------|------|------|
| `config.yaml` | 后端主配置(生产) | `server/config.yaml` |
| `config.docker.yaml` | 后端 Docker 配置 | `server/config.docker.yaml` |
| `.env.development` | 前端开发环境变量 | `web/.env.development` |
| `.env.production` | 前端生产环境变量 | `web/.env.production` |

**config.yaml 核心配置项**:

```yaml
system:
  env: public            # 环境: public(生产) / develop(开发)
  addr: 8888             # 监听端口
  db-type: mysql
  use-multipoint: false  # 单点登录

mysql:
  path: 127.0.0.1:3306   # 数据库地址
  db-name: caiji          # 数据库名
  username: root
  password: xxx
  max-idle-conns: 10      # 最大空闲连接
  max-open-conns: 100     # 最大打开连接

redis:
  addr: 127.0.0.1:6379
  password: ""
  db: 0

jwt:
  signing-key: "xxx"      # JWT 签名密钥
  expires-time: 7d        # 过期时间
  buffer-time: 1d         # 缓冲时间(自动续签)
```

**前端环境变量**:

```bash
VITE_BASE_API = /api          # 主后端 API 前缀
VITE_CAIJI_API = /caiji       # 采集服务前缀
VITE_SERVER_PORT = 8888       # 后端端口
VITE_CLI_PORT = 8889          # 前端开发端口
```

### 6.3 开发命令

#### 后端

```bash
cd server
go mod tidy                              # 整理依赖
go build -v                              # 编译
go run main.go                           # 启动(使用 config.yaml)
go run main.go -c config.docker.yaml     # 指定配置文件启动
go test ./utils/...                      # 运行测试(仅 utils/ 有测试)
```

#### 前端

```bash
cd web
npm install          # 安装依赖
npm run serve        # 开发服务器 (端口 8889)
npm run build        # 生产构建
```

#### Docker / Makefile

```bash
make build-server-local   # 本地编译后端
make build-web-local      # 本地编译前端
make build                # 容器化完整构建
```

### 6.4 后端启动序列

```mermaid
graph LR
    A[main.go] --> B[Viper 加载配置]
    B --> C[Zap 初始化日志]
    C --> D[GORM 连接 MySQL]
    D --> E[RegisterTables 自动迁移]
    E --> F[Timer 定时任务]
    F --> G[DBList 多数据源]
    G --> H[MongoDB 连接]
    H --> I[Redis 连接]
    I --> J[初始化路由]
    J --> K[启动 HTTP Server :8888]
```

### 6.5 新增模块教程 (后端 5 步 + 前端 3 步)

#### 后端 5 步

**步骤 1: 模型层** `server/model/example/`

```go
// model/example/example.go
package example

type Example struct {
    Id         int    `json:"id" gorm:"primaryKey;autoIncrement"`
    Name       string `json:"name" gorm:"type:varchar(100);comment:名称"`
    Status     int    `json:"status" gorm:"type:tinyint;default:0;comment:状态"`
    Inputtime  int    `json:"inputtime" gorm:"type:int(10);comment:创建时间"`
}

func (Example) TableName() string { return "example" }
```

```go
// model/example/request/example.go
package request

import "www.offcn.com/caiji/model/common/request"

type ExampleList struct {
    request.PageInfo
    Name   string `json:"name"`
    Status int    `json:"status"`
}
```

**步骤 2: 服务层** `server/service/example/`

```go
// service/example/example.go
package example

import (
    "www.offcn.com/caiji/global"
    exampleModel "www.offcn.com/caiji/model/example"
    "www.offcn.com/caiji/model/example/request"
)

type ExampleService struct{}

func (s *ExampleService) GetList(info request.ExampleList) (list []exampleModel.Example, total int64, err error) {
    db := global.GVA_DB.Model(&exampleModel.Example{})
    if info.Name != "" {
        db = db.Where("name LIKE ?", "%"+info.Name+"%")
    }
    err = db.Count(&total).Error
    if err != nil { return }
    err = db.Order("id desc").
        Limit(info.PageSize).
        Offset((info.Page - 1) * info.PageSize).
        Find(&list).Error
    return
}
```

```go
// service/example/enter.go
package example

type ServiceGroup struct {
    ExampleService
}
```

在 `service/enter.go` 中添加:
```go
type ServiceGroup struct {
    // ... 已有的
    ExampleServiceGroup example.ServiceGroup
}
```

**步骤 3: API 层** `server/api/v1/example/`

```go
// api/v1/example/example.go
package example

import (
    "github.com/gin-gonic/gin"
    "www.offcn.com/caiji/model/common/response"
    "www.offcn.com/caiji/model/example/request"
)

type ExampleApi struct{}

func (a *ExampleApi) List(c *gin.Context) {
    var req request.ExampleList
    c.ShouldBindJSON(&req)
    list, total, err := exampleService.GetList(req)
    if err != nil {
        response.FailWithMessage(err.Error(), c)
        return
    }
    response.OkWithDetailed(response.PageResult{
        List: list, Total: total,
        Page: req.Page, PageSize: req.PageSize,
    }, "获取成功!", c)
}
```

```go
// api/v1/example/enter.go
package example

import "www.offcn.com/caiji/service"

type ApiGroup struct {
    ExampleApi
}

var exampleService = service.ServiceGroupApp.ExampleServiceGroup.ExampleService
```

在 `api/v1/enter.go` 中添加:
```go
type ApiGroup struct {
    // ... 已有的
    ExampleApiGroup example.ApiGroup
}
```

**步骤 4: 路由层** `server/router/example/`

```go
// router/example/example.go
package example

import (
    "github.com/gin-gonic/gin"
    v1 "www.offcn.com/caiji/api/v1"
    "www.offcn.com/caiji/middleware"
)

type ExampleRouter struct{}

func (r *ExampleRouter) InitExampleRouter(Router *gin.RouterGroup) {
    exampleRouter := Router.Group("example").Use(middleware.OperationRecord())
    exampleRouterNoRecord := Router.Group("example")

    api := v1.ApiGroupApp.ExampleApiGroup.ExampleApi
    {
        exampleRouter.POST("create", api.Create)   // 有审计
        exampleRouter.POST("delete", api.Delete)    // 有审计
    }
    {
        exampleRouterNoRecord.POST("list", api.List) // 无审计
    }
}
```

```go
// router/example/enter.go
package example

type RouterGroup struct {
    ExampleRouter
}
```

在 `router/enter.go` 中添加:
```go
type RouterGroup struct {
    // ... 已有的
    ExampleRouterGroup example.RouterGroup
}
```

**步骤 5: 路由接入** `server/initialize/router.go`

```go
// 在 PrivateGroup 中添加:
exampleRouter := router.RouterGroupApp.ExampleRouterGroup
exampleRouter.InitExampleRouter(PrivateGroup)
```

#### 前端 3 步

**步骤 1**: `web/src/api/example.js`

```javascript
import service from '@/utils/request'

export const getExampleList = (data) => service({ url: '/example/list', method: 'post', data })
export const createExample = (data) => service({ url: '/example/create', method: 'post', data })
export const deleteExample = (data) => service({ url: '/example/delete', method: 'post', data })
```

**步骤 2**: `web/src/view/example/index.vue`

按 [第 7.2 节标准列表页模式](#72-vue-组件结构) 创建页面。

**步骤 3**: 后台系统菜单管理中添加菜单项。

### 6.6 服务依赖规则

```go
// enter.go 中声明服务依赖（包级变量）
var (
    exampleService = service.ServiceGroupApp.ExampleServiceGroup.ExampleService
    areaService    = service.ServiceGroupApp.SystemServiceGroup.AreaService
)

// Handler 中直接调用
list, total, err := exampleService.GetList(req)
```

- 服务依赖必须在 `enter.go` 中声明为包级变量
- 通过 `service.ServiceGroupApp` 链式引用
- 禁止在 Handler 函数内部 new Service

### 6.7 调试技巧

| 场景 | 方法 |
|------|------|
| 查看 SQL 日志 | `config.yaml` 的 `mysql.log-mode` 设为 `true` |
| 查看请求日志 | 检查 `server/log/` 目录 |
| 前端 API 调试 | F12 → Network → 筛选 XHR |
| 数据库调试 | 直接查分表 `SELECT * FROM coll_news_2024_03 WHERE id=xxx` |
| Redis 调试 | `redis-cli` 查看队列 `ZCARD spider_url_A` |

### 6.8 Git 提交规范

```
[文件名/模块名]: 简短描述

# 示例:
README.md: fix xxx bug
文章列表接口增加附件筛选功能
增加学员反匹公告查询的排序order
```

---

## 第 7 章：测试与质量

> **适合谁读**: 开发者
> **何时读**: 编写测试、代码审查时

### 7.1 当前测试状况

**总体覆盖率**: 极低，仅 `server/utils/` 有单元测试。

| 目录 | 测试文件 | 说明 |
|------|----------|------|
| `utils/` | `breakpoint_continue_test.go` | 断点续传工具测试 |
| `utils/` | `md5_test.go` | MD5 工具测试 |
| `utils/` | `reload_test.go` | 热重载测试 |
| `utils/` | `validator_test.go` | 验证器测试 |
| `utils/` | `zip_test.go` | 压缩工具测试 |

**前端**: 无测试框架配置，无测试文件。

### 7.2 高风险未测试区域

| 优先级 | 模块 | 风险 |
|--------|------|------|
| P0 | 文章发布 (分表写入 + CMS 推送) | 数据不一致 |
| P0 | AI Prompt 执行 (ERP 转发) | 无超时，可能挂起 |
| P1 | 附件下载/上传 (FTP + OSS) | 超时、文件损坏 |
| P1 | 采集认领/废弃/恢复 | 并发竞争 |
| P2 | 动态分表查询 | 跨月数据缺失 |
| P2 | 多分类发布 (无事务) | 部分写入 |

### 7.3 ESLint 规则 (前端)

| 规则 | 配置 |
|------|------|
| 分号 | 禁止 (`'semi': [2, 'never']`) |
| 引号 | 单引号 (`'quotes': [2, 'single']`) |
| 缩进 | 2 空格 (`'indent': [2, 2]`) |
| Vue 组件名 | PascalCase (`'vue/name-property-casing': ['error', 'PascalCase']`) |
| console | 允许 (`'no-console': 'off'`) |

### 7.4 测试改进路线

1. **短期**: 为 P0 场景添加集成测试 (文章发布、Prompt 执行)
2. **中期**: 为 Service 层添加单元测试，Mock 数据库
3. **长期**: 前端引入 Vitest + Vue Test Utils

---

## 第 8 章：部署与运维

> **适合谁读**: 运维/DevOps
> **何时读**: 部署上线时

### 8.1 部署架构

```mermaid
graph TB
    Internet[互联网] --> Nginx

    subgraph 服务器
        Nginx[Nginx 反向代理]
        Nginx -->|静态文件| Dist[web/dist/]
        Nginx -->|/api/| Backend[Go 后端 :8888]
        Backend --> MySQL[(MySQL)]
        Backend --> Redis[(Redis)]
        Backend --> MongoDB[(MongoDB)]
    end

    Backend -->|推送| CMS[CMS 外部服务]
    Backend -->|转发| ERP[ERP 外部服务]
    Backend -->|上传| OSS[阿里云 OSS]
    Backend -->|上传| FTP[FTP 服务器]
    Spider[爬虫微服务 :8181] --> Redis
    Spider --> MySQL
```

### 8.2 部署方式

| 方式 | 适用场景 | 配置文件 |
|------|----------|----------|
| 本地裸机 | 开发/测试 | `config.yaml` |
| Docker Compose | 小规模生产 | `deploy/docker-compose/docker-compose.yaml` |
| Kubernetes | 大规模生产 | `deploy/kubernetes/` 目录 |

### 8.3 方式一：本地裸机部署

```bash
# 1. 编译后端
cd server
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o caiji-server -v
scp caiji-server config.yaml user@server:/var/www/html/server/

# 2. 编译前端
cd web && npm run build
scp -r dist/ user@server:/var/www/html/web/dist/

# 3. 启动后端
cd /var/www/html/server && nohup ./caiji-server &
```

#### Nginx 关键配置

```nginx
server {
    listen 80;
    server_name 127.0.0.1;
    root /var/www/html/web/dist;

    # API 代理 (去掉 /api 前缀)
    location ^~ /api/ {
        proxy_pass http://127.0.0.1:8888/;
        proxy_connect_timeout 120s;
        proxy_send_timeout    120s;
        proxy_read_timeout    120s;
    }

    # SPA 路由
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 强制下载附件
    location ~* \.(txt|pdf|doc|xls)$ {
        add_header Content-Disposition "attachment";
    }
}
```

#### Supervisor 配置

```ini
[program:caiji-server]
command=/var/www/html/server/caiji-server
directory=/var/www/html/server
autostart=true
autorestart=true
stdout_logfile=/dev/stdout
stdout_logfile_maxbytes=0
```

### 8.4 方式二：Docker Compose 部署

```mermaid
graph LR
    subgraph Docker Network 177.7.0.0/16
        Web["gva-web :8080"]
        Server["gva-server :8888"]
        MySQL["gva-mysql :3306"]
        Redis["gva-redis :6379"]
    end

    Host[宿主机] -->|8080| Web
    Host -->|8888| Server
    Host -->|13306| MySQL
    Host -->|16379| Redis
```

```bash
cd deploy/docker-compose
docker-compose up -d            # 后台启动全部
docker-compose logs -f server   # 查看后端日志
docker-compose restart server   # 重启后端
docker-compose down             # 停止全部
```

| 容器名 | 镜像 | 内部端口 | 宿主端口 | 固定 IP |
|--------|------|----------|----------|---------|
| gva-web | nginx:alpine | 8080 | 8080 | 177.7.0.11 |
| gva-server | golang:alpine | 8888 | 8888 | 177.7.0.12 |
| gva-mysql | mysql:8.0.21 | 3306 | 13306 | 177.7.0.13 |
| gva-redis | redis:6.0.6 | 6379 | 16379 | 177.7.0.14 |

### 8.5 方式三：Kubernetes 部署

**资源清单** (`deploy/kubernetes/`):

| 文件 | 类型 | 说明 |
|------|------|------|
| `server/gva-server-configmap.yaml` | ConfigMap | 后端 config.yaml |
| `server/gva-server-deployment.yaml` | Deployment | 1 副本, CPU 1000m, 内存 2Gi |
| `server/gva-server-service.yaml` | Service | ClusterIP :8888 |
| `web/gva-web-configmap.yaml` | ConfigMap | Nginx 配置 |
| `web/gva-web-deploymemt.yaml` | Deployment | 1 副本, CPU 500m, 内存 1Gi |
| `web/gva-web-service.yaml` | Service | ClusterIP :8080 |
| `web/gva-web-ingress.yaml` | Ingress | 域名路由 |

**健康检查**: `GET /health` (liveness + readiness + startup probe)

**镜像仓库**: `registry.cn-hangzhou.aliyuncs.com/gva/`

### 8.6 超时配置汇总

| 层级 | 位置 | 超时值 | 说明 |
|------|------|--------|------|
| Nginx proxy | `caiji.conf` | 120s | API 代理超时 |
| Go HTTP Server (Windows) | `core/server_win.go` | 20s | **远小于 Nginx 120s，需调整** |
| Go HTTP Server (Unix) | `core/server_other.go` | 60s | endless 服务器 |
| 附件下载 | `articles.go` | 6 min | context.WithTimeout |
| 附件上传 | `articles.go` | 3 min | context.WithTimeout |
| ERP 转发 | `router/enter.go` | **无超时** | http.Client 默认无限，需修复 |

### 8.7 运维故障排查

#### 后端无法启动

| 现象 | 排查命令 | 常见原因 |
|------|----------|----------|
| `connection refused` | `telnet {mysql_host} 3306` | MySQL 不可达/密码错误 |
| `redis: connection refused` | `redis-cli -h {host} ping` | Redis 不可达 |
| `bind: address already in use` | `lsof -i :8888` | 端口被占用 |
| `panic: nil pointer` | 检查 `server/log/` | 全局变量未初始化 |

#### 前端白屏/404

| 现象 | 排查 | 解决 |
|------|------|------|
| 刷新 404 | 检查 Nginx `try_files` | 添加 `try_files $uri $uri/ /index.html` |
| 白屏无报错 | F12 Network 检查 401 | Token 过期，重新登录 |
| API Network Error | `curl http://localhost:8888/health` | 确认后端运行中 |

#### CMS 推送失败

```bash
curl -X POST http://cms.offcn.com:88/api.php?op=caijiToPoolAsync \
  -H "Content-Type: application/json" -d '{"test": 1}'
grep "推送cms" server/log/*.log
```

#### Redis 采集队列异常

```bash
redis-cli -h {host} -a {pass}
> ZCARD spider_url_A          # A类队列数量
> ZRANGE spider_url_A 0 -1    # 列出A类所有URL
> HGET spider_url_rule {url}  # 查看抓取规则
```

#### 日志文件位置

| 日志 | 路径 |
|------|------|
| Go 应用日志 | `server/log/` |
| Nginx 访问日志 | `/var/log/nginx/caiji-local-access.log` |
| Nginx 错误日志 | `/var/log/nginx/caiji-local-error.log` |

---

## 第 9 章：已知问题与改进建议

> **适合谁读**: 技术负责人、开发者
> **何时读**: 规划迭代、技术评审时

### 9.1 已知 Bug（按严重程度排序）

#### P0 — 致命级

| # | 文件:行号 | 问题 | 影响 | 修复建议 |
|---|-----------|------|------|----------|
| 1 | `api/v1/articles/articles.go:561` | `var wg *sync.WaitGroup` 指针未初始化 | 调用 Analysis() 必定 panic | 改为 `var wg sync.WaitGroup` |
| 2 | `api/v1/articles/articles.go:536` | `log.Fatal(err)` 在附件上传失败时 | 直接终止进程 | 改为 `response.FailWithMessage` |
| 3 | `service/example/exa_file_upload_download.go:95` | `panic(err)` 中 `err` 未定义 | 运行时行为不确定 | 改为 `panic(uploadErr)` |

#### P1 — 高风险

| # | 文件:行号 | 问题 | 修复建议 |
|---|-----------|------|----------|
| 4 | `utils/ftputil/ftp.go` | `Login()` 永远返回 nil | 返回实际错误 |
| 5 | `initialize/router.go:58-59` | JWT+Casbin 鉴权被注释 | 取消注释并测试 |
| 6 | `router/enter.go:60` | `http.Client{}` 无超时 | 添加 `Timeout: 30*time.Second` |
| 7 | `core/server_win.go:17` | WriteTimeout 仅 20s | 调整为 300s |

#### P2 — 中风险

| # | 文件:行号 | 问题 | 修复建议 |
|---|-----------|------|----------|
| 8 | `articles.go:456` | `ext[1:]` 无扩展名时 panic | 添加长度检查 |
| 9 | `articles.go:216-258` | 多分类插入无事务 | 包裹 `db.Transaction()` |
| 10 | `articles.go:485` | `fmt.Printf` 用于日志 | 改为 `global.GVA_LOG.Info()` |
| 11 | `articles.go:515` | 硬编码路径 `D:\download\` | 移入 config.yaml |

### 9.2 TODO 清单

| 优先级 | 文件:行号 | TODO 内容 | 建议处理 |
|--------|-----------|-----------|----------|
| P0 | `initialize/router.go:58` | `//TODO add auth` | 恢复 JWT + Casbin |
| P1 | `articles.go:171` | `@TODO 上线需要remove 掉` | 删除或降级为 Debug |
| P1 | `articles.go:567` | `TODO 将数据推送到解析大模型` | 实现 AI 推送逻辑 |
| P2 | `utils/ast/ast_rollback.go:149` | `TODO 删除空的{}` | AST 工具优化 |
| P2 | `utils/plugin/plugin_uinx.go:48` | `TODO 返回的参数不一样` | 统一返回参数 |

### 9.3 代码质量问题

#### 日志规范违规

| 文件 | 违规方式 | 应改为 |
|------|----------|--------|
| `articles.go:426` | `fmt.Printf` | `GVA_LOG.Warn()` |
| `articles.go:485` | `fmt.Printf` | `GVA_LOG.Info()` |
| `articles.go:565` | `fmt.Println` | `GVA_LOG.Debug()` |
| `prompt.go:119` | `log.Printf` | `GVA_LOG.Error()` |
| `prompt.go:354-386` | `log.Println` | `GVA_LOG.Error()` |
| `sys_caiji.go:43` | `fmt.Println` | `GVA_LOG.Debug()` |

#### N+1 查询问题

| 位置 | 问题 | 改进方案 |
|------|------|----------|
| `sys_caiji.go:477-500` | `GetCaijiNodeList` 循环逐个查地区 | 批量查询 |
| `sys_caiji.go:620` | `BackupList` 循环逐个查节点 | 批量查询 |
| `prompt.go:404-411` | `handleArticleCase` 循环逐个查内容 | 批量 JOIN |

> **参考**: `ExportNodeList` (`sys_caiji.go:303-345`) 已实现批量优化，可作为模板。

### 9.4 架构改进建议

#### 短期 (1-2 周)

| 改进项 | 优先级 | 工作量 | 收益 |
|--------|--------|--------|------|
| 恢复 JWT+Casbin 鉴权 | P0 | 1天 | 安全 |
| 修复 3 个 P0 Bug | P0 | 0.5天 | 稳定性 |
| ERP Client 添加超时 | P1 | 0.5天 | 防连接泄漏 |
| 统一错误响应格式 | P2 | 1天 | 一致性 |

#### 中期 (1-2 月)

| 改进项 | 优先级 | 工作量 | 收益 |
|--------|--------|--------|------|
| CMS 推送添加重试+消息队列 | P1 | 1周 | 数据一致性 |
| 多分类发布包裹事务 | P1 | 2天 | 数据完整性 |
| 配置外部化(硬编码路径) | P2 | 2天 | 跨平台部署 |
| 添加 CI/CD 流水线 | P2 | 1周 | 自动化 |
| 核心路径单元测试 | P2 | 2周 | 质量保障 |

#### 长期 (3-6 月)

| 改进项 | 说明 |
|--------|------|
| 数据库迁移工具 | 当前无版本化迁移 |
| 采集队列独立服务 | Redis 改为 RabbitMQ/Kafka |
| API 版本管理 | 当前无版本号 |
| 前端测试覆盖 | Vitest + Vue Test Utils |
| 监控告警 | Prometheus + Grafana |

---

## 第 10 章：快速参考

> **适合谁读**: 所有团队成员
> **何时读**: 日常开发随时查阅

### 10.1 关键文件速查

| 文件 | 用途 | 优先级 |
|------|------|--------|
| `server/main.go` | 入口，初始化序列 | 必读 |
| `server/initialize/router.go` | 路由注册总入口 | 必读 |
| `server/global/global.go` | 全局变量定义 | 必读 |
| `server/config.yaml` | 所有配置项 | 必读 |
| `server/model/common/response/response.go` | 统一响应格式 | 必读 |
| `server/api/v1/enter.go` | API 层模块注册 | 必读 |
| `server/service/enter.go` | Service 层模块注册 | 必读 |
| `server/router/enter.go` | Router 层模块注册 + ERP 转发 | 必读 |
| `server/api/v1/articles/articles.go` | 文章发布(最复杂业务) | 重点 |
| `server/api/v1/system/sys_caiji.go` | 采集管理(最大文件) | 重点 |
| `server/api/v1/prompt/prompt.go` | AI 提示词解析 | 重点 |
| `server/model/db/structs.go` | 自定义 GORM 类型 | 参考 |
| `web/src/utils/request.js` | Axios 封装 | 必读 |
| `web/src/permission.js` | 前端路由守卫 | 参考 |
| `deploy/nginx/vhost/caiji.conf` | Nginx 配置 | 运维必读 |

### 10.2 全局变量速查

```go
global.GVA_DB       // *gorm.DB         — MySQL 主库
global.GVA_DBList   // map[string]*gorm.DB — 多数据源
global.GVA_MDB      // *mongo.Client    — MongoDB
global.GVA_REDIS    // *redis.Client    — Redis
global.GVA_LOG      // *zap.Logger      — 日志
global.GVA_CONFIG   // config.Server    — 全部配置
global.GVA_VP       // *viper.Viper     — 配置读取器

// 获取当前登录用户
claims, _ := utils.GetClaims(c)
userId := claims.BaseClaims.ID
userName := claims.BaseClaims.Username
```

### 10.3 统一响应速查

```go
// 成功 (code=0)
response.Ok(c)
response.OkWithMessage("操作成功!", c)
response.OkWithData(data, c)
response.OkWithDetailed(response.PageResult{
    List: list, Total: total, Page: page, PageSize: pageSize,
}, "获取成功!", c)

// 失败 (code=7)
response.FailWithMessage("参数错误!", c)

// 自定义 code
response.Result(response.SUCCESS, data, "msg", c)  // SUCCESS=0
response.Result(response.ERROR, nil, "msg", c)     // ERROR=7
```

### 10.4 常用 GORM 查询模式

```go
// 基础分页查询
db := global.GVA_DB.Table(model.GetTableName(year, month))
db.Where("status = ?", 1)
db.Count(&total)
db.Limit(pageSize).Offset((page - 1) * pageSize).Find(&list)

// Map 条件构建
condition := map[string]interface{}{"status": 1, "type": 2}
db.Where(condition).Find(&list)

// JSON 列查询
db.Where("JSON_CONTAINS(attachment_type, ?)", `"pdf"`)
db.Where("JSON_LENGTH(attachment_url) > 0")

// 动态分表
tableName := fmt.Sprintf("coll_news_%s_%s", year, month)
global.GVA_DB.Table(tableName).Where("id = ?", id).First(&article)
```

### 10.5 新人 3 天学习计划

#### Day 1：理解框架

| 时间 | 任务 | 阅读 |
|------|------|------|
| 上午 | 搭建本地环境，跑通前后端 | 本手册第 6 章 |
| 下午 | 理解启动流程和路由注册 | `main.go` → `initialize/router.go` |
| 下午 | 理解 enter.go 模块注册链 | `api/v1/enter.go` → `service/enter.go` → `router/enter.go` |

#### Day 2：理解业务

| 时间 | 任务 | 阅读 |
|------|------|------|
| 上午 | 理解采集数据生命周期 | `sys_caiji.go` (认领/弃用/恢复) |
| 上午 | 理解文章发布流程 | `articles/articles.go` (Publish 方法) |
| 下午 | 理解 AI 提示词模块 | `prompt/prompt.go` |
| 下午 | 操作前端页面，对照代码理解 | `web/src/view/article/` |

#### Day 3：动手实践

| 时间 | 任务 | 参考 |
|------|------|------|
| 上午 | 尝试新增一个简单 API | 本手册第 6.5 节 |
| 下午 | 修复一个已知 Bug | 本手册第 9.1 节(选 P2 级) |
| 下午 | 阅读编码规范 | 根目录 `CLAUDE.quick.md` |

### 10.6 FAQ

**Q: 为什么所有接口都用 POST？**
A: 项目惯例，不使用 RESTful 风格。统一 `POST /module/action` 格式。

**Q: 为什么 `ShouldBindJSON` 不检查错误？**
A: 项目惯例。绑定失败后通过后续手动校验捕获。

**Q: 文章表为什么按月分表？**
A: 文章量大，按月分为 `coll_news_YYYY_MM` + `coll_news_data_YYYY_MM`，查询时必须传 year 和 month。

**Q: 为什么鉴权被注释了？**
A: `router.go:58` 的 `//TODO add auth`，开发调试期遗留。上线前必须恢复。

**Q: 前端三个 Axios 实例分别什么时候用？**
A: `request.js` (`/api`, 带 Token) 管理后台; `requestCaiji.js` (`/caiji`) 采集服务; `requestCms.js` CMS。

**Q: `db.JSON` 和 `db.Datetime` 是什么？**
A: `server/model/db/structs.go` 自定义 GORM 类型。`db.JSON` 实现了 Scanner/Valuer 接口；`db.Datetime` 将 MySQL datetime 映射为 Go string。

**Q: 如何添加定时任务？**
A: `config.yaml` 的 `timer.detail` 添加配置。复杂任务修改 `initialize/timer.go`。

**Q: 如何查看 Swagger 文档？**
A: 启动后端后访问 `http://localhost:8888/swagger/index.html`。修改注释后 `cd server && swag init`。
