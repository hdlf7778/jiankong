# workspace/docs/schema/ — 数据库 Schema 文档

本目录包含项目所有 GORM 模型的结构化文档，从 `server/model/` 源码扫描生成。

---

## 文件索引

| 文件 | 内容 | 表数量 |
|------|------|--------|
| [tables-overview.md](tables-overview.md) | 所有数据库表总览 + 分表策略 + 自定义类型 | 全部 |
| [business-models.md](business-models.md) | 业务模型: 文章、附件、提示词、公告、职位 | 10 表 |
| [system-models.md](system-models.md) | 系统模型: 用户、角色、菜单、地区、分类、采集等 | 22 表 |
| [request-response.md](request-response.md) | 请求/响应结构体: 所有 API 的入参/出参定义 | — |

---

## 使用场景

| 需求 | 查阅文件 |
|------|----------|
| 快速查找某张表的结构 | `tables-overview.md` 表名索引 |
| 了解文章/附件字段详情 | `business-models.md` |
| 了解用户/角色/权限表 | `system-models.md` |
| 编写 API 时查参数结构 | `request-response.md` |
| 了解分表策略和自定义类型 | `tables-overview.md` |

---

## 维护规则

- **产生方式**: AI 扫描 `server/model/` 源码生成
- **更新时机**: 新增/修改数据库表结构时
- **审核要求**: 人工审核确认后方可采用
