# 业务模型 Schema

本文件描述所有业务相关的 GORM 模型，对应 `server/model/articles/`、`server/model/attachment/`、`server/model/prompt/`、`server/model/announcement_detail/`、`server/model/position_base/` 目录。

---

## 1. Article (文章主表)

- **源文件**: `server/model/articles/articles.go`
- **数据库表**: `coll_news_YYYY_MM` (动态分表)
- **主键**: `Id` (mediumint(8) unsigned AUTO_INCREMENT)
- **分表方法**: `GetTableName(year, month string) string`

### 字段列表

| 字段名 | Go 类型 | JSON 标签 | GORM 类型 | 说明 |
|--------|---------|-----------|-----------|------|
| Id | int | `id` | mediumint(8) unsigned AUTO_INCREMENT | 主键 |
| Allccid | int | `allccid` | mediumint(8) unsigned DEFAULT '0' | 对应总编辑库id |
| Typeid | int | `typeid` | smallint(5) unsigned DEFAULT '0' | 考试类型id (公务员等) |
| Catid | int | `catid` | smallint(5) unsigned DEFAULT '0' | 考试类型二级标签 |
| Parent_type | int | `parent_type` | smallint(5) unsigned DEFAULT '0' | 考试栏目id 父类标签 |
| Child_type | int | `child_type` | smallint(5) unsigned DEFAULT '0' | 考试栏目id 子类标签 |
| Thumb | string | `thumb` | varchar(500) DEFAULT '' | 标题图片URL |
| Areaid | int | `areaid` | smallint(5) unsigned DEFAULT '0' | 地区id |
| Cityid | int | `cityid` | smallint(5) unsigned DEFAULT '0' | 地市id |
| County | int | `county` | smallint(5) unsigned DEFAULT '0' | 区县id |
| Year | string | `year` | char(4) | 年份 |
| Title | string | `title` | varchar(180) DEFAULT '' | 标题 |
| Brief | string | `brief` | varchar(180) DEFAULT '' | 简洁标题 |
| Keywords | string | `keywords` | char(40) DEFAULT '' | 关键字 |
| Description | string | `description` | mediumtext | 描述 |
| Originaltitle | string | `originaltitle` | varchar(180) DEFAULT '' | 原文标题 |
| Url | string | `url` | varchar(500) | 当前标题的url地址 |
| Status | int | `status` | tinyint(1) unsigned DEFAULT '1' | 发布状态 |
| Username | string | `username` | char(60) | 发布人 |
| Inputtime | int | `inputtime` | int(10) unsigned DEFAULT '0' | 发布时间 (Unix秒) |
| Updatetime | int | `updatetime` | int(10) unsigned DEFAULT '0' | 修改时间 (Unix秒) |
| Receive_time | int | `receive_time` | int(10) unsigned DEFAULT '0' | 认领时间 (Unix秒) |
| Add_time | int | `add_time` | int(10) unsigned DEFAULT '0' | 原站发布时间 (Unix秒) |
| Receive_name | string | `receive_name` | char(60) DEFAULT '' | 认领人 |
| Ggtype | int | `ggtype` | tinyint(1) unsigned DEFAULT '1' | 公告类型: 1否 2一般 3重要 |
| Zkrsnum | int | `zkrsnum` | mediumint(10) unsigned | 招考人数数字 |
| Ybmsj_start | int | `ybmsj_start` | int(10) | 网上预报名开始时间 |
| Ybmsj_end | int | `ybmsj_end` | int(10) | 网上预报名结束时间 |
| Ybmsj_content | string | `ybmsj_content` | varchar(255) | 网上预报名时间解释 |
| Bmsj_start | int | `bmsj_start` | int(10) | 报名开始时间 |
| Bmsj_end | int | `bmsj_end` | int(10) | 报名结束时间 |
| Bmsj_content | string | `bmsj_content` | varchar(255) | 报名时间备注 |
| Jfqrsj_start | int | `jfqrsj_start` | int(10) | 缴费确认时间开始 |
| Jfqrsj_end | int | `jfqrsj_end` | int(10) | 缴费确认时间结束 |
| Jfqrsj_content | string | `jfqrsj_content` | varchar(255) | 缴费确认时间备注 |
| Zgscsj_start | int | `zgscsj_start` | int(10) | 资格审查时间开始 |
| Zgscsj_end | int | `zgscsj_end` | int(10) | 资格审查时间结束 |
| Zgscsj_content | string | `zgscsj_content` | varchar(255) | 资格审查时间备注 |
| Zkzdysj_start | int | `zkzdysj_start` | int(10) | 准考证打印时间开始 |
| Zkzdysj_end | int | `zkzdysj_end` | int(10) | 准考证打印时间结束 |
| Zkzdysj_content | string | `zkzdysj_content` | varchar(255) | 准考证打印时间备注 |
| Bssj_start | int | `bssj_start` | int(10) | 笔试时间开始 |
| Bssj_end | int | `bssj_end` | int(10) | 笔试时间结束 |
| Bssj_content | string | `bssj_content` | varchar(255) | 笔试时间备注 |
| Zwbmsj_start | int | `zwbmsj_start` | int(10) | 职位报名时间开始 |
| Zwbmsj_end | int | `zwbmsj_end` | int(10) | 职位报名时间结束 |
| Zwbmsj_content | string | `zwbmsj_content` | varchar(255) | 职位报名时间备注 |
| Bbmsj_start | int | `bbmsj_start` | int(10) | 补报名时间开始 |
| Bbmsj_end | int | `bbmsj_end` | int(10) | 补报名时间结束 |
| Bbmsj_content | string | `bbmsj_content` | varchar(255) | 补报名时间备注 |
| Mssj_start | int | `mssj_start` | int(10) | 面试时间开始 |
| Mssj_end | int | `mssj_end` | int(10) | 面试时间结束 |
| Mssj_content | string | `mssj_content` | varchar(255) | 面试时间备注 |
| Cjcxsj_start | int | `cjcxsj_start` | int(10) | 成绩查询时间开始 |
| Cjcxsj_end | int | `cjcxsj_end` | int(10) | 成绩查询时间结束 |
| Cjcxsj_content | string | `cjcxsj_content` | varchar(255) | 成绩查询时间备注 |
| Bsqrsj_start | int | `bsqrsj_start` | int(10) | 笔试确认时间开始 |
| Bsqrsj_end | int | `bsqrsj_end` | int(10) | 笔试确认时间结束 |
| Bsqrsj_content | string | `bsqrsj_content` | varchar(255) | 笔试确认时间备注 |
| Nbfiles | string | `nbfiles` | mediumtext | 内部附件地址 |
| Meitiid | int | `meitiid` | tinyint(1) DEFAULT '0' | 媒体标识 |
| Bsnr_content | string | `bsnr_content` | varchar(255) | 事业单位笔试内容 |
| Bankid | int | `bankid` | tinyint(3) DEFAULT '0' | 银行 |
| Isschool | int | `isschool` | tinyint(3) DEFAULT '0' | 招聘 |
| Copyfrom | string | `copyfrom` | varchar(255) | 来源 |
| AttachmentType | db.JSON | `attachment_type` | JSON | 附件类型 (JSON数组) |
| AttachmentUrl | db.JSON | `attachment_url` | JSON | 附件URL (JSON数组) |
| AttachmentUrlDeal | db.JSON | `attachment_url_deal` | JSON | 处理后的附件URL |
| AnalysisStatus | int | `analysis_status` | tinyint(3) DEFAULT '0' | 解析状态: 0默认 1解析中 2已解析 |
| AnalysisContent | db.JSON | `analysis_content` | JSON | AI解析内容 |

