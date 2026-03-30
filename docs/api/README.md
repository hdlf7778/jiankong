# workspace/docs/api/ — API 接口文档

本目录包含项目所有后端 API 的完整文档，从 `server/router/` 和 `server/api/v1/` 源码扫描生成。

---

## 文件索引

| 文件 | 内容 | 接口数量 |
|------|------|----------|
| [routes-overview.md](routes-overview.md) | 全部路由总览 + 认证机制 + 响应格式 + ERP 转发 | 全部 |
| [business-api.md](business-api.md) | 业务接口: 文章、附件、提示词、公告详情 | ~30 |
| [system-api.md](system-api.md) | 系统接口: 用户、角色、菜单、API管理、字典、审计等 | ~40 |
| [caiji-api.md](caiji-api.md) | 采集接口: 采集节点/列表、地区、分类、类型、关键词、认领词、年份、统计 | ~50 |
| [frontend-api-map.md](frontend-api-map.md) | 前端 API 文件与后端路由的对应关系 | 31 文件 |

---

## 使用场景

| 需求 | 查阅文件 |
|------|----------|
| 快速查找某个接口的路径和方法 | `routes-overview.md` |
| 了解文章/附件/提示词接口详情 | `business-api.md` |
| 了解用户/角色/权限相关接口 | `system-api.md` |
| 了解采集/地区/分类等接口 | `caiji-api.md` |
| 前端调用对应后端哪个接口 | `frontend-api-map.md` |

---

## 维护规则

- **产生方式**: AI 扫描 `server/router/` + `server/api/v1/` 源码生成
- **更新时机**: 新增/修改 API 接口时
- **审核要求**: 人工审核确认后方可采用
