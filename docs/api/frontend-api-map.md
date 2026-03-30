# 前端 API 文件与后端路由对应关系

本文件列出 `web/src/api/` 下所有 31 个 API 文件，标注每个前端函数对应的后端路由。

**请求实例说明**:
- `request` = `@/utils/request.js` (主后端, baseURL: `/api`)
- `requestCaiji` = `@/utils/requestCaiji.js` (采集微服务, baseURL: `/caiji`)
- `requestCms` = `@/utils/requestCms.js` (CMS 微服务)

---

## 1. adoptWord.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getKeywordList` | POST | `/adoptWord/list` |
| `addWord` | POST | `/adoptWord/addWord` |
| `editWord` | POST | `/adoptWord/editWord` |
| `delWord` | POST | `/adoptWord/delWord` |
| `listorder` | POST | `/adoptWord/listorder` |

---

## 2. api.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getApiList` | POST | `/api/getApiList` |
| `createApi` | POST | `/api/createApi` |
| `getApiById` | POST | `/api/getApiById` |
| `updateApi` | POST | `/api/updateApi` |
| `setAuthApi` | POST | `/api/setAuthApi` |
| `getAllApis` | POST | `/api/getAllApis` |
| `deleteApi` | POST | `/api/deleteApi` |
| `deleteApisByIds` | DELETE | `/api/deleteApisByIds` |

---

## 3. area.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `editArea` | POST | `/area/editArea` |
| `delArea` | GET | `/area/delArea?areaid={id}` |
| `addArea` | POST | `/area/addArea` |
| `getAll` | GET | `/area/getAll` |
| `getProvinceList` | GET | `/area/getProvince` |
| `getCityList` | GET | `/area/getCity?areaid={id}` |

---

## 4. article.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getCount` | POST | `/article/getCount` |
| `getList` | POST | `/article/list` |
| `getArticleInfo` | GET | `/article/getArticleInfo?id=&year=&month=` |
| `delArticle` | POST | `/article/delete` |
| `getAliToken` | POST | `/article/getOssUploadToken` |
| `uploadArticleAttachment` | POST | `/article/getOssUploadToken` |

> **注意**: `uploadArticleAttachment` 和 `getAliToken` 指向相同路由，可能是复制粘贴错误。

---

## 5. attachment.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getList` | POST | `/attachment/list` |
| `saveData` | POST | `/attachment/uploadData` |
| `editFilepath` | POST | `/attachment/editFileInfo` |
| `delFile` | POST | `/attachment/deleteFile` |

---

## 6. authority.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getAuthorityList` | POST | `/authority/getAuthorityList` |
| `deleteAuthority` | POST | `/authority/deleteAuthority` |
| `createAuthority` | POST | `/authority/createAuthority` |
| `copyAuthority` | POST | `/authority/copyAuthority` |
| `setDataAuthority` | POST | `/authority/setDataAuthority` |
| `updateAuthority` | PUT | `/authority/updateAuthority` |

---

## 7. authorityBtn.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getAuthorityBtnApi` | POST | `/authorityBtn/getAuthorityBtn` |
| `setAuthorityBtnApi` | POST | `/authorityBtn/setAuthorityBtn` |
| `canRemoveAuthorityBtnApi` | POST | `/authorityBtn/canRemoveAuthorityBtn` |

---

## 8. autoCode.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `preview` | POST | `/autoCode/preview` |
| `createTemp` | POST | `/autoCode/createTemp` (responseType: blob) |
| `getDB` | GET | `/autoCode/getDB` |
| `getTable` | GET | `/autoCode/getTables` |
| `getColumn` | GET | `/autoCode/getColumn` |
| `getSysHistory` | POST | `/autoCode/getSysHistory` |
| `rollback` | POST | `/autoCode/rollback` |
| `getMeta` | POST | `/autoCode/getMeta` |
| `delSysHistory` | POST | `/autoCode/delSysHistory` |
| `createPackageApi` | POST | `/autoCode/createPackage` |
| `getPackageApi` | POST | `/autoCode/getPackage` |
| `deletePackageApi` | POST | `/autoCode/delPackage` |
| `createPlugApi` | POST | `/autoCode/createPlug` |
| `installPlug` | POST | `/autoCode/installPlug` |

