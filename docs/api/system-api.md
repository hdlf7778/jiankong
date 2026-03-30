# 系统管理接口文档

本文件描述用户管理、角色管理、菜单管理、API 管理、Casbin 权限、JWT、系统配置、字典、操作记录、自动代码生成、按钮权限、数据库初始化等系统级 API。

---

## 1. 公共接口 (无需认证)

- **路由前缀**: `/base`
- **Handler**: `BaseApi` (`server/api/v1/system/sys_user.go`)
- **Router**: `server/router/system/sys_base.go`
- **路由组**: PublicGroup

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| POST | `/base/login` | 用户登录 | `{ "username": "", "password": "", "captcha": "", "captchaId": "" }` |
| POST | `/base/captcha` | 获取验证码 | — |
| GET | `/base/loginCode` | 验证口令码 | `?code=xxx` |

**登录响应**:
```json
{
  "code": 0,
  "data": {
    "user": { "ID": 1, "userName": "admin", "authority": {...} },
    "token": "eyJhbG...",
    "expiresAt": 1710100000
  },
  "msg": "登录成功"
}
```

---

## 2. 用户管理

- **路由前缀**: `/user`
- **Handler**: `BaseApi` (`server/api/v1/system/sys_user.go`)
- **Router**: `server/router/system/sys_user.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/user/admin_register` | 管理员注册账号 | `Register` 结构体 |
| POST | `/user/changePassword` | 修改密码 | `ChangePasswordStruct` |
| POST | `/user/setUserAuthority` | 设置用户角色 | `{ "ID": 1, "authorityId": "888" }` |
| DELETE | `/user/deleteUser` | 删除用户 | `{ "ID": 1 }` |
| PUT | `/user/setUserInfo` | 设置用户信息 | `SysUser` 结构体 |
| PUT | `/user/setSelfInfo` | 设置自身信息 | `SysUser` 结构体 |
| POST | `/user/setUserAuthorities` | 设置用户权限组 | `{ "ID": 1, "authorityIds": ["888","999"] }` |
| POST | `/user/resetPassword` | 重置密码 | `{ "ID": 1 }` |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| POST | `/user/getUserList` | 分页获取用户列表 | `PageInfo` |
| GET | `/user/getUserInfo` | 获取自身信息 | — |

---

## 3. 角色管理

- **路由前缀**: `/authority`
- **Handler**: `AuthorityApi` (`server/api/v1/system/sys_authority.go`)
- **Router**: `server/router/system/sys_authority.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/authority/createAuthority` | 创建角色 | `SysAuthority` 结构体 |
| POST | `/authority/deleteAuthority` | 删除角色 | `{ "authorityId": "888" }` |
| PUT | `/authority/updateAuthority` | 更新角色 | `SysAuthority` 结构体 |
| POST | `/authority/copyAuthority` | 拷贝角色 | `{ "authority": {...}, "oldAuthorityId": "888" }` |
| POST | `/authority/setDataAuthority` | 设置角色资源权限 | `{ "authorityId": "888", "dataAuthorityId": [...] }` |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/authority/getAuthorityList` | 获取角色列表 | `PageInfo` |

---

## 4. 菜单管理

- **路由前缀**: `/menu`
- **Handler**: `AuthorityMenuApi` (`server/api/v1/system/sys_menu.go`)
- **Router**: `server/router/system/sys_menu.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/menu/addBaseMenu` | 新增菜单 | `SysBaseMenu` 结构体 |
| POST | `/menu/addMenuAuthority` | 设置角色菜单权限 | `{ "menus": [...], "authorityId": "888" }` |
| POST | `/menu/deleteBaseMenu` | 删除菜单 | `{ "ID": 1 }` |
| POST | `/menu/updateBaseMenu` | 更新菜单 | `SysBaseMenu` 结构体 |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/menu/getMenu` | 获取菜单树 (当前用户) | — |
| POST | `/menu/getMenuList` | 分页获取菜单列表 | `PageInfo` |
| POST | `/menu/getBaseMenuTree` | 获取基础菜单树 | — |
| POST | `/menu/getMenuAuthority` | 获取指定角色菜单 | `{ "authorityId": "888" }` |
| POST | `/menu/getBaseMenuById` | 根据 ID 获取菜单 | `{ "ID": 1 }` |

