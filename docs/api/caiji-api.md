# 采集 & 配置接口文档

本文件描述采集管理、地区、分类、考试类型、关键词、弃用词、认领词、年份、统计相关 API。

所有接口均在 `InitCaijiRouter()` 中注册 (`server/router/system/sys_caiji.go`)。

---

## 1. 采集管理

- **路由前缀**: `/caiji`
- **Handler**: `CaijiApi` (`server/api/v1/system/sys_caiji.go`)

### 查询接口 (无审计)

#### 1.1 POST `/caiji/getNodeList` — 网站库列表

- **请求体**: `request.CaijiNode`

```json
{
  "page": 1, "pageSize": 10,
  "name": "",            // 可选: 名称搜索
  "nodeid": "",          // 可选: 节点id
  "flag": 0,             // 可选: 标记
  "nodeStatus": 0,       // 可选: 节点状态
  "httpstatus": 0,       // 可选: HTTP状态
  "areaid": 0,           // 可选: 地区
  "cityid": 0,           // 可选: 城市
  "add_username": "",    // 可选: 添加人
  "lastDateStart": 0,    // 可选: 最后采集时间范围
  "lastDateEnd": 0
}
```

- **响应**: `PageResult` 包含 `SysNode[]` (含 AreaName)

#### 1.2 POST `/caiji/getCaijiList` — 采集文章列表

- **请求体**: `request.CaijiList`

```json
{
  "page": 1, "pageSize": 10,
  "title": "",             // 可选: 标题搜索
  "caijiTimeStart": 0,    // 可选: 采集时间范围
  "caijiTimeEnd": 0,
  "adopt": 0,             // 可选: 认领状态
  "disuse": 0,            // 可选: 废弃状态
  "areaids": [[110,1101]], // 可选: 地区 (多级)
  "typejobid": [1],       // 可选: 考试类型
  "is_publish": 0,        // 可选: 发布状态
  "receive_name": "",     // 可选: 认领人
  "publish_name": ""      // 可选: 发布人
}
```

- **响应**: `PageResult` 包含 `CaijiListResponse[]` (含 name, area_name, typename, catname, tagname)

#### 1.3 GET `/caiji/getCaijiContent` — 获取采集文章内容

- **请求参数** (Query): `?id=1` 或 `?url_md5=xxx`
- **响应**: `CaijiContent` (正文内容)

#### 1.4 GET `/caiji/getNodeInfo` — 获取节点详情

- **请求参数** (Query): `?nodeid=1`
- **响应**: `SysNodeInfo` (完整节点配置)

#### 1.5 POST `/caiji/checkContent` — 检测敏感词

- **请求体**: `request.CheckContent`

```json
{
  "content": "待检测的文本内容",
  "types": "1"
}
```

#### 1.6 POST `/caiji/getBackupList` — 备用库列表

- **请求体**: `request.Backup`
- **响应**: `PageResult` 包含 `BackupListResponse[]`

#### 1.7 POST `/caiji/exportNodeList` — 导出网站列表

- **请求体**: `request.CaijiNode`
- **响应**: Excel 文件或节点数据

### 写操作接口 (有审计)

#### 1.8 POST `/caiji/caijiAdopt` — 认领/取消认领

- **请求体**: `request.CaijiAdopt`

```json
{
  "id": [1, 2, 3],
  "adopt": 1,              // 1=认领
  "adopt_user": "admin",
  "adopt_time": 1710000000,
  "typejobids": [1, 2]     // 考试类型
}
```

#### 1.9 POST `/caiji/editCaijiAdopt` — 修改认领栏目

- **请求体**: 认领栏目修改数据

#### 1.10 POST `/caiji/deleteNews` — 删除采集文章

- **请求体**: `{ "id": [1, 2] }` 或类似结构

#### 1.11 GET `/caiji/deleteNode` — 删除节点

- **请求参数** (Query): `?nodeid=1`

#### 1.12 POST `/caiji/deleteBackup` — 删除备用库文章

- **请求体**: ID 列表

#### 1.13 POST `/caiji/pushBackup` — 推送备用库文章

- **请求体**: ID 列表
- **业务逻辑**: 将备用库文章推送回采集列表

#### 1.14 POST `/caiji/saveNodeInfo` — 保存规则配置

- **请求体**: `request.CaijiNodeInfo` (包含 `SysCaiji` 结构)

#### 1.15 GET `/caiji/joinList` — 加入抓取队列

- **请求参数** (Query): `?nodeid=1`
- **业务逻辑**: 将节点加入爬虫采集队列

#### 1.16 POST `/caiji/recovery` — 已弃用恢复

- **请求体**: ID 列表
- **业务逻辑**: 恢复已弃用的采集内容

---

## 2. 地区管理

- **路由前缀**: `/area`
- **Handler**: `AreaApi` (`server/api/v1/system/area.go`)

| 方法 | 路径 | 功能 | 请求参数 |
|------|------|------|----------|
| GET | `/area/getProvince` | 获取省份列表 | — |
| GET | `/area/getCity` | 获取城市列表 | `?areaid=110` |
| GET | `/area/getAll` | 获取全部地区 (树形) | — |
| POST | `/area/addArea` | 新增地区 | `Area` 结构体 |
| GET | `/area/delArea` | 删除地区 | `?areaid=1` |
| POST | `/area/editArea` | 修改地区 | `Area` 结构体 |

