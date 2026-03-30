import service from '@/utils/request'

// 获取提示词列表
export const postPromptList = (data) => {
  return service({
    url: '/prompt/list',
    method: 'post',
    data: data
  })
}

// 获取考试类型
export const postExamTypeList = () => {
  return service({
    url: '/cat/getCatTreeLevel',
    method: 'post'
  })
}

// 执行（添加）提示词
export const postExecPrompt = (data) => {
  return service({
    url: '/prompt/add',
    method: 'post',
    data: data
  })
}

// 提示词入库
export const postWriteToDB = (data) => {
  // 需要修改
  return service({
    url: '/prompt/toGraph',
    method: 'post',
    data: data
  })
}

// 删除提示词
export const postDelPrompt = (data) => {
  return service({
    url: '/prompt/delete',
    method: 'post',
    data: data
  })
}

// 获取解析数据
// 分为公告提示词和职位提示词，根据 type 区分
export const fetchContentParsedData = (data) => {
  return service({
    url: '/prompt/listDetail',
    method: 'post',
    data: data
  })
}

// 获取专业数据
export const postMajorsData = (data) => {
  return service({
    url: '/prompt/getMajorList',
    method: 'post',
    data: data
  })
}

// 获取通用配置数据
export const getCommonConfigData = () => {
  return service({
    url: '/prompt/getCommonConfig',
    method: 'post',
    data: {}
  })
}

// 获取地区树形数据
export const getRegionData = (data) => {
  return service({
    url: '/prompt/getDistrictTreeList',
    method: 'post',
    data: data
  })
}

// 提交文章或者职位解析数据更改
export const updateAIGCContent = (data) => {
  return service({
    url: '/prompt/updateAIGC',
    method: 'post',
    data: data
  })
}

// 获取资格证书
export const getCertificateList = (data) => {
  return service({
    url: '/prompt/getAllQualificationCertificate',
    method: 'post',
    data: data
  })
}
