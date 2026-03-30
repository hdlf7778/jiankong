# Frontend CLAUDE.md

本文件为前端代码库的 AI 辅助开发指南，基于对代码的全面扫描生成，供人工审核确认。

---

## 1. 项目基本信息

| 项 | 值 |
|---|---|
| 框架 | Vue 3.2.25 + Composition API |
| 构建 | Vite 3.0.1 |
| UI 库 | Element Plus 2.2.30 |
| 状态管理 | Pinia 2.0.9 |
| HTTP | Axios 0.19.2 (3 个实例) |
| 富文本 | TinyMCE 5.1.0 |
| 图表 | ECharts 5.3.2 |
| 样式 | SCSS |
| 路由 | Vue Router 4 (Hash 模式, 动态路由) |
| 应用名 | 中公教育采集系统 |

---

## 2. 构建与运行

```bash
cd workspace/frontend

npm install              # 安装依赖 (或 yarn install)
npm run serve            # 开发服务器 (Vite, 端口 8889)
npm run build            # 生产构建 (输出 dist/)
npm run preview          # 预览构建结果
```

**Docker 构建**: Node 16 + yarn build → nginx:alpine 静态托管

---

## 3. 环境变量

| 变量 | 开发 | 生产 | 说明 |
|------|------|------|------|
| `VITE_CLI_PORT` | 8889 | 8889 | 前端端口 |
| `VITE_SERVER_PORT` | 8888 | 8888 | 后端端口 |
| `VITE_CAIJI_PORT` | 8181 | 8181 | 采集微服务端口 |
| `VITE_BASE_API` | /api | /api | 主后端 API 前缀 |
| `VITE_CAIJI_API` | /caiji | /caiji | 采集服务前缀 |
| `VITE_BASE_PATH` | http://127.0.0.1 | 103.10.85.46 | 服务器地址 |
| `VITE_CMS_API` | (未定义) | (未定义) | CMS 服务前缀 (vite.config.js 代理和 requestCms.js 引用，但 .env 中未定义) |
| `VITE_CMS_PATH` | (未定义) | (未定义) | CMS 服务地址 (vite.config.js 代理引用，但 .env 中未定义) |
| `VITE_EDITOR` | vscode | — | IDE 集成 |

---

## 4. Vite 配置要点 (vite.config.js)

```
基础路径:    ./  (相对路径)
构建目标:    ES2017
压缩:       terser
Chunk 警告:  1500KB
```

**开发代理**:
| 路径 | 目标 | 说明 |
|------|------|------|
| `/api` | `http://127.0.0.1:8888/` | 主后端 |
| `/caiji` | `http://127.0.0.1:8181/` | 采集微服务 |
| `/cms` | CMS 服务 | CMS 接口 |

**插件 (开发环境)**:
- `fullImport` — 完整导入 Element Plus (无 tree-shaking, 加速 HMR)
- `gvaPosition` — DOM 元素标记源码位置, 支持 Shift+Click 跳转 IDE

**插件 (生产环境)**:
- `unplugin-auto-import` — 自动导入 Vue/Router API
- `unplugin-vue-components` — Element Plus 组件按需注册
- `@vitejs/plugin-legacy` — 浏览器兼容

**CSS**:
- SCSS 预处理, 通过 `additionalData` 注入 Element Plus 主题变量

---

## 5. 目录结构

