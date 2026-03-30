# 系统模型 Schema

本文件描述所有系统相关的 GORM 模型，对应 `server/model/system/` 目录。

---

## GVA 框架核心表

### 1. SysUser (系统用户表)

- **源文件**: `server/model/system/sys_user.go`
- **数据库表**: `sys_users`
- **基类**: `global.GVA_MODEL` (ID, CreatedAt, UpdatedAt, DeletedAt)

| 字段名 | Go 类型 | JSON 标签 | GORM 说明 | 备注 |
|--------|---------|-----------|-----------|------|
| *(GVA_MODEL)* | — | — | — | ID, CreatedAt, UpdatedAt, DeletedAt |
| UUID | uuid.UUID | `uuid` | index | 用户UUID |
| Username | string | `userName` | index | 用户登录名 |
| Password | string | `-` (隐藏) | — | 用户登录密码 |
| NickName | string | `nickName` | default:系统用户 | 用户昵称 |
| SideMode | string | `sideMode` | default:dark | 用户侧边主题 |
| HeaderImg | string | `headerImg` | default:... | 用户头像 |
| BaseColor | string | `baseColor` | default:#fff | 基础颜色 |
| ActiveColor | string | `activeColor` | default:#1890ff | 活跃颜色 |
| AuthorityId | uint | `authorityId` | default:888 | 用户角色ID |
| Authority | SysAuthority | `authority` | foreignKey:AuthorityId | 用户角色 (关联) |
| Authorities | []SysAuthority | `authorities` | many2many:sys_user_authority | 多角色 (M:N) |
| Phone | string | `phone` | — | 用户手机号 |
| Email | string | `email` | — | 用户邮箱 |
| Enable | int | `enable` | default:1 | 用户状态: 1正常 2冻结 |

---

### 2. SysAuthority (角色权限表)

- **源文件**: `server/model/system/sys_authority.go`
- **数据库表**: `sys_authorities`
- **主键**: `AuthorityId` (uint, unique)

| 字段名 | Go 类型 | JSON 标签 | GORM 说明 | 备注 |
|--------|---------|-----------|-----------|------|
| CreatedAt | time.Time | — | — | 创建时间 |
| UpdatedAt | time.Time | — | — | 更新时间 |
| DeletedAt | *time.Time | — | sql:index | 删除时间 |
| AuthorityId | uint | `authorityId` | not null;unique;primary_key;size:90 | 角色ID |
| AuthorityName | string | `authorityName` | — | 角色名 |
| ParentId | *uint | `parentId` | — | 父角色ID |
| DataAuthorityId | []*SysAuthority | `dataAuthorityId` | many2many:sys_data_authority_id | 数据权限 |
| Children | []SysAuthority | `children` | gorm:"-" | 子角色 (非DB) |
| SysBaseMenus | []SysBaseMenu | `menus` | many2many:sys_authority_menus | 菜单权限 (M:N) |
| Users | []SysUser | `-` (隐藏) | many2many:sys_user_authority | 关联用户 |
| DefaultRouter | string | `defaultRouter` | default:dashboard | 默认菜单路由 |

---

### 3. SysApi (接口注册表)

- **源文件**: `server/model/system/sys_api.go`
- **数据库表**: `sys_apis`
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID, CreatedAt, UpdatedAt, DeletedAt |
| Path | string | `path` | api路径 |
| Description | string | `description` | api中文描述 |
| ApiGroup | string | `apiGroup` | api组 |
| Method | string | `method` | 方法 (default:POST) |

---

### 4. SysBaseMenu (菜单定义表)

- **源文件**: `server/model/system/sys_base_menu.go`
- **数据库表**: `sys_base_menus`
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID, CreatedAt, UpdatedAt, DeletedAt |
| MenuLevel | uint | `-` (隐藏) | 菜单层级 |
| ParentId | string | `parentId` | 父菜单ID |
| Path | string | `path` | 路由path |
| Name | string | `name` | 路由name |
| Hidden | bool | `hidden` | 是否在列表隐藏 |
| Component | string | `component` | 对应前端文件路径 |
| Sort | int | `sort` | 排序标记 |
| Meta | Meta | `meta` | 附加属性 (embedded) |
| SysAuthoritys | []SysAuthority | `authoritys` | 关联角色 (M:N) |
| Children | []SysBaseMenu | `children` | 子菜单 (gorm:"-") |
| Parameters | []SysBaseMenuParameter | `parameters` | 菜单参数 |
| MenuBtn | []SysBaseMenuBtn | `menuBtn` | 菜单按钮 |

