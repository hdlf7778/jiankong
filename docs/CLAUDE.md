# docs/CLAUDE.md — 项目文档体系导航

本文件为 workspace 项目文档体系的索引和使用指南，帮助开发者和 AI 快速找到所需信息。

---

## 1. 文档地图

```
workspace/
├── AGENTS.md                          ← AI Agent 协作指南
├── CLAUDE.quick.md                    ← workspace 编码规范速查 (~140行)
├── WORK_MANUAL.md                     ← workspace 项目工作手册 (~900行)
├── WORK_MANUAL_QUICK.md               ← workspace 工作手册速查 (~130行)
├── backend/
│   ├── CLAUDE.md                      ← 后端专属开发指南 (Go/Gin/GORM, 20章)
│   └── ...                            ← 后端源码 (复制自 server/)
├── frontend/
│   ├── CLAUDE.md                      ← 前端专属开发指南 (Vue/Vite/Element Plus, 20章)
│   └── ...                            ← 前端源码 (复制自 web/)
└── docs/
    ├── CLAUDE.md                      ← 本文件: 文档体系导航 + 项目概览
    ├── schema/                        ← 数据库 Schema 文档
    │   ├── README.md                  ← Schema 文档导航
    │   ├── tables-overview.md         ← 全部表速查
    │   ├── business-models.md         ← 业务模型详情
    │   ├── system-models.md           ← 系统模型详情
    │   └── request-response.md        ← 请求/响应结构体
    └── api/                           ← API 接口文档
        ├── README.md                  ← API 文档导航
        ├── routes-overview.md         ← 全部路由速查
        ├── business-api.md            ← 业务接口详情
        ├── caiji-api.md               ← 采集&配置接口详情
        ├── system-api.md              ← 系统管理接口详情
        └── frontend-api-map.md        ← 前端 API 文件→后端路由映射

原始项目文档 (workspace 外):
├── CLAUDE.md                          ← 项目级全栈开发规范
├── CLAUDE.quick.md                    ← 精简版规范 (日常开发节省 token)
└── docs/
    ├── 项目工作手册.md                  ← 完整业务手册 (10章, 2100+行)
    └── 完整项目文件夹结构总览.md         ← 目录结构 + 文件用途说明
```

---

## 2. 各文档定位与内容

### 2.1 workspace 内文档

| 文档 | 定位 | 核心内容 |
|------|------|----------|
| `AGENTS.md` | AI Agent 协作指南 | 知识索引、工作规范、任务分解策略、已知问题 |
| `CLAUDE.quick.md` | 编码规范速查 (~140行) | 后端+前端强制规范、代码模板、禁止事项 |
| `WORK_MANUAL.md` | 项目工作手册 (~900行) | 10 章: 全景、架构、数据字典、API、业务流程、开发、测试、部署、问题、速查 |
| `WORK_MANUAL_QUICK.md` | 工作手册速查 (~130行) | 业务流程、数据库、部署、P0 问题精选 |
| `backend/CLAUDE.md` | 后端深度指南 (20 章) | 启动序列、全局单例、路由详表、中间件、数据模型、查询模式、配置结构、工具函数 |
| `frontend/CLAUDE.md` | 前端深度指南 (20 章) | Vite 配置、Pinia Store、HTTP 层、31个 API 模块、74页面、组件、样式体系 |
| `docs/CLAUDE.md` | 文档导航 + 项目概览 | 本文件 |
| `docs/schema/*.md` | 数据库 Schema (4文件) | 表总览、业务模型、系统模型、请求响应结构体 |
| `docs/api/*.md` | API 接口文档 (5文件) | 路由总览、业务API、采集API、系统API、前端API映射 |

### 2.2 项目根目录文档

| 文档 | 定位 | 核心内容 |
|------|------|----------|
| 根 `CLAUDE.md` | 全栈综合规范 (~750行) | 编码规范、命名约定、架构模式、新增模块清单、DO/DON'T |
| `CLAUDE.quick.md` | 日常速查 (~150行) | 从 CLAUDE.md 提炼的最核心 20% |
| `docs/项目工作手册.md` | 完整业务手册 (2117行) | 10 章: 项目全景、架构、数据字典、API、业务流程、开发运维、测试、部署、改进、速查 |
| `docs/完整项目文件夹结构总览.md` | 目录索引 (480行) | 完整目录树、文件用途、产生方式、阅读指引 |

---

## 3. 按场景查阅指南

### 3.1 新人入职

```
阅读顺序:
1. docs/项目工作手册.md 第1章 (项目全景)     → 理解业务和角色
2. docs/完整项目文件夹结构总览.md             → 了解文件组织
3. CLAUDE.quick.md                           → 掌握核心规范
4. workspace/backend/CLAUDE.md 或 frontend/  → 深入对应端技术细节
```