```
frontend/
├── index.html                  # 入口 HTML
├── package.json                # 依赖 (Vue 3, Element Plus, Pinia, Vite...)
├── vite.config.js              # Vite 配置 (代理/插件/构建)
├── .env.development            # 开发环境变量
├── .env.production             # 生产环境变量
├── .eslintrc.js                # ESLint 规则
├── vitePlugin/                 # 自定义 Vite 插件
│   ├── fullImport/             # 开发环境 Element Plus 完整导入
│   ├── gvaPosition/            # IDE 源码跳转
│   └── codeServer/             # IDE 文件打开服务
├── public/
│   └── tinymce/                # TinyMCE 编辑器静态资源
└── src/
    ├── main.js                 # 入口: GVA核心 → Pinia → 指令 → Router
    ├── App.vue                 # 根组件 (Element Plus 中文国际化)
    ├── permission.js           # 导航守卫 + 动态路由加载
    ├── router/index.js         # 静态路由 (仅 Login)
    ├── core/                   # GVA 框架核心
    │   ├── config.js           # 应用名/Logo 配置
    │   ├── gin-vue-admin.js    # 插件入口
    │   └── global.js           # 全局注册 (Element Plus 图标)
    ├── pinia/                  # 状态管理
    │   └── modules/
    │       ├── user.js         # 用户: 登录/登出/信息/主题
    │       ├── router.js       # 路由: 动态菜单/keep-alive
    │       └── dictionary.js   # 字典: 缓存/按需加载
    ├── api/                    # API 请求函数 (31 个文件)
    ├── utils/                  # 工具函数 (22+ 文件)
    ├── components/             # 可复用组件 (16+ 文件)
    ├── directive/              # 自定义指令
    │   └── auth.js             # v-auth 权限指令
    ├── view/                   # 页面视图 (65+ 文件)
    ├── style/                  # SCSS 样式 (9 文件)
    ├── assets/                 # 静态资源 (图片/Logo)
    └── plugin/                 # 应用插件 (Email)
```

---

## 6. 启动初始化序列 (main.js)

```
1. import core/gin-vue-admin    → 加载 GVA 框架
2. import permission.js         → 注册导航守卫
3. import directive/auth        → 注册 v-auth 指令
4. createPinia()                → 创建状态管理
5. NProgress 配置               → 进度条 (不显示 spinner)
6. createApp(App)               → 创建 Vue 实例
7. app.use(run, store, auth, router) → 按序挂载插件
8. app.mount('#app')            → 挂载
```

**导航守卫流程 (permission.js)**:
```
beforeEach:
  ├─ 无 token → 白名单页 (Login) ? 放行 : 重定向 Login
  └─ 有 token → SetAsyncRouter() 加载动态菜单
              → GetUserInfo() 获取用户信息
              → router.addRoute() 注册路由
              → 放行
afterEach:
  └─ 滚动到顶部 + 关闭 NProgress
```

---

## 7. 路由系统

### 静态路由 (router/index.js)

唯一静态路由:
```javascript
{ path: '/login', name: 'Login', component: () => import('@/view/login/index.vue') }
```

使用 `createWebHashHistory` (Hash 模式)。

### 动态路由 (pinia/modules/router.js)

1. `SetAsyncRouter()` 调用 `/menu/getMenu` 获取菜单
2. 菜单数据包裹到 Layout 组件中
3. `asyncRouterHandle()` 将组件路径字符串转为动态 import
4. 添加 404 和 reload-error 兜底路由
5. `KeepAliveFilter()` 提取需要缓存的组件

**组件加载** (utils/asyncRouter.js):
```javascript
const modules = import.meta.glob('../view/**/*.vue')
const pluginModules = import.meta.glob('../plugin/**/*.vue')
// 将字符串路径 "view/article/list.vue" 转为动态 import 函数
```

---

## 8. 状态管理 (Pinia)

### 8.1 user.js — 用户状态

| 状态 | 说明 |
|------|------|
| `userInfo` | { uuid, nickName, headerImg, authority, sideMode, activeColor, baseColor } |
| `token` | JWT 令牌 (localStorage 持久化) |
| `loadingInstance` | 全局 Loading 实例 |

| 方法 | 说明 |
|------|------|
| `LoginIn(loginInfo)` | 登录 → 设置 token → 加载路由 |
| `LoginOut()` | JWT 黑名单 → 清除存储 → 跳转 Login |
| `GetUserInfo()` | 获取 /user/getUserInfo |
| `ResetUserInfo()` | 合并用户数据 |
| `changeSideMode(data)` | 切换主题 (dark/light/自定义色) |
| `ClearStorage()` | 清除 localStorage + sessionStorage + cookie |

