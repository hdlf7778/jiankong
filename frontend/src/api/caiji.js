import service from '@/utils/request'
import caijiService from '@/utils/requestCaiji'

export const exportNodeList = (data) => {
  return service({
    url: '/caiji/exportNodeList',
    method: 'post',
    data,
    responseType: 'blob'
  })
}

export const recovery = (data) => {
  return service({
    url: '/caiji/recovery',
    method: 'post',
    data: data
  })
}

export const pushBackup = (data) => {
  return service({
    url: '/caiji/pushBackup',
    method: 'post',
    data: data
  })
}

// 删除备用库数据
export const delBackup = (data) => {
  return service({
    url: '/caiji/deleteBackup',
    method: 'post',
    data: data
  })
}

// 备用库列表
export const getBackupList = (data) => {
  return service({
    url: '/caiji/getBackupList',
    method: 'post',
    data: data
  })
}

export const getDisInfoByName = (data) => {
  return service({
    url: '/disUseKeyword/getInfoByName?keywords=' + data,
    method: 'get'
  })
}

export const addDisUse = (data) => {
  return service({
    url: '/disUseKeyword/add',
    method: 'post',
    data
  })
}

export const editDisUse = (data) => {
  return service({
    url: '/disUseKeyword/edit',
    method: 'post',
    data
  })
}

export const delDisUse = (data) => {
  return service({
    url: '/disUseKeyword/del',
    method: 'post',
    data
  })
}

export const getDisUseList = (data) => {
  return service({
    url: '/disUseKeyword/list',
    method: 'post',
    data
  })
}

export const deleteNode = (data) => {
  return service({
    url: '/caiji/deleteNode?nodeid=' + data,
    method: 'get'
  })
}

export const deleteNews = (data) => {
  return service({
    url: '/caiji/deleteNews',
    method: 'post',
    data
  })
}

export const getNodeList = (data) => {
  return service({
    url: '/caiji/getNodeList',
    method: 'post',
    data: data
  })
}

// 修改采集认领
export const editCaijiAdopt = (data) => {
  return service({
    url: '/caiji/editCaijiAdopt',
    method: 'post',
    data
  })
}

// 采集认领和取消认领
export const caijiAdopt = (data) => {
  return service({
    url: '/caiji/caijiAdopt',
    method: 'post',
    data
  })
}

export const getCaijiList = (data) => {
  return service({
    url: '/caiji/getCaijiList',
    method: 'post',
    data: data
  })
}

export const getCaijiContent = (data) => {
  return service({
    url: '/caiji/getCaijiContent?urlMd5=' + data.urlMd5,
    method: 'get'
  })
}

export const getNodeInfo = (data) => {
  return service({
    url: '/caiji/getNodeInfo?nodeid=' + data.nodeid,
    method: 'get'
  })
}

export const saveNodeInfo = (data) => {
  return service({
    url: '/caiji/saveNodeInfo',
    method: 'post',
    data: data
  })
}

export const joinList = (data) => {
  return service({
    url: '/caiji/joinList?nodeid=' + data.nodeid + '&status=' + data.status,
    method: 'get'
  })
}

export const testRule = (data) => {
  return caijiService({
    url: '/testRule',
    method: 'post',
    data: data
  })
}

export const manualCaiji = (data) => {
  return caijiService({
    url: '/spider?url=' + data,
    method: 'get'
  })
}

export const checkContent = (data) => {
  return service({
    url: '/caiji/checkContent',
    method: 'post',
    data: data
  })
}

export const publish = (data) => {
  return service({
    url: '/article/publish',
    method: 'post',
    data: data
  })
}
