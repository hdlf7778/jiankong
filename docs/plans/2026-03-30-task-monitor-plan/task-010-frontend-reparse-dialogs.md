# Task 010: 前端重新解析弹窗（单个+批量）

**depends-on**: ["009"]
**type**: impl

## 目标

实现单个重新解析弹窗（公告/职位共用结构）和批量重新解析弹窗。

## BDD Scenario

```gherkin
Scenario: 单个重新解析弹窗 - 基本展示
  Given 点击「重解公告」或「重解职位」
  Then 弹出 680dp 宽的弹窗
  And 标题为「重新解析公告」或「重新解析职位」
  And 显示基本信息：任务ID、文章ID、文章标题、考试类型（显示名称）
  And 显示提示词执行ID
  And textarea 默认填充上次使用的提示词内容（公告解析取 announcementPromptContent，职位解析取 positionPromptContent）

Scenario: 提示词编辑与警告
  Given 重新解析弹窗已打开
  When 用户编辑了 textarea 中的提示词内容
  Then 自动显示黄色警告条：「提示词已修改，将使用编辑后的版本执行本次解析（不覆盖原模板）」
  When 用户恢复原文
  Then 警告条消失

Scenario: 单个重新解析提交
  Given 提示词未修改
  When 点击「确认解析」
  Then 使用原始提示词执行解析
  Given 提示词已修改
  When 点击「确认解析」
  Then 使用编辑后的新版本执行，不覆盖原模板
  And 提交后关闭弹窗
  And 对应环节状态更新为「处理中」

Scenario: 批量重新解析 - 前置校验
  Given 用户未勾选任何任务
  When 点击「批量重解公告/职位」
  Then 提示「请先勾选需要操作的任务」
  Given 勾选的任务中无录入成功的
  When 点击「批量重解公告/职位」
  Then 提示「所选任务中没有录入成功的，无法重新解析」

Scenario: 批量重新解析弹窗
  Given 勾选了含录入成功的任务
  When 点击「批量重解公告/职位」
  Then 弹出 700dp 宽弹窗
  And 顶部 Hero 区：图标 + 标题「确认对 N 个任务重新解析公告/职位？」
  And 任务清单表格：4 列（任务ID、考试类型、文章标题、执行ID）
  And 仅列出录入成功的任务（自动过滤）
  And 底部提示说明

Scenario: 批量重新解析提交
  Given 批量弹窗已打开
  When 点击「确认」
  Then 每个任务使用各自上次的提示词执行解析
  And 所有任务状态更新为「处理中」
  And 关闭弹窗，刷新列表
```

## 需修改的文件

### `frontend/src/view/taskMonitor/taskMonitorList.vue`

添加两个弹窗组件：

**单个重新解析弹窗** (el-dialog):
- 宽度 680dp
- 基本信息区: Grid 2 列（任务ID/文章ID/文章标题/考试类型）
- 提示词编辑框:
  - 外容器: bg #F0F1F6，border 1px #E6E8F0，radius 8
  - header: 左侧「提示词」标签+图标，右侧执行ID
  - textarea: 100% 宽，minHeight 160px，12.5sp Mono #5A5A72，lineHeight 1.7x
  - focus: bg rgba(37,99,235,0.02)
- 修改警告条: 11.5sp #D97706，bg rgba(217,119,6,0.06)，border 1px rgba(217,119,6,0.2)
  - 显示条件: 提示词内容 !== 原始内容
- 底部: 「取消」+ 「确认解析」(Primary)

**批量重新解析弹窗** (el-dialog):
- 宽度 700dp
- Hero 区:
  - icon 容器 56×56，radius 16
  - 公告: 绿色渐变背景，绿色 SVG
  - 职位: 蓝色渐变背景，蓝色 SVG
  - 标题 16sp W600 + 说明 13sp #9898AC
- 任务清单:
  - border 1px #E6E8F0，radius 8
  - 表头 bg #F8F9FC
  - 4 列: 任务ID(130) | 考试类型(100) | 文章标题(flex1) | 执行ID(80 右对齐)
  - 行 hover bg rgba(37,99,235,0.06)
- 底部提示: 12sp #9898AC，bg #F8F9FC
- 按钮: 「取消」+ 「确认重新解析」(Primary)

## 验证

- 单个弹窗正常打开/关闭
- 提示词默认填充上次内容
- 编辑后黄色警告出现，恢复后消失
- 提交成功后弹窗关闭，状态更新
- 批量弹窗前置校验正常
- 批量弹窗自动过滤非录入成功任务
- 批量提交后所有任务状态更新
