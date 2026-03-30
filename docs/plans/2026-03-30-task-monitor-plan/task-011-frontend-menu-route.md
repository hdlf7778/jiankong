# Task 011: 前端菜单注册 + 路由集成

**depends-on**: ["010"]
**type**: impl

## 目标

将任务监控页面注册到系统菜单和路由中。

## BDD Scenario

```gherkin
Scenario: 菜单注册
  Given 系统使用动态路由从后端加载菜单
  When 在 sys_base_menu 表中插入任务监控菜单记录
  Then 「文章管理」下出现「任务监控」子菜单
  And 位于「文章列表」下方

Scenario: 路由访问
  Given 菜单已注册
  When 点击「任务监控」菜单
  Then 正确加载 view/taskMonitor/index.vue → taskMonitorList.vue
  And 面包屑显示「文章管理 / 任务监控」
  And 菜单激活态正确（高亮白色，背景 Accent15%，左侧蓝色指示条）
```

## 操作说明

由于菜单是从后端数据库动态加载的，需要在数据库中插入菜单记录。

### 方式一：通过管理界面

1. 登录系统后台
2. 进入「系统管理」→「菜单管理」
3. 找到「文章管理」父菜单
4. 新增子菜单：
   - 路由 Name: `taskMonitor`
   - 路由 Path: `taskMonitor`
   - 组件路径: `view/taskMonitor/index.vue`
   - 菜单标题: 任务监控
   - 排序: 在「文章列表」之后
   - 图标: 选择合适图标

5. 在「任务监控」下新增子菜单：
   - 路由 Name: `taskMonitorList`
   - 路由 Path: `taskMonitorList`
   - 组件路径: `view/taskMonitor/taskMonitorList.vue`
   - 菜单标题: 任务监控列表
   - hidden: true（如果不需要显示子菜单）

### 方式二：直接 SQL 插入

```sql
-- 查找文章管理的 parent_id
SELECT id FROM sys_base_menus WHERE title = '文章管理';

-- 插入任务监控菜单（parent_id 替换为上面查到的值）
INSERT INTO sys_base_menus (
    menu_level, parent_id, path, name, component, sort,
    meta_title, meta_icon, meta_keep_alive
) VALUES (
    0, {文章管理ID}, 'taskMonitor', 'taskMonitor',
    'view/taskMonitor/index.vue', 2,
    '任务监控', 'monitor', 1
);

-- 插入列表子路由
INSERT INTO sys_base_menus (
    menu_level, parent_id, path, name, component, sort,
    meta_title, meta_keep_alive, hidden
) VALUES (
    0, LAST_INSERT_ID(), 'taskMonitorList', 'taskMonitorList',
    'view/taskMonitor/taskMonitorList.vue', 1,
    '任务监控', 1, 1
);

-- 为角色分配菜单权限
INSERT INTO sys_authority_menus (sys_authority_authority_id, sys_base_menu_id)
SELECT authority_id, {新菜单ID} FROM sys_authorities;
```

### 确保前端组件可被动态路由发现

在 `frontend/src/utils/asyncRouter.js` 中，组件通过 `import.meta.glob('../view/**/*.vue')` 自动发现，因此只要 `.vue` 文件位于 `src/view/` 目录下即可被自动注册。

## 验证

- 菜单中「文章管理」下存在「任务监控」子菜单
- 点击菜单页面正常加载
- 面包屑正确
- 菜单激活态样式正确
- keep-alive 缓存生效
