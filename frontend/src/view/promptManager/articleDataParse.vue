<template>
  <div>
    <el-table
      :data="dataList"
      :show-header="false"
      style="width: 100%"
      border
    >
      <el-table-column>
        <template #default="{ row, $index }">
          <!-- vertical -->
          <div class="vertical-container">
            <!-- 公告解析 type = 1 -->
            <div v-if="promptType === 1">
              <!-- 公告原始数据部分 -->
              <div class="field-group">
                <div class="title">【ID {{ row.announcement_id }} 公告 {{ $index + 1 }}】解析内容</div>
                <div class="info">{{ row.original_analysis_content }}</div>
              </div>

              <!-- 公告解析数据部分 -->
              <div class="field-group">
                <div class="title">【ID {{ row.announcement_id }} 公告 {{ $index + 1 }}】解析结果</div>
                <div class="subtitle">公告信息</div>
                <div class="info">
                  {{
                    `公告标题：${(row.analysis_content.Announcemen?.title || '')}
                     公告链接：${(row.analysis_content.Announcemen?.url || '')}
                     考试年份：${(row.analysis_content.Announcemen?.Examyear || '')}
                     发布日期：${(row.analysis_content.Announcemen?.releasedate || '')}`
                  }}
                </div>
                <ContentSection
                  title="考试信息"
                  :data="dataCombine.getExamination(row.analysis_content)"
                />
                <ContentSection
                  title="笔试考试时间及相关考试科目"
                  :data="dataCombine.getExamTime(row.analysis_content)"
                />
                <ContentSection
                  title="笔试考试的相关科目"
                  :data="dataCombine.getWrittenSubject(row.analysis_content)"
                />
                <div class="subtitle">限制报考的相关信息</div>
                <div class="info">
                  {{
                    `限制报考：${(row.analysis_content.Restrictionsapplication?.Restrictionsapplication_name || '')}`
                  }}
                </div>
                <ContentSection
                  title="职位相关要求"
                  :data="dataCombine.articlePositionRequire(row.analysis_content.positionRequireInformation)"
                />
                <ContentSection
                  title="职位相关信息"
                  :data="dataCombine.articlePositionInformation(row.analysis_content.positionInformation, additionalData)"
                />
              </div>
            </div>

            <!-- 职位解析 type = 2 -->
            <div v-else>
              <!-- 职位原始数据部分 -->
              <div class="field-group">
                <div class="title">【ID {{ row.origin_data.positionInformation.announcement_id }} 职位 {{ $index + 1 }}】解析内容</div>
                <ContentSection
                  title="地区相关信息"
                  :data="dataCombine.getDistrictInformation(row.origin_data.districtInformation, areaList)"
                />
                <ContentSection
                  title="上级主管单位信息"
                  :data="dataCombine.getUnitUpInformation(row.origin_data.unitUpInformation)"
                />
                <ContentSection
                  title="用人部门单位信息"
                  :data="dataCombine.getUnitInformation(row.origin_data.unitInformation)"
                />
                <ContentSection
                  title="用人部门/科室信息"
                  :data="dataCombine.getUnitDepInformation(row.origin_data.unitDepInformation)"
                />
                <ContentSection
                  title="职位相关信息"
                  :data="dataCombine.getPositionInformation(row.origin_data.positionInformation, false)"
                />
                <ContentSection
                  title="报考要求"
                  :data="dataCombine.getPositionRequirement(row.origin_data.positionRequireInformation, false, additionalData)"
                />
                <ContentSection
                  title="考试信息"
                  :data="dataCombine.getExamInformation(row.origin_data.examInformation)"
                />
                <div class="subtitle">未匹配字段</div>
                <div class="info">{{ row.origin_data.not_match_field || '' }}</div>
              </div>

              <!-- 职位解析数据部分 -->
              <div class="field-group">
                <div class="title">【ID {{ row.phase_data.positionInformation.announcement_id }} 职位 {{ $index + 1 }}】解析结果</div>
                <ContentSection
                  title="地区相关信息"
                  :data="dataCombine.getDistrictInformation(row.phase_data.districtInformation, areaList)"
                />
                <ContentSection
                  title="上级主管单位信息"
                  :data="dataCombine.getUnitUpInformation(row.phase_data.unitUpInformation)"
                />
                <ContentSection
                  title="用人部门单位信息"
                  :data="dataCombine.getUnitInformation(row.phase_data.unitInformation)"
                />
                <ContentSection
                  title="用人部门/科室信息"
                  :data="dataCombine.getUnitDepInformation(row.phase_data.unitDepInformation)"
                />
                <ContentSection
                  title="职位相关信息"
                  :data="dataCombine.getPositionInformation(row.phase_data.positionInformation, true)"
                />
                <ContentSection
                  title="报考要求"
                  :data="dataCombine.getPositionRequirement(row.phase_data.positionRequireInformation, true, additionalData)"
                />
                <ContentSection
                  title="考试信息"
                  :data="dataCombine.getExamInformation(row.phase_data.examInformation)"
                />
              </div>
            </div>

            <div class="action-container">
              <el-button
                type="primary"
                size="small"
                :disabled="Number(route.query.dbStatus) !== 1"
                @click="handleEdit(row)"
              >
                编  辑
              </el-button>
            </div>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <div class="list-footer">
      <div class="pages">
        <el-pagination
          background
          small
          layout="total, sizes, prev, pager, next, jumper"
          :current-page="page"
          :total="total"
          @current-change="handlePageChanged"
          @size-change="handleSizeChanged"
        />
      </div>
    </div>

    <div style="width: 80%">

      <!-- 文章解析弹框 -->
      <el-drawer
        v-if="isEditArticleVisible"
        v-model="isEditArticleVisible"
        title="编辑公告解析数据"
        size="80%"
        :close-on-click-modal="false"
      >
        <ArticleEditor
          :parsed-data="parsedData"
          :common-config-data="commonConfigData"
          @submitArticleDataUpdate="submitArticleDataUpdate"
          @dismissUpdateEditor="dismissUpdateEditor"
        />
      </el-drawer>

      <!-- 职位解析弹框 -->
      <el-drawer
        v-if="isEditJobVisible"
        v-model="isEditJobVisible"
        title="编辑职位解析数据"
        :close-on-click-modal="false"
        size="80%"
      >
        <JobEditor
          :parsed-data="parsedData"
          :exam-type-list="examTypeList"
          :area-list="areaList"
          :majors-data="majorsData"
          :common-config-data="commonConfigData"
          :certificate-list="certificateList"
          @submitJobDataUpdate="submitJobDataUpdate"
          @dismissUpdateEditor="dismissUpdateEditor"
        />
      </el-drawer>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { fetchContentParsedData, updateAIGCContent, postExamTypeList, postMajorsData, getCommonConfigData, getRegionData, getCertificateList } from '../../api/prompt'