### 3.2 日常开发

| 任务 | 查阅文档 |
|------|----------|
| 后端新增接口 | `backend/CLAUDE.md` → 第12节 Handler 模式、第7节路由 |
| 前端新增页面 | `frontend/CLAUDE.md` → 第11.2节 标准列表页模式 |
| 新增完整模块 | 根 `CLAUDE.md` → 第9节 新增模块操作清单 |
| 查数据库表结构 | `docs/schema/` 或 `WORK_MANUAL.md` → 第3章 数据字典 |
| 查 API 接口 | `docs/api/` 或 `WORK_MANUAL.md` → 第4章 API 手册 |
| 理解业务流程 | `WORK_MANUAL.md` → 第5章 核心业务流程 |
| 部署相关 | `WORK_MANUAL.md` → 第8章 部署与运维 |

### 3.3 AI 辅助开发

| 场景 | 加载的文档 | 说明 |
|------|-----------|------|
| 简单改动 | `CLAUDE.quick.md` | 节省 token, 够用 |
| 后端复杂任务 | `backend/CLAUDE.md` | 全部后端细节 |
| 前端复杂任务 | `frontend/CLAUDE.md` | 全部前端细节 |
| 全栈任务 | 根 `CLAUDE.md` + 对应端 CLAUDE.md | 规范 + 细节 |
| 需要业务背景 | `docs/项目工作手册.md` 相关章节 | 按需加载章节 |

---

## 4. 项目工作手册章节速查

`docs/项目工作手册.md` 共 10 章:

| 章节 | 起始行 | 适合谁 | 内容 |
|------|--------|--------|------|
| 第1章 项目全景 | L5 | 所有人 | 一句话描述、核心角色、技术栈、外部依赖 |
| 第2章 架构解析 | L94 | 开发者/架构师 | 整体架构图、认证流程、数据流向、模块依赖 |
| 第3章 数据字典 | L355 | 后端开发 | 所有数据库表结构、字段说明、分表策略 |
| 第4章 API 手册 | L669 | 全栈开发 | 所有 API 路由、请求/响应格式、示例 |
| 第5章 核心业务流程 | L944 | 全栈开发 | 采集→认领→编辑→发布→AI解析 完整流程 |
| 第6章 开发运维手册 | L1304 | 开发者 | 本地开发、调试、配置、常见问题 |
| 第7章 测试与质量 | L1587 | 开发者 | 测试策略、测试文件、质量保障 |
| 第8章 部署与运维 | L1656 | 运维/DevOps | Docker/K8s/Nginx/Supervisor 部署 |
| 第9章 已知问题 | L1884 | 开发者 | 技术债务、改进建议 |
| 第10章 快速参考 | L1983 | 所有人 | 速查表、常用命令 |

---

## 5. 项目概览

### 5.1 一句话描述

中公教育采集系统是一个面向教育行业的**内容采集-审核-发布全流程管理平台**，从各招考网站自动采集公告信息，经人工审核编辑后发布到 CMS 系统，并通过 AI 大模型对公告内容进行结构化解析入库。

### 5.2 核心业务流程

```
爬虫采集 → 未认领列表 → 编辑认领/分类 → 文章编辑(富文本/附件/公告字段)
  → 发布(写入分月表 + 推送CMS) → AI Prompt解析 → 结构化数据入库ERP
```

### 5.3 核心角色

| 角色 | 职责 |
|------|------|
| 编辑人员 | 认领采集数据 → 编辑文章 → 发布 |
| 运营人员 | 创建 Prompt → AI 解析公告 → 审核结果 → 入库 ERP |
| 超级管理员 | 用户/角色/菜单/API 权限管理 |
| 采集设置管理员 | 维护分类树、地区、关键词等基础数据 |

### 5.4 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.18 + Gin 1.7.0 + GORM 1.23.4 + Casbin + Zap + Viper |
| 前端 | Vue 3.2.25 + Vite 3.0.1 + Element Plus 2.2.30 + Pinia |
| 数据 | MySQL (Aliyun RDS) + MongoDB + Redis |
| 存储 | Aliyun OSS + FTP |
| 部署 | Docker + Nginx + Supervisor + K8s |

### 5.5 服务端口

| 服务 | 端口 |
|------|------|
| 后端 API (Gin) | 8888 |
| 前端开发 (Vite) | 8889 |
| 采集微服务 (爬虫) | 8181 |
| MySQL | 3306 |
| Redis | 6379 |
| MongoDB | 27017 |

### 5.6 外部服务依赖

