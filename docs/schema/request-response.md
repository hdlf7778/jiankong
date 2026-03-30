# 请求/响应结构体 Schema

本文件描述所有 API 的请求(Request)和响应(Response)结构体，对应 `server/model/*/request/` 和 `server/model/*/response/` 目录。

---

## 1. 通用基础结构

### 1.1 PageInfo (分页参数基类)

- **源文件**: `server/model/common/request/common.go`

```go
type PageInfo struct {
    Page     int    `json:"page" form:"page"`
    PageSize int    `json:"pageSize" form:"pageSize"`
    Keyword  string `json:"keyword" form:"keyword"`
    NickName string `json:"nickName" form:"nickName"`
    UserName string `json:"userName" form:"userName"`
    GetAuthorityId                                      // 嵌入 AuthorityId
}
```

### 1.2 GetById

```go
type GetById struct {
    ID int `json:"id" form:"id"`
}
```

### 1.3 IdsReq

```go
type IdsReq struct {
    Ids []int `json:"ids" form:"ids"`
}
```

### 1.4 GetAuthorityId

```go
type GetAuthorityId struct {
    AuthorityId uint `json:"authorityId" form:"authorityId"`
}
```

### 1.5 SearchApiParams (排序分页基类)

- **源文件**: `server/model/system/request/sys_api.go`
- 嵌入 `SysApi` + `PageInfo`

```go
type SearchApiParams struct {
    system.SysApi
    request.PageInfo
    OrderKey string `json:"orderKey"`  // 排序字段
    Desc     bool   `json:"desc"`      // 降序: true
}
```

### 1.6 统一响应结构

- **源文件**: `server/model/common/response/response.go`

```go
type Response struct {
    Code int         `json:"code"`   // 0=成功, 7=失败
    Data interface{} `json:"data"`
    Msg  string      `json:"msg"`
}
```

### 1.7 PageResult (分页响应)

- **源文件**: `server/model/common/response/common.go`

```go
type PageResult struct {
    List     interface{} `json:"list"`
    Total    int64       `json:"total"`
    Page     int         `json:"page"`
    PageSize int         `json:"pageSize"`
}
```

---

## 2. 文章模块请求

- **源文件**: `server/model/articles/request/articles.go`

### 2.1 Article (创建/编辑文章)

嵌入 `articles.Article` 全部字段，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Content | string | `content` | 文章正文 |
| Add_introduce | bool | `add_introduce` | 是否添加简介 |
| Introcude_length | int | `introcude_length` | 简介长度 |
| Shengid | int | `shengid` | 省id |
| TableYear | string | `table_year` | 目标表年份 |
| TableMonth | string | `table_month` | 目标表月份 |
| CatMulti | [][]int | `cat_multi` | 多分类 (二维数组) |
| Attachments | []string | `attachments` | 附件列表 |

### 2.2 ArticleList (文章列表查询)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Year | string | `year` | 年份 (必填) |
| Month | string | `month` | 月份 (必填) |
| StartTime | int | `caijiTimeStart` | 采集开始时间 |
| EndTime | int | `caijiTimeEnd` | 采集结束时间 |
| Title | string | `title` | 标题搜索 |
| TypeId | int | `typeid` | 考试类型 |
| CatId | int | `catid` | 分类 |
| ChildType | int | `child_type` | 子栏目 |
| ParentType | int | `parent_type` | 父栏目 |
| AreaId | int | `areaid` | 地区 |
| CityId | int | `cityid` | 城市 |
| County | int | `county` | 区县 |
| Username | string | `username` | 发布人 |
| GGType | int | `gg_type` | 公告类型 |
| AttachmentTypes | []string | `attachment_types` | 附件类型筛选 |
| Allccid | string | `allccid` | 总编辑库id |
| Id | int | `id` | 文章id |
| AnalysisStatus | int | `analysis_status` | 解析状态 |
| AnalysisContentNotEmpty | bool | `analysis_content_not_empty` | 是否查询解析内容不为空 |
| HasAttachment | int | `has_attachment` | 附件筛选: 0全部 1有 2无 |
| Months | []string | `months` | 离散月份列表 |
| RangeOrderKey | string | `range_order_key` | 跨月排序字段 |
| RangeDesc | bool | `range_desc` | 跨月是否降序 |

### 2.3 ArticleDel (文章删除)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Ids | []int | `ids` | 文章id列表 |
| Year | string | `year` | 年份 |
| Month | string | `month` | 月份 |

### 2.4 ArticleCount (文章统计查询)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Year | string | `year` | 年份 |
| Month | string | `month` | 月份 |
| StartTime | int | `start_time` | 开始时间 |
| EndTime | int | `end_time` | 结束时间 |

### 2.5 DownloadArticleAttachment

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Ym | string | `y_m` | 年月 |