| 计算属性 | 说明 |
|----------|------|
| `mode` | 当前主题模式值 |
| `sideMode` | dark=#191a23, light=#fff, 其他=自定义色 |
| `baseColor` | 与 sideMode 相反的颜色 |
| `activeColor` | 始终为 Element Plus 主色 |

### 8.2 router.js — 路由状态

| 状态 | 说明 |
|------|------|
| `asyncRouters` | 后端返回的动态路由 |
| `keepAliveRouters` | 需要 keep-alive 的组件列表 |
| `routerList` | 扁平化菜单列表 |
| `routeMap` | 路由名 → 组件映射 |

### 8.3 dictionary.js — 字典缓存

| 方法 | 说明 |
|------|------|
| `getDictionary(type)` | 有缓存返回缓存, 否则从 API 加载 |

---

## 9. HTTP 请求层

### 三个 Axios 实例

| 文件 | baseURL | Token | Loading | 用途 |
|------|---------|:-----:|:-------:|------|
| `request.js` | `/api` | Y | Y (400ms 防抖) | 主后端 |
| `requestCaiji.js` | `/caiji` | N | N | 采集微服务 |
| `requestCms.js` | `/cms` | N | N | CMS 服务 |

### request.js 拦截器

**请求拦截**:
- 注入 `x-token` (从 localStorage)
- 注入 `x-user-id` (从 userInfo)
- 管理 Loading 计数器 (400ms 延迟显示)
- 可通过 `donNotShowLoading: true` 跳过 Loading

**响应拦截**:
- `code === 0` → 成功
- `new-token` header → 自动刷新 token
- 错误 → `ElMessage.error(msg)` 中文提示
- reload 标志 → 清除 token, 重定向 Login
- 500 → 详细错误弹窗
- 404 → 路由未找到提示

---

## 10. API 模块 (31 个文件)

### 核心业务 API

| 文件 | 函数 | HTTP 客户端 |
|------|------|------------|
| `article.js` | getCount, getList, getArticleInfo, delArticle, getAliToken, uploadArticleAttachment | request |
| `attachment.js` | getList, saveData, editFilepath, delFile | request |
| `caiji.js` | getCaijiList, getCaijiContent, caijiAdopt, publish, deleteNews, getNodeList, getNodeInfo, saveNodeInfo, pushBackup, getBackupList, testRule, manualCaiji, checkContent... | request + requestCaiji |
| `prompt.js` | postPromptList, postExamTypeList, postExecPrompt, postWriteToDB, postDelPrompt, fetchContentParsedData, postMajorsData, getRegionData, updateAIGCContent, getCertificateList | request |
| `cat.js` | getCatData, getCatList, getCatExist, saveCat, deleteCat, getParentCat, hide | request |
| `area.js` | getAll, getProvinceList, getCityList, editArea, delArea, addArea | request |
| `keyword.js` | getKeywordList, saveKeyword, deleteKeyword, getKeywordByCat | request |
| `stat.js` | getTimeStat, getCountStat | request |
| `years.js` | getYearsList, addYear, editYear, isExistName | request |
| `adoptWord.js` | getKeywordList, addWord, editWord, delWord, listorder | request |
| `type.js` | getType, addType, delType | request |

### 系统管理 API