### 公告时间字段分组

Article 包含 11 组时间段字段，每组由 `_start`、`_end`、`_content` 三个字段组成:

| 前缀 | 含义 |
|------|------|
| `ybmsj` | 网上预报名时间 |
| `bmsj` | 报名时间 |
| `jfqrsj` | 缴费确认时间 |
| `zgscsj` | 资格审查时间 |
| `zkzdysj` | 准考证打印时间 |
| `bssj` | 笔试时间 |
| `zwbmsj` | 职位报名时间 |
| `bbmsj` | 补报名时间 |
| `mssj` | 面试时间 |
| `cjcxsj` | 成绩查询时间 |
| `bsqrsj` | 笔试确认时间 |

---

## 1.1 ArticleList (文章列表视图)

- **源文件**: `server/model/articles/articles.go`
- **用途**: 列表查询结果 (字段子集 + 扩展)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Title | string | `title` | 标题 |
| Allccid | int | `allccid` | 总编辑库id |
| Url | string | `url` | URL |
| Typeid | int | `typeid` | 考试类型id |
| Catid | int | `catid` | 分类id |
| Parent_type | int | `parent_type` | 父栏目 |
| Child_type | int | `child_type` | 子栏目 |
| Areaid | int | `areaid` | 地区id |
| Cityid | int | `cityid` | 城市id |
| Year | string | `year` | 年份 |
| Username | string | `username` | 发布人 |
| Receive_name | string | `receive_name` | 认领人 |
| Inputtime | int | `inputtime` | 发布时间 |
| Updatetime | int | `updatetime` | 修改时间 |
| Receive_time | int | `receive_time` | 认领时间 |
| AttachmentType | db.JSON | `attachment_type` | 附件类型 |
| AttachmentUrl | db.JSON | `attachment_url` | 附件URL |
| AnalysisStatus | int | `analysis_status` | 解析状态 |
| AnalysisContent | db.JSON | `analysis_content` | 解析内容 |
| OriginalAnalysisContent | string | `original_analysis_content` | 原始解析内容 |
| AnnouncementId | int | `announcement_id` | 公告详情id |
| Add_time | int | `add_time` | 原站发布时间 |
| HasAttachment | bool | `has_attachment` | 是否有附件 (gorm:"-", 计算字段) |