import * as dataCombine from '@/utils/dataParsedCombine.js'

// 内容组件（两列）
import ContentSection from '@/components/prompt/parsedContentSection.vue'
// 职位编辑
import JobEditor from '@/components/prompt/jobDataParse.vue'
// 公告编辑
import ArticleEditor from '@/components/prompt/articleParsedDataEditor.vue'

const route = useRoute()

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const promptID = ref(Number(route.query.id))
const promptType = ref(0)
const isEditArticleVisible = ref(false)
const isEditJobVisible = ref(false)

// 当前文章或者职位的 id
const currentUpdateID = ref(0)

// data list
const dataList = ref([])

const parsedData = ref({})

// 考试类型
const examTypeList = ref([])
// 地区数据
const areaList = ref([])
// 专业数据
const majorsData = ref({
  dzMajorsList: [],
  bkMajorsList: [],
  yjsMajorsList: []
})
// 通用配置数据
const commonConfigData = ref({})
// 资格证书数据
const certificateList = ref([])

// 辅助数据集合
const additionalData = ref({
  majorsData: majorsData,
  commonConfigData: commonConfigData,
  certificateList: certificateList
})

/**
 * 获取考试类型
 */
const getExamTypeList = async() => {
  const examTypes = await postExamTypeList()
  if (examTypes.code === 0) {
    examTypeList.value = examTypes.data.list === null ? [] : examTypes.data.list
  }
}

// 获取专业
const getAllMajorData = async() => {
  try {
    // 定义请求配置数组
    const requests = [
      { education_level: 2, key: 'dzMajorsList' },
      { education_level: 3, key: 'bkMajorsList' },
      { education_level: 5, key: 'yjsMajorsList' }
    ]

    // 并发执行所有请求
    const results = await Promise.all(
      requests.map(({ education_level, key }) =>
        postMajorsData({ education_level, return_tree: 1, return_string: ['id'] })
          .then(res => ({ key, data: res.code === 0 ? res.data : null }))
          .catch(() => ({ key, data: null })) // 错误处理
      )
    )

    // 结构化存储结果
    results.forEach(({ key, data }) => {
      if (data) {
        majorsData.value[key] = data
      }
    })
  } catch (error) {
    console.error('专业数据请求失败:', error)
  }
}

