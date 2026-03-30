# Task 003: 后端 API + Router 层 - HTTP 接口

**depends-on**: ["002"]
**type**: impl

## 目标

在 `backend/api/v1/taskmonitor/` 和 `backend/router/taskmonitor/` 下创建 HTTP Handler 和路由定义。

## BDD Scenario

```gherkin
Scenario: 任务列表接口
  Given 用户已登录
  When POST /taskMonitor/list 传入筛选条件
  Then 返回 code=0 和分页任务数据

Scenario: 任务详情接口
  Given 用户已登录
  When POST /taskMonitor/detail 传入 taskId
  Then 返回 code=0 和任务完整信息（含状态变更记录）

Scenario: 统计概览接口
  Given 用户已登录
  When POST /taskMonitor/stats
  Then 返回 code=0 和今日 5 项统计指标

Scenario: 单个重新解析接口
  Given 用户已登录且任务录入状态为成功
  When POST /taskMonitor/reparse 传入 taskId、type、可选 promptContent
  Then 返回 code=0，任务状态更新为处理中
  And Service 层直接调用 ERP 解析接口

Scenario: 批量重新解析接口
  Given 用户已登录
  When POST /taskMonitor/batchReparse 传入 taskIds 和 type
  Then 返回 code=0，合法任务状态批量更新为处理中

Scenario: 参数校验
  Given 请求参数不合法（如 taskId 为空）
  When 调用任意接口
  Then 返回错误信息，不执行业务逻辑
```

## 需创建的文件

### 1. `backend/api/v1/taskmonitor/enter.go`

```go
type ApiGroup struct {
    TaskMonitorApi
}
var taskMonitorService = service.ServiceGroupApp.TaskMonitorServiceGroup.TaskMonitorService
```

### 2. `backend/api/v1/taskmonitor/task_monitor.go`

Handler 方法：
- `List(c *gin.Context)` - 绑定 ListRequest, 调用 service.List, 返回 PageResult
- `Detail(c *gin.Context)` - 绑定 DetailRequest, 调用 service.GetDetail, 返回任务+日志
- `Stats(c *gin.Context)` - 调用 service.GetStats, 返回 StatsResponse
- `Reparse(c *gin.Context)` - 绑定 ReparseRequest, 从 JWT claims 获取操作人, 调用 service.Reparse
- `BatchReparse(c *gin.Context)` - 绑定 BatchReparseRequest, 获取操作人, 调用 service.BatchReparse

每个 Handler 遵循项目模式：
1. `c.ShouldBindJSON(&req)` 绑定参数
2. 参数校验
3. 调用 Service
4. `response.OkWithDetailed()` 或 `response.FailWithMessage()` 返回

### 3. `backend/router/taskmonitor/enter.go`

```go
type RouterGroup struct {
    TaskMonitorRouter
}
```

### 4. `backend/router/taskmonitor/task_monitor.go`

路由定义：
```go
func (r *TaskMonitorRouter) InitTaskMonitorRouter(Router *gin.RouterGroup) {
    tmRouter := Router.Group("taskMonitor")
    tmApi := v1.ApiGroupApp.TaskMonitorApiGroup.TaskMonitorApi
    {
        tmRouter.POST("list", tmApi.List)
        tmRouter.POST("detail", tmApi.Detail)
        tmRouter.POST("stats", tmApi.Stats)
        tmRouter.POST("reparse", tmApi.Reparse)
        tmRouter.POST("batchReparse", tmApi.BatchReparse)
    }
}
```

## 验证

- 编译通过: `cd backend && go build ./api/v1/taskmonitor/... && go build ./router/taskmonitor/...`
- 5 个路由全部注册
- Handler 中正确获取 JWT claims 中的操作人信息
- 错误响应使用中文提示
