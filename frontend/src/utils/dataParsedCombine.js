// data combine
// article data
import { areaTreeDataMapings, certificateTreeDataMapings } from '@/utils/constant.js'
const { areaFieldMappings, areaValueMappings } = areaTreeDataMapings
const { certificateFieldMappings, certificateValueMappings } = certificateTreeDataMapings
// 公告原始数据拆分
export const getExamination = (item) => {
  return [
    {
      left: `报名时间：${item.Examination?.applicationTime_time || ''}`,
      right: `报名开始时间：${item.Examination?.applicationTime_start || ''}`
    },
    {
      left: `报名结束时间：${item.Examination?.applicationTime_end || ''}`,
      right: `报考网站：${item.Examination?.applicationWebsite || ''}`
    },
    {
      left: `资格审查时间：${item.Examination?.reviewTime_time || ''}`,
      right: `缴费时间：${item.Examination?.paymentTime_time || ''}`
    },
    {
      left: `缴费开始时间：${item.Examination?.paymentTime_start || ''}`,
      right: `缴费结束时间：${item.Examination?.paymentTime_end || ''}`
    },
    {
      left: `准考证打印时间：${item.Examination?.ticketTime_time || ''}`,
      right: `笔试成绩查询时间：${item.Examination?.examscore_time || ''}`
    },
    {
      left: `笔试成绩计算说明：${item.Examination?.examscorecalculation_name || ''}`,
      right: `综合成绩计算说明：${item.Examination?.comprehensivescorecalculation_name || ''}`,
    }
  ]
}

export const getExamTime = (item) => {
  return [
    {
      left: `公共科目考试时间/考试名称：${item.examtime?.examtime_Public || ''}`,
      right: `特例考试时间/考试名称/职位名称：${item.examtime?.examtime_spec || ''}`
    }
  ]
}

export const getWrittenSubject = (item) => {
  return [
    {
      left: `公共科目：${item.Writtensubject?.Writtensubject_Publicsubject || ''}`,
      right: `专业科目：${item.Writtensubject?.Writtensubject_Professionalsubject || ''}`
    },
    {
      left: `外语水平测试：${item.Writtensubject?.Writtensubject_LanguageTest || ''}`,
      right: ''
    }
  ]
}

export const articlePositionRequire = (item) => {
  return [
    {
      left: `基层工作最低年限：${item?.workExperience || ''}`,
      right: `大专年龄要求：${item?.junior_college_age_requirement || ''}`
    },
    {
      left: `本科年龄要求：${item?.undergraduate_age_requirement || ''}`,
      right: `硕士年龄要求：${item?.master_age_requirement || ''}`
    },
    {
      left: `博士年龄要求：${item?.doctorate_age_requirement || ''}`,
      right: ''
    }
  ]
}

export const articlePositionInformation = (item, additionalData) => {
  return [
    {
      left: `招聘形式：${getRecruitmentMethodString(item?.recruitment_methods_deal, additionalData.commonConfigData.recruitmentMethod
      ) || ''}`,
      right: ''
    }
  ]
}

// position data
// 职位原始数据拆分
export const getDistrictInformation = (item, areaList) => {
  return [
    {
      left: `所属省份：${getPlaceName(item.province, item.province_deal, areaList)}`,
      right: `所属市（州）：${getPlaceName(item.city, item.city_deal, areaList)}`
    },
    {
      left: `所属区（县）：${getPlaceName(item.county, item.county_deal, areaList)}`,
      right: ''
    }
  ]
}

export const getUnitUpInformation = (item) => {
  return [
    {
      left: `主管单位：${item.competent_unit || ''}`,
      right: ''
    }
  ]
}

export const getUnitInformation = (item) => {
  return [
    {
      left: `单位名称：${item.unit_name || ''}`,
      right: ''
    }
  ]
}

export const getUnitDepInformation = (item) => {
  return [
    {
      left: `部门名称：${item.dep_name || ''}`,
      right: ''
    }
  ]
}

export const getPositionInformation = (item) => {
  return [
    {
      left: `职位名称：${item.ps_name || ''}`,
      right: `职位分类：${item.ps_cat || ''}`
    },
    {
      left: `职位代码：${item.ps_code || ''}`,
      right: `职位简介：${item.ps_brief || ''}`
    },
    {
      left: `工作地点：${getLocationDetail(item.work_location_deal) || ''}`,
      right: `落户地点：${getLocationDetail(item.settlement_location_deal) || ''}`
    },
    {
      left: `招考人数：${item.recruitment_number || ''}`,
      right: `学段：${item.education_stage || ''}`
    },
    {
      left: `学科：${item.ps_subject || ''}`,
      right: `薪资待遇：${item.salary_benefits || ''}`
    }
  ]
}