// 获取地区
const getRegionTreeData = async() => {
  const requestData = { return_tree: 1 }
  const regionTreeData = await getRegionData(requestData)
  if (regionTreeData.code === 0) {
    areaList.value = regionTreeData.data
  }
}

// 获取通用配置数据
const getCommonConfigInfo = async() => {
  const commonConfigInfo = await getCommonConfigData()
  if (commonConfigInfo.code === 0) {
    commonConfigData.value = commonConfigInfo.data
  }
}

const getParsedData = async() => {
  if (promptID.value === null) {
    ElMessage({ message: '数据获取失败：prompt id 缺失！' })
    return
  }

  try {
    const response = await fetchContentParsedData({ page: page.value, page_size: pageSize.value, prompt_id: promptID.value })
    total.value = response.data.total
    promptType.value = response.data.type

    // final data
    dataList.value = response.data.list
  } catch (error) {
    ElMessage({ message: '数据获取失败：' + error.message, type: 'error' })
  }
}

// 获取资格证书
const fetchCertificateList = async() => {
  const requestData = { return_string: 1, return_tree: 1 }
  const response = await getCertificateList(requestData)
  if (response.code === 0) {
    certificateList.value = response.data
  }
}

onMounted(() => {
  getAllMajorData()
  getRegionTreeData()
  getCommonConfigInfo()
  getExamTypeList()
  fetchCertificateList()

  getParsedData()
})

// pager
const handlePageChanged = (value) => {
  page.value = value
  getParsedData()
}

const handleSizeChanged = (value) => {
  pageSize.value = value
  getParsedData()
}

// edit
const handleEdit = (row) => {
  if (promptType.value === 1) {
    currentUpdateID.value = row.announcement_id
    parsedData.value = row.analysis_content
    isEditArticleVisible.value = true
  } else {
    currentUpdateID.value = row.phase_data.positionInformation.id
    parsedData.value = row.phase_data
    isEditJobVisible.value = true
  }
}

// 文章公告数据
const submitArticleDataUpdate = (form, editData) => {
  const data = {
    id: currentUpdateID.value,
    type: 1,
    analysis_content: JSON.stringify(editData)
  }
  submitParsedDataUpdate(form, data)
}

// 职位数据编辑
const submitJobDataUpdate = async(form, jobData) => {
  const data = {
    id: currentUpdateID.value,
    type: 2,
    phase_data: JSON.stringify(jobData)
  }
  submitParsedDataUpdate(form, data)
}

const dismissUpdateEditor = (form) => {
  form.resetFields()
  isEditArticleVisible.value = false
  isEditJobVisible.value = false
}

const submitParsedDataUpdate = async(form, data) => {
  try {
    const result = await updateAIGCContent(data)
    if (result.code === 0) {
      ElMessage({ message: '提交成功！', type: 'success' })
      dismissUpdateEditor(form)
      getParsedData()
    } else {
      ElMessage({ message: '提交失败：' + result.message, type: 'error' })
    }
  } catch (error) {
    ElMessage({ message: '提交失败：' + error.message, type: 'error' })
  }
}
</script>

<style scoped>
/* 垂直布局容器 */
.vertical-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}

/* 字段组样式 */
.field-group {
  display: grid;
  gap: 8px;
  padding-bottom: 5px;
}

/* 最后一组去除下边框 */
.field-group:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.title {
  font-size: 16px;
  font-weight: 700;
  color: #000000;
  line-height: 1.5;
}

.subtitle {
  font-size: 14px;
  font-weight: 700;
  color: #303133;
  line-height: 1.6;
}

.content {
  width: 100%;
  font-size: 14px;
  color: #303133;
  line-height: 1.0;
  white-space: pre-wrap;
}

.info {
  font-size: 14px;
  color: #303133;
  line-height: 1.6;
  white-space: pre-line;
}

.row {
  display: flex;
  margin-bottom: 8px; /* 行间距 */
}

.action-container {
  margin-top: 10px;
  margin-right: 20px;
  display: flex;
  justify-content: flex-end;
}

.list-footer {
  display: flex;
  background-color: #fff;
}

.pages {
  margin-left: auto;
  margin-right: 37px;
}

.button-container {
  margin-top: 10px;
  margin-right: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 使用深度选择器修改标题颜色 */
::v-deep .el-drawer__title {
  color: black;
}
</style>
