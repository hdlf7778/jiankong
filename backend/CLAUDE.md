# Backend CLAUDE.md

本文件为后端代码库的 AI 辅助开发指南，基于对代码的全面扫描生成，供人工审核确认。

---

## 1. 项目基本信息

| 项 | 值 |
|---|---|
| Go Module | `www.offcn.com/caiji` |
| Go 版本 | 1.18 |
| Web 框架 | Gin 1.7.0 |
| ORM | GORM 1.23.4 |
| 数据库 | MySQL (主) + MongoDB + Redis |
| 认证 | JWT (golang-jwt/jwt v4) + Casbin RBAC |
| 日志 | Zap + 按日期轮转 |
| 配置 | Viper (YAML, 支持热更新) |
| 定时任务 | robfig/cron v3 |
| 文件存储 | Local / Aliyun OSS / Qiniu / Tencent COS / AWS S3 / Huawei OBS / FTP |
| 服务端口 | 8888 |

---

## 2. 构建与运行

```bash
cd workspace/backend

go mod tidy                              # 安装依赖
go build -v                              # 编译
go run main.go                           # 默认使用 config.yaml
go run main.go -c config.docker.yaml     # Docker 配置
go test ./utils/...                      # 运行测试 (仅 utils/ 有测试)
```

**Docker 构建**:
```bash
# Dockerfile: 两阶段构建 (golang:alpine -> alpine:latest)
# 暴露端口 8888, 入口: ./server -c config.docker.yaml
```

---

## 3. 启动初始化序列

`main.go` 启动顺序:

```
1. core.Viper()           → 加载 config.yaml (支持 -c 参数 / GVA_CONFIG 环境变量)
2. initialize.OtherInit() → 初始化 JWT 黑名单缓存 + 允许的文件扩展名
3. core.Zap()             → 初始化 Zap 日志器 (按日期轮转到 log/ 目录)
4. initialize.Gorm()      → 连接主数据库 (MySQL/PgSQL/Oracle/MSSQL)
5. initialize.Timer()     → 启动定时清理任务 (sys_operation_records 90天, jwt_blacklists 7天)
6. initialize.DBList()    → 初始化多数据库连接
7. initialize.Mongo()     → 连接 MongoDB
8. core.RunWindowsServer()→ 初始化 Redis → 加载 JWT 黑名单 → 注册路由 → 启动 HTTP 服务
```

---

## 4. 目录结构

```
backend/
├── main.go                    # 入口
├── config.yaml                # 生产配置
├── config.docker.yaml         # Docker 配置
├── global/
│   ├── global.go              # 全局单例 (GVA_DB, GVA_REDIS, GVA_LOG, GVA_CONFIG, GVA_MDB 等)
│   └── model.go               # 基础模型 GVA_MODEL (ID, CreatedAt, UpdatedAt, DeletedAt)
├── core/
│   ├── server.go              # RunWindowsServer - 服务启动主逻辑
│   ├── server_win.go          # Windows: 标准 http.Server
│   ├── server_other.go        # Linux: endless 优雅重启
│   ├── viper.go               # Viper 配置加载 (支持热更新)
│   ├── zap.go                 # Zap 日志初始化
│   └── internal/              # Zap 编码器、日志轮转、常量
├── config/                    # 配置结构体定义 (映射 YAML 各节)
│   ├── config.go              # Server 顶层结构体
│   ├── gorm_mysql.go          # MySQL 连接配置
│   ├── attachment.go          # 附件/FTP 配置
│   ├── erp.go / mall.go       # ERP/Mall 外部服务配置
│   └── ...                    # jwt, zap, redis, mongo, cors, timer, captcha 等
├── initialize/
│   ├── router.go              # 路由注册总入口 (PublicGroup + PrivateGroup)
│   ├── gorm.go                # GORM 连接 + RegisterTables (AutoMigrate)
│   ├── gorm_mysql.go          # MySQL 连接实现
│   ├── redis.go               # Redis 连接
│   ├── mongo.go               # MongoDB 连接
│   ├── timer.go               # 定时任务注册
│   ├── db_list.go             # 多数据库初始化
│   ├── outer.go               # 其他初始化 (JWT缓存, 文件扩展名)
│   ├── plugin.go              # 插件注册 (Email 插件)
│   ├── ensure_tables.go       # 表迁移工具
│   └── validator.go           # 验证规则注册 (PageVerify, IdVerify)
├── api/v1/                    # HTTP 处理器 (控制器层)
├── router/                    # Gin 路由注册
├── service/                   # 业务逻辑层
├── model/                     # 数据模型 + 请求/响应结构体
├── middleware/                # Gin 中间件
├── utils/                     # 工具函数 (唯一有测试的目录)
├── plugin/                    # 插件系统 (email, ws)
├── source/                    # 系统初始化数据 (API/用户/菜单/权限/Casbin)
└── packfile/                  # 静态资源打包 (go-bindata)
```