---

## 1.2 ArticleCount (文章统计)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Username | string | `username` | 发布人 |
| Ggtype | int | `ggtype` | 公告类型 |
| Total | int | `total` | 总数 |

---

## 2. Content (文章内容表)

- **源文件**: `server/model/articles/content.go`
- **数据库表**: `coll_news_data_YYYY_MM` (动态分表)
- **主键**: `Id` (mediumint(8), 与 Article.Id 对应)

| 字段名 | Go 类型 | JSON 标签 | GORM 类型 | 说明 |
|--------|---------|-----------|-----------|------|
| Id | int | `id` | mediumint(8) unsigned DEFAULT '0' | 主键 (对应文章Id) |
| Content | string | `content` | mediumtext | 文章正文内容 |
| Paginationtype | int | `paginationtype` | tinyint(1) unsigned DEFAULT '0' | 分页: 0不分页 1自动 2手动 |
| Maxcharperpage | int | `maxcharperpage` | mediumint(8) unsigned DEFAULT '0' | 自动分页字数 |
| Copyfrom | string | `copyfrom` | varchar(100) DEFAULT '' | 来源 |

---

## 3. Attachment (附件表)

- **源文件**: `server/model/attachment/attachment.go`
- **数据库表**: `fujian`
- **主键**: `Aid`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Aid | int | `aid` | 主键 |
| Filename | string | `filename` | 文件名 |
| Biaoqian | string | `biaoqian` | 标签 |
| Downtime | int | `downtime` | 下载时间 (Unix秒) |
| Addtime | int | `addtime` | 添加时间 (Unix秒) |
| Username | string | `username` | 上传人 |
| Filepath | string | `filepath` | 文件路径 |
| Isdel | int | `isdel` | 是否删除 |
| Filenote | string | `filenote` | 文件备注 |

---

## 4. Path (附件路径表)

- **源文件**: `server/model/attachment/path.go`
- **数据库表**: `fujianpath`
- **关联**: `Aid` 对应 `Attachment.Aid`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Aid | int | `aid` | 附件id (外键→fujian.Aid) |
| Filepath | string | `filepath` | 文件路径 |

---

## 5. PromptManagement (提示词管理表)

- **源文件**: `server/model/prompt/prompt_management.go`
- **数据库表**: `prompt_management`
- **主键**: `Id` (uint32 AUTO_INCREMENT)

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| Id | uint32 | `id` | id | 主键 |
| Type | uint32 | `type` | type | 提示词类型: 1公告 2职位 |
| Content | string | `content` | content | 提示词内容 |
| ExamType | uint32 | `exam_type` | exam_type | 考试类型 |
| Date | db.JSON | `date` | date | 时间 (JSON) |
| Num | uint32 | `num` | num | 数量: 1=10条 2=100条 3=全部 |
| Creator | string | `creator` | creator | 创建人 |
| CreatedAt | db.Datetime | `created_at` | created_at | 创建时间 |
| UpdatedAt | db.Datetime | `updated_at` | updated_at | 更新时间 |
| Status | uint32 | `status` | status | 状态: 0正常 1删除 |
| PhaseStatus | uint32 | `phase_status` | phase_status | 解析状态: 1未解析 2解析中 3已解析 |
| DbStatus | uint32 | `db_status` | db_status | 入库状态: 1未入库 2入库中 3执行入库 4入库完成 |