export const getPositionRequirement = (item, isParsed, additionalData) => {
  if (isParsed) {
    return [
      {
        left: `性别要求：${findDataInList([item.sex_requirement_deal], additionalData.commonConfigData.genders) || ''}`,
        right: `大专年龄要求：${item.junior_college_age_requirement || ''}`
      },
      {
        left: `本科年龄要求：${item.undergraduate_age_requirement || ''}`,
        right: `硕士年龄要求：${item.master_age_requirement || ''}`
      },
      {
        left: `博士年龄要求：${item.doctorate_age_requirement || ''}`,
        right: `学历要求：${item.education_level_requirement || ''}`
      },
      {
        left: `学历性质要求：${getRecruitmentMethodString(item.education_nature_requirement_deal, additionalData.commonConfigData.educationType

        ) || ''}`,
        right: `学校层级：${getRecruitmentMethodNamesString(item.school_requirements_deal, additionalData.commonConfigData.schoolTier) || ''}`
      },
      {
        left: `大专专业要求：${transformMajorDataToNameList(item.junior_college_major_requirements_deal, additionalData.majorsData.dzMajorsList) || ''}`,
        right: `本科专业要求：${transformMajorDataToNameList(item.undergraduate_major_requirements_deal, additionalData.majorsData.bkMajorsList) || ''}`
      },
      {
        left: `研究生专业要求：${transformMajorDataToNameList(item.graduate_major_requirements_deal, additionalData.majorsData.yjsMajorsList) || ''}`,
        right: `学位要求：${item.degree_requirement || ''}`
      },
      {
        left: `是否允许以学位证所列专业报考：${item.allow_degree_major_application || ''}`,
        right: `民族要求：${findDataInList(item.ethnicity_requirement_deal, additionalData.commonConfigData.ethnicities) || ''}`
      },
      {
        left: `政治面貌：${item.political_status || ''}`,
        right: `户籍：${getLocationDetail(item.household_registration_deal) || ''}`
      },
      {
        left: `户口：${getLocationDetail(item.hukou_deal) || ''}`,
        right: `生源地：${getLocationDetail(item.source_area_deal) || ''}`
      },
      {
        left: `居住证要求：${item.residence_permit_requirements || ''}`,
        right: `毕业生类型：${getRecruitmentMethodNamesString(item.graduate_type_deal, additionalData.commonConfigData.graduateTypes) || ''}`
      },
      {
        left: `招考范围：${item.recruitment_scope || ''}`,
        right: `招录对象：${item.recruitment_object || ''}`
      },
      {
        left: `基层工作最低年限：${item.minimum_years_of_basework || ''}`,
        right: `服务基层项目工作经历：${item.grassroots_project_experience || ''}`
      },
      {
        left: `外语等级：${getRecruitmentMethodNamesString(item.foreign_language_requirements_deal, additionalData.commonConfigData.languageLevel) || ''}`,
        right: `资格证书要求：${getDisplayedTreeStructureName(item.qualification_certificate_requirements_deal, additionalData.certificateList, certificateFieldMappings, certificateValueMappings, '/') || ''}`
      },
      {
        left: `留学回国人员要求：${item.overseas_study_returnee_requirements || ''}`,
        right: `非应届毕业生要求：${item.non_graduating_students_requirements || ''}`
      },
      {
        left: `职称要求：${item.professional_title_requirements || ''}`,
        right: `其它要求：${item.other_requirements || ''}`
      },
      {
        left: `备注：${item.remarks || ''}`,
        right: `工作年限：${getRecruitmentMethodString(item.workyears_deal, additionalData.commonConfigData.yearsOfExperience) || ''}`
      }
    ]
  } else {
    return [
      {
        left: `性别要求：${item.sex_requirement || ''}`,
        right: `年龄要求：${item.age_requirement || ''}`
      },
      {
        left: `学历要求：${item.education_level_requirement || ''}`,
        right: `学历性质要求：${getRecruitmentMethodString(item.education_nature_requirement_deal, additionalData.commonConfigData.educationType

        ) || ''}`
      },
      {
        left: `学校要求：${item.school_requirements || ''}`,
        right: `专业要求：${item.major || ''}`
      },
      {
        left: `学位要求：${item.degree_requirement || ''}`,
        right: `是否允许以学位证所列专业报考：${item.allow_degree_major_application || ''}`
      },
      {
        left: `民族：${item.ethnicity_requirement || ''}`,
        right: `政治面貌：${item.political_status || ''}`
      },
      {
        left: `户籍：${item.household_registration || ''}`,
        right: `户口：${item.hukou || ''}`
      },
      {
        left: `生源地：${item.source_area || ''}`,
        right: `居住证要求：${item.residence_permit_requirements || ''}`
      },
      {
        left: `毕业生类型：${getRecruitmentMethodNamesString(item.graduate_type_deal, additionalData.commonConfigData.graduateTypes) || ''}`,
        right: `考录范围：${item.recruitment_scope || ''}`
      },
      {
        left: `考录对象：${item.recruitment_object || ''}`,
        right: `基层工作最低年限：${item.minimum_years_of_basework || ''}`
      },
      {
        left: `服务基层项目工作经历：${item.grassroots_project_experience || ''}`,
        right: `外语等级：${getRecruitmentMethodNamesString(item.foreign_language_requirements_deal, additionalData.commonConfigData.languageLevel) || ''}`
      },
      {
        left: `资格证书要求：${getDisplayedTreeStructureName(item.qualification_certificate_requirements_deal, additionalData.certificateList, certificateFieldMappings, certificateValueMappings, '/') || ''}`,
        right: `留学回国人员要求：${item.overseas_study_returnee_requirements || ''}`
      },
      {
        left: `非应届毕业生要求：${item.non_graduating_students_requirements || ''}`,
        right: `职称要求：${item.professional_title_requirements || ''}`
      },
      {
        left: `其它要求：${item.other_requirements || ''}`,
        right: `备注：${item.remarks || ''}`
      },
      {
        left: `工作年限：${getRecruitmentMethodString(item.workyears_deal, additionalData.commonConfigData.yearsOfExperience) || ''}`,
        right: `工作经历：${item.workyears || ''}`

      }
    ]
  }
}

