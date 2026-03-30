-- 任务监控菜单注册 SQL
-- 使用前请先查询文章管理的菜单ID：
-- SELECT id FROM sys_base_menus WHERE meta_title = '文章管理';
-- 将下面 @article_parent_id 替换为查询到的实际ID

-- 方式1：如果你知道文章管理的ID（假设为 X），直接替换执行
-- 方式2：通过管理后台 → 超级管理员 → 菜单管理 手动添加

-- 插入任务监控父菜单（在文章管理下）
INSERT INTO sys_base_menus (
    menu_level, hidden, parent_id, path, `name`, component, sort,
    meta_keep_alive, meta_title, meta_icon, created_at, updated_at
) VALUES (
    0, 0, @article_parent_id, 'taskMonitor', 'taskMonitor',
    'view/taskMonitor/index.vue', 2,
    1, '任务监控', 'monitor', NOW(), NOW()
);

SET @tm_id = LAST_INSERT_ID();

-- 插入任务监控列表子页面（hidden=1，不在菜单中显示子级）
INSERT INTO sys_base_menus (
    menu_level, hidden, parent_id, path, `name`, component, sort,
    meta_keep_alive, meta_title, created_at, updated_at
) VALUES (
    0, 1, @tm_id, 'taskMonitorList', 'taskMonitorList',
    'view/taskMonitor/taskMonitorList.vue', 1,
    1, '任务监控', NOW(), NOW()
);

-- 为所有角色分配菜单权限
INSERT INTO sys_authority_menus (sys_authority_authority_id, sys_base_menu_id)
SELECT authority_id, @tm_id FROM sys_authorities;

INSERT INTO sys_authority_menus (sys_authority_authority_id, sys_base_menu_id)
SELECT authority_id, LAST_INSERT_ID() FROM sys_authorities;