> **注意**: `getSysHistory`, `rollback`, `getMeta`, `delSysHistory` 后端路由在 `sys_auto_code_history.go` 中注册。

---

## 9. breakpoint.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `findFile` | GET | `/fileUploadAndDownload/findFile` |
| `breakpointContinue` | POST | `/fileUploadAndDownload/breakpointContinue` (multipart) |
| `breakpointContinueFinish` | POST | `/fileUploadAndDownload/breakpointContinueFinish` |
| `removeChunk` | POST | `/fileUploadAndDownload/removeChunk` |

---

## 10. caiji.js

**请求实例**: request + requestCaiji

| 前端函数 | 实例 | 方法 | 后端路由 |
|---------|------|------|---------|
| `exportNodeList` | request | POST | `/caiji/exportNodeList` (responseType: blob) |
| `recovery` | request | POST | `/caiji/recovery` |
| `pushBackup` | request | POST | `/caiji/pushBackup` |
| `delBackup` | request | POST | `/caiji/deleteBackup` |
| `getBackupList` | request | POST | `/caiji/getBackupList` |
| `getDisInfoByName` | request | GET | `/disUseKeyword/getInfoByName?keywords=` |
| `addDisUse` | request | POST | `/disUseKeyword/add` |
| `editDisUse` | request | POST | `/disUseKeyword/edit` |
| `delDisUse` | request | POST | `/disUseKeyword/del` |
| `getDisUseList` | request | POST | `/disUseKeyword/list` |
| `deleteNode` | request | GET | `/caiji/deleteNode?nodeid=` |
| `deleteNews` | request | POST | `/caiji/deleteNews` |
| `getNodeList` | request | POST | `/caiji/getNodeList` |
| `editCaijiAdopt` | request | POST | `/caiji/editCaijiAdopt` |
| `caijiAdopt` | request | POST | `/caiji/caijiAdopt` |
| `getCaijiList` | request | POST | `/caiji/getCaijiList` |
| `getCaijiContent` | request | GET | `/caiji/getCaijiContent?urlMd5=` |
| `getNodeInfo` | request | GET | `/caiji/getNodeInfo?nodeid=` |
| `saveNodeInfo` | request | POST | `/caiji/saveNodeInfo` |
| `joinList` | request | GET | `/caiji/joinList?nodeid=&status=` |
| `testRule` | **requestCaiji** | POST | `/testRule` |
| `manualCaiji` | **requestCaiji** | GET | `/spider?url=` |
| `checkContent` | request | POST | `/caiji/checkContent` |
| `publish` | request | POST | `/article/publish` |

> **注意**: `publish` 和弃用词相关函数跨后端路由组，在同一前端文件中混用。

---

## 11. casbin.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `UpdateCasbin` | POST | `/casbin/updateCasbin` |
| `getPolicyPathByAuthorityId` | POST | `/casbin/getPolicyPathByAuthorityId` |

---

## 12. cat.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `hide` | GET | `/cat/hide?id=` |
| `getCatData` | GET | `/cat/getCatTree` |
| `getCatList` | GET | `/cat/getCatList?pid=` |
| `getCatExist` | GET | `/cat/getCatExist?id=&name=` |
| `saveCat` | POST | `/cat/saveCat` |
| `deleteCat` | GET | `/cat/deleteCat?id=` |
| `getParentCat` | GET | `/cat/getParentCat?catid=` |

---

## 13. cms.js

**请求实例**: requestCms

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `checkData` | POST | `/checkContent` |

---

## 14. customer.js

**请求实例**: request
**备注**: GVA 原生模块，本项目未使用。

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `createExaCustomer` | POST | `/customer/customer` |
| `updateExaCustomer` | PUT | `/customer/customer` |
| `deleteExaCustomer` | DELETE | `/customer/customer` |
| `getExaCustomer` | GET | `/customer/customer` |
| `getExaCustomerList` | GET | `/customer/customerList` |

---

## 15. email.js

**请求实例**: request
**备注**: GVA 原生模块。

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `emailTest` | POST | `/email/emailTest` |