export const getExamInformation = (item) => {
  return [
    {
      left: `考试类别：${item.exam_category || ''}`,
      right: `考试科目：${item.exam_subjects || ''}`
    },
    {
      left: `专业测试：${item.professional_test || ''}`,
      right: `面试人员比例：${item.interview_ratio || ''}`
    }
  ]
}

// ==============  以下方法是解析数据映射组装  ==============

// 用于在职位编辑页面，转换地区、专业相关数据，即将所给数据转换为对应代码 code 值，便于控件展示
export const handleDataMapping = (data) => {
  data.positionInformation.settlement_location_deal = mappingLocationDealList(data.positionInformation.settlement_location_deal)
  data.positionInformation.work_location_deal = mappingLocationDealList(data.positionInformation.work_location_deal)
  data.positionRequireInformation.household_registration_deal = mappingLocationDealList(data.positionRequireInformation.household_registration_deal)
  data.positionRequireInformation.hukou_deal = mappingLocationDealList(data.positionRequireInformation.hukou_deal)
  data.positionRequireInformation.source_area_deal = mappingLocationDealList(data.positionRequireInformation.source_area_deal)

  data.positionRequireInformation.undergraduate_major_requirements_deal = extractMajorCodes(data.positionRequireInformation.undergraduate_major_requirements_deal)
  data.positionRequireInformation.junior_college_major_requirements_deal = extractMajorCodes(data.positionRequireInformation.junior_college_major_requirements_deal)
  data.positionRequireInformation.graduate_major_requirements_deal = extractMajorCodes(data.positionRequireInformation.graduate_major_requirements_deal)

  // 学校层级
  data.positionRequireInformation.school_requirements_deal = processObj2Id(data.positionRequireInformation.school_requirements_deal)
  // 外语等级
  data.positionRequireInformation.foreign_language_requirements_deal = processObj2Id(data.positionRequireInformation.foreign_language_requirements_deal)
  // 资格证书要求
  data.positionRequireInformation.qualification_certificate_requirements_deal = getCertificateRequirements(data.positionRequireInformation.qualification_certificate_requirements_deal)
  return data
}