| 文件 | 主要函数 |
|------|----------|
| `user.js` | login, loginCode, captcha, register, getUserList, setUserInfo, setSelfInfo, deleteUser, changePassword, resetPassword, setUserAuthority, setUserAuthorities, getUserInfo |
| `menu.js` | asyncMenu, getMenuList, addBaseMenu, getBaseMenuTree, addMenuAuthority, getMenuAuthority, deleteBaseMenu, updateBaseMenu |
| `authority.js` | getAuthorityList, createAuthority, deleteAuthority, copyAuthority, updateAuthority, setDataAuthority |
| `api.js` | getApiList, createApi, updateApi, deleteApi, getAllApis, setAuthApi |
| `casbin.js` | UpdateCasbin, getPolicyPathByAuthorityId |
| `jwt.js` | jsonInBlacklist (登出) |
| `system.js` | getSystemConfig, setSystemConfig, getSystemState |
| `sysOperationRecord.js` | getSysOperationRecordList, deleteSysOperationRecord, deleteSysOperationRecordByIds |
| `sysDictionary.js` | CRUD 系统字典 |
| `sysDictionaryDetail.js` | CRUD 字典详情 |
| `authorityBtn.js` | 按钮级权限 |
| `autoCode.js` | 代码生成 preview/createTemp/getDB/getTable/getColumn... |

### 其他 API

| 文件 | 说明 |
|------|------|
| `cms.js` | CMS 集成 (requestCms) |
| `entityAttrs.js` | 实体属性管理 |
| `breakpoint.js` | 断点续传 |
| `fileUploadAndDownload.js` | 文件管理 |
| `customer.js` | 客户管理 (示例) |
| `email.js` | 邮件测试 |
| `github.js` | GitHub API (直接 axios) |
| `initdb.js` | 数据库初始化 |

---

## 11. 页面视图 (view/)

### 11.1 页面总览

| 目录 | 页面 | 说明 |
|------|------|------|
| `login/` | index | 登录 (验证码 + loginCode + 密码复杂度校验) |
| `dashboard/` | index, echartsLine | 首页仪表盘 (问候语 + 快捷入口 + 图表) |
| `layout/` | index, aside, history, search, setting, bottomInfo, screenfull | 应用外壳 (响应式侧边栏 + 面包屑 + 用户菜单) |
| `article/` | index, list, count | 文章管理 (CRUD + 附件 + 分类/地区级联) |
| `attachment/` | index, list | 附件管理 (FTP 上传 + 文件备注) |
| `caiji/` | CaijiList, CaijiNode, caijiListAdopt, caijiListNotAdopt, caijiListDisuse, backupList | 数据采集 (未采纳/已采纳/废弃/备份 + TinyMCE 编辑器) |
| `caijiSet/` | Area, Cat, Type, Keyword, Years, Disuse, adoptWord | 采集配置 (地区/分类/类型/关键词/年份) |
| `caijiStat/` | CountStat, WaitStat | 采集统计 |
| `promptManager/` | promptList, articleDataParse, entityAttribute, promptSceneChat | 提示词管理 (执行/解析/入图谱) |
| `person/` | person | 个人中心 (头像/昵称/密码/手机/邮箱) |
| `superAdmin/` | api, authority, dictionary, menu, operation, user | 超级管理员 (用户/角色/菜单/API/字典/审计) |
| `systemTools/` | autoCode, autoCodeAdmin, autoPkg, autoPlug, formCreate, installPlugin, system | 系统工具 |
| `error/` | index, reload | 错误页 (404, 重载错误) |
| `example/` | breakpoint, customer, upload | 示例页 |

### 11.2 标准列表页模式 (MUST)

