# Task 005: 前端 API 模块

**depends-on**: []
**type**: impl

## 目标

创建 `frontend/src/api/taskMonitor.js`，定义与后端 5 个接口对应的 API 函数。

## BDD Scenario

```gherkin
Scenario: 前端 API 函数定义
  Given 后端提供 5 个 POST 接口
  When 创建 taskMonitor.js API 文件
  Then 导出 getTaskMonitorList、getTaskMonitorDetail、getTaskMonitorStats、reparseTask、batchReparseTask 五个函数
  And 每个函数使用 request（主后端 Axios 实例）
  And 请求路径与后端路由一致
```

## 需创建的文件

### `frontend/src/api/taskMonitor.js`

```javascript
import service from '@/utils/request'

// 任务列表（分页+筛选）
export const getTaskMonitorList = (data) => {
  return service({ url: '/taskMonitor/list', method: 'post', data })
}

// 任务详情
export const getTaskMonitorDetail = (data) => {
  return service({ url: '/taskMonitor/detail', method: 'post', data })
}

// 今日统计概览
export const getTaskMonitorStats = (data) => {
  return service({ url: '/taskMonitor/stats', method: 'post', data })
}

// 单个重新解析
export const reparseTask = (data) => {
  return service({ url: '/taskMonitor/reparse', method: 'post', data })
}

// 批量重新解析
export const batchReparseTask = (data) => {
  return service({ url: '/taskMonitor/batchReparse', method: 'post', data })
}
```

## 验证

- 文件语法正确，import 路径正确
- 5 个函数全部导出
- 使用主后端 `request` 实例（带 token）
