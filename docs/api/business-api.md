# 业务接口文档

本文件描述文章管理、附件管理、提示词管理和公告详情的 API 接口。

---

## 1. 文章管理

- **路由前缀**: `/article`
- **Handler**: `ArticleApi` (`server/api/v1/articles/articles.go`)
- **Router**: `server/router/articles/articles.go`

### 1.1 POST `/article/list` — 文章列表

- **审计日志**: 无
- **请求体**: `request.ArticleList`

```json
{
  "page": 1,
  "pageSize": 10,
  "orderKey": "id",
  "desc": true,
  "year": "2024",          // 必填
  "month": "03",           // 必填
  "title": "公务员",        // 可选: 标题模糊搜索
  "typeid": 1,             // 可选: 考试类型
  "catid": 0,              // 可选: 分类
  "parent_type": 0,        // 可选: 父栏目
  "child_type": 0,         // 可选: 子栏目
  "areaid": 0,             // 可选: 地区
  "cityid": 0,             // 可选: 城市
  "county": 0,             // 可选: 区县
  "username": "",          // 可选: 发布人
  "gg_type": 0,            // 可选: 公告类型
  "caijiTimeStart": 0,     // 可选: 时间范围
  "caijiTimeEnd": 0,
  "attachment_types": [],   // 可选: 附件类型筛选
  "has_attachment": 0,      // 可选: 0全部 1有附件 2无附件
  "analysis_status": 0,    // 可选: 解析状态
  "allccid": ""            // 可选: 总编辑库id
}
```

- **响应**: `PageResult` 包含 `response.List[]`

```json
{
  "code": 0,
  "data": {
    "list": [{
      "id": 1, "title": "...", "typename": "公务员",
      "catname": "招考", "area_name": "北京", "city_name": "海淀",
      "parent_name": "...", "child_name": "...",
      "inputtime": 1710000000, "attachment_url": [...],
      "analysis_status": 0, "has_attachment": true
    }],
    "total": 100, "page": 1, "pageSize": 10
  },
  "msg": "获取成功!"
}
```

### 1.2 GET `/article/getArticleInfo` — 文章详情

- **审计日志**: 无
- **请求参数** (Query): `id=1&year=2024&month=03`
- **响应**: `response.Info` (Article 全部字段 + Content 正文)

### 1.3 POST `/article/publish` — 文章发布

- **审计日志**: 有
- **请求体**: `request.Article`

```json
{
  "id": 0,                     // 0=新增, >0=编辑
  "title": "公告标题",
  "content": "<p>正文HTML</p>",
  "typeid": 1,
  "catid": 2,
  "parent_type": 3,
  "child_type": 4,
  "areaid": 110,
  "cityid": 1101,
  "year": "2024",
  "table_year": "2024",        // 目标表年份
  "table_month": "03",         // 目标表月份
  "cat_multi": [[1,2],[3,4]],  // 多分类
  "attachments": ["url1"],     // 附件列表
  "add_introduce": true,       // 是否自动生成简介
  "introcude_length": 100,     // 简介长度
  "bmsj_start": 1710000000,    // 报名开始时间
  "bmsj_end": 1710100000,      // 报名结束时间
  "...": "其余 Article 字段"
}
```

- **响应**: `OkWithMessage("操作成功!", c)` 或 `FailWithMessage(...)`
- **业务逻辑**: 写入分月表 → 推送 CMS webhook → 更新采集状态

### 1.4 POST `/article/delete` — 删除文章

- **审计日志**: 有
- **请求体**: `request.ArticleDel`

```json
{
  "ids": [1, 2, 3],
  "year": "2024",
  "month": "03"
}
```

### 1.5 POST `/article/getCount` — 文章统计

- **请求体**: `request.ArticleCount`

```json
{
  "year": "2024",
  "month": "03",
  "start_time": 1710000000,
  "end_time": 1710100000
}
```

- **响应**: 按用户和公告类型统计的文章数量列表

### 1.6 POST `/article/getOssUploadToken` — 获取 OSS 上传令牌

- **请求体**: 空或任意
- **响应**: 阿里云 OSS STS 临时凭证 (AccessKeyId, AccessKeySecret, SecurityToken, Endpoint, BucketName)

### 1.7 POST `/article/downloadArticleAttachment` — 下载附件

- **请求体**: `request.DownloadArticleAttachment`

```json
{ "y_m": "2024_03" }
```

### 1.8 POST `/article/uploadArticleAttachment` — 上传附件

- **请求体**: `request.UploadArticleList` (包含 OSS 凭证)

### 1.9 POST `/article/analysis` — AI 解析

- **请求体**: `request.Analysis`

```json
{
  "year": "2024",
  "month": "03",
  "ids": [1, 2, 3]
}
```

- **业务逻辑**: 批量提交文章到 AI 解析队列

### 1.10 POST `/article/rangeList` — 离散时间范围查询

- **请求体**: `request.ArticleList` (使用 `months` 字段)