**Meta (嵌入结构体)**:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ActiveName | string | `activeName` | 高亮菜单 |
| KeepAlive | bool | `keepAlive` | 是否缓存 |
| DefaultMenu | bool | `defaultMenu` | 是否基础路由 |
| Title | string | `title` | 菜单名 |
| Icon | string | `icon` | 菜单图标 |
| CloseTab | bool | `closeTab` | 自动关闭tab |

**SysBaseMenuParameter**:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| SysBaseMenuID | uint | — | 菜单ID (外键) |
| Type | string | `type` | params 或 query |
| Key | string | `key` | 参数key |
| Value | string | `value` | 参数值 |

**SysBaseMenuBtn** (`server/model/system/sys_menu_btn.go`):

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| Name | string | `name` | 按钮关键key |
| Desc | string | `desc` | 按钮备注 |
| SysBaseMenuID | uint | `sysBaseMenuID` | 菜单ID |

---

### 5. SysOperationRecord (操作记录表)

- **源文件**: `server/model/system/sys_operation_record.go`
- **数据库表**: `sys_operation_records` (GORM 默认复数)
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| *(GVA_MODEL)* | — | — | — | ID 等 |
| Ip | string | `ip` | ip | 请求ip |
| Method | string | `method` | method | 请求方法 |
| Path | string | `path` | path | 请求路径 |
| Status | int | `status` | status | 请求状态 |
| Latency | time.Duration | `latency` | latency | 延迟 |
| Agent | string | `agent` | agent | 代理 |
| ErrorMessage | string | `error_message` | error_message | 错误信息 |
| Body | string | `body` | body | 请求Body (text) |
| Resp | string | `resp` | resp | 响应Body (text) |
| UserID | int | `user_id` | user_id | 用户id |
| User | SysUser | `user` | — | 关联用户 |

---

### 6. SysDictionary (字典表)

- **源文件**: `server/model/system/sys_dictionary.go`
- **数据库表**: `sys_dictionaries`
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 列名 | 说明 |
|--------|---------|-----------|------|------|
| *(GVA_MODEL)* | — | — | — | ID 等 |
| Name | string | `name` | name | 字典名（中） |
| Type | string | `type` | type | 字典名（英） |
| Status | *bool | `status` | status | 状态 |
| Desc | string | `desc` | desc | 描述 |
| SysDictionaryDetails | []SysDictionaryDetail | `sysDictionaryDetails` | — | 字典明细 |

---

### 7. SysDictionaryDetail (字典明细表)

- **源文件**: `server/model/system/sys_dictionary_detail.go`
- **数据库表**: `sys_dictionary_details`
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 列名 | 说明 |
|--------|---------|-----------|------|------|
| *(GVA_MODEL)* | — | — | — | ID 等 |
| Label | string | `label` | label | 展示值 |
| Value | int | `value` | value | 字典值 |
| Status | *bool | `status` | status | 启用状态 |
| Sort | int | `sort` | sort | 排序标记 |
| SysDictionaryID | int | `sysDictionaryID` | sys_dictionary_id | 关联字典ID |

---

### 8. JwtBlacklist (JWT 黑名单表)

- **源文件**: `server/model/system/sys_jwt_blacklist.go`
- **数据库表**: `jwt_blacklists` (GORM 默认)
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| Jwt | string | — | jwt (text) |

---

### 9. SysAutoCodeHistory (代码生成历史表)

- **源文件**: `server/model/system/sys_autocode_history.go`
- **数据库表**: `sys_auto_code_histories` (GORM 默认)
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| Package | string | `package` | 包名 |
| BusinessDB | string | `businessDB` | 业务数据库 |
| TableName | string | `tableName` | 表名 |
| RequestMeta | string | `requestMeta` | 前端传入结构化信息 (text) |
| AutoCodePath | string | `autoCodePath` | 其他meta信息 (text) |
| InjectionMeta | string | `injectionMeta` | 注入的内容 (text) |
| StructName | string | `structName` | 结构体名 |
| StructCNName | string | `structCNName` | 结构体中文名 |
| ApiIDs | string | `apiIDs` | api表注册内容 |
| Flag | int | `flag` | 状态: 0创建 1回滚 |