---

## 5. API 管理

- **路由前缀**: `/api`
- **Handler**: `SystemApiApi` (`server/api/v1/system/sys_api.go`)
- **Router**: `server/router/system/sys_api.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/api/createApi` | 创建 API | `SysApi` 结构体 |
| POST | `/api/deleteApi` | 删除 API | `{ "ID": 1 }` |
| POST | `/api/getApiById` | 获取单条 API | `{ "ID": 1 }` |
| POST | `/api/updateApi` | 更新 API | `SysApi` 结构体 |
| DELETE | `/api/deleteApisByIds` | 批量删除 API | `{ "ids": [1, 2, 3] }` |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/api/getAllApis` | 获取所有 API (不分页) | — |
| POST | `/api/getApiList` | 分页获取 API 列表 | `PageInfo` + 筛选条件 |

---

## 6. Casbin 权限

- **路由前缀**: `/casbin`
- **Handler**: `CasbinApi` (`server/api/v1/system/sys_casbin.go`)
- **Router**: `server/router/system/sys_casbin.go`

| 方法 | 路径 | 功能 | 审计 | 请求体 |
|------|------|------|------|--------|
| POST | `/casbin/updateCasbin` | 更新角色 API 权限 | 有 | `{ "authorityId": "888", "casbinInfos": [{"path": "/api/xxx", "method": "POST"}] }` |
| POST | `/casbin/getPolicyPathByAuthorityId` | 获取角色权限列表 | 无 | `{ "authorityId": "888" }` |

---

## 7. JWT 管理

- **路由前缀**: `/jwt`
- **Handler**: `JwtApi` (`server/api/v1/system/sys_jwt.go`)
- **Router**: `server/router/system/sys_jwt.go`

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/jwt/jsonInBlacklist` | JWT 加入黑名单 (登出) | — (从 Header 获取 token) |

---

## 8. 系统配置

- **路由前缀**: `/system`
- **Handler**: `SystemApi` (`server/api/v1/system/sys_system.go`)
- **Router**: `server/router/system/sys_system.go`
- **审计日志**: 全部有

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/system/getSystemConfig` | 获取配置文件内容 | — |
| POST | `/system/setSystemConfig` | 设置配置文件内容 | `System` 配置结构体 |
| POST | `/system/getServerInfo` | 获取服务器信息 | — |
| POST | `/system/reloadSystem` | 重启服务 | — |

---

## 9. 字典管理

- **路由前缀**: `/sysDictionary`
- **Handler**: `DictionaryApi` (`server/api/v1/system/sys_dictionary.go`)
- **Router**: `server/router/system/sys_dictionary.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/sysDictionary/createSysDictionary` | 新建字典 | `SysDictionary` 结构体 |
| DELETE | `/sysDictionary/deleteSysDictionary` | 删除字典 | `{ "ID": 1 }` |
| PUT | `/sysDictionary/updateSysDictionary` | 更新字典 | `SysDictionary` 结构体 |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求参数 |
|------|------|------|----------|
| GET | `/sysDictionary/findSysDictionary` | 根据 ID 获取字典 | `?ID=1` 或 `?type=xxx` |
| GET | `/sysDictionary/getSysDictionaryList` | 获取字典列表 | `?page=1&pageSize=10` |

---

## 10. 字典详情管理

- **路由前缀**: `/sysDictionaryDetail`
- **Handler**: `DictionaryDetailApi` (`server/api/v1/system/sys_dictionary_detail.go`)
- **Router**: `server/router/system/sys_dictionary_detail.go`

### 写操作 (有审计)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/sysDictionaryDetail/createSysDictionaryDetail` | 新建字典详情 | `SysDictionaryDetail` 结构体 |
| DELETE | `/sysDictionaryDetail/deleteSysDictionaryDetail` | 删除字典详情 | `{ "ID": 1 }` |
| PUT | `/sysDictionaryDetail/updateSysDictionaryDetail` | 更新字典详情 | `SysDictionaryDetail` 结构体 |

