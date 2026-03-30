# API 路由总览

本文件提供所有 API 路由的索引、认证机制、响应格式和 ERP 转发说明。

---

## 1. 全局配置

| 项目 | 值 | 说明 |
|------|-----|------|
| 基础路径前缀 | `{routerPrefix}` (当前为空) | 由 `config.yaml` 中 `system.routerPrefix` 配置 |
| 后端端口 | 8888 | Gin 服务 |
| 认证状态 | **已注释** (`//TODO add auth`) | JWT + Casbin 中间件已注释，开发阶段不鉴权 |
| Swagger | `GET /swagger/*any` | ginSwagger 自动文档 |
| 健康检查 | `GET /health` | 返回 `"ok"` |

---

## 2. 路由分组

路由分为 **PublicGroup** (无需鉴权) 和 **PrivateGroup** (需鉴权，但当前已注释):

### PublicGroup (公开路由)

| 路由组 | 注册方法 | 说明 |
|--------|---------|------|
| `/base` | `InitBaseRouter` | 登录、验证码、口令验证 |
| `/init` | `InitInitRouter` | 数据库初始化 |
| `/cat` | `InitCaijiRouterPublic` | 栏目树 (公开) |

### PrivateGroup (需认证路由)

| 路由组 | 注册方法 | 说明 | 详见 |
|--------|---------|------|------|
| `/article` | `InitArticleRouter` | 文章管理 | [business-api.md](business-api.md#1-文章管理) |
| `/attachment` | `InitAttachmentRouter` | 附件管理 | [business-api.md](business-api.md#2-附件管理) |
| `/prompt` | `InitPromptRouter` | 提示词管理 | [business-api.md](business-api.md#3-提示词管理) |
| `/announcementDetail` | `InitAnnouncementDetailRouter` | 公告详情 | [business-api.md](business-api.md#4-公告详情) |
| `/caiji` | `InitCaijiRouter` | 采集管理 | [caiji-api.md](caiji-api.md#1-采集管理) |
| `/area` | (在 InitCaijiRouter 内) | 地区管理 | [caiji-api.md](caiji-api.md#2-地区管理) |
| `/type` | (在 InitCaijiRouter 内) | 考试类型 | [caiji-api.md](caiji-api.md#3-考试类型) |
| `/cat` | (在 InitCaijiRouter 内) | 栏目管理 | [caiji-api.md](caiji-api.md#4-栏目管理) |
| `/keyword` | (在 InitCaijiRouter 内) | 关键词 | [caiji-api.md](caiji-api.md#5-关键词管理) |
| `/disUseKeyword` | (在 InitCaijiRouter 内) | 弃用词 | [caiji-api.md](caiji-api.md#6-弃用词管理) |
| `/adoptWord` | (在 InitCaijiRouter 内) | 认领词 | [caiji-api.md](caiji-api.md#7-认领词管理) |
| `/years` | (在 InitCaijiRouter 内) | 年份管理 | [caiji-api.md](caiji-api.md#8-年份管理) |
| `/stat` | (在 InitCaijiRouter 内) | 统计 | [caiji-api.md](caiji-api.md#9-统计) |
| `/user` | `InitUserRouter` | 用户管理 | [system-api.md](system-api.md#1-用户管理) |
| `/api` | `InitApiRouter` | API 管理 | [system-api.md](system-api.md#2-api-管理) |
| `/authority` | `InitAuthorityRouter` | 角色管理 | [system-api.md](system-api.md#3-角色管理) |
| `/menu` | `InitMenuRouter` | 菜单管理 | [system-api.md](system-api.md#4-菜单管理) |
| `/casbin` | `InitCasbinRouter` | 权限管理 | [system-api.md](system-api.md#5-casbin-权限) |
| `/jwt` | `InitJwtRouter` | JWT 管理 | [system-api.md](system-api.md#6-jwt-管理) |
| `/system` | `InitSystemRouter` | 系统配置 | [system-api.md](system-api.md#7-系统配置) |
| `/sysDictionary` | `InitSysDictionaryRouter` | 字典管理 | [system-api.md](system-api.md#8-字典管理) |
| `/sysDictionaryDetail` | `InitSysDictionaryDetailRouter` | 字典明细 | [system-api.md](system-api.md#9-字典明细) |
| `/sysOperationRecord` | `InitSysOperationRecordRouter` | 操作记录 | [system-api.md](system-api.md#10-操作记录) |
| `/autoCode` | `InitAutoCodeRouter` + `InitAutoCodeHistoryRouter` | 代码生成 | [system-api.md](system-api.md#11-代码生成) |
| `/authorityBtn` | `InitAuthorityBtnRouterRouter` | 按钮权限 | [system-api.md](system-api.md#12-按钮权限) |

---

## 3. 统一响应格式

### 成功响应

```json
{
  "code": 0,
  "data": { ... },
  "msg": "操作成功"
}
```

### 失败响应

```json
{
  "code": 7,
  "data": {},
  "msg": "参数错误!"
}
```

### 分页响应 (data 部分)

```json
{
  "list": [ ... ],
  "total": 100,
  "page": 1,
  "pageSize": 10
}
```

---

## 4. 认证机制 (当前已注释)

```
请求头: x-token: <JWT token>
验证流程: JWTAuth() → CasbinHandler() → Handler
```

- JWT 从 Header `x-token` 获取
- Casbin 按 `(role_id, resource_path, http_method)` 校验
- **当前状态**: 认证中间件已注释，所有接口均可直接访问

---

## 5. OperationRecord 中间件

部分路由组使用 `middleware.OperationRecord()` 记录操作日志:

| 路由组 | 是否记录 | 说明 |
|--------|---------|------|
| `/article` (publish, delete) | 是 | 仅写操作 |
| `/attachment` | 是 | 全部操作 |
| `/caiji` (写操作) | 是 | 认领、删除等 |
| `/user` (写操作) | 是 | 注册、修改等 |
| `/api` (写操作) | 是 | 创建、删除等 |
| `/authority` (写操作) | 是 | 创建、修改角色 |
| `/menu` (写操作) | 是 | 新增、修改菜单 |
| `/casbin` (写操作) | 是 | 更新权限 |
| `/sysDictionary` (写操作) | 是 | CRUD |
| `/sysDictionaryDetail` (写操作) | 是 | CRUD |
| `/system` | 是 | 全部操作 |
| `/prompt` | 否 | 已注释 |
| 其余查询接口 | 否 | 无审计日志 |

---

## 6. ERP 转发

部分接口通过 `ForwardERPRequest()` 直接转发到 ERP 系统:

```
ERP 地址: config.yaml → erp.domain
转发方式: POST 请求, JSON Body 透传, 响应直接返回
```

| 本地路由 | ERP 目标路径 | 功能 |
|---------|-------------|------|
| `POST /prompt/updateAIGC` | `/api/caiJi/updateAIGC` | 更新AI解析数据 |
| `POST /prompt/getMajorList` | `/api/caiJi/majors/list` | 获取专业数据 |
| `POST /prompt/getDistrictTreeList` | `/api/caiJi/districtTree/list` | 获取地区树 |
| `POST /prompt/getCommonConfig` | `/api/caiJi/getCommonConfig` | 获取通用配置 |
| `POST /prompt/graphPosition` | `/api/caiJi/position/graphPosition` | 匹配职位列表 |
| `POST /prompt/getAllQualificationCertificate` | `/api/caiJi/getAllQualificationCertificate` | 获取资格证书 |

---

## 7. 全部路由速查表

### 业务接口

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/article/list` | 文章列表 | - |
| GET | `/article/getArticleInfo` | 文章详情 | - |
| POST | `/article/publish` | 文章发布 | Y |
| POST | `/article/delete` | 删除文章 | Y |
| POST | `/article/getCount` | 文章统计 | - |
| POST | `/article/getOssUploadToken` | 获取OSS上传令牌 | - |
| POST | `/article/downloadArticleAttachment` | 下载附件 | - |
| POST | `/article/uploadArticleAttachment` | 上传附件 | - |
| POST | `/article/analysis` | AI解析 | - |
| POST | `/article/rangeList` | 离散时间范围查询 | - |
| POST | `/attachment/list` | 附件列表 | Y |
| POST | `/attachment/upload` | 上传附件 | Y |
| POST | `/attachment/uploadData` | 保存上传数据 | Y |
| POST | `/attachment/editFileInfo` | 修改附件备注 | Y |
| POST | `/attachment/deleteFile` | 删除附件 | Y |
| POST | `/prompt/list` | 提示词列表 | - |
| POST | `/prompt/add` | 新增提示词 | - |
| POST | `/prompt/listDetail` | 提示词详情列表 | - |
| POST | `/prompt/edit` | 编辑提示词 | - |
| POST | `/prompt/toGraph` | 入库操作 | - |
| POST | `/prompt/delete` | 删除提示词 | - |
| POST | `/prompt/exec` | 执行提示词 | - |
| POST | `/prompt/updateAIGC` | 更新AI数据 (ERP转发) | - |
| POST | `/prompt/getMajorList` | 获取专业 (ERP转发) | - |
| POST | `/prompt/getDistrictTreeList` | 获取地区树 (ERP转发) | - |
| POST | `/prompt/getCommonConfig` | 获取通用配置 (ERP转发) | - |
| POST | `/prompt/graphPosition` | 匹配职位 (ERP转发) | - |
| POST | `/prompt/getAllQualificationCertificate` | 资格证书 (ERP转发) | - |
| POST | `/announcementDetail/list` | 公告详情列表 | - |

### 采集 & 配置接口

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/caiji/getNodeList` | 网站库列表 | - |
| POST | `/caiji/getCaijiList` | 采集文章列表 | - |
| GET | `/caiji/getCaijiContent` | 采集文章内容 | - |
| GET | `/caiji/getNodeInfo` | 节点详情 | - |
| POST | `/caiji/checkContent` | 检测敏感词 | - |
| POST | `/caiji/editCaijiAdopt` | 修改认领栏目 | Y |
| POST | `/caiji/deleteNews` | 删除采集文章 | Y |
| GET | `/caiji/deleteNode` | 删除节点 | Y |
| POST | `/caiji/deleteBackup` | 删除备用库文章 | Y |
| POST | `/caiji/pushBackup` | 推送备用库文章 | Y |
| POST | `/caiji/caijiAdopt` | 认领/取消认领 | Y |
| POST | `/caiji/saveNodeInfo` | 保存规则配置 | Y |
| GET | `/caiji/joinList` | 加入抓取队列 | Y |
| POST | `/caiji/recovery` | 已弃用恢复 | Y |
| POST | `/caiji/getBackupList` | 备用库列表 | - |
| POST | `/caiji/exportNodeList` | 导出网站列表 | - |
| GET | `/area/getProvince` | 获取省份 | - |
| GET | `/area/getCity` | 获取城市 | - |
| GET | `/area/getAll` | 获取全部地区 | - |
| POST | `/area/addArea` | 新增地区 | - |
| GET | `/area/delArea` | 删除地区 | - |
| POST | `/area/editArea` | 修改地区 | - |
| GET | `/type/getType` | 获取考试类型 | - |
| POST | `/type/addType` | 添加考试类型 | - |
| GET | `/type/delType` | 删除考试类型 | - |
| GET | `/cat/getCatList` | 获取栏目列表 | - |
| GET | `/cat/getCatTree` | 获取栏目树 | - |
| POST | `/cat/getCatTreeLevel` | 获取栏目树(公开) | - |
| POST | `/cat/saveCat` | 保存栏目 | - |
| GET | `/cat/getCatExist` | 检查栏目是否存在 | - |
| GET | `/cat/deleteCat` | 删除栏目 | - |
| GET | `/cat/getParentCat` | 获取父级栏目 | - |
| GET | `/cat/hide` | 弃用栏目 | - |
| POST | `/keyword/getKeywordList` | 关键词列表 | - |
| POST | `/keyword/saveKeyword` | 保存关键词 | - |
| GET | `/keyword/deleteKeyword` | 删除关键词 | - |
| POST | `/keyword/getKeywordByCat` | 按栏目获取关键词 | - |
| POST | `/disUseKeyword/list` | 弃用词列表 | - |
| POST | `/disUseKeyword/edit` | 修改弃用词 | - |
| POST | `/disUseKeyword/add` | 添加弃用词 | - |
| POST | `/disUseKeyword/del` | 删除弃用词 | - |
| GET | `/disUseKeyword/getInfoByName` | 查找弃用词 | - |
| POST | `/adoptWord/list` | 认领词列表 | - |
| POST | `/adoptWord/addWord` | 添加认领词 | - |
| POST | `/adoptWord/editWord` | 编辑认领词 | - |
| POST | `/adoptWord/delWord` | 删除认领词 | - |
| POST | `/adoptWord/listorder` | 认领词排序 | - |
| GET | `/years/list` | 年份列表 | - |
| POST | `/years/add` | 添加年份 | - |
| PUT | `/years/edit` | 修改年份 | - |
| GET | `/years/isExistName` | 年份是否存在 | - |
| POST | `/stat/getTimeStat` | 采集时间统计 | - |
| POST | `/stat/getCountStat` | 采集数量统计 | - |

### 系统管理接口

| 方法 | 路径 | 功能 | 审计 |
|------|------|------|------|
| POST | `/base/login` | 登录 | - |
| POST | `/base/captcha` | 获取验证码 | - |
| GET | `/base/loginCode` | 验证口令码 | - |
| POST | `/user/admin_register` | 管理员注册 | Y |
| POST | `/user/changePassword` | 修改密码 | Y |
| POST | `/user/setUserAuthority` | 设置用户权限 | Y |
| DELETE | `/user/deleteUser` | 删除用户 | Y |
| PUT | `/user/setUserInfo` | 设置用户信息 | Y |
| PUT | `/user/setSelfInfo` | 设置自身信息 | Y |
| POST | `/user/setUserAuthorities` | 设置用户权限组 | Y |
| POST | `/user/resetPassword` | 重置密码 | Y |
| POST | `/user/getUserList` | 用户列表 | - |
| GET | `/user/getUserInfo` | 获取自身信息 | - |
| POST | `/api/createApi` | 创建API | Y |
| POST | `/api/deleteApi` | 删除API | Y |
| POST | `/api/getApiById` | 获取API详情 | Y |
| POST | `/api/updateApi` | 更新API | Y |
| DELETE | `/api/deleteApisByIds` | 批量删除API | Y |
| POST | `/api/getAllApis` | 获取全部API | - |
| POST | `/api/getApiList` | API列表 | - |
| POST | `/authority/createAuthority` | 创建角色 | Y |
| POST | `/authority/deleteAuthority` | 删除角色 | Y |
| PUT | `/authority/updateAuthority` | 更新角色 | Y |
| POST | `/authority/copyAuthority` | 拷贝角色 | Y |
| POST | `/authority/setDataAuthority` | 设置数据权限 | Y |
| POST | `/authority/getAuthorityList` | 角色列表 | - |
| POST | `/menu/addBaseMenu` | 新增菜单 | Y |
| POST | `/menu/addMenuAuthority` | 菜单关联角色 | Y |
| POST | `/menu/deleteBaseMenu` | 删除菜单 | Y |
| POST | `/menu/updateBaseMenu` | 更新菜单 | Y |
| POST | `/menu/getMenu` | 获取菜单树 | - |
| POST | `/menu/getMenuList` | 菜单列表 | - |
| POST | `/menu/getBaseMenuTree` | 动态路由树 | - |
| POST | `/menu/getMenuAuthority` | 角色菜单 | - |
| POST | `/menu/getBaseMenuById` | 按ID获取菜单 | - |
| POST | `/casbin/updateCasbin` | 更新权限 | Y |
| POST | `/casbin/getPolicyPathByAuthorityId` | 获取角色权限路径 | - |
| POST | `/jwt/jsonInBlacklist` | JWT加入黑名单 | - |
| POST | `/system/getSystemConfig` | 获取系统配置 | Y |
| POST | `/system/setSystemConfig` | 设置系统配置 | Y |
| POST | `/system/getServerInfo` | 获取服务器信息 | Y |
| POST | `/system/reloadSystem` | 重启服务 | Y |
| POST | `/sysDictionary/createSysDictionary` | 创建字典 | Y |
| DELETE | `/sysDictionary/deleteSysDictionary` | 删除字典 | Y |
| PUT | `/sysDictionary/updateSysDictionary` | 更新字典 | Y |
| GET | `/sysDictionary/findSysDictionary` | 查找字典 | - |
| GET | `/sysDictionary/getSysDictionaryList` | 字典列表 | - |
| POST | `/sysDictionaryDetail/createSysDictionaryDetail` | 创建字典明细 | Y |
| DELETE | `/sysDictionaryDetail/deleteSysDictionaryDetail` | 删除字典明细 | Y |
| PUT | `/sysDictionaryDetail/updateSysDictionaryDetail` | 更新字典明细 | Y |
| GET | `/sysDictionaryDetail/findSysDictionaryDetail` | 查找字典明细 | - |
| GET | `/sysDictionaryDetail/getSysDictionaryDetailList` | 字典明细列表 | - |
| POST | `/sysOperationRecord/createSysOperationRecord` | 创建操作记录 | - |
| DELETE | `/sysOperationRecord/deleteSysOperationRecord` | 删除操作记录 | - |
| DELETE | `/sysOperationRecord/deleteSysOperationRecordByIds` | 批量删除记录 | - |
| GET | `/sysOperationRecord/findSysOperationRecord` | 查找操作记录 | - |
| GET | `/sysOperationRecord/getSysOperationRecordList` | 操作记录列表 | - |
| GET | `/autoCode/getDB` | 获取数据库列表 | - |
| GET | `/autoCode/getTables` | 获取表列表 | - |
| GET | `/autoCode/getColumn` | 获取字段信息 | - |
| POST | `/autoCode/preview` | 预览代码 | - |
| POST | `/autoCode/createTemp` | 创建代码 | - |
| POST | `/autoCode/createPackage` | 创建包 | - |
| POST | `/autoCode/getPackage` | 获取包 | - |
| POST | `/autoCode/delPackage` | 删除包 | - |
| POST | `/autoCode/createPlug` | 创建插件模板 | - |
| POST | `/autoCode/installPlugin` | 安装插件 | - |
| POST | `/autoCode/getMeta` | 获取meta信息 | - |
| POST | `/autoCode/rollback` | 回滚代码 | - |
| POST | `/autoCode/delSysHistory` | 删除回滚记录 | - |
| POST | `/autoCode/getSysHistory` | 回滚记录列表 | - |
| POST | `/authorityBtn/getAuthorityBtn` | 获取按钮权限 | - |
| POST | `/authorityBtn/setAuthorityBtn` | 设置按钮权限 | - |
| POST | `/authorityBtn/canRemoveAuthorityBtn` | 检查按钮可否移除 | - |
| POST | `/init/initdb` | 初始化数据库 | - |
| POST | `/init/checkdb` | 检测数据库状态 | - |