---

### 10. SysAutoCode (自动代码包表)

- **源文件**: `server/model/system/sys_auto_code.go`
- **数据库表**: `sys_auto_codes` (GORM 默认)
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| PackageName | string | `packageName` | 包名 |
| Label | string | `label` | 展示名 |
| Desc | string | `desc` | 描述 |

---

## 业务配置表

### 11. Area (地区配置表)

- **源文件**: `server/model/system/sys_area.go`
- **数据库表**: `area`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Areaid | int | `areaid` | 地区id |
| Name | string | `name` | 地区名称 |
| Parentid | int | `parentid` | 父地区id |
| Child | int | `child` | 是否有子地区 |
| Table_prefix | string | `table_prefix` | 表前缀 |
| Citycode | string | `citycode` | 城市编码 |
| Disabled | int | `disabled` | 是否禁用 |
| Sort | int | `sort` | 排序 |
| Arrchildid | string | `arrchildid` | 所有子地区id |

---

### 12. Cat (分类栏目表)

- **源文件**: `server/model/system/sys_cat.go`
- **数据库表**: `type_menu`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Pid | int | `pid` | 父分类id |
| Name | string | `name` | 分类名称 |
| Tid | int | `tid` | 关联类型id |
| Ordid | int | `ordid` | 排序 |
| Pro | string | `pro` | 属性 |

**CatTree**: 嵌入 Cat，增加 `Children []CatTree` (gorm:"-")，用于树形结构。

---

### 13. Type (考试类型表)

- **源文件**: `server/model/system/sys_type.go`
- **数据库表**: `type_job`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Name | string | `name` | 类型名称 |
| Add_username | string | `add_username` | 添加人 |
| Add_time | int | `add_time` | 添加时间 (Unix秒) |
| Sort | int | `sort` | 排序 |
| Disabled | int | `disabled` | 是否禁用 |

---

### 14. SysCategory (系统栏目表)

- **源文件**: `server/model/system/sys_category.go`
- **数据库表**: `sys_category`
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| Catname | string | `catname` | 栏目名称 |
| Pid | int | `pid` | 父ID |
| Listorder | int | `listorder` | 排序 |
| Typeid | int | `typeid` | 考试类型ID |

---

### 15. KeywordList (关键词关联表)

- **源文件**: `server/model/system/sys_keyword.go`
- **数据库表**: `keywordgl`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Typeid | int | `typeid` | 考试类型id |
| Catid | int | `catid` | 分类id |
| Keywords | string | `keywords` | 关键词 |

---

### 16. DisUseKeyword (废弃关键词表)

- **源文件**: `server/model/system/sys_disuse.go`
- **数据库表**: `searchword`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Keywords | string | `keywords` | 关键词 |
| Username | string | `username` | 操作人 |
| Inputtime | int | `inputtime` | 添加时间 (Unix秒) |

---

### 17. AdoptWord (认领词表)

- **源文件**: `server/model/system/sys_adopt_word.go`
- **数据库表**: `adopt_words` (GORM 默认)
- **基类**: `global.GVA_MODEL`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(GVA_MODEL)* | — | — | ID 等 |
| Name | string | `name` | 关键词名称 |
| Type | string | `type` | 类型: enum('1','2','3') 1栏目 2项目 3组合 |
| Listorder | uint | `listorder` | 排序 (smallint, default:0) |
| AdoptRelates | []AdoptRelate | — | 关联栏目 (foreignKey:AdoptWordId) |

**AdoptRelate**:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| AdoptWordId | uint | `adoptWordId` | 认领词ID (外键) |
| CatId | uint | `catid` | 栏目ID |

---

### 18. Years (年份配置表)

- **源文件**: `server/model/system/years.go`
- **数据库表**: `years` (GORM 默认)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Name | string | `name` | 年份名称 |
| Add_time | int | `add_time` | 添加时间 (Unix秒) |
| Add_username | string | `add_username` | 添加人 |
| Disabled | int | `disabled` | 是否禁用 |

