# Task 012: 前后端联调 + UI 细节校准

**depends-on**: ["004", "011"]
**type**: impl

## 目标

前后端联调，确保数据流通畅，UI 细节符合 PRD 第 8 章设计规范。

## BDD Scenario

```gherkin
Scenario: 前后端数据联通
  Given 前端和后端都已开发完成
  When 访问任务监控页面
  Then 统计概览显示真实数据
  And 筛选搜索返回正确结果
  And 任务列表分页正常
  And 任务详情弹窗数据完整
  And 重新解析操作成功执行

Scenario: 时间格式统一
  Given 后端返回 Unix 时间戳
  When 前端渲染时间字段
  Then 所有时间显示为 YYYY-MM-DD HH:mm:ss 格式
  And 折行显示的时间：第一行日期，第二行时间

Scenario: 状态字段映射
  Given 后端返回 int8 状态值
  When 前端渲染状态列
  Then 正确映射为中文标签和对应颜色

Scenario: 职位表文件预览
  Given 后端返回 positionFiles JSON
  When 点击文件标签
  Then 新窗口打开 Office Online 预览
  And URL 正确编码

Scenario: 跳转交互
  Given 任务列表中的文章ID
  When 点击文章ID
  Then 跳转到文章列表页面，自动筛选定位到该文章

Scenario: UI 设计规范检查
  Given 页面渲染完成
  Then 统计卡片颜色、字号、间距符合 PRD 8.1
  And 筛选区控件宽度、圆角符合 PRD 8.2
  And 表格列宽、字号、颜色符合 PRD 8.3
  And 详情弹窗尺寸、间距符合 PRD 8.4
  And 重新解析弹窗尺寸符合 PRD 8.5/8.6
```

## 联调要点

### 数据格式对齐

1. **时间字段**: 后端返回 Unix 时间戳（秒），前端乘以 1000 转为 JS 毫秒后格式化
2. **状态映射**: 确认前后端状态码一致（0=待处理/待解析, 1=处理中, 2=成功, 3=失败）
3. **positionFiles**: 后端存 JSON 字符串，前端 JSON.parse 后渲染
4. **分页参数**: 前端 page/pageSize → 后端 page/page_size
5. **响应格式**: `{ code: 0, data: { list, total, page, pageSize }, msg }`

### 跳转逻辑

1. **文章ID 跳转**: `router.push({ path: '/article/list', query: { id: articleId } })`
2. **重新上传跳转**: 同上，引导用户找到文章并重新上传附件

### UI 细节校准清单

- [ ] 统计卡片数字字体 monospace
- [ ] 表格等宽字体字段（任务ID、时间、职位数）
- [ ] 状态 Chip 处理中闪烁动画 1.4s
- [ ] 报错浮层 pre-wrap 保留格式
- [ ] 时间线节点颜色编码正确
- [ ] 提示词 textarea minHeight 160px
- [ ] 修改警告条颜色正确
- [ ] 批量弹窗 Hero 区渐变背景

## 验证

对照 PRD 第 9 章「开发自测清单」逐条验证：
- 9.1 菜单与页面框架 ✓
- 9.2 统计概览 ✓
- 9.3 筛选搜索区 ✓
- 9.4 任务列表 ✓
- 9.5 任务详情弹窗 ✓
- 9.6 重新解析弹窗（单个） ✓
- 9.7 批量重新解析弹窗 ✓
- 9.8 任务创建与状态流转 ✓
- 9.9 数据模型字段 ✓
- 9.10 非功能性 ✓