const processObj2Id = (data) => {
  const result = []
  if (Array.isArray(data)) {
    data.forEach(item => {
      if (item.level_deal) {
        result.push(item.level_deal)
      }
    })
    return result
  }
  return null
}

// 学校层级、外语等级id转obj数据映射
export const processSchoolTierCode2Obj = (ids) => {
  const result = []

  if (Array.isArray(ids)) {
    ids.forEach(item => {
      result.push({
        'level': '',
        'level_deal': item,
      })
    })
    return result
  }
  return null
}

// 资格证书
export const findCertificateObjectById = (ids) => {
  const result = []
  if (Array.isArray(ids)) {
    ids.forEach(item => {
      result.push({
        'level': '',
        'level_deal': item,
        'name': ''
      })
    })
    return result
  }
  return null
}

const getRecruitmentMethodNamesString = (data, list) => {
  // 用于存储匹配到的 name 属性
  const names = []
  // 遍历 data 数组
  for (let i = 0; i < data.length; i++) {
    // 使用 find 方法查找匹配项
    const matchedItem = list.find(item => item.id === data[i].level_deal)
    // 如果找到匹配项，将其 name 属性添加到 names 数组中
    if (matchedItem) {
      names.push(matchedItem.name)
    }
  }
  // 将 names 数组中的元素拼接成字符串
  return names.join('；')
}
// 招聘方式、招聘形式数据映射
const getRecruitmentMethodString = (data, list) => {
  // 使用 find 方法查找匹配项
  const matchedItem = list.find(item => {
    return item.id === data
  }
  )
  // 如果找到匹配项，返回其 name 属性，否则返回空字符串
  return matchedItem ? matchedItem.name : ''
}

// 资格证书数据获取
const getCertificateRequirements = (list) => {
  if (!Array.isArray(list)) return []

  const deal = list
    .map((item) => {
      return item.subject_deal || item.level_deal || item.name_deal
    })
    .filter(item => item)

  return deal
}
// 资格证书展示解包

// data 是 id 数组，通过比对 data 里面的 id，从 list 里面找到对应的值 name
const findDataInList = (data, list) => {
  const result = data.map(id => {
    const item = list.find(item => item.id === id)
    return item ? item.name : null
  }).filter(name => name)

  return result.join('；')
}

// 根据 item 和 item_deal 生成地区信息，这里只有一级，即省市区中的一级
const getPlaceName = (name, deal, areaList) => {
  if (isStringValid(name)) return name
  if (isStringValid(deal)) return getPlaceNameByCode(deal, areaList)
  return ''
}

// 根据地区 code 值，和标准地区树形结构 list，查找 code 对应的地区名
const getPlaceNameByCode = (code, list) => {
  // 不能用 forEach，卧槽特么的。。。。。
  for (const node of list) {
    if (node.code === code) {
      return node.name || ''
    }

    if (node.children && node.children.length > 0) {
      const childName = getPlaceNameByCode(code, node.children)
      // 如果在子节点中找到了匹配的 code，返回对应的名称
      if (childName) {
        return childName
      }
    }
  }
  // 没有找到匹配的 code，返回空字符串
  return ''
}

// 从地区数据里面，拿到地区码，规则为：优先取区码，然后市码，然后省码
const mappingLocationDealList = (locationDealList) => {
  return locationDealList.map(item => {
    return item.district_deal || item.city_deal || item.province_deal
  }).filter(item => item)
}

// 用于从给 list 中，提取出专业 id，然后把这些 id 跟标准专业数据比对，获取相应的专业名称，并生成所有专业名拼接的字符串
const transformMajorDataToNameList = (list, marjorList) => {
  const codes = extractMajorCodes(list)
  const result = []
  codes.forEach(item => {
    const name = findMajorNameByCode(item, marjorList)
    if (isStringValid(name)) result.push(name)
  })

  return result.join('；')
}

// 专业 id 数组转为专业模型数组
export const majorCodeToModelList = (list, majorList) => {
  const ls = []
  list.forEach((item) => {
    ls.push({
      major_id: item,
      majorName: findMajorNameByCode(item, majorList),
      major_deal: [],
    })
  })

  return ls
}

