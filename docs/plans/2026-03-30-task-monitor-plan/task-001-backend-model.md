# Task 001: 后端 Model 层 - 数据模型定义

**depends-on**: []
**type**: impl

## 目标

在 `backend/model/taskmonitor/` 下创建任务监控的数据模型、请求 DTO 和响应 DTO。

## BDD Scenario

```gherkin
Scenario: 任务监控数据模型定义
  Given 后端项目遵循 4 层架构模式
  When 创建 taskmonitor 模型包
  Then 包含 TaskMonitor 主模型结构体，字段覆盖 PRD 3.2 节全部字段
  And 包含 TaskStatusLog 状态变更记录结构体
  And 包含请求 DTO（ListRequest, DetailRequest, ReparseRequest, BatchReparseRequest, StatsRequest）
  And 包含响应 DTO（StatsResponse）
  And 模型有正确的 GORM tag 和 JSON tag
  And TableName() 方法返回正确的表名
```

## 需创建的文件

### 1. `backend/model/taskmonitor/task_monitor.go`

主模型 `TaskMonitor` 结构体，字段包括：
- `Id` (uint64, 主键自增)
- `TaskId` (string, 任务ID, 格式 T{YYYYMMDD}{序号}, unique index)
- `ArticleId` (int, 文章ID)
- `ArticleTable` (string, 文章所在分表名, 如 coll_news_2026_03)
- `ArticleTitle` (string, 文章标题)
- `ExamType` (int, 考试类型ID, 关联 `type_job.id`)
- `PublishTime` (int64, 发布时间 Unix 时间戳)
- `PositionFiles` (string, 职位表文件 JSON 数组, 存 `[{name, ossPath}]`)
- `EntryStatus` (int8, 录入状态: 0=待处理 1=处理中 2=成功 3=失败)
- `EntryError` (string, 录入报错内容, type:text)
- `AnnouncementParseStatus` (int8, 公告解析状态: 0=待解析 1=处理中 2=成功 3=失败)
- `AnnouncementParseError` (string, 公告解析报错, type:text)
- `PositionParseStatus` (int8, 职位解析状态: 0=待解析 1=处理中 2=成功 3=失败)
- `PositionParseError` (string, 职位解析报错, type:text)
- `EntryPositionCount` (int, 录入职位数)
- `ParsePositionCount` (int, 解析职位数)
- `Operator` (string, 操作人, 格式 "姓名(mis号)")
- `AnnouncementPromptExecId` (string, 公告解析提示词执行ID)
- `AnnouncementPromptContent` (string, 公告解析提示词内容, type:text)
- `PositionPromptExecId` (string, 职位解析提示词执行ID)
- `PositionPromptContent` (string, 职位解析提示词内容, type:text)
- `CreatedAt` (int64, 任务创建时间 Unix)
- `UpdatedAt` (int64, 更新时间 Unix)

状态变更记录模型 `TaskStatusLog`：
- `Id` (uint64, 主键)
- `TaskId` (string, 关联任务ID, index)
- `OperationType` (string, 操作类型: entry/announcement_parse/position_parse)
- `Status` (int8, 状态值)
- `Operator` (string, 操作人)
- `ErrorReason` (string, 失败原因, type:text)
- `CreatedAt` (int64, 操作时间 Unix)

### 2. `backend/model/taskmonitor/request/task_monitor.go`

请求结构体：
- `ListRequest` - page, pageSize, articleId, articleTitle, entryStatus, announcementParseStatus, positionParseStatus, operator, examType(int, 关联 type_job.id), publishStartTime, publishEndTime, createStartTime, createEndTime
- `DetailRequest` - taskId
- `StatsRequest` - (空, 自动取当日)
- `ReparseRequest` - taskId, type(announcement/position), promptContent(可选)
- `BatchReparseRequest` - taskIds([]string), type(announcement/position)

### 3. `backend/model/taskmonitor/response/task_monitor.go`

响应结构体：
- `StatsResponse` - totalCount, entrySuccessCount, entryFailCount, parseSuccessCount, parseFailCount

## 验证

- 结构体编译通过: `cd backend && go build ./model/taskmonitor/...`
- 字段覆盖 PRD 3.2 节全部核心字段
- GORM tag 中 column 名使用 snake_case
- JSON tag 使用 camelCase (与前端交互)