---

## 6. PromptExeRecord (提示词执行记录表)

- **源文件**: `server/model/prompt/prompt_exe_record.go`
- **数据库表**: `prompt_exe_record`
- **主键**: `Id` (uint32 AUTO_INCREMENT)

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| Id | uint32 | — | id | 主键 |
| PromptId | uint32 | — | prompt_id | 提示词id (外键→prompt_management.Id) |
| Year | uint32 | — | year | 年份 |
| Mouth | uint32 | — | mouth | 月份 (注意: 拼写为 mouth 非 month) |
| CreatedAt | time.Time | — | created_at | 执行时间 |
| UpdatedAt | time.Time | — | updated_at | 执行更新时间 |
| Status | uint8 | — | status | 执行状态: 0未执行 1已执行 |
| Creator | string | — | creator | 执行人 |

---

## 7. AnnouncementDetail (公告详情表)

- **源文件**: `server/model/announcement_detail/announcement_detail.go`
- **数据库表**: `announcement_detail`
- **主键**: `Id` (uint64 AUTO_INCREMENT)

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| Id | uint64 | `id` | id | 主键 |
| AnnouncementId | uint32 | `announcement_id` | announcement_id | 公告的id |
| Title | string | `title` | title | 公告的标题 |
| CreatedAt | db.Datetime | `created_at` | created_at | 创建时间 |
| UpdatedAt | db.Datetime | `updated_at` | update_at | 更新时间 (注意: 列名为 update_at) |
| Status | uint32 | `status` | status | 状态 |

### AnnouncementDetailWithExtra (扩展视图)

嵌入 `AnnouncementDetail` 并添加以下字段 (来自关联查询):

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Year | string | `year` | 年份 |
| TypeId | uint32 | `type_id` | 考试类型id |
| TypeName | string | `type_name` | 考试类型名称 |
| InputTime | uint32 | `inputtime` | 发布时间 (Unix秒) |
| InputTimeStr | string | `inputtime_str` | 发布日期 (字符串) |
| Url | string | `url` | 公告原文链接 |
| ReleaseDate | string | `release_date` | 发布日期 |

---

## 8. PositionBaseDetailPhase (职位解析数据表)

- **源文件**: `server/model/position_base/position_base_detail_phase.go`
- **数据库表**: `position_base_detail_phase`
- **主键**: `PositionBaseDetailId` (uint32, 非自增)

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| PositionBaseDetailId | uint32 | — | position_base_detail_id | 主键 (position_base_detail表的主键id) |
| PhaseData | string | — | phase_data | 大模型解析数据 (JSON) |
| FinalPhaseData | string | — | final_phase_data | 业务调整结果 (JSON) |
| CreatedAt | time.Time | — | created_at | 创建时间 |
| UpdatedAt | time.Time | — | updated_at | 更新时间 |
| PhaseStatus | int | — | phase_status | 解析状态: 0未解析 1解析中 2解析完成 3修改完成 |
| Status | int | — | status | 状态: 0合法 1删除 |
| PushStatus | int | — | push_status | 推送状态: 1未推送 2已推送 |

---

## 9. 响应视图模型

### response.List (文章列表响应)

- **源文件**: `server/model/articles/response/list.go`
- 嵌入 `ArticleList` 并添加名称字段:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(ArticleList 全部字段)* | — | — | 见上 |
| TypeName | string | `typename` | 考试类型名称 |
| CatName | string | `catname` | 分类名称 |
| ParentName | string | `parent_name` | 父栏目名称 |
| ChildName | string | `child_name` | 子栏目名称 |
| AreaName | string | `area_name` | 地区名称 |
| CityName | string | `city_name` | 城市名称 |

### response.Info (文章详情响应)

嵌入 `Article` 并添加:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(Article 全部字段)* | — | — | 见上 |
| Content | string | `content` | 文章正文内容 |

---

## 10. ArticleAttachment (辅助结构体)

- **源文件**: `server/model/articles/articles.go`
- **用途**: 附件 URL 解析时使用

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| URL | string | `url` | 附件地址 |
| Type | string | `type` | 附件类型 |
