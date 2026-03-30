import service from '@/utils/request'

export const getList = (data) => {
  return service({
    url: '/attachment/list',
    method: 'post',
    data
  })
}

export const saveData = (data) => {
  return service({
    url: '/attachment/uploadData',
    method: 'post',
    data
  })
}

export const editFilepath = (data) => {
  return service({
    url: '/attachment/editFileInfo',
    method: 'post',
    data
  })
}

export const delFile = (data) => {
  return service({
    url: '/attachment/deleteFile',
    method: 'post',
    data
  })
}
