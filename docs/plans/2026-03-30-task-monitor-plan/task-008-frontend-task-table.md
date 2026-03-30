# Task 008: 前端任务列表表格

**depends-on**: ["007"]
**type**: impl

## 目标

在 taskMonitorList.vue 中实现 16 列任务列表表格、工具栏、分页、状态 Chip、报错浮层。

## BDD Scenario

```gherkin
Scenario: 任务列表表格 16 列
  Given 后端返回任务列表数据
  When 渲染表格
  Then 包含 16 列：复选框、任务ID、文章ID、文章标题、考试类型、发布时间、职位表、录入状态、公告解析、职位解析、录入职位数、解析职位数、操作人、任务创建时间、更新时间、操作
  And 表格 min-width 1800dp，水平可滚动
  And 表头 sticky
  And 行 hover 背景变色

Scenario: 操作按钮动态显示
  Given 任务列表已渲染
  When 任务录入状态=失败
  Then 显示：任务详情 | 查看文章 | 重新上传（红色）
  When 任务录入状态=成功
  Then 显示：任务详情 | 查看文章 | 重解公告 | 重解职位
  When 任务录入状态=处理中或待处理
  Then 仅显示：任务详情 | 查看文章

Scenario: 状态 Chip 样式
  Given 表格渲染状态列
  Then 成功=绿色圆点+绿色文字
  And 失败=红色圆点+红色文字，下方显示「查看详情」链接
  And 处理中=蓝色闪烁圆点+蓝色文字
  And 待处理/待解析=灰色圆点+灰色文字

Scenario: 报错详情浮层
  Given 某环节状态为失败
  When 点击「查看详情」链接
  Then 弹出居中浮层，maxWidth 560dp
  And 显示等宽字体报错内容，保留换行格式
  And 支持滚动查看
  And 可通过 ✕/遮罩/ESC 关闭

Scenario: 分页
  Given 任务列表已渲染
  Then 默认每页 20 条
  And 支持切换 50/100 条
  And 切换页码或每页条数重新请求数据

Scenario: 批量操作工具栏
  Given 勾选了任务
  When 点击「批量重解公告」或「批量重解职位」
  Then 触发批量重新解析弹窗（Task 010）
  When 点击「刷新」
  Then 重新加载列表数据

Scenario: 职位表文件标签
  Given 任务有关联的职位表文件
  Then 竖向排列文件名标签
  And 每个标签可点击
  And 点击后新窗口打开 Office Online 预览
  And URL 格式: https://view.officeapps.live.com/op/embed.aspx?src={编码后的OSS路径}
```

## 需修改的文件

### `frontend/src/view/taskMonitor/taskMonitorList.vue`

**工具栏**: 标题 + 计数 Badge + 批量重解公告按钮 + 批量重解职位按钮 + 刷新按钮

**表格列配置** (el-table):

| 列 | prop | width | 特殊处理 |
|---|---|---|---|
| 复选框 | - | 34 | type="selection" |
| 任务ID | taskId | 130 | 等宽字体 11sp #9898AC |
| 文章ID | articleId | 80 | 可点击跳转，蓝色 |
| 文章标题 | articleTitle | 240 min | max 2行 ellipsis，可点击开详情 |
| 考试类型 | examTypeName | 100 | 显示 type_job.name（后端 JOIN 返回） |
| 发布时间 | publishTime | 100 | 折行：日期+时间，Unix 转换 |
| 职位表 | positionFiles | 180 | 竖排文件标签组件 |
| 录入状态 | entryStatus | 100 | StatusChip 组件 |
| 公告解析 | announcementParseStatus | 100 | StatusChip |
| 职位解析 | positionParseStatus | 100 | StatusChip |
| 录入职位数 | entryPositionCount | 80 | 有值绿色，无值灰色 – |
| 解析职位数 | parsePositionCount | 80 | 有值蓝色，无值灰色 – |
| 操作人 | operator | 100 | - |
| 任务创建时间 | createdAt | 100 | 折行 |
| 更新时间 | updatedAt | 100 | 折行 |
| 操作 | - | 220 | 动态按钮，fixed="right" |

**Status Chip 渲染**:
- 成功(2): 绿色圆点 `#059669` + 文字，bg `rgba(5,150,105,0.06)`
- 失败(3): 红色圆点 `#DC2626` + 文字 + 「查看详情」链接，bg `rgba(220,38,38,0.05)`
- 处理中(1): 蓝色闪烁圆点 `#2563EB` + 文字 (animation: pulse 1.4s infinite)
- 待处理/待解析(0): 灰色圆点 `#C8C8D4` + 文字

**报错浮层**: el-dialog，居中，maxWidth 560，等宽字体 `white-space: pre-wrap`

**分页**: el-pagination，page-sizes=[20,50,100]，layout="total, sizes, prev, pager, next, jumper"

## 验证

- 16 列全部渲染
- 操作按钮根据状态动态显示
- 状态 Chip 颜色和动画正确
- 报错浮层打开/关闭正常
- 分页切换正常
- 文件标签点击跳转 Office Online 预览
- 空状态显示「暂无数据」