---

## 5. 全局单例

```go
// global/global.go
global.GVA_DB                  // *gorm.DB        - MySQL 主数据库
global.GVA_DBList              // map[string]*gorm.DB - 多数据库 (按别名)
global.GVA_REDIS               // *redis.Client   - Redis
global.GVA_MDB                 // *mongo.Client   - MongoDB
global.GVA_LOG                 // *zap.Logger     - 日志
global.GVA_CONFIG              // config.Server   - 配置
global.GVA_VP                  // *viper.Viper    - Viper 实例
global.GVA_Timer               // timer.Timer     - 定时任务
global.GVA_Concurrency_Control // *singleflight.Group - 并发控制
global.BlackCache              // local_cache.Cache - JWT 黑名单缓存
global.AllowExt                // map[string]struct{} - 允许的文件扩展名
```

辅助函数: `GetGlobalDBByDBName(name)`, `MustGetGlobalDBByDBName(name)`

---

## 6. 业务模块清单

### 6.1 模块总览

| 模块 | 路由组 | 核心功能 |
|------|--------|----------|
| Articles | `/article` | 文章发布、编辑、删除、列表、附件上传下载、CMS 推送、跨月范围查询 |
| Attachment | `/attachment` | 附件列表、FTP 上传/删除、文件备注编辑 |
| Prompt | `/prompt` | 提示词管理、执行、AI 分析、ERP 转发 (职位/地区/专业) |
| AnnouncementDetail | `/announcementDetail` | 公告详情列表、状态筛选、文章关联 |
| System | 多个子路由 | 用户/角色/菜单/API/字典/采集节点/地区/分类/统计/关键词 |
| Example | `customer` / `fileUploadAndDownload` | 示例模块 (客户管理、断点续传) |
| Files | `fileUpload` | 文件上传 (占位) |

### 6.2 每个模块的四层结构 (enter.go 注册模式)

以 articles 模块为例:

```
api/v1/articles/enter.go       → ApiGroup { ArticleApi }  + 服务依赖声明
router/articles/enter.go       → RouterGroup { ArticleRouter }
service/articles/enter.go      → ServiceGroup { ArticleService }
model/articles/                → articles.go, content.go, request/, response/
```

所有模块在各层的 `enter.go` 中注册到父级 `enter.go`:

```go
// api/v1/enter.go
type ApiGroup struct {
    SystemApiGroup             system.ApiGroup
    ExampleApiGroup            example.ApiGroup
    ArticlesApiGroup           articles.ApiGroup
    AttachmentApiGroup         attachment.ApiGroup
    PromptApiGroup             prompt.ApiGroup
    AnnouncementDetailApiGroup announcement_detail.ApiGroup
}
var ApiGroupApp = new(ApiGroup)

// service/enter.go - 同理
// router/enter.go - 同理 + ForwardERPRequest() 函数
```

---

## 7. 路由与 API

### 7.1 路由注册 (initialize/router.go)

**公开路由** (无需认证):
- `GET /health` - 健康检查
- InitBaseRouter (登录/验证码)
- InitInitRouter (数据库初始化)
- InitCaijiRouterPublic (采集公开接口)

**私有路由** (认证中间件已注释 `//TODO add auth`):
- 系统: API/JWT/User/Menu/System/Casbin/AutoCode/Authority/Dictionary/OperationRecord
- 业务: Article/Attachment/Prompt/AnnouncementDetail
- 示例: Customer/FileUploadAndDownload

### 7.2 各模块路由详情