---

## 16. entityAttrs.js

**请求实例**: request
**备注**: URL 为空字符串，疑似未完成的占位文件。

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `postAddEntity` | POST | `` (空) |
| `postDelEntity` | POST | `` (空) |
| `postSaveEntityRelation` | POST | `` (空) |

---

## 17. fileUploadAndDownload.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getFileList` | POST | `/fileUploadAndDownload/getFileList` |
| `deleteFile` | POST | `/fileUploadAndDownload/deleteFile` |
| `editFileName` | POST | `/fileUploadAndDownload/editFileName` |

---

## 18. github.js

**请求实例**: 独立 axios 实例 (直连 GitHub API)
**备注**: GVA 原生模块，用于展示开源项目信息。

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `Commits` | GET | `https://api.github.com/repos/flipped-aurora/gin-vue-admin/commits` |
| `Members` | GET | `https://api.github.com/orgs/FLIPPED-AURORA/members` |

---

## 19. initdb.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `initDB` | POST | `/init/initdb` |
| `checkDB` | POST | `/init/checkdb` |

---

## 20. jwt.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `jsonInBlacklist` | POST | `/jwt/jsonInBlacklist` |

---

## 21. keyword.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getKeywordList` | POST | `/keyword/getKeywordList` |
| `saveKeyword` | POST | `/keyword/saveKeyword` |
| `deleteKeyword` | GET | `/keyword/deleteKeyword?id=` |
| `getKeywordByCat` | POST | `/keyword/getKeywordByCat` |

---

## 22. menu.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `asyncMenu` | POST | `/menu/getMenu` |
| `getMenuList` | POST | `/menu/getMenuList` |
| `addBaseMenu` | POST | `/menu/addBaseMenu` |
| `getBaseMenuTree` | POST | `/menu/getBaseMenuTree` |
| `addMenuAuthority` | POST | `/menu/addMenuAuthority` |
| `getMenuAuthority` | POST | `/menu/getMenuAuthority` |
| `deleteBaseMenu` | POST | `/menu/deleteBaseMenu` |
| `updateBaseMenu` | POST | `/menu/updateBaseMenu` |
| `getBaseMenuById` | POST | `/menu/getBaseMenuById` |

---

## 23. prompt.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 | 说明 |
|---------|------|---------|------|
| `postPromptList` | POST | `/prompt/list` | 提示词列表 |
| `postExamTypeList` | POST | `/cat/getCatTreeLevel` | 获取考试类型 (跨路由组) |
| `postExecPrompt` | POST | `/prompt/add` | 新增提示词 |
| `postWriteToDB` | POST | `/prompt/toGraph` | 入库操作 |
| `postDelPrompt` | POST | `/prompt/delete` | 删除提示词 |
| `fetchContentParsedData` | POST | `/prompt/listDetail` | 解析详情 |
| `postMajorsData` | POST | `/prompt/getMajorList` | ERP 转发: 专业数据 |
| `getCommonConfigData` | POST | `/prompt/getCommonConfig` | ERP 转发: 通用配置 |
| `getRegionData` | POST | `/prompt/getDistrictTreeList` | ERP 转发: 地区树 |
| `updateAIGCContent` | POST | `/prompt/updateAIGC` | ERP 转发: 更新解析 |
| `getCertificateList` | POST | `/prompt/getAllQualificationCertificate` | ERP 转发: 资格证书 |

---

## 24. stat.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getTimeStat` | POST | `/stat/getTimeStat` |
| `getCountStat` | POST | `/stat/getCountStat` |

---

## 25. sysDictionary.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `createSysDictionary` | POST | `/sysDictionary/createSysDictionary` |
| `deleteSysDictionary` | DELETE | `/sysDictionary/deleteSysDictionary` |
| `updateSysDictionary` | PUT | `/sysDictionary/updateSysDictionary` |
| `findSysDictionary` | GET | `/sysDictionary/findSysDictionary` |
| `getSysDictionaryList` | GET | `/sysDictionary/getSysDictionaryList` |

---

