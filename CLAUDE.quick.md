# CLAUDE.quick.md — workspace 日常开发速查

> 强制规则 + 代码模板。完整版见 `backend/CLAUDE.md` 和 `frontend/CLAUDE.md`。

---

## 构建命令

```bash
cd workspace/backend  && go run main.go        # 后端 :8888
cd workspace/frontend && npm run serve         # 前端 :8889
cd workspace/backend  && go test ./utils/...   # 唯一有测试的目录
```

## 新增模块清单 (MUST)

**后端 5 步**: model/ → service/ → api/v1/ → router/ → initialize/router.go
每层创建子目录 + `enter.go`，在父级 `enter.go` 注册，最后接入路由。

**前端 3 步**: api/xxx.js → view/xxx/index.vue → 后台添加菜单

---

## 后端强制规范

### 四层架构 (MUST)

```
Router → API Handler → Service → Model    (禁止跨层)
router/xxx/  api/v1/xxx/  service/xxx/  model/xxx/
```

### 统一响应 (MUST)

```go
response.OkWithDetailed(response.PageResult{
    List: result, Total: total, Page: req.Page, PageSize: req.PageSize,
}, "获取成功!", c)
response.FailWithMessage("参数错误!", c)    // code: 0=成功, 7=失败
```

### Handler 模板 (MUST)

```go
func (a *XxxApi) List(c *gin.Context) {
    var req request.XxxList
    c.ShouldBindJSON(&req)                          // 不检查绑定错误(项目惯例)
    if req.RequiredField == "" {                     // 手动校验
        response.FailWithMessage("xxx不能为空!", c); return
    }
    list, total, err := xxxService.GetList(req)
    if err != nil {
        response.FailWithMessage(err.Error(), c); return
    }
    response.OkWithDetailed(response.PageResult{
        List: list, Total: total, Page: req.Page, PageSize: req.PageSize,
    }, "获取成功!", c)
}
```

### 动态分表 (MUST)

```go
func (Article) GetTableName(year, month string) string {
    return "coll_news_" + year + "_" + month
}
// 使用: global.GVA_DB.Table(model.GetTableName(year, month))
```

### 日志 (MUST)

```go
global.GVA_LOG.Error("操作失败", zap.Error(err))   // 禁止 fmt.Println / log.Println
```

### 服务依赖 (MUST): enter.go 包级变量

```go
var articleService = service.ServiceGroupApp.ArticleServiceGroup.ArticleService
```

### 路由注册 (MUST)

- 写操作 (publish/delete/edit): 加 `middleware.OperationRecord()`
- 查询操作: **不加** OperationRecord
- URL 风格: `POST /module/action`，不用 RESTful

### 命名约定

| 维度 | 规则 | 示例 |
|------|------|------|
| JSON(系统模型) | camelCase | `json:"userName"` |
| JSON(业务模型) | snake_case | `json:"child_type"` |
| 表名(系统) | sys_ + 复数 | `sys_users` |
| 表名(业务) | 单数 | `prompt_management` |
| 业务时间戳 | int (Unix秒) | `Inputtime int` |

---

## 前端强制规范

### 双 script 模式 (MUST)

```vue
<script>
export default { name: 'ComponentName' }
</script>
<script setup>
// Composition API
</script>
```

### API 封装 (MUST)

```javascript
import service from '@/utils/request'
export const getList = (data) => service({ url: '/xxx/list', method: 'post', data })
```

三个实例: `request.js`(/api, 带token) | `requestCaiji.js`(/caiji) | `requestCms.js`

### 列表页标准流程 (MUST)

```javascript
const r = await getList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
if (r.code === 0) { list.value = r.data.list || []; total.value = r.data.total }
```

### 时间处理 (MUST)

```javascript
formatTimeToStr(item.inputtime * 1000, 'yyyy-MM-dd')  // 后端Unix秒 × 1000
```

### ESLint: 无分号 | 单引号 | 2空格缩进

---

## 禁止事项

- **不要** RESTful (`DELETE /article/:id`)，统一 POST + 动作名
- **不要** 业务模型用 `time.Time`，用 `int` (Unix 秒)
- **不要** `fmt.Println` 打日志，用 `global.GVA_LOG`
- **不要** Handler 直接操作数据库，必须走 Service 层
- **不要** 前端硬编码 baseURL，走环境变量
- **不要** 查询接口加 OperationRecord
- **不要** ShouldBindJSON 后 panic

---

## 全局变量速查

```go
global.GVA_DB       // MySQL      global.GVA_MDB      // MongoDB
global.GVA_REDIS    // Redis      global.GVA_LOG      // Zap Logger
global.GVA_CONFIG   // 配置        claims, _ := utils.GetClaims(c) // 当前用户
```

## 关键文件

| 文件 | 用途 |
|------|------|
| `backend/initialize/router.go` | 路由注册总入口 |
| `backend/model/common/response/response.go` | 统一响应 |
| `backend/model/db/structs.go` | 自定义类型 (db.JSON, db.Datetime, db.BitBool) |
| `backend/router/enter.go` | 路由组注册 + ERP 转发 |
| `frontend/src/utils/request.js` | Axios 封装 (token/loading) |
| `frontend/src/permission.js` | 动态路由守卫 |

---

## 何时需要读完整版

| 场景 | 读哪里 |
|------|--------|
| 新增完整业务模块 | 根 `CLAUDE.md` §9 或 `WORK_MANUAL.md` §6.5 |
| 后端深度开发 (模型/查询/中间件) | `backend/CLAUDE.md` |
| 前端深度开发 (页面/组件/状态) | `frontend/CLAUDE.md` |
| 查数据库表结构 | `docs/schema/` |
| 查 API 接口详情 | `docs/api/` |
| 理解业务流程 | `WORK_MANUAL.md` §5 |
| 部署/运维 | `WORK_MANUAL.md` §8 |