**Articles** (`POST /article/...`):
| 路由 | 方法 | 说明 | OperationRecord |
|------|------|------|:---:|
| `publish` | POST | 发布文章 | Y |
| `delete` | POST | 删除文章 | Y |
| `list` | POST | 文章列表 | N |
| `getArticleInfo` | GET | 获取文章详情 | N |
| `getCount` | POST | 文章统计 | N |
| `getOssUploadToken` | POST | OSS 上传令牌 | N |
| `downloadArticleAttachment` | POST | 下载附件 | N |
| `uploadArticleAttachment` | POST | 上传附件 | N |
| `analysis` | POST | AI 分析 | N |
| `rangeList` | POST | 跨月范围查询 | N |

**Prompt** (`POST /prompt/...`):
| 路由 | 说明 | ERP 转发 |
|------|------|:---:|
| `add` | 新增提示词 | N |
| `list` | 提示词列表 | N |
| `listDetail` | 提示词详情 | N |
| `edit` | 编辑提示词 | N |
| `delete` | 删除提示词 | N |
| `exec` | 执行提示词 | N |
| `toGraph` | 标记入图谱 | N |
| `updateAIGC` | 更新 AI 生成内容 | Y |
| `getMajorList` | 获取专业列表 | Y |
| `getDistrictTreeList` | 获取地区树 | Y |
| `getCommonConfig` | 获取通用配置 | Y |
| `graphPosition` | 匹配职位 | Y |
| `getAllQualificationCertificate` | 获取证书列表 | Y |

**Attachment** (`POST /attachment/...`): list, upload, uploadData, editFileInfo, deleteFile

**AnnouncementDetail** (`POST /announcementDetail/list`): 公告详情列表

---

## 8. 中间件

| 文件 | 中间件 | 说明 |
|------|--------|------|
| `jwt.go` | `JWTAuth()` | x-token 验证, 黑名单检查, claims 注入 context |
| `casbin_rbac.go` | `CasbinHandler()` | RBAC 权限校验 (role_id, path, method), develop 环境跳过 |
| `operation.go` | `OperationRecord()` | 审计日志 (IP/方法/路径/请求体/响应/耗时), 仅用于写操作 |
| `cors.go` | `Cors()` / `CorsByRules()` | CORS 跨域 (allow-all / strict-whitelist) |
| `limit_ip.go` | `LimitWithTime()` | IP 限流 (Redis 计数器, 默认 15000次/小时) |
| `error.go` | `GinRecovery()` | panic 恢复, 断管错误特殊处理 |
| `logger.go` | `DefaultLogger()` | 结构化日志 (JSON, K8s 收集用) |
| `email.go` | `ErrorToEmail()` | 非 200 响应时发送邮件通知 |
| `loadtls.go` | `LoadTls()` | HTTPS 重定向 |
| `need_init.go` | `NeedInit()` | 检查数据库是否已初始化 |

---

## 9. 数据模型

### 9.1 基础模型

**系统模型** — 使用 `global.GVA_MODEL`:
```go
type GVA_MODEL struct {
    ID        uint           `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`  // 软删除
}
```

**业务模型** — 自定义主键 + Unix 时间戳:
```go
type Article struct {
    Id         int `json:"id" gorm:"type:mediumint(8) unsigned NOT NULL AUTO_INCREMENT"`
    Inputtime  int `json:"inputtime" gorm:"type:int(10) unsigned;comment:发布时间"`
    Updatetime int `json:"updatetime" gorm:"type:int(10) unsigned;comment:修改时间"`
}
```

### 9.2 自定义数据类型 (model/db/structs.go)

| 类型 | 用途 | 数据库类型 |
|------|------|-----------|
| `db.JSON` | MySQL JSON 列, 支持 null 安全 | JSON |
| `db.BitBool` | Go bool ↔ MySQL bit(1) | BIT(1) |
| `db.Datetime` | 格式化时间 `yyyy-MM-dd HH:mm:ss` | DATETIME |
| `db.StringArray` | JSON 字符串数组 | JSON |

### 9.3 核心业务模型

**Article** (`model/articles/articles.go`):
- 78 个字段, 动态表名 `coll_news_YYYY_MM`
- `AttachmentUrl` / `AttachmentType` 使用 `db.JSON`
- `GetTableName(year, month)` 方法实现月分表

**Content** (`model/articles/content.go`):
- 文章正文, 动态表名 `coll_news_data_YYYY_MM`

**Attachment** (`model/attachment/attachment.go`):
- 表名 `fujian`, 附件文件管理

