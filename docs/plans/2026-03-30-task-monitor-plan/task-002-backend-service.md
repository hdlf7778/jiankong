# Task 002: 后端 Service 层 - 业务逻辑

**depends-on**: ["001"]
**type**: impl

## 目标

在 `backend/service/taskmonitor/` 下实现任务监控的全部业务逻辑。

## BDD Scenario

```gherkin
Scenario: 任务列表查询
  Given 数据库中存在多条任务记录
  When 调用 List 方法传入筛选条件和分页参数
  Then 返回符合条件的任务列表、总数
  And 结果按任务创建时间倒序排列
  And 支持文章ID精确匹配、文章标题模糊搜索、多状态筛选、操作人模糊匹配、时间范围筛选

Scenario: 今日统计概览
  Given 数据库中存在今日创建的任务
  When 调用 GetStats 方法
  Then 返回今日任务总数、录入成功数、录入失败数
  And 解析成功数 = 公告解析和职位解析都为成功的任务数
  And 解析失败数 = 公告解析或职位解析任一为失败的任务数

Scenario: 任务详情
  Given 数据库中存在指定 taskId 的任务
  When 调用 GetDetail 方法
  Then 返回任务完整信息 + 关联的状态变更记录（按时间正序）

Scenario: 单个重新解析
  Given 任务的录入状态为成功
  When 调用 Reparse 方法，type=announcement 或 position
  Then 对应环节状态更新为"处理中"
  And 记录状态变更日志
  And 更新操作人为当前用户
  And 直接调用 ERP 解析接口（参考现有 router/enter.go 中 ForwardERPRequest 模式）
  And 若提供了自定义 promptContent 则使用自定义内容，否则使用上次提示词

Scenario: 批量重新解析
  Given 传入多个 taskId，部分录入状态为成功
  When 调用 BatchReparse 方法
  Then 过滤出录入成功的任务
  And 逐个更新状态为"处理中"
  And 逐个记录状态变更日志
  And 逐个直接调用 ERP 解析接口（每个任务使用各自上次的提示词）

Scenario: 任务ID生成
  Given 当日已有 N 条任务
  When 创建新任务
  Then 生成格式为 T{YYYYMMDD}{三位序号} 的任务ID（如 T20260327001）
```

## 需创建的文件

### 1. `backend/service/taskmonitor/enter.go`

```go
type ServiceGroup struct {
    TaskMonitorService
}
```

### 2. `backend/service/taskmonitor/task_monitor.go`

方法列表：
- `List(req request.ListRequest) (list []taskmonitor.TaskMonitor, total int64, err error)` - 带条件分页查询
- `GetDetail(taskId string) (task taskmonitor.TaskMonitor, logs []taskmonitor.TaskStatusLog, err error)` - 任务详情 + 状态日志
- `GetStats() (stats response.StatsResponse, err error)` - 今日统计
- `Reparse(req request.ReparseRequest, operator string) error` - 单个重新解析，直接调 ERP 解析接口
- `BatchReparse(req request.BatchReparseRequest, operator string) error` - 批量重新解析，逐个调 ERP
- `callERPReparse(taskId string, parseType string, promptContent string) error` - 内部方法，封装 ERP HTTP 调用（参考 ForwardERPRequest 模式）
- `GenerateTaskId() (string, error)` - 生成任务ID
- `CreateTask(task taskmonitor.TaskMonitor) error` - 创建任务（由外部录入流程调用）
- `UpdateTaskStatus(taskId string, field string, status int8, errorContent string, operator string) error` - 更新任务状态并记录日志

### 查询逻辑要点

- `articleId`: 精确匹配 `WHERE article_id = ?`
- `articleTitle`: 模糊 `WHERE article_title LIKE ?`
- `entryStatus/announcementParseStatus/positionParseStatus`: 精确匹配（-1 或空表示不限）
- `operator`: 模糊 `WHERE operator LIKE ?`
- `examType`: 精确匹配 `WHERE exam_type = ?`（int, 关联 type_job.id）
- 列表响应中需附带考试类型名称：LEFT JOIN `type_job` ON `task_monitor.exam_type = type_job.id`，取 `type_job.name` 作为 `examTypeName` 返回给前端
- 时间范围: `WHERE created_at BETWEEN ? AND ?`（Unix 时间戳比较）
- 排序: `ORDER BY created_at DESC`

### 统计逻辑要点

```sql
-- 今日起止时间（Unix 时间戳）
-- totalCount: WHERE created_at >= todayStart AND created_at < tomorrowStart
-- entrySuccessCount: + AND entry_status = 2
-- entryFailCount: + AND entry_status = 3
-- parseSuccessCount: + AND announcement_parse_status = 2 AND position_parse_status = 2
-- parseFailCount: + AND (announcement_parse_status = 3 OR position_parse_status = 3)
```

## 验证

- 编译通过: `cd backend && go build ./service/taskmonitor/...`
- List 方法支持全部 11 个筛选条件
- GetStats 逻辑与 PRD 4.1 节一致（解析成功=两个都成功，解析失败=任一失败）
- Reparse 正确更新状态为处理中并记录日志