// 根据提供的已选 id 或者 code 值，动态生成树形结构的平铺展示
// fieldMappings 最终需要生成的结构模板
// valueMappings 需要和原始数据对应的字段对象
export const processCodeToTree = (codeList, dataList, fieldMappings, valueMappings, separator) => {
  const codeSet = new Set(codeList)
  const resultList = []

  // 根据字段对象 fieldMappings，构建一个需要生成的 defaultResult
  const defaultResult = Object.keys(fieldMappings).reduce((acc, key) => {
    const fieldValue = fieldMappings[key]
    acc[fieldValue] = ''
    return acc
  }, {})

  // valueMappings
  const { idKey, valueKey } = valueMappings

  // 生成 combinedField 的值
  const generateCombinedValue = (firstLevelNode, secondLevelNode, node) => {
    let combinedValue = ''
    if (firstLevelNode && firstLevelNode[valueKey]) {
      combinedValue += firstLevelNode[valueKey] || ''
    }
    if (secondLevelNode && secondLevelNode[valueKey]) {
      combinedValue += (separator + secondLevelNode[valueKey] || '')
    }
    if (node && node[valueKey]) {
      combinedValue += (separator + node[valueKey] || '')
    }
    return combinedValue
  }

  // 递归遍历节点
  const traverse = (node, firstLevelNode, secondLevelNode, depth) => {
    if (codeSet.has(node[idKey])) {
      const result = { ...defaultResult }
      const firstField = fieldMappings.firstLevel
      const firstDealField = fieldMappings.firstLevelDeal
      const secondField = fieldMappings.secondLevel
      const secondDealField = fieldMappings.secondLevelDeal
      const thirdField = fieldMappings.thirdLevel
      const thirdDealField = fieldMappings.thirdLevelDeal
      const combinedField = fieldMappings.combinedName

      switch (depth) {
        case 0: // 一级节点
          result[firstDealField] = node[idKey]
          result[firstField] = node[valueKey]
          result[combinedField] = generateCombinedValue(node, null, null)
          break
        case 1: // 二级节点
          result[secondDealField] = node[idKey]
          result[secondField] = node[valueKey]
          result[firstDealField] = firstLevelNode[idKey]
          result[firstField] = firstLevelNode[valueKey]
          result[combinedField] = generateCombinedValue(firstLevelNode, node, null)
          break
        case 2: // 三级节点
          result[thirdDealField] = node[idKey]
          result[thirdField] = node[valueKey]
          result[secondDealField] = secondLevelNode[idKey]
          result[secondField] = secondLevelNode[valueKey]
          result[firstDealField] = firstLevelNode[idKey]
          result[firstField] = firstLevelNode[valueKey]
          result[combinedField] = generateCombinedValue(firstLevelNode, secondLevelNode, node)
          break
        default:
          break
      }
      resultList.push(result)
    }
    // 处理子节点
    if (Array.isArray(node.children)) {
      node.children.forEach((child) => {
        let currentFirst = firstLevelNode
        let currentSecond = secondLevelNode
        if (depth === 0) { // 当前是第一级节点，子节点是二级节点
          currentFirst = { [idKey]: node[idKey], [valueKey]: node[valueKey] }
        } else if (depth === 1) { // 当前是第二级节点，子节点是三级节点
          currentSecond = { [idKey]: node[idKey], [valueKey]: node[valueKey] }
        }
        traverse(child, currentFirst, currentSecond, depth + 1)
      })
    }
  }

  // 遍历所有一级节点
  dataList.forEach((node) => {
    traverse(node, null, null, 0)
  })

  return resultList
}

