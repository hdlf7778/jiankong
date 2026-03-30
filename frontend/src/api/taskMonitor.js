import service from '@/utils/request'

// 任务列表（分页+筛选）
export const getTaskMonitorList = (data) => {
  return service({
    url: '/taskMonitor/list',
    method: 'post',
    data: data
  })
}

// 任务详情
export const getTaskMonitorDetail = (data) => {
  return service({
    url: '/taskMonitor/detail',
    method: 'post',
    data: data
  })
}

// 今日统计概览
export const getTaskMonitorStats = (data) => {
  return service({
    url: '/taskMonitor/stats',
    method: 'post',
    data: data
  })
}

// 单个重新解析
export const reparseTask = (data) => {
  return service({
    url: '/taskMonitor/reparse',
    method: 'post',
    data: data
  })
}

// 批量重新解析
export const batchReparseTask = (data) => {
  return service({
    url: '/taskMonitor/batchReparse',
    method: 'post',
    data: data
  })
}