### 2.6 UploadArticleList (上传文章列表)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Year | string | `year` | 年份 |
| Month | string | `month` | 月份 |
| Endpoint | string | `endPoint` | OSS端点 |
| BucketName | string | `bucketName` | OSS桶名 |
| AccessKeyId | string | `accessKeyId` | AK ID |
| AccessKeySecret | string | `accessKeySecret` | AK Secret |
| SecurityToken | string | `securityToken` | 安全令牌 |

### 2.7 Analysis (AI解析)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Year | string | `year` | 年份 |
| Month | string | `month` | 月份 |
| Ids | []int | `ids` | 文章id列表 |

---

## 3. 附件模块请求

- **源文件**: `server/model/attachment/request/attachment.go`

### 3.1 ListRequest (附件列表)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Filename | string | `filename` | 文件名搜索 |
| Filenote | string | `filenote` | 备注搜索 |

### 3.2 UploadData (附件上传)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Isdel | int | `isdel` | 是否删除 |
| Addtime | int | `addtime` | 添加时间 |
| Downtime | int | `downtime` | 下载时间 |
| Username | string | `username` | 上传人 |
| Biaoqian | string | `biaoqian` | 标签 |
| FileData | []FileInfo | `file_data` | 文件数据列表 |

### 3.3 FileInfo

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Filepath | string | `filepath` | 文件路径 |
| Filename | string | `filename` | 文件名 |

---

## 4. 提示词模块请求

- **源文件**: `server/model/prompt/request/prompt.go`

### 4.1 List (提示词列表)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ExamType | uint32 | `exam_type` | 考试类型 |
| Type | uint32 | `type` | 提示词类型 |
| PhaseStatus | uint32 | `phase_status` | 解析状态 |
| DbStatus | uint32 | `db_status` | 入库状态 |
| Page | int | `page` | 页码 |
| PageSize | int | `page_size` | 每页条数 |

### 4.2 ListDetail (提示词详情列表)

| 字段名 | Go 类型 | JSON 标签 | binding | 说明 |
|--------|---------|-----------|---------|------|
| PromptId | int | `prompt_id` | required | 提示词ID |
| Page | int | `page` | — | 页码 |
| PageSize | int | `page_size` | — | 每页条数 |

### 4.3 Add (新增提示词)

| 字段名 | Go 类型 | JSON 标签 | binding | 说明 |
|--------|---------|-----------|---------|------|
| Type | uint32 | `type` | required | 提示词类型 |
| Content | string | `content` | required | 提示词内容 |
| ExamType | uint32 | `exam_type` | — | 考试类型 |
| Date | []string | `date` | required | 时间范围 |
| Num | uint32 | `num` | required | 数量选择 |
| Username | string | `username` | required | 用户名 |

### 4.4 Edit (编辑提示词)

| 字段名 | Go 类型 | JSON 标签 | binding | 说明 |
|--------|---------|-----------|---------|------|
| Id | uint32 | `id` | required | 提示词ID |
| Content | string | `content` | — | 提示词内容 |
| ExamType | uint32 | `exam_type` | — | 考试类型 |

### 4.5 Exec (执行提示词)

| 字段名 | Go 类型 | JSON 标签 | binding | 说明 |
|--------|---------|-----------|---------|------|
| Id | uint32 | `id` | required | 提示词ID |
| Year | uint32 | `year` | — | 年份 |
| Mouth | uint32 | `mouth` | — | 月份 |

### 4.6 UpdateAIGCReq (更新AI解析结果)

| 字段名 | Go 类型 | JSON 标签 | binding | 说明 |
|--------|---------|-----------|---------|------|
| PromptId | int | `prompt_id` | required | 提示词ID |
| ArticleId | int | `article_id` | — | 文章ID |
| AnalysisContent | string | `analysis_content` | — | 解析内容 |
| PositionBaseDetailId | int | `position_base_detail_id` | — | 职位详情ID |

---

## 5. 公告详情模块请求

- **源文件**: `server/model/announcement_detail/request/announcement_detail.go`

### 5.1 List (公告列表)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | uint32 | `id` | ID |
| AnnouncementId | uint32 | `announcement_id` | 公告id |
| Title | string | `title` | 标题搜索 |
| Status | uint32 | `status` | 状态筛选 |
| Page | int | `page` | 页码 |
| PageSize | int | `page_size` | 每页条数 |

---

## 6. 采集模块请求

- **源文件**: `server/model/system/request/sys_caiji.go`