### 查询接口 (无审计)

| 方法 | 路径 | 功能 | 请求参数 |
|------|------|------|----------|
| GET | `/sysDictionaryDetail/findSysDictionaryDetail` | 根据 ID 获取字典详情 | `?ID=1` |
| GET | `/sysDictionaryDetail/getSysDictionaryDetailList` | 获取字典详情列表 | `?sysDictionaryID=1&page=1&pageSize=10` |

---

## 11. 操作记录

- **路由前缀**: `/sysOperationRecord`
- **Handler**: `OperationRecordApi` (`server/api/v1/system/sys_operation_record.go`)
- **Router**: `server/router/system/sys_operation_record.go`
- **审计日志**: 无 (自身即为审计)

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| POST | `/sysOperationRecord/createSysOperationRecord` | 新建操作记录 | `SysOperationRecord` 结构体 |
| DELETE | `/sysOperationRecord/deleteSysOperationRecord` | 删除操作记录 | `{ "ID": 1 }` |
| DELETE | `/sysOperationRecord/deleteSysOperationRecordByIds` | 批量删除操作记录 | `{ "ids": [1, 2, 3] }` |
| GET | `/sysOperationRecord/findSysOperationRecord` | 根据 ID 获取操作记录 | `?ID=1` |
| GET | `/sysOperationRecord/getSysOperationRecordList` | 获取操作记录列表 | `?page=1&pageSize=10` |

---

## 12. 自动代码生成

- **路由前缀**: `/autoCode`
- **Handler**: `AutoCodeApi` (`server/api/v1/system/sys_auto_code.go`)
- **Router**: `server/router/system/sys_auto_code.go`
- **审计日志**: 无

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| GET | `/autoCode/getDB` | 获取数据库列表 | — |
| GET | `/autoCode/getTables` | 获取指定数据库的表 | `?dbName=xxx` |
| GET | `/autoCode/getColumn` | 获取指定表所有字段信息 | `?tableName=xxx&dbName=xxx` |
| POST | `/autoCode/preview` | 代码预览 | 自动代码配置结构体 |
| POST | `/autoCode/createTemp` | 创建自动化代码 | 自动代码配置结构体 |
| POST | `/autoCode/createPackage` | 创建 package 包 | `{ "packageName": "xxx" }` |
| POST | `/autoCode/getPackage` | 获取 package 包列表 | — |
| POST | `/autoCode/delPackage` | 删除 package 包 | `{ "ID": 1 }` |
| POST | `/autoCode/createPlug` | 自动插件包模板 | 插件配置结构体 |
| POST | `/autoCode/installPlugin` | 自动安装插件 | 插件包文件 |

---

## 13. 按钮权限

- **路由前缀**: `/authorityBtn`
- **Handler**: `AuthorityBtnApi` (`server/api/v1/system/sys_authority_btn.go`)
- **Router**: `server/router/system/sys_authority_btn.go`
- **审计日志**: 无

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/authorityBtn/getAuthorityBtn` | 获取角色按钮权限 | `{ "authorityId": "888", "menuID": 1 }` |
| POST | `/authorityBtn/setAuthorityBtn` | 设置角色按钮权限 | `{ "authorityId": "888", "menuID": 1, "selected": [1,2] }` |
| POST | `/authorityBtn/canRemoveAuthorityBtn` | 检查能否移除按钮权限 | `{ "ID": 1 }` |

---

## 14. 数据库初始化

- **路由前缀**: `/init`
- **Handler**: `DBApi` (`server/api/v1/system/sys_initdb.go`)
- **Router**: `server/router/system/sys_initdb.go`
- **路由组**: PublicGroup (无需认证)
- **审计日志**: 无

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/init/initdb` | 初始化数据库 | 数据库连接配置 |
| POST | `/init/checkdb` | 检测是否需要初始化 | — |