```vue
<template>
  <!-- 1. 搜索区域 -->
  <div class="gva-search-box">
    <el-form :inline="true" :model="searchInfo">
      <!-- 筛选条件: 输入框/下拉/日期/级联 -->
      <el-button type="primary" @click="onSubmit">查询</el-button>
      <el-button @click="onReset">重置</el-button>
    </el-form>
  </div>

  <!-- 2. 操作按钮 -->
  <el-button type="primary" @click="handleAdd">新增</el-button>

  <!-- 3. 数据表格 -->
  <el-table :data="list" @selection-change="handleSelectionChange">
    <el-table-column type="selection" width="55" />
    <!-- 数据列 -->
    <el-table-column label="操作" fixed="right">
      <template #default="scope">
        <el-button @click="handleEdit(scope.row)">编辑</el-button>
        <el-button type="danger" @click="handleDelete(scope.row)">删除</el-button>
      </template>
    </el-table-column>
  </el-table>

  <!-- 4. 分页 -->
  <el-pagination :current-page="page" :total="total"
    @current-change="handlePageChange" @size-change="handleSizeChange" />

  <!-- 5. 弹窗 (v-if 条件挂载) -->
  <el-dialog v-model="dialogVisible">
    <!-- 编辑/新增表单 -->
  </el-dialog>
</template>

<script>
export default { name: 'ComponentName' }  // keep-alive 需要
</script>

<script setup>
import { ref, reactive } from 'vue'

const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const list = ref([])
const searchInfo = ref({})

const getList = async () => {
  const r = await apiGetList({
    page: page.value, pageSize: pageSize.value,
    ...searchInfo.value
  })
  if (r.code === 0) {
    list.value = r.data.list || []
    total.value = r.data.total
  }
}

const onSubmit = () => { page.value = 1; getList() }
const onReset = () => { searchInfo.value = {}; getList() }
const handlePageChange = (val) => { page.value = val; getList() }
const handleSizeChange = (val) => { pageSize.value = val; getList() }
</script>
```

### 11.3 Layout 外壳 (view/layout/)

**响应式断点**:
- `< 1000px` — 移动端, 侧边栏隐藏
- `1000-1200px` — 侧边栏折叠 (54px)
- `> 1200px` — 侧边栏展开 (220px)

**核心功能**:
- 动态主题 (dark/light/自定义色)
- 面包屑导航
- 用户下拉菜单 (角色切换/个人中心/登出)
- keep-alive 路由缓存
- 路由历史标签页
- 全局搜索
- 全屏切换

**组件通信**: Mitt 事件总线 (collapse, mobile, reload, loading)

### 11.4 采集已采纳页 (caijiListAdopt) — 最复杂页面

功能亮点:
- TinyMCE 富文本编辑器 (zh_CN, 完整插件)
- 多分类级联选择 (单选/多选切换)
- 地区级联选择 (省/市/区)
- 公告时间节点模板 (报名/缴费/准考证/笔试/面试...)
- Ali OSS 文件上传
- 内容来源检测 API
- 表单校验 (自定义验证器)
- 批量操作 (删除/取消采纳/废弃/修改分类)

---

## 12. 可复用组件 (components/)

### 业务组件

| 组件 | 路径 | 说明 |
|------|------|------|
| Cat | `components/cat/cat.vue` | 分类级联选择器 |
| Area | `components/area/area.vue` | 地区级联选择器 (省→市→区) |
| ArticleEdit | `components/article/index.vue` | 文章编辑表单 |
| WarningBar | `components/warningBar/warningBar.vue` | 警告提示条 |
| ChooseImg | `components/chooseImg/index.vue` | 图片选择器 |
| CustomPic | `components/customPic/index.vue` | 头像显示 |

### 上传组件

| 组件 | 路径 | 说明 |
|------|------|------|
| UploadAttachment | `components/upload/attachment.vue` | 拖拽上传 (进度条, 图片<2M自动压缩, 最多10个) |
| AliUploadAttachment | `components/upload/aliAttachment.vue` | Ali OSS 上传 |
| UploadImage | `components/upload/image.vue` | 图片上传 |
| UploadCommon | `components/upload/common.vue` | 通用上传 |

### 提示词编辑组件

| 组件 | 路径 | 说明 |
|------|------|------|
| promptEditor | `components/prompt/promptEditor.vue` | 提示词 CRUD 编辑器 |
| articleParsedDataEditor | `components/prompt/articleParsedDataEditor.vue` | 文章解析数据编辑 |
| entityAttrsEditor | `components/prompt/entityAttrsEditor.vue` | 实体属性编辑 |
| entityRelation | `components/prompt/entityRelation.vue` | 实体关系编辑 |
| jobDataParse | `components/prompt/jobDataParse.vue` | 职位数据解析 |
| parsedContentSection | `components/prompt/parsedContentSection.vue` | 解析内容展示 |

