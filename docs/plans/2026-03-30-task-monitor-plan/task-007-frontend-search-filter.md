# Task 007: 前端筛选搜索区

**depends-on**: ["006"]
**type**: impl

## 目标

在 taskMonitorList.vue 中实现 11 个查询条件的筛选搜索区。

## BDD Scenario

```gherkin
Scenario: 筛选搜索区完整性
  Given 页面已加载
  When 查看筛选搜索区
  Then 包含 11 个查询项：文章ID、文章标题、录入状态、公告解析、职位解析、操作人、考试类型、发布开始时间、发布结束时间、任务创建开始时间、任务创建结束时间
  And 包含「搜索」和「重置」两个按钮

Scenario: 搜索与重置
  Given 用户填写了筛选条件
  When 点击「搜索」按钮
  Then 以填写的条件组合查询（交集），页码重置为 1
  When 点击「重置」按钮
  Then 清空所有条件，列表恢复全量

Scenario: 控件规格
  Given 筛选区渲染完毕
  Then 文章ID输入框宽 110dp
  And 文章标题输入框宽 160dp
  And 录入状态/公告解析/职位解析下拉宽 100dp
  And 操作人输入框宽 90dp
  And 考试类型下拉宽 140dp，含 31 项枚举
  And 时间选择器宽 195dp，支持秒级选择
  And 所有控件高度 34dp，圆角 6dp
  And 焦点态 border #2563EB + box-shadow
```

## 需修改的文件

### `frontend/src/view/taskMonitor/taskMonitorList.vue`

在统计概览下方添加筛选搜索区：

**布局**: Surface 卡片容器，padding 20/24，radius 12，marginBottom 20，shadow Sm。内部 FlowRow，gap=12dp，alignItems=Bottom。

**控件清单**:

| 字段 | 控件 | el-form-item label | 宽度 | 绑定字段 |
|------|------|-------------------|------|----------|
| 文章ID | el-input | 文章ID | 110px | searchInfo.articleId |
| 文章标题 | el-input | 文章标题 | 160px | searchInfo.articleTitle |
| 录入状态 | el-select | 录入状态 | 100px | searchInfo.entryStatus |
| 公告解析 | el-select | 公告解析 | 100px | searchInfo.announcementParseStatus |
| 职位解析 | el-select | 职位解析 | 100px | searchInfo.positionParseStatus |
| 操作人 | el-input | 操作人 | 90px | searchInfo.operator |
| 考试类型 | el-select | 考试类型 | 140px | searchInfo.examType |
| 发布开始时间 | el-date-picker (datetime) | 发布时间 | 195px | searchInfo.publishStartTime |
| 发布结束时间 | el-date-picker (datetime) | 至 | 195px | searchInfo.publishEndTime |
| 任务创建开始时间 | el-date-picker (datetime) | 创建时间 | 195px | searchInfo.createStartTime |
| 任务创建结束时间 | el-date-picker (datetime) | 至 | 195px | searchInfo.createEndTime |

**下拉选项**:

录入状态: 全部/成功/失败/处理中/待处理
公告解析: 全部/成功/失败/处理中/待解析
职位解析: 全部/成功/失败/处理中/待解析
考试类型: **从 `type_job` 表动态加载**（复用现有接口，如 `/prompt/getExamTypeList` 或系统中已有的考试类型接口），不硬编码。页面 onMounted 时调用接口获取列表，绑定 id 为 value、name 为 label

**按钮**: 搜索(Primary) + 重置(Default, marginLeft=auto)

## 验证

- 11 个查询控件全部渲染
- 搜索按钮触发查询，多条件取交集
- 重置按钮清空所有条件
- 时间选择器支持秒级选择（type="datetime", format="YYYY-MM-DD HH:mm:ss"）
- 考试类型下拉从接口动态加载，选中值为 int 型 typeid
