# 任务监控功能 - 实施计划

> 来源 PRD：`docs/prd/任务监控.md` | 创建日期：2026-03-30

---

## Goal

在采集系统「文章管理」下新增「任务监控」子菜单，实现职位表录入、公告解析、职位解析三个环节的全链路状态可视化、异常定位与重试、状态变更记录、提示词灵活管控。

## Context

### 动机

业务老师在文章编辑完成后，需要上传职位表并依次进行公告解析和职位解析。当前缺少全链路监控，异常处理效率低、排障困难。本功能提供统一的任务监控界面，涵盖统计概览、筛选搜索、任务列表、详情弹窗、重新解析等能力。

### 约束

- 后端：Go 1.18 + Gin + GORM + MySQL，遵循 4 层架构（model/service/api/router）
- 前端：Vue 3 + Element Plus + Pinia，Composition API + `<script setup>`
- 菜单为后端动态加载，需在 `sys_base_menu` 中注册
- 文章表按年月分表（`coll_news_YYYY_MM`），任务监控表为独立表
- 重新解析直接调用 ERP 解析接口（参考 ForwardERPRequest 模式），不走 prompt 模块
- 考试类型存 int (typeid)，关联 `type_job` 表，前端动态加载
- PRD 补充：公告解析提示词内容也需存储（PRD 原文仅提及职位解析提示词内容）
- 所有时间精确到秒，格式 `YYYY-MM-DD HH:mm:ss`

### 当前状态 vs 目标状态

| 维度 | 当前 | 目标 |
|------|------|------|
| 录入状态监控 | 无 | 统一任务列表实时展示 |
| 解析异常处理 | 手动查数据库 | 页面内查看报错+一键重解 |
| 状态变更追溯 | 无记录 | 完整时间线记录 |
| 提示词管理 | 仅在提示词模块 | 重解时可查看/编辑提示词 |
| 批量操作 | 无 | 支持批量重解公告/职位 |

---

## Architecture

### 后端新增模块

```
backend/
├── model/taskmonitor/
│   ├── task_monitor.go          # 主模型
│   ├── request/task_monitor.go  # 请求 DTO
│   └── response/task_monitor.go # 响应 DTO
├── service/taskmonitor/
│   ├── enter.go                 # ServiceGroup 注册
│   └── task_monitor.go          # 业务逻辑
├── api/v1/taskmonitor/
│   ├── enter.go                 # ApiGroup 注册
│   └── task_monitor.go          # HTTP Handler
└── router/taskmonitor/
    ├── enter.go                 # RouterGroup 注册
    └── task_monitor.go          # 路由定义
```

### 前端新增文件

```
frontend/src/
├── api/taskMonitor.js           # API 请求函数
└── view/taskMonitor/
    ├── index.vue                # 路由 wrapper (keep-alive)
    └── taskMonitorList.vue      # 主列表页
```

### API 接口设计

| 路由 | 方法 | 说明 |
|------|------|------|
| `/taskMonitor/list` | POST | 任务列表（分页+筛选） |
| `/taskMonitor/detail` | POST | 任务详情（含状态变更记录） |
| `/taskMonitor/stats` | POST | 今日统计概览（5 个指标） |
| `/taskMonitor/reparse` | POST | 单个重新解析（公告/职位） |
| `/taskMonitor/batchReparse` | POST | 批量重新解析 |

---

## Execution Plan