**PromptManagement** (`model/prompt/prompt_management.go`):
- 使用 GVA_MODEL 基类, 提示词管理
- 字段: type (1:公告 2:职位), content, exam_type, date (JSON), status, phase_status, db_status

**PromptExeRecord** (`model/prompt/prompt_exe_record.go`):
- 提示词执行记录

**AnnouncementDetail** (`model/announcement_detail/`):
- 公告详情, 支持扩展字段 (year, type_id, url, release_date)

**PositionBaseDetailPhase** (`model/position_base/`):
- AI 解析结果: phase_data (JSON), final_phase_data (JSON), phase_status, push_status

### 9.4 数据库表命名

| 类型 | 规则 | 示例 |
|------|------|------|
| 系统表 | `sys_` 前缀, 复数 | `sys_users`, `sys_authorities` |
| 文章主表 | 按月分表 | `coll_news_2024_03` |
| 文章内容表 | 按月分表 | `coll_news_data_2024_03` |
| 业务表 | 单数, 无前缀 | `fujian`, `prompt_management`, `announcement_detail` |
| 采集节点 | 固定表 | `all_collection_node` |
| 分类 | 固定表 | `type_menu`, `type_job` |
| 关键词 | 固定表 | `keywordgl`, `searchword` |

### 9.5 系统模型 (model/system/) — 85+ 文件

核心: SysUser, SysAuthority, SysApi, SysBaseMenu, SysOperationRecord
业务: Area (地区层级), Cat (分类), Type (类型), SysCaiji (采集节点), Keyword, DisUseKeyword, AdoptWord, Years
系统: JwtBlacklist, SysDictionary, AutoCode, Casbin, InitDB

---

## 10. 数据查询模式

### 10.1 动态表名

```go
// 模型定义
func (Article) GetTableName(year, month string) string {
    return "coll_news_" + year + "_" + month
}

// Service 使用
db := global.GVA_DB.Table(articles.Article{}.GetTableName(info.Year, info.Month))
```

### 10.2 链式条件构建

```go
db := global.GVA_DB.Table(tableName)
if len(info.Title) > 0 {
    db = db.Where("title like ?", "%"+info.Title+"%")
}
if info.HasAttachment == 1 {
    db = db.Where("attachment_url IS NOT NULL AND JSON_LENGTH(attachment_url) > 0")
}
// JSON 列过滤
if len(info.AttachmentTypes) > 0 {
    for _, t := range info.AttachmentTypes {
        conditions = append(conditions, "JSON_CONTAINS(attachment_type, ?)")
        args = append(args, fmt.Sprintf(`"%s"`, t))
    }
    db = db.Where(strings.Join(conditions, " OR "), args...)
}
err = db.Count(&total).Error
err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&list).Error
```

### 10.3 Map 条件查询 (Prompt 模块)

```go
db := global.GVA_DB.Model(&prompt.PromptManagement{})
if len(condition) > 0 {
    db = db.Where(condition)
}
db.Count(&total)
db.Order("id desc").Offset(offset).Limit(pageSize).Find(&info)
```

### 10.4 UNION ALL 跨月查询

```go
queries := []string{}
for _, table := range tables {
    query := "SELECT * FROM " + table + " WHERE 1=1"
    // 拼接条件...
    queries = append(queries, query)
}
unionQuery := strings.Join(queries, " UNION ALL ")
countQuery := "SELECT COUNT(*) FROM (" + unionQuery + ") AS combined"
```

### 10.5 事务

```go
global.GVA_DB.Transaction(func(tx *gorm.DB) error {
    // 批量删除操作
    return nil
})
```

---

## 11. 统一响应格式

```go
// model/common/response/response.go
type Response struct {
    Code int         `json:"code"`   // 0=成功, 7=失败
    Data interface{} `json:"data"`
    Msg  string      `json:"msg"`
}

// 成功
response.Ok(c)
response.OkWithMessage("创建成功", c)
response.OkWithData(data, c)
response.OkWithDetailed(response.PageResult{List, Total, Page, PageSize}, "获取成功!", c)

// 失败
response.FailWithMessage("参数错误!", c)
response.FailWithDetailed(data, "错误信息", c)
```

**分页**:
```go
// 请求: PageInfo { Page, PageSize, Keyword, ... }
// 响应: PageResult { List, Total, Page, PageSize }
```