```json
{
  "page": 1,
  "pageSize": 10,
  "months": ["2024-01", "2024-03", "2024-05"],
  "range_order_key": "inputtime",
  "range_desc": true,
  "analysis_status": 2
}
```

- **业务逻辑**: 跨多月表 UNION ALL 查询已解析公告

---

## 2. 附件管理

- **路由前缀**: `/attachment`
- **Handler**: `AttachmentApi` (`server/api/v1/attachment/attachment.go`)
- **审计日志**: 全部有

### 2.1 POST `/attachment/list` — 附件列表

- **请求体**: `request.ListRequest`

```json
{
  "page": 1, "pageSize": 10,
  "filename": "",   // 可选: 文件名搜索
  "filenote": ""    // 可选: 备注搜索
}
```

- **响应**: `PageResult` 包含 `Attachment[]`

### 2.2 POST `/attachment/upload` — 上传附件

- **请求方式**: `multipart/form-data`
- **响应**: 返回 FTP 文件路径列表

### 2.3 POST `/attachment/uploadData` — 保存上传数据

- **请求体**: `request.UploadData`

```json
{
  "username": "admin",
  "biaoqian": "标签",
  "file_data": [
    { "filepath": "/path/to/file", "filename": "file.pdf" }
  ]
}
```

### 2.4 POST `/attachment/editFileInfo` — 修改附件备注

- **请求体**: 附件信息 (aid, filenote)

### 2.5 POST `/attachment/deleteFile` — 删除附件

- **请求体**: 附件 id

---

## 3. 提示词管理

- **路由前缀**: `/prompt`
- **Handler**: `PromptApi` (`server/api/v1/prompt/prompt.go`)
- **审计日志**: 无

### 3.1 POST `/prompt/list` — 提示词列表

- **请求体**: `request.List`

```json
{
  "page": 1, "page_size": 10,
  "type": 1,            // 可选: 1公告 2职位
  "exam_type": 0,       // 可选: 考试类型
  "phase_status": 0,    // 可选: 解析状态
  "db_status": 0        // 可选: 入库状态
}
```

- **响应**: `PageResult` 包含 `PromptManagement[]`

### 3.2 POST `/prompt/add` — 新增提示词

- **请求体**: `request.Add`

```json
{
  "type": 1,
  "content": "提示词内容...",
  "exam_type": 1,
  "date": ["2024-01", "2024-03"],
  "num": 1,
  "username": "admin"
}
```

### 3.3 POST `/prompt/listDetail` — 提示词详情列表

- **请求体**: `request.ListDetail`

```json
{
  "prompt_id": 1,
  "page": 1, "page_size": 10
}
```

- **响应**: 关联的文章/职位解析结果列表

### 3.4 POST `/prompt/edit` — 编辑提示词

- **请求体**: `request.Edit`

```json
{
  "id": 1,
  "content": "新的提示词内容",
  "exam_type": 2
}
```

### 3.5 POST `/prompt/toGraph` — 入库操作

- **请求体**: `{ "id": 1 }` (提示词ID)
- **业务逻辑**: 将解析结果推送到 ERP 入库

### 3.6 POST `/prompt/delete` — 删除提示词

- **请求体**: `{ "id": 1 }`
- **业务逻辑**: 软删除 (设置 status=1)

### 3.7 POST `/prompt/exec` — 执行提示词

- **请求体**: `request.Exec`

```json
{
  "id": 1,
  "year": 2024,
  "mouth": 3
}
```

- **业务逻辑**: 触发 AI 对指定月份的文章进行提示词解析

### 3.8-3.13 ERP 转发接口

以下接口透传到 ERP 系统:

| 路由 | ERP 路径 | 功能 |
|------|---------|------|
| `POST /prompt/updateAIGC` | `/api/caiJi/updateAIGC` | 更新AI解析数据 |
| `POST /prompt/getMajorList` | `/api/caiJi/majors/list` | 获取专业数据 |
| `POST /prompt/getDistrictTreeList` | `/api/caiJi/districtTree/list` | 获取地区树 |
| `POST /prompt/getCommonConfig` | `/api/caiJi/getCommonConfig` | 获取通用配置 |
| `POST /prompt/graphPosition` | `/api/caiJi/position/graphPosition` | 匹配职位 |
| `POST /prompt/getAllQualificationCertificate` | `/api/caiJi/getAllQualificationCertificate` | 资格证书 |

---

## 4. 公告详情

- **路由前缀**: `/announcementDetail`
- **Handler**: `AnnouncementDetailApi` (`server/api/v1/announcement_detail/announcement_detail.go`)
- **审计日志**: 无

### 4.1 POST `/announcementDetail/list` — 公告详情列表

- **请求体**: `request.List`

```json
{
  "page": 1, "page_size": 10,
  "announcement_id": 0,   // 可选: 公告id
  "title": "",             // 可选: 标题搜索
  "status": 0              // 可选: 状态筛选
}
```

- **响应**: `PageResult` 包含 `AnnouncementDetailWithExtra[]`