---

## 13. 工具函数 (utils/)

### 核心工具

| 文件 | 函数 | 说明 |
|------|------|------|
| `date.js` | `formatTimeToStr(times, pattern)` | Unix 毫秒 → 格式化字符串, 默认 `yyyy-MM-dd hh:mm:ss` |
| `date.js` | `Date.prototype.Format(fmt)` | Date 对象格式化扩展 |
| `bus.js` | mitt() | 全局事件总线 (Mitt) |
| `asyncRouter.js` | `asyncRouterHandle(routes)` | 菜单 → Vue Router 路由转换 |
| `randomPass.js` | `randomPass()` | 生成安全密码 (字母+数字+符号) |
| `randomPass.js` | `checkPass(pass)` | 密码复杂度校验 |
| `dictionary.js` | `getDict(type)` | 从 Pinia 获取字典 |
| `dictionary.js` | `showDictLabel(dict, code)` | 字典值 → 标签 |
| `btnAuth.js` | `useBtnAuth()` | 获取按钮权限 (路由 meta) |
| `commonHandler.js` | `filterNullValues(obj)` | 过滤 null/undefined 属性 |
| `image.js` | `ImageCompress` | 图片压缩 (Canvas) |
| `downloadImg.js` | `downloadImage(url)` | 下载图片 |
| `page.js` | `getPageTitle()` | 设置 document.title |
| `fmtRouterTitle.js` | `fmtTitle(title, route)` | 路由标题 ${param} 替换 |
| `format.js` | `formatBoolean` / `formatDate` / `filterDict` | 数据格式化 |
| `stringFun.js` | `toUpperCase` / `toLowerCase` / `toSQLLine` / `toHump` | 命名转换 |
| `closeThisPage.js` | — | 关闭当前标签页 |
| `positionToCode.js` | `initDom()` | 开发环境 Shift+Click 跳转 IDE |

### 业务工具

| 文件 | 说明 |
|------|------|
| `ggTime.js` | 公告时间映射表 (12KB), getTimeFields(typeid, catid), formatGGTime(), formatGGTimeToStr() |
| `dataParsedCombine.js` | 数据解析组合 (27KB), 文章/职位数据解析, 地区/证书/专业树处理 |
| `constant.js` | 常量: 地区树字段映射, 证书树字段映射 |
| `AliUploadUtil.js` | Aliyun OSS 客户端配置 |

---

## 14. 自定义指令

### v-auth (directive/auth.js)

```vue
<!-- 仅角色 1, 2 可见 -->
<el-button v-auth="'1,2'">操作</el-button>

<!-- 角色 1 不可见 -->
<el-button v-auth.not="'1'">操作</el-button>

<!-- 数组形式 -->
<el-button v-auth="[1, 2, 3]">操作</el-button>
```

实现: mounted 钩子检查 `userInfo.authorityId`, 不匹配则 `el.parentNode.removeChild(el)`

---

## 15. 样式体系

### SCSS 变量 (style/basics.scss)

```scss
$width-aside: 220px;       // 侧边栏宽度
$height-header: 60px;      // 顶栏高度
$bg-main: #f0f2f5;         // 主区域背景
$white-bg: #fff;           // 白色背景
font-size: 14px;           // 基础字号
```

### Element Plus 主题 (style/element/index.scss)

```scss
@forward 'element-plus/theme-chalk/src/common/var.scss' with (
  $colors: ('primary': ('base': #4d70ff), ...)
);
```

主色: `#4d70ff`, 成功: `#67c23a`, 警告: `#e6a23c`, 危险: `#f56c6c`

### 样式文件

| 文件 | 说明 |
|------|------|
| `main.scss` | 主样式 (1226行): 布局/表格/分页/按钮/卡片/响应式 |
| `base.scss` | 工具类: .clearfix, .fl-left, .fl-right, .mg, .left-mg-sm, .top-mg-lg, .title-1 |
| `basics.scss` | CSS 变量定义 |
| `button.scss` | 按钮样式 |
| `mobile.scss` | 移动端适配 |
| `newLogin.scss` | 登录页样式 |
| `element_visiable.scss` | Element Plus 可见性覆盖 |
| `iconfont.css` | 图标字体 |