### 6.1 CaijiNode (采集节点查询)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Nodeid | string | `nodeid` | 节点id |
| Name | string | `name` | 名称搜索 |
| Flag | int | `flag` | 标记 |
| NodeStatus | int | `nodeStatus` | 节点状态 |
| HttpStatus | int | `httpstatus` | HTTP状态 |
| Areaid | int | `areaid` | 地区id |
| Cityid | int | `cityid` | 城市id |
| Type | int | `type` | 类型 |
| LastDateStart | int | `lastDateStart` | 最后采集开始时间 |
| LastDateEnd | int | `lastDateEnd` | 最后采集结束时间 |
| AddTimeStart | int | `add_time_start` | 添加开始时间 |
| AddTimeEnd | int | `add_time_end` | 添加结束时间 |
| AddUsername | string | `add_username` | 添加人 |
| Comment | string | `comment` | 备注 |

### 6.2 CaijiList (采集列表查询)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Title | string | `title` | 标题搜索 |
| Name | string | `name` | 名称搜索 |
| CaijiTimeEnd | int | `caijiTimeEnd` | 采集结束时间 |
| CaijiTimeStart | int | `caijiTimeStart` | 采集开始时间 |
| Adopt | int | `adopt` | 认领状态 |
| Disuse | int | `disuse` | 废弃状态 |
| PubTimeStart | int | `pubTimeStart` | 发布开始时间 |
| PubTimeEnd | int | `pubTimeEnd` | 发布结束时间 |
| Areaids | [][]int | `areaids` | 地区id (多级) |
| TypeJobId | []int | `typejobid` | 考试类型id |
| IsPublish | int | `is_publish` | 是否发布 |
| PublishName | string | `publish_name` | 发布人 |
| ReceiveName | string | `receive_name` | 认领人 |
| RTimeStart | int | `rTimeStart` | 认领开始时间 |
| RTimeEnd | int | `rTimeEnd` | 认领结束时间 |
| DisabledName | string | `disabled_name` | 废弃人 |

### 6.3 Backup (备份查询)

嵌入 `SearchApiParams`，额外:

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Title | string | `title` | 标题 |
| Name | string | `name` | 名称 |
| CaijiTimeEnd | int | `caijiTimeEnd` | 采集结束时间 |
| CaijiTimeStart | int | `caijiTimeStart` | 采集开始时间 |
| Areaid | int | `areaid` | 地区id |
| Cityid | int | `cityid` | 城市id |
| TypeJobId | []int | `typejobid` | 考试类型 |

### 6.4 CaijiAdopt (采集认领操作)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Id | []int | `id` | 内容id列表 |
| Adopt | int | `adopt` | 认领标记 |
| Disuse | int | `disuse` | 废弃标记 |
| AdoptUser | string | `adopt_user` | 认领人 |
| AdoptTime | int | `adopt_time` | 认领时间 |
| DisuseUser | string | `disuse_user` | 废弃人 |
| Typejobids | []int | `typejobids` | 考试类型ids |

### 6.5 CheckContent (内容检查)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Content | string | `content` | 内容 |
| Types | string | `types` | 类型 |

---

## 7. 用户模块请求

- **源文件**: `server/model/system/request/sys_user.go`

### 7.1 Register (用户注册)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Username | string | `userName` | 用户名 |
| Password | string | `passWord` | 密码 |
| NickName | string | `nickName` | 昵称 |
| HeaderImg | string | `headerImg` | 头像链接 |
| AuthorityId | uint | `authorityId` | 角色id |
| Enable | int | `enable` | 是否启用 |
| AuthorityIds | []uint | `authorityIds` | 多角色id |
| Phone | string | `phone` | 电话号码 |
| Email | string | `email` | 电子邮箱 |

### 7.2 Login (用户登录)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| Username | string | `username` | 用户名 |
| Password | string | `password` | 密码 |
| Captcha | string | `captcha` | 验证码 |
| CaptchaId | string | `captchaId` | 验证码ID |

### 7.3 ChangePasswordReq (修改密码)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ID | uint | `-` | 从JWT提取 |
| Password | string | `password` | 原密码 |
| NewPassword | string | `newPassword` | 新密码 |

### 7.4 SetUserAuth (设置角色)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| AuthorityId | uint | `authorityId` | 角色ID |

### 7.5 SetUserAuthorities (设置多角色)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ID | uint | — | 用户ID |
| AuthorityIds | []uint | `authorityIds` | 角色ID列表 |

### 7.6 ChangeUserInfo (修改用户信息)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ID | uint | — | 主键ID |
| NickName | string | `nickName` | 用户昵称 |
| Phone | string | `phone` | 手机号 |
| AuthorityIds | []uint | `authorityIds` | 角色ID (gorm:"-") |
| Email | string | `email` | 邮箱 |
| HeaderImg | string | `headerImg` | 头像 |
| SideMode | string | `sideMode` | 侧边主题 |
| Enable | int | `enable` | 冻结用户 |

### 7.7 RestUserPass (重置密码)

| 字段名 | Go 类型 | JSON 标签 | 说明 |
|--------|---------|-----------|------|
| ID | uint | — | 用户ID |
| Password | string | `resetPass` | 新密码 |
