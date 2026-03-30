# 数据库表总览

本文件提供所有数据库表的索引、分表策略和自定义数据类型说明。

---

## 1. 表名总览

### 1.1 业务表

| Go 模型 | 数据库表名 | 说明 | 详见 |
|---------|-----------|------|------|
| `Article` | `coll_news_YYYY_MM` | 文章主表 (动态分表) | [business-models.md#article](business-models.md#1-article-文章主表) |
| `Content` | `coll_news_data_YYYY_MM` | 文章内容表 (动态分表) | [business-models.md#content](business-models.md#2-content-文章内容表) |
| `Attachment` | `fujian` | 附件表 | [business-models.md#attachment](business-models.md#3-attachment-附件表) |
| `Path` | `fujianpath` | 附件路径表 | [business-models.md#path](business-models.md#4-path-附件路径表) |
| `PromptManagement` | `prompt_management` | 提示词管理表 | [business-models.md#prompt](business-models.md#5-promptmanagement-提示词管理表) |
| `PromptExeRecord` | `prompt_exe_record` | 提示词执行记录表 | [business-models.md#promptexe](business-models.md#6-promptexerecord-提示词执行记录表) |
| `AnnouncementDetail` | `announcement_detail` | 公告详情表 | [business-models.md#announcement](business-models.md#7-announcementdetail-公告详情表) |
| `PositionBaseDetailPhase` | `position_base_detail_phase` | 职位解析数据表 | [business-models.md#position](business-models.md#8-positionbasedetailphase-职位解析数据表) |

### 1.2 系统表 (GVA 框架)

| Go 模型 | 数据库表名 | 说明 | 详见 |
|---------|-----------|------|------|
| `SysUser` | `sys_users` | 系统用户 | [system-models.md#sysuser](system-models.md#1-sysuser-系统用户表) |
| `SysAuthority` | `sys_authorities` | 角色/权限 | [system-models.md#sysauthority](system-models.md#2-sysauthority-角色权限表) |
| `SysApi` | `sys_apis` | API 接口注册 | [system-models.md#sysapi](system-models.md#3-sysapi-接口注册表) |
| `SysBaseMenu` | `sys_base_menus` | 菜单定义 | [system-models.md#sysbasemenu](system-models.md#4-sysbasemenu-菜单定义表) |
| `SysOperationRecord` | `sys_operation_records` | 操作审计日志 | [system-models.md#sysoperationrecord](system-models.md#5-sysoperationrecord-操作记录表) |
| `SysDictionary` | `sys_dictionaries` | 字典主表 | [system-models.md#sysdictionary](system-models.md#6-sysdictionary-字典表) |
| `SysDictionaryDetail` | `sys_dictionary_details` | 字典明细 | [system-models.md#sysdictionarydetail](system-models.md#7-sysdictionarydetail-字典明细表) |
| `JwtBlacklist` | `jwt_blacklists` | JWT 黑名单 | [system-models.md#jwtblacklist](system-models.md#8-jwtblacklist-jwt-黑名单表) |
| `SysAutoCodeHistory` | `sys_auto_code_histories` | 代码生成历史 | [system-models.md#autocode](system-models.md#9-sysautocodehistory-代码生成历史表) |
| `SysAutoCode` | `sys_auto_codes` | 自动代码包 | [system-models.md#syautocode](system-models.md#10-sysautocode-自动代码包表) |

### 1.3 业务配置表

| Go 模型 | 数据库表名 | 说明 | 详见 |
|---------|-----------|------|------|
| `Area` | `area` | 地区配置 | [system-models.md#area](system-models.md#11-area-地区配置表) |
| `Cat` | `type_menu` | 分类/栏目树 | [system-models.md#cat](system-models.md#12-cat-分类栏目表) |
| `Type` | `type_job` | 考试类型 | [system-models.md#type](system-models.md#13-type-考试类型表) |
| `SysCategory` | `sys_category` | 系统栏目 | [system-models.md#syscategory](system-models.md#14-syscategory-系统栏目表) |
| `KeywordList` | `keywordgl` | 关键词关联 | [system-models.md#keyword](system-models.md#15-keywordlist-关键词关联表) |
| `DisUseKeyword` | `searchword` | 废弃关键词 | [system-models.md#disuse](system-models.md#16-disusekeyword-废弃关键词表) |
| `AdoptWord` | `adopt_words` | 认领词 | [system-models.md#adopt](system-models.md#17-adoptword-认领词表) |
| `Years` | `years` | 年份配置 | [system-models.md#years](system-models.md#18-years-年份配置表) |

### 1.4 采集相关表

| Go 模型 | 数据库表名 | 说明 | 详见 |
|---------|-----------|------|------|
| `SysCaiji` / `SysNodeInfo` | `all_collection_node` | 采集节点 | [system-models.md#syscaiji](system-models.md#19-syscaiji--sysnodeinfo-采集节点表) |
| `SysCaijiList` | `all_collection_content` | 采集内容列表 | [system-models.md#syscaijilist](system-models.md#20-syscaijilist-采集内容列表表) |
| `CaijiContent` | `all_collection_content_data` | 采集内容数据 | [system-models.md#caijicontent](system-models.md#21-caijicontent-采集内容数据表) |
| `CaijiBackup` | `coll_backup` | 采集备份 | [system-models.md#caijibackup](system-models.md#22-caijibackup-采集备份表) |

### 1.5 关联表 / 统计表

| Go 模型 | 数据库表名 | 说明 | 详见 |
|---------|-----------|------|------|
| `SysUserAuthority` | `sys_user_authority` | 用户-角色关联 | [system-models.md#sysuserauthority](system-models.md#23-sysuserauthority-用户角色关联表) |
| `SysAuthorityMenu` | `sys_authority_menus` | 角色-菜单关联 | [system-models.md#sysauthoritymenu](system-models.md#24-sysauthoritymenu-角色菜单关联表) |
| `SysAuthorityBtn` | `sys_authority_btns` | 角色-按钮关联 | [system-models.md#sysauthoritybtn](system-models.md#25-sysauthoritybtn-角色按钮关联表) |
| `TimeStat` | `time_stat` | 采集时间统计 | [system-models.md#timestat](system-models.md#26-timestat-采集时间统计表) |
| `CountStat` | `count_stat` | 采集数量统计 | [system-models.md#countstat](system-models.md#27-countstat-采集数量统计表) |
| `Fenxiao` | `fenxiao` | 分销/是否有职位表 | [system-models.md#fenxiao](system-models.md#28-fenxiao-分销表) |

---

## 2. 动态分表策略

### 2.1 文章分表 (`coll_news_YYYY_MM`)

```
coll_news_2024_01
coll_news_2024_02
coll_news_2024_03
...
```

- **分表规则**: 按年月分表，格式 `coll_news_{year}_{month}`
- **Go 实现**: `Article.GetTableName(year, month)` 返回目标表名
- **默认表名**: `Article.TableName()` 返回当前月表
- **查询方式**: 通过 `global.GVA_DB.Table(tableName)` 指定表名
- **跨月查询**: 使用 `UNION ALL` 合并多月数据

### 2.2 文章内容分表 (`coll_news_data_YYYY_MM`)

```
coll_news_data_2024_01
coll_news_data_2024_02
...
```

- **分表规则**: 与文章主表一一对应
- **关联方式**: `Content.Id` 对应 `Article.Id` (同月同表)

---

## 3. 基础模型

### 3.1 GVA_MODEL (系统模型基类)

```go
// global/model.go
type GVA_MODEL struct {
    ID        uint           `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`  // 软删除, JSON 隐藏
}
```

使用此基类的模型: `SysUser`, `SysApi`, `SysBaseMenu`, `SysOperationRecord`, `SysDictionary`, `SysDictionaryDetail`, `SysAutoCodeHistory`, `SysAutoCode`, `SysCategory`, `AdoptWord`, `JwtBlacklist`, `SysBaseMenuBtn`, `SysBaseMenuParameter`

### 3.2 业务模型主键

业务模型不使用 GVA_MODEL，而是自定义主键:
- `Article.Id` — `mediumint(8) unsigned AUTO_INCREMENT`
- `Attachment.Aid` — `primaryKey`
- `PromptManagement.Id` — `uint32 AUTO_INCREMENT`
- `AnnouncementDetail.Id` — `uint64 AUTO_INCREMENT`
- `PositionBaseDetailPhase.PositionBaseDetailId` — `uint32 primaryKey autoIncrement:false`

---

## 4. 自定义数据类型 (model/db/structs.go)

| 类型 | Go 底层 | MySQL 类型 | 用途 | 使用示例 |
|------|---------|-----------|------|----------|
| `db.JSON` | `[]byte` | `JSON` | 存储 JSON 对象/数组 | `Article.AttachmentUrl`, `Article.AttachmentType`, `PromptManagement.Date` |
| `db.Datetime` | `time.Time` | `DATETIME` | 格式化为 `yyyy-MM-dd HH:mm:ss` | `PromptManagement.CreatedAt`, `AnnouncementDetail.CreatedAt` |
| `db.BitBool` | `bool` | `BIT(1)` | MySQL 位字段布尔值 | (预留, 当前未大量使用) |
| `db.StringArray` | `[]string` | `JSON` | JSON 字符串数组 | (预留, 当前未大量使用) |

### 4.1 db.JSON 详细说明

```go
type JSON []byte
```

- 实现了 `driver.Valuer` 和 `sql.Scanner` 接口
- 实现了 `json.Marshaler` 和 `json.Unmarshaler` 接口
- `nil` 或 `"null"` 判定为空 (`IsNull()`)
- 典型用法: 存储附件 URL 数组、解析结果 JSON

### 4.2 db.Datetime 详细说明

```go
type Datetime time.Time
```

- JSON 序列化格式: `"2006-01-02 15:04:05"`
- 提供 `String()` 和 `StringNew()` (仅日期) 方法

---

## 5. 时间字段约定

| 场景 | Go 类型 | 存储方式 | 示例字段 |
|------|---------|---------|----------|
| 系统模型时间 | `time.Time` | MySQL DATETIME (由 GORM 管理) | `GVA_MODEL.CreatedAt` |
| 业务模型时间 | `int` | Unix 秒 (int(10)) | `Article.Inputtime`, `Article.Updatetime` |
| 提示词时间 | `db.Datetime` | MySQL DATETIME (自定义格式化) | `PromptManagement.CreatedAt` |
| 公告时间 | `db.Datetime` | MySQL DATETIME | `AnnouncementDetail.CreatedAt` |
| 执行记录时间 | `time.Time` | MySQL DATETIME | `PromptExeRecord.CreatedAt` |

---

## 6. 表关系图 (简化 ERD)

```
sys_users ─── M:N ──── sys_authorities ─── M:N ──── sys_base_menus
    │                       │                            │
    │              sys_user_authority              sys_authority_menus
    │              sys_data_authority_id           sys_authority_btns
    │
    └──> sys_operation_records (UserID)

all_collection_node (采集节点)
    │
    └──> all_collection_content (采集列表, Nodeid)
             │
             └──> all_collection_content_data (采集内容, Url_md5)

coll_news_YYYY_MM (文章主表)
    │
    ├──> coll_news_data_YYYY_MM (文章内容, Id)
    ├──> announcement_detail (公告详情, AnnouncementId)
    └──> prompt_management ──> prompt_exe_record (PromptId)

fujian (附件表)
    │
    └──> fujianpath (附件路径, Aid)

area (地区) ──> coll_news (Areaid, Cityid, County)
type_job (考试类型) ──> coll_news (Typeid)
type_menu (分类) ──> coll_news (Catid, Parent_type, Child_type)
keywordgl (关键词) ──> type_job + type_menu (Typeid, Catid)

adopt_words (认领词)
    │
    └──> adopt_relates (AdoptWordId, CatId)

sys_dictionaries
    │
    └──> sys_dictionary_details (SysDictionaryID)

position_base_detail_phase (职位解析, 独立表与 ERP 关联)
```
