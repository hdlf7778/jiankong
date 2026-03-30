import service from '@/utils/request'

export const getCount = (data) => {
  return service({
    url: '/article/getCount',
    method: 'post',
    data
  })
}

export const getList = (data) => {
  return service({
    url: '/article/list',
    method: 'post',
    data
  })
}

export const getArticleInfo = (data) => {
  return service({
    url: '/article/getArticleInfo?id=' + data.id + '&year=' + data.year + '&month=' + data.month,
    method: 'get'
  })
}

export const delArticle = (data) => {
  return service({
    url: '/article/delete',
    method: 'post',
    data
  })
}

export const getAliToken = (data) => {
  return service({
    url: '/article/getOssUploadToken',
    method: 'post',
    data
  })
}

export const uploadArticleAttachment = (data) => {
  return service({
    url: '/article/getOssUploadToken',
    method: 'post',
    data
  })
}