---

## 采集相关表

### 19. SysCaiji / SysNodeInfo (采集节点表)

- **源文件**: `server/model/system/sys_caiji.go`
- **数据库表**: `all_collection_node`
- **说明**: 两个 struct 映射同一张表

**SysCaiji** (列表视图):

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Nodeid | int | `nodeid` | 节点id |
| Name | string | `name` | 节点名称 |
| Urlpage | string | `urlpage` | URL模板 |
| Typename | string | `typename` | 类型名 |
| Areaid | int | `areaid` | 地区id |
| Cityid | int | `cityid` | 城市id |
| Flag | int | `flag` | 标记 |
| Lastdate | int | `lastdate` | 最后采集时间 |
| Httpstatus | int | `httpstatus` | HTTP状态 |
| Node_status | int | `node_status` | 节点状态 |
| Weight | int | `weight` | 权重 |
| Corr_username | string | `corr_username` | 修改人 |
| Corr_time | int | `corr_time` | 修改时间 |
| Corr_userid | int | `corr_userid` | 修改人id |
| Page_base | string | `page_base` | 分页基础 |
| Add_username | string | `add_username` | 添加人 |
| Add_time | int | `add_time` | 添加时间 |
| Disabled | int | `disabled` | 是否禁用 |
| Comment | string | `comment` | 备注 |

**SysNodeInfo** (详情视图, 扩展字段):

额外包含: `Sourcetype`, `Range`, `Content_range`, `Content_tag`, `Rules`, `Json_rule`, `Sourcecharset`, `Add_userid`

**SysNode**: 嵌入 SysCaiji，增加 `AreaName string`。

---

### 20. SysCaijiList (采集内容列表表)

- **源文件**: `server/model/system/sys_caiji_list.go`
- **数据库表**: `all_collection_content`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Title | string | `title` | 标题 |
| Url | string | `url` | URL |
| Time | int | `time` | 时间 |
| Add_time | int | `add_time` | 添加时间 |
| Url_md5 | string | `url_md5` | URL MD5 |
| Nodeid | int | `nodeid` | 节点id |
| Is_receive | int | `is_receive` | 是否认领 |
| Receive_name | string | `receive_name` | 认领人 |
| Receive_time | int | `receive_time` | 认领时间 |
| Typejobid | int | `typejobid` | 考试类型id |
| Typejobids | string | `typejobids` | 考试类型ids |
| Is_publish | int | `is_publish` | 是否发布 |
| Publish_name | string | `publish_name` | 发布人 |
| Disabled_name | string | `disabled_name` | 废弃人 |
| Allcatid | string | `allcatid` | 所有分类id |
| Allparenttype | string | `allparenttype` | 所有父栏目 |
| Areaid | int | `-` (隐藏) | 地区id |
| Cityid | int | `-` (隐藏) | 城市id |
| Status | int | `-` (隐藏) | 状态 |
| AttachmentType | db.JSON | `attachment_type` | 附件类型 |
| AttachmentUrl | db.JSON | `attachment_url` | 附件URL |
| OctopusWebsiteName | string | `octopus_website_name` | 八爪鱼网站名称 |

---

### 21. CaijiContent (采集内容数据表)

- **源文件**: `server/model/system/sys_caiji_list.go`
- **数据库表**: `all_collection_content_data`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Url_md5 | string | `url_md5` | URL MD5 (关联 SysCaijiList) |
| Content | string | `content` | 内容 |

---

### 22. CaijiBackup (采集备份表)