const getDisplayedTreeStructureName = (deals, dataList, fieldMappings, valueMappings, separator) => {
  // 根据地区 code 值，和标准地区树形结构 list，查找 code 对应的地区名
  const getTreeNodeNameByCode = (code, list) => {
    // valueMappings
    const { idKey, valueKey } = valueMappings

    // 第一级 code
    const foundNode = list.find(node => node[idKey] === code)
    if (foundNode) {
      return foundNode[valueKey] || ''
    }

    // 查找子节点
    let result = ''
    list.some((node) => {
      if (node.children && node.children.length > 0) {
        const childName = getTreeNodeNameByCode(code, node.children)
        if (childName) {
          result = childName
          return true
        }
      }
      return false
    })

    return result
  }

  const getTreeNodeName = (name, deal, areaList) => {
    if (isValidString(name)) return name
    if (isValidString(deal)) return getTreeNodeNameByCode(deal, areaList)
    return ''
  }

  // 所有数据都会在 deals 数组里面获取
  if (!Array.isArray(deals) || deals.length === 0) return ''

  const firstField = fieldMappings.firstLevel
  const firstDealField = fieldMappings.firstLevelDeal
  const secondField = fieldMappings.secondLevel
  const secondDealField = fieldMappings.secondLevelDeal
  const thirdField = fieldMappings.thirdLevel
  const thirdDealField = fieldMappings.thirdLevelDeal
  const combinedField = fieldMappings.combinedName

  const combinedString = deals.map((item) => {
    if (item[combinedField] && isValidString(item[combinedField])) {
      return item[combinedField]
    }

    return [getTreeNodeName(item[firstField], item[firstDealField], dataList, valueMappings), getTreeNodeName(item[secondField], item[secondDealField], dataList, valueMappings), getTreeNodeName(item[thirdField], item[thirdDealField], dataList, valueMappings)]
      .filter(nameItem => nameItem)
      .join(separator)
  }).join('，')

  return combinedString
}

// 根据区 code 溯源省市区关系，形成对应节点
export const processCertificateCode = (code, list) => {
  const codeSet = new Set(code)
  const resultList = []
  const defaultResult = {
    name: '',
    level: '',
    subject: '',
    name_deal: '',
    level_deal: '',
    subject_deal: '',
    certificate_name: ''
  }

  // 递归遍历节点
  const traverse = (node, parentName, parentLevel, depth) => {
    if (codeSet.has(node.id)) {
      const result = { ...defaultResult }
      switch (depth) {
        case 0: // 省节点
          result.name_deal = node.id
          result.name = node.name
          result.certificate_name = node.name
          break
        case 1: // 市节点
          result.level_deal = node.id
          result.level = node.name
          result.name_deal = parentName.id
          result.name = parentName.name
          result.certificate_name = `${parentName.name} - ${node.name}`
          break
        case 2: // 区节点
          result.subject_deal = node.id
          result.subject = node.name
          result.level_deal = parentLevel.id
          result.level = parentLevel.name
          result.name_deal = parentName.id
          result.name = parentName.name
          result.certificate_name = `${parentName.name} - ${parentLevel.name} - ${node.name}`
          break
        default:
          break
      }
      resultList.push(result)
    }
    // 处理子节点
    if (node.children) {
      node.children.forEach((child) => {
        let currentName = parentName
        let currentLevel = parentLevel
        if (depth === 0) { // 当前是省，子节点是市
          currentName = { name_deal: node.id, name: node.name }
        } else if (depth === 1) { // 当前是市，子节点是区
          currentLevel = { level_deal: node.id, name: node.name }
        }
        traverse(child, currentName, currentLevel, depth + 1)
      })
    }
  }

  // 遍历所有省节点
  list.forEach(certificateNode => traverse(certificateNode, null, null, 0))

  return resultList
}

// 根据返回的地区信息，拼接详细地址
const getLocationDetail = (list) => {
  if (Array.isArray(list)) {
    const locations = []
    list.forEach((item) => {
      const name = item.province + item.city + item.district
      if (isStringValid(name)) locations.push(name)
    })

    return locations.join('；')
  }

  return ''
}

// 根据返回的专业信息，获取专业 id 数组，先从外层 major_id 取值，然后从 major_deal 取值
const extractMajorCodes = (list) => {
  const result = []
  list.forEach((item) => {
    if (isStringValid(item.major_id)) {
      result.push(item.major_id)
    }
    if (item.major_deal && item.major_deal.length > 0) {
      item.major_deal.forEach((deal) => {
        if (isStringValid(deal.majorValue)) { result.push(deal.majorValue) }
      })
    }
  })

  return result
}

// 根据获取的专业 id，递归地从标准专业目录获取专业名称
export const findMajorNameByCode = (major_id, data) => {
  const search = (items) => {
    for (const item of items) {
      if (item.id === major_id) {
        if (isStringValid(item.major_name)) return item.major_name
      }

      if (item.children && item.children.length > 0) {
        const result = search(item.children)
        if (result) {
          return result
        }
      }
    }

    return null
  }

  return search(data)
}

// 校验是否非空字符串
const isStringValid = (string) => {
  return (string !== undefined) && (string !== null) && (string !== '')
}
const isValidString = (str) => {
  return typeof str === 'string' && str.trim() !== ''
}
