# Task 009: 前端任务详情弹窗

**depends-on**: ["008"]
**type**: impl

## 目标

实现任务详情弹窗，包含基本信息、处理流程 Pipeline、报错详情、状态变更时间线。

## BDD Scenario

```gherkin
Scenario: 打开任务详情弹窗
  Given 任务列表已渲染
  When 点击「任务详情」按钮或文章标题
  Then 弹出 840dp 宽的详情弹窗
  And 标题显示「任务详情 · {任务ID}」
  And 可通过关闭按钮/遮罩/ESC 关闭

Scenario: 基本信息区
  Given 详情弹窗已打开
  Then 以 2 列网格展示：任务ID、文章ID（可点击跳转）、文章标题、考试类型、发布时间、职位表文件（可点击预览）、录入职位数、解析职位数、操作人、任务创建时间、更新时间

Scenario: 处理流程 Pipeline
  Given 详情弹窗已打开
  Then 展示三步流水线：STEP1 职位表录入 → STEP2 公告解析 → STEP3 职位解析
  And STEP1 成功时显示录入条数，失败时显示「需重新上传」
  And STEP2 显示公告解析提示词执行ID
  And STEP3 显示职位解析提示词执行ID，成功时显示解析职位数

Scenario: 报错详情容器
  Given 任务存在失败环节
  Then 在流程图下方显示红色背景报错容器
  And 等宽字体，maxHeight 200dp 可滚动
  And 保留换行和缩进格式

Scenario: 状态变更时间线
  Given 任务有状态变更记录
  Then 以时间线形式展示所有变化记录
  And 每条包含：时间戳、状态图标（颜色编码）、操作描述、失败原因（仅失败时）

Scenario: 底部操作按钮
  Given 任务录入状态=失败
  Then 显示「跳转重新上传」+「关闭」
  Given 任务录入状态=成功
  Then 显示「重新解析公告」+「重新解析职位」+「关闭」
```

## 需修改的文件

### `frontend/src/view/taskMonitor/taskMonitorList.vue`

在页面中添加任务详情弹窗部分（el-dialog）。

**弹窗规格**:
- 宽度 840dp，maxHeight 88vh，居中
- header: 17sp W600 #1A1A2E，padding 20/28
- body padding: 28
- footer: padding 16/28，gap=8，靠右

**基本信息区**:
- CSS Grid 2 列，rowGap=12，columnGap=24
- key: 12.5sp #9898AC，minWidth=90dp
- value: 13.5sp W500 #1A1A2E
- 文章ID 可点击跳转（蓝色链接）
- 职位表文件可点击预览（Office Online）

**Section 标题**:
- 13.5sp W600 #1A1A2E，左侧 3×14dp 蓝色指示条 #2563EB

**处理流程 Pipeline**:
- 容器: bg #F8F9FC，border 1px #F0F1F6，radius 8
- 三步等分 Row，步骤间 1px 分割线
- STEP 编号: 10sp W600 #C8C8D4
- 步骤名称: 13sp W600 #1A1A2E
- 辅助说明: 11sp #9898AC
- 状态 Chip 显示在步骤名下方

**报错详情容器**:
- bg rgba(220,38,38,0.05)，border 1px rgba(220,38,38,0.18)，radius 8
- padding 14/18，12.5sp Mono #991B1B，lineHeight 1.7x
- maxHeight 200dp，overflow-y auto，white-space pre-wrap

**状态变更时间线**:
- 左侧轴线 1.5dp 宽 #E6E8F0
- 节点圆点 14×14，border 2px，不同状态不同颜色
- 时间: 11.5sp Mono #9898AC
- 描述: 13sp #1A1A2E
- 错误原因: 12sp #DC2626，红色半透明背景

**底部按钮**:
- 录入=失败: Primary「跳转重新上传」+ Default「关闭」
- 录入=成功: Primary「重新解析公告」+ Primary「重新解析职位」+ Default「关闭」

## 验证

- 弹窗正常打开/关闭
- 基本信息 2 列网格显示正确
- Pipeline 三步流水线渲染正确
- 报错容器仅失败时显示
- 时间线按时间正序展示
- 底部按钮根据状态动态显示
- 文章ID点击跳转正常