---

## 12. Handler 编写模式

```go
func (a *ArticleApi) List(c *gin.Context) {
    var req request.ArticleList
    c.ShouldBindJSON(&req)                        // 绑定参数 (不检查绑定错误 — 项目惯例)

    if req.Year == "" || req.Month == "" {         // 手动校验
        response.FailWithMessage("年份和月份不能为空!", c)
        return
    }

    list, total, err := articleService.GetList(req)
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

**关键约定**:
- 参数绑定用 `c.ShouldBindJSON()`, 不检查返回的 error
- 业务校验手动进行, 不依赖 validator 标签 (少数 prompt 模块使用 `binding:"required"`)
- 错误信息用中文
- Handler 不直接操作数据库, 必须通过 Service 层

---

## 13. 日志规范

```go
global.GVA_LOG.Info("article publish", zap.Any("data", string(jsonBytes)))
global.GVA_LOG.Error("推送cms失败", zap.String("response", resp), zap.Error(err))
```

- **必须**: 使用 `global.GVA_LOG`, 不用 `fmt.Println` / `log.Println`
- 日志消息用中文
- 用 `zap.Error(err)` 附带错误, `zap.Any` / `zap.String` 附带上下文

---

## 14. 工具函数 (utils/)

### 核心工具

| 文件 | 功能 |
|------|------|
| `clamis.go` | JWT Claims 提取: GetClaims, GetUserID, GetUserUuid, GetUserInfo |
| `jwt.go` | JWT 令牌管理: NewJWT, CreateToken, CreateClaims, ParseToken |
| `hash.go` | Bcrypt 哈希: BcryptHash, BcryptCheck |
| `md5.go` | MD5 哈希 |
| `verify.go` | 数据验证框架: Verify, Rules (NotEmpty, Ge, Lt, Eq 等) |
| `request.go` | HTTP 请求封装: NewRequest, SendRequest, ForwardERPRequest |
| `erp.go` | ERP 服务调用: GetPositionList |
| `oss.go` | Aliyun OSS 操作: CreateOSSClient, UploadFileToOSS |
| `file_operations.go` | 文件操作: FileMove, FileExist, DownloadFile |
| `strings.go` | 字符串: FirstUpper, FirstLower, FilterHtmlTag |
| `fmt_plus.go` | 格式化: StructToMap, ArrayToString |
| `server.go` | 系统监控: CPU, RAM, Disk, OS |
| `human_duration.go` | 时间解析: ParseDuration (支持 'd' 天) |
| `directory.go` | 目录操作: PathExists, CreateDir |
| `checkPass.go` | 密码复杂度校验 |
| `zip.go` / `zipfiles.go` | ZIP 压缩/解压 |
| `breakpoint_continue.go` | 断点续传 |
| `db_automation.go` | 数据库清理: ClearTable |
| `injection_code.go` | AST 代码注入 |
| `reload.go` | Unix 进程重载 |

### 子目录

| 目录 | 功能 |
|------|------|
| `utils/ast/` | Go AST 操作 (自动代码生成/回滚) |
| `utils/upload/` | 多 OSS 上传适配 (Local, Aliyun, AWS, Qiniu, Tencent, Huawei) |
| `utils/timer/` | Cron 定时任务管理 |
| `utils/captcha/` | Redis 验证码存储 |
| `utils/ftputil/` | FTP 客户端 (上传/目录创建) |
| `utils/plugin/` | 插件接口 + Unix 加载器 |

### 测试文件

- `utils/human_duration_test.go`
- `utils/validator_test.go`
- `utils/ast/ast_auto_enter_test.go`
- `utils/ast/ast_gorm_test.go`
- `utils/ast/ast_router_test.go`
- `utils/ast/ast_rollback_test.go`
- `utils/timer/timed_task_test.go`

---

## 15. 插件系统

| 插件 | 路径 | 功能 |
|------|------|------|
| Email | `plugin/email/` | SMTP/TLS 邮件发送, 完整 MVC 结构 |
| WebSocket | `plugin/ws/` | WebSocket 连接管理 |
| Plugin Tool | `plugin/plugin-tool/` | 插件 API/菜单注册工具 |

Email 插件结构完整: api/ + router/ + service/ + config/ + global/ + model/ + utils/

---

## 16. 配置文件结构 (config.yaml)

```yaml
jwt:          # signing-key, expires-time (1d), buffer-time, issuer
zap:          # level (info), format (console), director (log/), show-line
system:       # env, addr (8888), db-type (mysql), oss-type, use-redis, iplimit-count
              # push-cms-api, push-caiji-api, cms-host, login-salt