- **源文件**: `server/model/system/caiji_backup.go`
- **数据库表**: `coll_backup`

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | int | `id` | 主键 |
| Title | string | `title` | 标题 |
| Url | string | `url` | URL |
| Time | int | `time` | 时间 |
| Add_time | int | `add_time` | 添加时间 |
| Url_md5 | string | `url_md5` | URL MD5 |
| Nodeid | int | `nodeid` | 节点id |
| Is_receive | int | `is_receive` | 是否认领 |
| Receive_name | string | `receive_name` | 认领人 |
| Receive_time | int | `receive_time` | 认领时间 |
| Typejobid | int | `typejobid` | 考试类型id |
| Typejobids | string | `typejobids` | 考试类型ids |
| Is_publish | int | `is_publish` | 是否发布 |
| Publish_name | string | `publish_name` | 发布人 |
| Disabled_name | string | `disabled_name` | 废弃人 |
| Allcatid | string | `allcatid` | 所有分类id |
| Allparenttype | string | `allparenttype` | 所有父栏目 |
| Areaid | int | `-` (隐藏) | 地区id |
| Cityid | int | `-` (隐藏) | 城市id |
| Status | int | `-` (隐藏) | 状态 |

---

## 关联表

### 23. SysUserAuthority (用户角色关联表)

- **源文件**: `server/model/system/sys_user_authority.go`
- **数据库表**: `sys_user_authority`

| 字段名 | Go 类型 | GORM 列名 | 说明 |
|--------|---------|-----------|------|
| SysUserId | uint | sys_user_id | 用户ID |
| SysAuthorityAuthorityId | uint | sys_authority_authority_id | 角色ID |

---

### 24. SysAuthorityMenu (角色菜单关联表)

- **源文件**: `server/model/system/sys_authority_menu.go`
- **数据库表**: `sys_authority_menus`

| 字段名 | Go 类型 | JSON 标签 | GORM 列名 | 说明 |
|--------|---------|-----------|-----------|------|
| MenuId | string | `menuId` | sys_base_menu_id | 菜单ID |
| AuthorityId | string | `-` (隐藏) | sys_authority_authority_id | 角色ID |

---

### 25. SysAuthorityBtn (角色按钮关联表)

- **源文件**: `server/model/system/sys_authority_btn.go`
- **数据库表**: `sys_authority_btns` (GORM 默认)

| 字段名 | Go 类型 | GORM 说明 | 备注 |
|--------|---------|-----------|------|
| AuthorityId | uint | — | 角色ID |
| SysMenuID | uint | — | 菜单ID |
| SysBaseMenuBtnID | uint | — | 菜单按钮ID |
| SysBaseMenuBtn | SysBaseMenuBtn | — | 按钮详情 (关联) |

---

## 统计表

### 26. TimeStat (采集时间统计表)

- **源文件**: `server/model/system/sys_stat.go`
- **数据库表**: `time_stat`

| 字段名 | Go 类型 | 说明 |
|--------|---------|------|
| Id | int | 主键 |
| Nodeid | int | 节点id |
| Wait_time | int | 等待时间 |
| Date | string | 日期 |

---

### 27. CountStat (采集数量统计表)

- **源文件**: `server/model/system/sys_stat.go`
- **数据库表**: `count_stat`

| 字段名 | Go 类型 | 说明 |
|--------|---------|------|
| Id | int | 主键 |
| Nodeid | int | 节点id |
| Fail | int | 失败数 |
| Info | string | 信息 |
| Date | string | 日期 |
| Updated_at | time.Time | 更新时间 |

---

### 28. Fenxiao (分销表)

- **源文件**: `server/model/system/sys_fenxiao.go`
- **数据库表**: `fenxiao`

| 字段名 | Go 类型 | 说明 |
|--------|---------|------|
| Id | int | 主键 |
| Isexist | int | 是否存在 |
| Cjaddtime | int | 采集添加时间 |
| Cjaddyear | int | 采集添加年份 |
| Cjaddmonth | int | 采集添加月份 |

---

## 辅助视图模型

### SysMenu (菜单视图)

- **源文件**: `server/model/system/sys_authority_menu.go`
- 嵌入 `SysBaseMenu`，用于带角色权限的菜单查询

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| *(SysBaseMenu)* | — | — | 所有菜单字段 |
| MenuId | string | `menuId` | 菜单ID |
| AuthorityId | uint | `-` (隐藏) | 角色ID |
| Children | []SysMenu | `children` | 子菜单 (gorm:"-") |
| Parameters | []SysBaseMenuParameter | `parameters` | 参数 |
| Btns | map[string]uint | `btns` | 按钮权限 (gorm:"-") |

### SysNode (采集节点视图)

- 嵌入 `SysCaiji`，增加 `AreaName string`