| 服务 | 用途 |
|------|------|
| CMS (`cms.offcn.com:88`) | 文章发布后推送 webhook |
| ERP (`erp.eoffcn.com`) | 职位/解析数据入库, Prompt 路由转发 |
| Mall API (`api.eoffcn.com`) | OSS 令牌获取 |
| FTP (`103.10.85.41:1021`) | 附件文件存储 |
| Aliyun OSS | 文章内附件/图片上传 |
| 爬虫微服务 (`:8181`) | 数据采集引擎 |

---

## 6. 业务模块速查

### 后端模块

| 模块 | 路由组 | 功能 | 关键技术点 |
|------|--------|------|-----------|
| articles | `/article` | 文章 CRUD + 发布 + CMS 推送 | 动态分表 `coll_news_YYYY_MM`, UNION ALL 跨月查询 |
| attachment | `/attachment` | 附件上传/下载/删除 | FTP 操作, 图片/文档 URL 分离 |
| prompt | `/prompt` | AI 提示词管理 + 执行 | ERP 转发, Map 条件查询, 状态机 |
| announcement_detail | `/announcementDetail` | 公告详情列表 | 状态筛选, 文章关联 |
| system | 多个子路由 | 用户/角色/菜单/地区/分类/统计/关键词 | GVA 框架核心 + 业务扩展 |

### 前端页面

| 目录 | 页面 | 功能 |
|------|------|------|
| `view/caiji/` | 采集列表 (未认领/已认领/废弃/备份) | 核心入口, TinyMCE 编辑, 批量操作 |
| `view/article/` | 文章列表/编辑/统计 | 分类/地区级联, 附件管理 |
| `view/attachment/` | 附件管理 | FTP 上传, 文件备注 |
| `view/promptManager/` | 提示词列表/数据解析/实体属性 | AI 解析, ERP 入库 |
| `view/caijiSet/` | 地区/分类/类型/关键词/年份配置 | 基础数据维护 |
| `view/caijiStat/` | 数量统计/待处理统计 | 数据报表 |
| `view/superAdmin/` | 用户/角色/菜单/API/字典/审计 | 系统管理 |

---

## 7. 文档维护规则

### 7.1 产生方式

| 文档 | 产生方式 | 维护者 |
|------|----------|--------|
| `AGENTS.md` | AI 生成 | AI 生成, **人工审核** |
| `CLAUDE.quick.md` | AI 从 CLAUDE.md 提炼 | AI 生成, **人工审核** |
| `WORK_MANUAL.md` | AI 编写 | AI 生成, **人工审核** |
| `WORK_MANUAL_QUICK.md` | AI 从 WORK_MANUAL.md 提炼 | AI 生成, **人工审核** |
| `backend/CLAUDE.md` | AI 扫描 backend/ 生成 | AI 生成, **人工审核** |
| `frontend/CLAUDE.md` | AI 扫描 frontend/ 生成 | AI 生成, **人工审核** |
| `docs/CLAUDE.md` | AI 生成 | AI 生成, **人工审核** |
| `docs/schema/*.md` | AI 扫描 model/ 生成 | AI 生成, **人工审核** |
| `docs/api/*.md` | AI 扫描 router/api/ 生成 | AI 生成, **人工审核** |
| 根 `CLAUDE.md` | AI 扫描 server/ + web/ 生成 | AI 生成, **人工审核** |
| `CLAUDE.quick.md` | 人工从 CLAUDE.md 提炼 | **人工编写** |
| `docs/项目工作手册.md` | 人工编写 | **人工编写** (AI 无法替代) |
| `docs/完整项目文件夹结构总览.md` | AI 生成 | AI 生成, **人工审核** |

### 7.2 更新时机

| 事件 | 需更新的文档 |
|------|-------------|
| 新增业务模块 | `backend/CLAUDE.md`, `frontend/CLAUDE.md`, 根 `CLAUDE.md`, `docs/项目工作手册.md` |
| 修改数据库表结构 | `docs/项目工作手册.md` 第3章 |
| 新增/修改 API | `docs/项目工作手册.md` 第4章 |
| 修改部署配置 | `docs/项目工作手册.md` 第8章 |
| 修改编码规范 | 根 `CLAUDE.md`, `CLAUDE.quick.md` |
| 新增工具/依赖 | 对应端的 `backend/CLAUDE.md` 或 `frontend/CLAUDE.md` |

### 7.3 三条核心原则

> **原则一: 文档是索引, 不是代码替代品**
> CLAUDE.md 系列提供规范和导航, AI 开发时必须读取实际代码文件。

> **原则二: 业务文档必须人工维护**
> `docs/项目工作手册.md` 包含业务背景、架构决策、数据流等, 只有人知道为什么这样设计。

> **原则三: AI 生成文档必须人工审核**
> 所有 AI 生成的 CLAUDE.md 在采用前必须经过人工审核确认, 避免幻觉和错误传播。