---

## 3. 考试类型

- **路由前缀**: `/type`
- **Handler**: `TypeApi` (`server/api/v1/system/type.go`)

| 方法 | 路径 | 功能 | 请求参数 |
|------|------|------|----------|
| GET | `/type/getType` | 获取考试类型列表 | — |
| POST | `/type/addType` | 添加考试类型 | `{ "name": "公务员" }` |
| GET | `/type/delType` | 删除考试类型 | `?id=1` |

---

## 4. 栏目管理

- **路由前缀**: `/cat`
- **Handler**: `CatApi` (`server/api/v1/system/sys_cat.go`)

| 方法 | 路径 | 功能 | 请求参数 | 公开 |
|------|------|------|----------|------|
| GET | `/cat/getCatList` | 获取栏目列表 | `?pid=1` | 否 |
| GET | `/cat/getCatTree` | 获取栏目树 | `?pro=1` | 否 |
| POST | `/cat/getCatTreeLevel` | 获取栏目树(分级) | — (无参数, 返回全部一级+子树) | **是** |
| POST | `/cat/saveCat` | 保存栏目 | `Cat` 结构体 | 否 |
| GET | `/cat/getCatExist` | 检查栏目是否存在 | `?id=1&name=xxx` | 否 |
| GET | `/cat/deleteCat` | 删除栏目 | `?id=1` | 否 |
| GET | `/cat/getParentCat` | 获取父级栏目 | `?catid=1` | 否 |
| GET | `/cat/hide` | 弃用栏目 | `?id=1` | 否 |

---

## 5. 关键词管理

- **路由前缀**: `/keyword`
- **Handler**: `KeywordApi` (`server/api/v1/system/keyword.go`)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/keyword/getKeywordList` | 关键词列表 | `request.KeywordList` |
| POST | `/keyword/saveKeyword` | 保存关键词 | `KeywordList` 结构体 |
| GET | `/keyword/deleteKeyword` | 删除关键词 | `?id=1` |
| POST | `/keyword/getKeywordByCat` | 按栏目获取关键词 | `request.KeywordSearch` |

**request.KeywordList:**
```json
{
  "page": 1, "pageSize": 10,
  "typeid": 1,       // 可选: 考试类型
  "catid": 0,        // 可选: 分类
  "keywords": ""     // 可选: 关键词搜索
}
```

---

## 6. 弃用词管理

- **路由前缀**: `/disUseKeyword`
- **Handler**: `DisUseApi` (`server/api/v1/system/disuse.go`)

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| POST | `/disUseKeyword/list` | 弃用词列表 | `request.DisUseSearch` |
| POST | `/disUseKeyword/add` | 添加弃用词 | `DisUseKeyword` 结构体 |
| POST | `/disUseKeyword/edit` | 修改弃用词 | `DisUseKeyword` 结构体 |
| POST | `/disUseKeyword/del` | 删除弃用词 | `{ "id": 1 }` |
| GET | `/disUseKeyword/getInfoByName` | 查找弃用词 | `?keywords=xxx` |

---

## 7. 认领词管理

- **路由前缀**: `/adoptWord`
- **Handler**: `AdoptWordApi` (`server/api/v1/system/adopt_word.go`)

| 方法 | 路径 | 功能 | 请求体 |
|------|------|------|--------|
| POST | `/adoptWord/list` | 认领词列表 | `request.AdoptWord` |
| POST | `/adoptWord/addWord` | 添加认领词 | 认领词数据 |
| POST | `/adoptWord/editWord` | 编辑认领词 | 认领词数据 |
| POST | `/adoptWord/delWord` | 删除认领词 | `{ "id": 1 }` |
| POST | `/adoptWord/listorder` | 认领词排序 | 排序数据 |

**request.AdoptWord:**
```json
{
  "page": 1, "pageSize": 10,
  "name": "",      // 可选: 名称搜索
  "type": "",      // 可选: 类型 1栏目 2项目 3组合
  "catid": []      // 可选: 栏目ID
}
```

---

## 8. 年份管理

- **路由前缀**: `/years`
- **Handler**: `YearsApi` (`server/api/v1/system/years.go`)

| 方法 | 路径 | 功能 | 请求体/参数 |
|------|------|------|-------------|
| GET | `/years/list` | 年份列表 | — |
| POST | `/years/add` | 添加年份 | `{ "name": "2024" }` |
| PUT | `/years/edit` | 修改年份 | `Years` 结构体 |
| GET | `/years/isExistName` | 年份是否存在 | `?name=2024` |

---

## 9. 统计

- **路由前缀**: `/stat`
- **Handler**: `StatApi` (`server/api/v1/system/stat.go`)

### 9.1 POST `/stat/getTimeStat` — 采集时间统计

- **请求体**: `request.TimeStat`

```json
{
  "page": 1, "pageSize": 10,
  "date": "2024-03-01",   // 可选: 日期
  "nodeid": 0              // 可选: 节点id
}
```

- **响应**: `PageResult` 包含 `TimeStatList[]`

### 9.2 POST `/stat/getCountStat` — 采集数量统计

- **请求体**: `request.CountStat`

```json
{
  "page": 1, "pageSize": 10,
  "date": "2024-03-01",
  "nodeid": 0,
  "httpstatus": 0          // 可选: HTTP状态
}
```

- **响应**: `PageResult` 包含 `CountStatList[]`