## 26. sysDictionaryDetail.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `createSysDictionaryDetail` | POST | `/sysDictionaryDetail/createSysDictionaryDetail` |
| `deleteSysDictionaryDetail` | DELETE | `/sysDictionaryDetail/deleteSysDictionaryDetail` |
| `updateSysDictionaryDetail` | PUT | `/sysDictionaryDetail/updateSysDictionaryDetail` |
| `findSysDictionaryDetail` | GET | `/sysDictionaryDetail/findSysDictionaryDetail` |
| `getSysDictionaryDetailList` | GET | `/sysDictionaryDetail/getSysDictionaryDetailList` |

---

## 27. sysOperationRecord.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `deleteSysOperationRecord` | DELETE | `/sysOperationRecord/deleteSysOperationRecord` |
| `deleteSysOperationRecordByIds` | DELETE | `/sysOperationRecord/deleteSysOperationRecordByIds` |
| `getSysOperationRecordList` | GET | `/sysOperationRecord/getSysOperationRecordList` |

---

## 28. system.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getSystemConfig` | POST | `/system/getSystemConfig` |
| `setSystemConfig` | POST | `/system/setSystemConfig` |
| `getSystemState` | POST | `/system/getServerInfo` |

---

## 29. type.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getType` | GET | `/type/getType` |
| `addType` | POST | `/type/addType` |
| `delType` | GET | `/type/delType?id=` |

---

## 30. user.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `login` | POST | `/base/login` |
| `loginCode` | GET | `/base/loginCode?code=` |
| `captcha` | POST | `/base/captcha` |
| `register` | POST | `/user/admin_register` |
| `changePassword` | POST | `/user/changePassword` |
| `getUserList` | POST | `/user/getUserList` |
| `setUserAuthority` | POST | `/user/setUserAuthority` |
| `deleteUser` | DELETE | `/user/deleteUser` |
| `setUserInfo` | PUT | `/user/setUserInfo` |
| `setSelfInfo` | PUT | `/user/setSelfInfo` |
| `setUserAuthorities` | POST | `/user/setUserAuthorities` |
| `getUserInfo` | GET | `/user/getUserInfo` |
| `resetPassword` | POST | `/user/resetPassword` |

---

## 31. years.js

**请求实例**: request

| 前端函数 | 方法 | 后端路由 |
|---------|------|---------|
| `getYearsList` | GET | `/years/list` |
| `addYear` | POST | `/years/add` |
| `editYear` | PUT | `/years/edit` |
| `isExistName` | GET | `/years/isExistName?name=` |

---

## 汇总统计

| 类别 | 文件数 | 函数数 |
|------|--------|--------|
| 业务模块 (采集/文章/附件/提示词) | 7 | 55 |
| 系统管理 (用户/角色/菜单/API/权限) | 8 | 39 |
| 系统配置 (字典/操作记录/系统/JWT/初始化) | 6 | 16 |
| 开发工具 (自动代码/断点上传/文件管理) | 3 | 21 |
| 基础数据 (地区/分类/类型/关键词/年份/认领词) | 6 | 27 |
| 外部/未使用 (GitHub/CMS/客户/邮件/实体) | 5 | 10 |
| **合计** | **31** | **~168** |

### 请求实例分布

| 实例 | 文件数 | 说明 |
|------|--------|------|
| `request.js` (主后端) | 28 | 绝大多数文件 |
| `requestCaiji.js` (采集微服务) | 1 (caiji.js 部分) | 仅 `testRule` 和 `manualCaiji` |
| `requestCms.js` (CMS) | 1 (cms.js) | 仅 `checkData` |
| 独立 axios | 1 (github.js) | 直连 GitHub API |

### 发现的问题

1. **article.js**: `uploadArticleAttachment` 和 `getAliToken` 指向相同 URL `/article/getOssUploadToken`
2. **entityAttrs.js**: 三个函数的 URL 均为空字符串，疑似未完成
3. **caiji.js**: 混合了采集 (`/caiji/`)、弃用词 (`/disUseKeyword/`) 和文章 (`/article/publish`) 三个路由组的接口
4. **api.js**: `setAuthApi` 函数调用 `/api/setAuthApi`，但后端路由中未找到该路由注册
