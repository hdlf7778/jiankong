# Task 004: 后端注册 - 路由/模型/enter.go 集成

**depends-on**: ["003"]
**type**: impl

## 目标

将 taskmonitor 模块注册到后端框架的各层 enter.go 和初始化文件中。

## BDD Scenario

```gherkin
Scenario: 模块注册完整
  Given taskmonitor 的 model/service/api/router 层已实现
  When 在各层 enter.go 和 initialize 文件中注册
  Then 后端启动时自动创建 task_monitor 和 task_status_log 表
  And /taskMonitor/* 路由可访问
  And 整个后端编译通过无报错
```

## 需修改的文件

### 1. `backend/model/enter.go` 或相应位置

如果存在 model 层的统一入口，添加 taskmonitor 包引用。

### 2. `backend/service/enter.go`

在 ServiceGroup 中添加：
```go
TaskMonitorServiceGroup taskmonitor.ServiceGroup
```

### 3. `backend/api/v1/enter.go`

在 ApiGroup 中添加：
```go
TaskMonitorApiGroup taskmonitor.ApiGroup
```

### 4. `backend/router/enter.go`

在 RouterGroup 中添加：
```go
TaskMonitor taskmonitor.RouterGroup
```

### 5. `backend/initialize/router.go`

在 PrivateGroup 中添加路由初始化：
```go
taskMonitorRouter := router.RouterGroupApp.TaskMonitor
taskMonitorRouter.InitTaskMonitorRouter(PrivateGroup)
```

### 6. `backend/initialize/gorm.go`

在 RegisterTables 函数中添加自动迁移：
```go
taskmonitor.TaskMonitor{},
taskmonitor.TaskStatusLog{},
```

## 验证

- 整体编译通过: `cd backend && go build -v`
- 启动后数据库自动创建 `task_monitor` 和 `task_status_log` 表
- 路由注册日志中包含 `/taskMonitor/*` 路径