redis:        # addr, password, username, db
mysql:        # path, port, db-name (offcn_caiji), username, password, pool 设置
mongo:        # path, port, db, username, password
captcha:      # key-long, img-width, img-height, open-captcha
timer:        # start, spec (@daily), detail (清理表配置)
cors:         # mode (strict-whitelist), whitelist
attachment:   # allow-ext, file-path, file-store-path, pic-path, ftp-host/port/user/pass
mall:         # domain, ak, sk, openDomain, pcDomain
erp:          # domain
autocode:     # 代码生成路径配置
```

**Docker 配置差异**: JWT 过期 7 天, Redis 使用 Docker 内网, use-redis=false

---

## 17. 外部服务集成

| 服务 | 用途 | 配置字段 |
|------|------|----------|
| CMS | 文章推送 | `system.push-cms-api` |
| 采集微服务 | 数据采集 | `system.push-caiji-api` (端口 8181) |
| ERP | 职位/地区/专业/证书查询 | `erp.domain` |
| Mall | OSS 令牌/商城 API | `mall.domain`, `mall.ak`, `mall.sk` |
| FTP | 附件上传/删除 | `attachment.ftp-*` |
| Aliyun OSS | 文件存储 | 通过 Mall API 获取临时凭证 |
| Aliyun RDS | MySQL 主库 | `mysql.*` |
| Aliyun Redis | 缓存/限流/验证码 | `redis.*` |

---

## 18. 编码规范速查

### 命名

| 维度 | 规范 |
|------|------|
| 文件名 | 小写 + 下划线: `sys_user.go`, `articles.go` |
| 结构体 | PascalCase: `ArticleApi`, `PromptService` |
| JSON (系统模型) | camelCase: `json:"userName"` |
| JSON (业务模型) | snake_case: `json:"child_type"` |
| GORM 列名 | snake_case: `gorm:"column:attachment_type"` |

### 必须遵守

- 使用 `response.OkWithDetailed` / `response.FailWithMessage` 统一响应
- 使用 `global.GVA_DB.Table()` 指定动态表名
- 服务依赖声明为 `enter.go` 中的包级变量
- 列表返回空数组而非 null
- OperationRecord 仅用于写操作
- Handler 不直接操作数据库

### 禁止

- 不用 RESTful 风格 (全部 POST + 动作名 URL)
- 不用 `time.Time` 做业务时间戳 (用 int Unix 秒)
- 不用 `fmt.Println` 打日志
- 不在 Handler 中直接操作数据库

---

## 19. 新增模块清单

1. `model/xxx/` — 模型 + `request/` + `response/`
2. `service/xxx/enter.go` — 服务组 → 注册到 `service/enter.go`
3. `api/v1/xxx/enter.go` — API 组 + 服务依赖 → 注册到 `api/v1/enter.go`
4. `router/xxx/enter.go` — 路由组 → 注册到 `router/enter.go`
5. `initialize/router.go` — 在 PrivateGroup/PublicGroup 中调用 `InitXxxRouter()`
6. `initialize/gorm.go` — 如有新表, 在 `RegisterTables()` 中添加 AutoMigrate

---

## 20. 关键文件速查

| 文件 | 用途 |
|------|------|
| `main.go` | 入口, 初始化序列 |
| `global/global.go` | 全局单例变量 |
| `initialize/router.go` | 路由注册总入口 |
| `model/common/response/response.go` | 统一响应函数 (Ok/Fail) |
| `model/common/request/common.go` | PageInfo 分页结构 |
| `model/db/structs.go` | 自定义 DB 类型 (JSON, Datetime, BitBool) |
| `middleware/jwt.go` | JWT 认证 |
| `middleware/casbin_rbac.go` | RBAC 权限 |
| `middleware/operation.go` | 审计日志 |
| `router/enter.go` | 路由组注册 + ERP 转发 |
| `config/config.go` | Server 配置顶层结构体 |
| `utils/clamis.go` | 获取当前用户信息 |
| `utils/request.go` | HTTP 请求 + ERP 转发 |