### 命名约定

- BEM 风格前缀: `gva-`, `admin-`, `layout-`, `el-`
- 搜索区域: `.gva-search-box`
- 表格容器: `.gva-table-box`
- 不使用 CSS Modules 或 Tailwind

---

## 16. ESLint 规则

| 规则 | 设置 |
|------|------|
| 分号 | 禁止 (`'semi': [2, 'never']`) |
| 引号 | 单引号 (`'quotes': [2, 'single']`) |
| 缩进 | 2 空格 (`'indent': [2, 2]`) |
| Vue 组件名 | PascalCase |
| console | 允许 (`'no-console': 'off'`) |
| no-undef | OFF (配合 auto-import) |

---

## 17. 时间处理约定 (MUST)

后端返回 Unix 秒, 前端显示需转毫秒:

```javascript
import { formatTimeToStr } from '@/utils/date'

// 显示
item.inputtime = formatTimeToStr(item.inputtime * 1000)                // yyyy-MM-dd hh:mm:ss
item.add_time = formatTimeToStr(item.add_time * 1000, 'yyyy-MM-dd')   // yyyy-MM-dd

// 提交 (JS Date → Unix 秒)
const unixSeconds = parseInt(new Date(dateValue).getTime() / 1000)
```

---

## 18. 编码规范速查

### 必须遵守

- 组件使用**双 script 模式**: `<script>` 声明 name + `<script setup>` 逻辑
- 列表数据 null 安全: `list.value = r.data.list || []`
- 响应判断: `if (r.code === 0) { ... }`
- 删除前弹 `ElMessageBox.confirm('确认删除?', '警告', { type: 'warning' })`
- 弹窗用 `v-if` 条件挂载 (性能)
- 搜索重置时 `page.value = 1`
- API 文件每个模块一个, 导出纯函数
- 日期范围提交时转 Unix 秒

### 禁止

- 不硬编码 API baseURL, 通过环境变量
- 不使用 Options API (统一 Composition API)
- 不使用分号
- 不使用双引号 (用单引号)

---

## 19. 新增页面清单

1. `src/api/xxx.js` — API 请求函数 (import 对应的 request 实例)
2. `src/view/xxx/index.vue` — 页面视图 (遵循标准列表页模式)
3. `src/components/xxx/` — 可复用组件 (如需要)
4. 后台菜单管理中添加菜单 (系统管理 → 菜单管理)

---

## 20. 关键文件速查

| 文件 | 用途 |
|------|------|
| `src/main.js` | 入口, 初始化序列 |
| `src/App.vue` | 根组件 (中文国际化) |
| `src/permission.js` | 导航守卫 + 动态路由 |
| `src/router/index.js` | 静态路由 (仅 Login) |
| `src/pinia/modules/user.js` | 用户状态 (登录/登出/主题) |
| `src/pinia/modules/router.js` | 动态路由状态 |
| `src/utils/request.js` | 主 HTTP 客户端 (/api) |
| `src/utils/requestCaiji.js` | 采集 HTTP 客户端 (/caiji) |
| `src/utils/date.js` | 时间格式化 |
| `src/utils/ggTime.js` | 公告时间映射 |
| `src/utils/dataParsedCombine.js` | 数据解析组合 |
| `src/directive/auth.js` | v-auth 权限指令 |
| `src/core/config.js` | 应用名/Logo |
| `src/style/element/index.scss` | Element Plus 主题 |
| `src/style/main.scss` | 主样式 |
| `src/style/base.scss` | 工具类 |
| `vite.config.js` | Vite 配置 (代理/插件/构建) |
| `.env.development` | 开发环境变量 |
| `.env.production` | 生产环境变量 |
