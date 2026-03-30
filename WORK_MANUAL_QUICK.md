# 项目工作手册 — 速查版

> 从 `WORK_MANUAL.md` 提炼的核心 20%。完整版共 10 章 ~900 行。

---

## 项目一句话

中公教育采集系统：招考网站**爬虫采集 → 人工审核编辑 → 发布 CMS → AI 结构化解析 → 入库 ERP**。

## 核心角色

| 角色 | 干什么 |
|------|--------|
| 编辑人员 | 认领采集数据 → 编辑文章 → 发布 |
| 运营人员 | 创建 Prompt → AI 解析公告 → 审核 → 入库 ERP |
| 超级管理员 | 用户/角色/菜单/API 权限管理 |
| 采集设置管理员 | 维护分类、地区、关键词等基础数据 |

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.18 + Gin 1.7.0 + GORM 1.23.4 + Casbin + Zap |
| 前端 | Vue 3.2 + Vite 3.0 + Element Plus 2.2 + Pinia |
| 数据 | MySQL 5.7+ (阿里云 RDS) + MongoDB + Redis |
| 外部 | CMS (`cms.offcn.com:88`) · ERP (`erp.eoffcn.com`) · OSS · FTP |

## 端口

后端 `8888` · 前端 `8889` · 爬虫 `8181` · MySQL `3306` · Redis `6379` · MongoDB `27017`

---

## 架构要点

```
四层: Router → API Handler → Service → Model (禁止跨层)
每层 enter.go 注册到父级，汇入 initialize/router.go
```

- **认证**: JWT (`x-token`) + Casbin RBAC — **当前已注释，上线前必须恢复**
- **分表**: 文章按月 `coll_news_YYYY_MM` + `coll_news_data_YYYY_MM`，查询必传 year/month
- **统一响应**: `{code: 0/7, data: {}, msg: "中文"}`
- **ERP 转发**: 透明代理，**无超时配置**

---

## 数据库速查

### 表分组

| 类型 | 示例 | 特点 |
|------|------|------|
| 系统表 | `sys_users`, `sys_authorities`, `casbin_rule` | GVA 框架，软删除 |
| 文章分表 | `coll_news_2024_03`, `coll_news_data_2024_03` | 按月，ID 一一对应 |
| 业务表 | `fujian`, `prompt_management`, `announcement_detail` | 单数命名，不分表 |
| 基础数据 | `area`, `type_menu`, `type_job`, `keywordgl`, `years` | 树形/列表 |

### 关键字段

| 字段 | 含义 |
|------|------|
| `ggtype` | 公告类型: 1否(非公告) 2一般公告 3重要公告 |
| `status` (文章) | 0草稿 / 1已发布 |
| `status` (提示词) | 0草稿 / 1上线 / 2下线 |
| `inputtime` | Unix 秒时间戳 |

---

## 核心业务流程

### 发布流程

```
编辑点发布 → 写 coll_news_YYYY_MM → 写 coll_news_data_YYYY_MM
  → 更新采集状态 → [多分类循环插入(无事务!)] → 同步推送 CMS(失败仅记日志)
```

### 采集生命周期

```
爬虫写入(待认领) → 认领 → 发布 / 废弃
                          废弃 → 恢复(待认领)
              待认领 → 备份 → 恢复
```

### AI 解析流程

```
选文章+提示词 → 组装 Prompt → 转发 ERP → ERP 调 AI → 返回结构化数据
  → 写入 prompt_exe_record → 人工审核 → 确认入库 ERP
```

---

## 开发速查

### 命令

```bash
cd workspace/backend  && go run main.go        # 后端
cd workspace/frontend && npm run serve         # 前端
cd workspace/backend  && go test ./utils/...   # 测试
```

### 新增模块

**后端 5 步**: `model/xxx/` → `service/xxx/` → `api/v1/xxx/` → `router/xxx/` → `initialize/router.go`

**前端 3 步**: `api/xxx.js` → `view/xxx/index.vue` → 后台菜单管理添加

### 关键文件

| 文件 | 必看 |
|------|------|
| `backend/main.go` | 入口 + 初始化序列 |
| `backend/initialize/router.go` | 路由注册总入口 |
| `backend/global/global.go` | 全局单例 (DB/Redis/Log) |
| `backend/model/common/response/response.go` | 统一响应 |
| `backend/router/enter.go` | 路由组注册 + ERP 转发 |
| `backend/api/v1/articles/articles.go` | 最复杂业务(文章发布) |
| `frontend/src/utils/request.js` | Axios 封装 |
| `frontend/src/permission.js` | 动态路由守卫 |

---

## 部署速查

| 方式 | 场景 | 配置 |
|------|------|------|
| 裸机 | 开发/测试 | `config.yaml` + Nginx + Supervisor |
| Docker Compose | 小规模生产 | `deploy/docker-compose/` |
| Kubernetes | 大规模生产 | `deploy/kubernetes/` |

**Nginx 核心**: `/api/` → proxy_pass `127.0.0.1:8888/`，SPA `try_files → /index.html`

**超时注意**: Nginx 120s / Go(Win) 20s / Go(Unix) 60s / 附件下载 6min / ERP **无超时**

---

## 致命问题 (P0)

| 问题 | 影响 | 修复 |
|------|------|------|
| `var wg *sync.WaitGroup` 未初始化 | Analysis() panic | 改 `var wg sync.WaitGroup` |
| `log.Fatal(err)` 附件上传失败 | 进程终止 | 改 `response.FailWithMessage` |
| JWT+Casbin 鉴权被注释 | 无认证 | 取消注释 `router.go:58-59` |
| `http.Client{}` 无超时 (ERP转发) | 连接泄漏 | 加 `Timeout: 30*time.Second` |

---

## 何时读完整版

| 需求 | 去哪 |
|------|------|
| 完整表结构/ER图 | `WORK_MANUAL.md` §3 或 `docs/schema/` |
| 全部 API 接口 | `WORK_MANUAL.md` §4 或 `docs/api/` |
| 业务流程时序图 | `WORK_MANUAL.md` §5 |
| 新增模块代码示例 | `WORK_MANUAL.md` §6.5 |
| 故障排查手册 | `WORK_MANUAL.md` §8.7 |
| 完整已知问题列表 | `WORK_MANUAL.md` §9 |
| 编码规范/代码模板 | `CLAUDE.quick.md` 或 `CLAUDE.md` |
| 后端深度技术细节 | `backend/CLAUDE.md` (20 章) |
| 前端深度技术细节 | `frontend/CLAUDE.md` (20 章) |
