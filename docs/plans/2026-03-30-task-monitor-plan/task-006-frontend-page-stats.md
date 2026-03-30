# Task 006: 前端页面框架 + 统计概览

**depends-on**: ["005"]
**type**: impl

## 目标

创建任务监控页面的框架结构和统计概览卡片区域。

## BDD Scenario

```gherkin
Scenario: 页面框架
  Given 在 view/taskMonitor/ 下创建组件
  When 访问任务监控页面
  Then 显示完整的页面布局：统计概览 → 筛选搜索 → 工具栏 → 任务列表 → 分页

Scenario: 统计概览卡片
  Given 后端返回今日统计数据
  When 页面加载时调用 getTaskMonitorStats
  Then 横向展示 5 个统计卡片：今日任务总数、录入成功、录入失败、解析成功、解析失败
  And 数字使用 32sp W700 等宽字体
  And 颜色映射：总数=#1A1A2E，录入成功=#059669，录入失败=#DC2626，解析成功=#2563EB，解析失败=#D97706
  And 标签使用 12sp W400 #9898AC
  And 卡片 hover 时背景从 #FFF 变为 #F8F9FC
  And 5 个卡片等分排列，gap=1dp 露底色 #E6E8F0 做分割线
  And 外层圆角 12dp
```

## 需创建的文件

### 1. `frontend/src/view/taskMonitor/index.vue`

路由 wrapper 组件（支持 keep-alive）：
- `<script>` 块声明 `name: 'TaskMonitor'`
- `<template>` 中 `<router-view>` + `<keep-alive>`

### 2. `frontend/src/view/taskMonitor/taskMonitorList.vue`

主列表页组件：
- `<script>` 块声明 `name: 'TaskMonitorList'`
- `<script setup>` 实现响应式逻辑
- 页面结构：
  1. 统计概览 Strip（5 个卡片）
  2. 筛选搜索区（Task 007）
  3. 工具栏 + 任务列表（Task 008）
  4. 分页

本 Task 仅实现统计概览部分 + 页面框架骨架。

### 统计概览 UI 规格

- 外层容器: `display: flex`, 5 等分, `gap: 1px`, `background: #E6E8F0`（gap 露底色做分割线）, `border-radius: 12px`, `overflow: hidden`, `box-shadow` Sm
- 单格: `background: #FFF`, `padding: 20px 24px`, `cursor: pointer`
- 单格 hover: `background: #F8F9FC`
- 数字: `font-size: 32px`, `font-weight: 700`, `font-family: monospace`, `letter-spacing: -1px`, `line-height: 1.1`
- 标签: `font-size: 12px`, `font-weight: 400`, `color: #9898AC`, `margin-top: 6px`

## 验证

- 组件编译通过
- 统计卡片 5 个全部渲染
- 颜色映射正确
- hover 效果正常