```yaml
tasks:
  - id: "001"
    subject: "后端 Model 层 - 数据模型定义"
    slug: "backend-model"
    type: "impl"
    depends-on: []
  - id: "002"
    subject: "后端 Service 层 - 业务逻辑"
    slug: "backend-service"
    type: "impl"
    depends-on: ["001"]
  - id: "003"
    subject: "后端 API + Router 层 - HTTP 接口"
    slug: "backend-api-router"
    type: "impl"
    depends-on: ["002"]
  - id: "004"
    subject: "后端注册 - 路由/模型/enter.go 集成"
    slug: "backend-registration"
    type: "impl"
    depends-on: ["003"]
  - id: "005"
    subject: "前端 API 模块"
    slug: "frontend-api"
    type: "impl"
    depends-on: []
  - id: "006"
    subject: "前端页面框架 + 统计概览"
    slug: "frontend-page-stats"
    type: "impl"
    depends-on: ["005"]
  - id: "007"
    subject: "前端筛选搜索区"
    slug: "frontend-search-filter"
    type: "impl"
    depends-on: ["006"]
  - id: "008"
    subject: "前端任务列表表格"
    slug: "frontend-task-table"
    type: "impl"
    depends-on: ["007"]
  - id: "009"
    subject: "前端任务详情弹窗"
    slug: "frontend-task-detail-dialog"
    type: "impl"
    depends-on: ["008"]
  - id: "010"
    subject: "前端重新解析弹窗（单个+批量）"
    slug: "frontend-reparse-dialogs"
    type: "impl"
    depends-on: ["009"]
  - id: "011"
    subject: "前端菜单注册 + 路由集成"
    slug: "frontend-menu-route"
    type: "impl"
    depends-on: ["010"]
  - id: "012"
    subject: "前后端联调 + UI 细节校准"
    slug: "integration-polish"
    type: "impl"
    depends-on: ["004", "011"]
```

## Task File References

- [Task 001: 后端 Model 层](./task-001-backend-model.md)
- [Task 002: 后端 Service 层](./task-002-backend-service.md)
- [Task 003: 后端 API + Router 层](./task-003-backend-api-router.md)
- [Task 004: 后端注册集成](./task-004-backend-registration.md)
- [Task 005: 前端 API 模块](./task-005-frontend-api.md)
- [Task 006: 前端页面框架 + 统计概览](./task-006-frontend-page-stats.md)
- [Task 007: 前端筛选搜索区](./task-007-frontend-search-filter.md)
- [Task 008: 前端任务列表表格](./task-008-frontend-task-table.md)
- [Task 009: 前端任务详情弹窗](./task-009-frontend-task-detail-dialog.md)
- [Task 010: 前端重新解析弹窗](./task-010-frontend-reparse-dialogs.md)
- [Task 011: 前端菜单注册](./task-011-frontend-menu-route.md)
- [Task 012: 前后端联调](./task-012-integration-polish.md)

## PRD Coverage

所有 PRD 功能点均已覆盖：

| PRD 章节 | 对应 Task |
|----------|-----------|
| 3. 数据模型 | Task 001 |
| 4.1 统计概览 | Task 002 (stats service) + Task 006 (UI) |
| 4.2 筛选搜索 | Task 002 (list service) + Task 007 (UI) |
| 4.3 任务列表 | Task 003 (list API) + Task 008 (UI) |
| 4.4 任务详情弹窗 | Task 003 (detail API) + Task 009 (UI) |
| 4.5 重新解析弹窗（单个） | Task 003 (reparse API) + Task 010 (UI) |
| 4.6 批量重新解析弹窗 | Task 003 (batchReparse API) + Task 010 (UI) |
| 5. 业务流程 | Task 002 (状态流转逻辑) |
| 6. 状态定义与流转 | Task 001 (枚举) + Task 002 (流转规则) |
| 8. UI 设计规范 | Task 006-010 (各 UI 组件) |
| 2.1 菜单位置 | Task 011 |

## Dependency Chain

```
001 (Model) ──→ 002 (Service) ──→ 003 (API/Router) ──→ 004 (Registration) ──┐
                                                                              ├──→ 012 (联调)
005 (FE API) ──→ 006 (Page+Stats) ──→ 007 (Search) ──→ 008 (Table) ──→ 009 (Detail) ──→ 010 (Reparse) ──→ 011 (Menu) ──┘
```

后端线（001→002→003→004）和前端线（005→006→...→011）可并行推进，最终在 Task 012 汇合联调。
