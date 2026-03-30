<template>
  <div>
    <el-form
      ref="articleForm"
      :model="articleData"
      label-width="150px"
      class="article-form"
      style="padding-bottom: 40px;"
    >
      <!-- 公告信息 -->
      <el-card class="form-card">
        <template #header>公告信息</template>
        <el-row>
          <el-col>
            <el-form-item label="公告标题">
              <el-input
                v-model="articleData.Announcemen.title"
                placeholder="请输入公告标题"
              />
            </el-form-item>
            <el-form-item label="公告链接">
              <el-input
                v-model="articleData.Announcemen.url"
                placeholder="请输入公告链接"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="考试年份">
              <el-select v-model="articleData.Announcemen.Examyear" placeholder="请选择考试年份">
                <el-option
                  v-for="year in years"
                  :key="year"
                  :label="year"
                  :value="year"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="发布日期">
              <el-date-picker
                v-model="articleData.Announcemen.releasedate"
                type="date"
                placeholder="选择日期"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <!-- 考试信息 -->
      <el-card v-if="articleData.Examination" class="form-card">
        <template #header>考试信息</template>
        <el-row>
          <el-col :span="12">
            <el-form-item label="报名时间">
              <el-input
                v-model="articleData.Examination.applicationTime_time"
                placeholder="请输入报名时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报名开始时间">
              <el-input
                v-model="articleData.Examination.applicationTime_start"
                placeholder="请输入报名开始时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报名结束时间">
              <el-input
                v-model="articleData.Examination.applicationTime_end"
                placeholder="请输入报名结束时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="报考网站">
              <el-input v-model="articleData.Examination.applicationWebsite" placeholder="请输入报考网站" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="资格审查时间">
              <el-input
                v-model="articleData.Examination.reviewTime_time"
                placeholder="请输入资格审查时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="缴费时间">
              <el-input
                v-model="articleData.Examination.paymentTime_time"
                placeholder="请输入缴费时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="缴费开始时间">
              <el-input
                v-model="articleData.Examination.paymentTime_start"
                placeholder="请输入缴费开始时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="缴费结束时间">
              <el-input
                v-model="articleData.Examination.paymentTime_end"
                placeholder="请输入缴费结束时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="准考证打印时间">
              <el-input
                v-model="articleData.Examination.ticketTime_time"
                placeholder="请输入准考证打印时间"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="笔试成绩查询时间">
              <el-input
                v-model="articleData.Examination.examscore_time"
                placeholder="请输入笔试成绩查询时间"
              />
            </el-form-item>
          </el-col>
          <el-col>
            <el-form-item label="笔试成绩计算说明">
              <el-input
                v-model="articleData.Examination.examscorecalculation_name"
                placeholder="请输入笔试成绩计算说明"
              />
            </el-form-item>
          </el-col>
          <el-col>
            <el-form-item label="综合成绩计算说明">
              <el-input
                v-model="articleData.Examination.examscorecalculation_name"
                placeholder="请输入综合成绩计算说明"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <!-- 笔试考试时间及相关考试科目 -->
      <el-card v-if="articleData.examtime" class="form-card">
        <template #header>笔试考试时间及相关考试科目</template>
        <el-row>
          <el-col>
            <el-form-item label="公共科目考试时间/考试名称">
              <el-input
                v-model="articleData.examtime.examtime_Public"
                placeholder="请输入公共科目考试时间/考试名称"
              />
            </el-form-item>
          </el-col>
          <el-col>
            <el-form-item label="特例考试时间/考试名称/职位名称">
              <el-input
                v-model="articleData.examtime.examtime_spec"
                placeholder="请输入特例考试时间/考试名称/职位名称"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <!-- 笔试考试的相关科目 -->
      <el-card class="form-card">
        <template #header>笔试考试的相关科目</template>
        <el-row>
          <el-col :span="12">
            <el-form-item label="公共科目">
              <el-input
                v-model="articleData.Writtensubject.Writtensubject_Publicsubject"
                placeholder="请输入公共科目"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="专业科目">
              <el-input
                v-model="articleData.Writtensubject.Writtensubject_Professionalsubject"
                placeholder="请输入专业科目"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="外语水平测试">
              <el-input
                v-model="articleData.Writtensubject.Writtensubject_LanguageTest"
                placeholder="请输入外语水平测试"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <!-- 限制报考的相关信息 -->
      <el-card v-if="articleData.Restrictionsapplication" class="form-card">
        <template #header>限制报考的相关信息</template>
        <el-row>
          <el-col>
            <el-form-item label="限制报考">
              <el-input
                v-model="articleData.Restrictionsapplication.Restrictionsapplication_name"
                placeholder="请输入限制报考条件"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <!-- 职位相关要求 -->
      <el-card v-if="articleData.positionRequireInformation" class="form-card">
        <template #header>职位相关要求</template>
        <el-row>
          <el-col>
            <el-form-item label="基层工作最低年限">
              <el-input
                v-model="articleData.positionRequireInformation.workExperience"
                placeholder="请输入基层工作最低年限"
              />
            </el-form-item>
            <el-form-item label="大专年龄要求">
              <el-input
                v-model="articleData.positionRequireInformation.junior_college_age_requirement"
                placeholder="请输入大专年龄要求"
              />
            </el-form-item>
            <el-form-item label="本科年龄要求">
              <el-input
                v-model="articleData.positionRequireInformation.undergraduate_age_requirement"
                placeholder="请输入本科年龄要求"
              />
            </el-form-item>
            <el-form-item label="硕士年龄要求">
              <el-input
                v-model="articleData.positionRequireInformation.master_age_requirement"
                placeholder="请输入硕士年龄要求"
              />
            </el-form-item>
            <el-form-item label="博士年龄要求">
              <el-input
                v-model="articleData.positionRequireInformation.doctorate_age_requirement"
                placeholder="请输入博士年龄要求"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>
      <!-- 职位相关信息 -->
      <el-card v-if="articleData.positionInformation" class="form-card">
        <template #header>职位相关信息</template>
        <el-row>
          <el-col :span="12">
            <el-form-item label="招聘形式" prop="positionInformation.recruitment_methods">
              <el-select
                v-model="articleData.positionInformation.recruitment_methods_deal"
                placeholder="请选择"
              >
                <el-option
                  v-for="item in commonConfigData.recruitmentMethod"
                  :key="item.id"
                  :label="item.name"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>
    </el-form>
    <div
      style="
        position: absolute;
        right: 0;
        bottom: 0;
        width: 100%;
        border-top: 1px solid #e9e9e9;
        padding: 10px 16px;
        background: #fff;
        text-align: right;
        box-sizing: border-box;
      "
    >
      <span class="button-container">
        <el-button @click="dismissUpdateEditor(articleForm)">取消</el-button>
        <el-button type="primary" @click="submitArticleDataUpdate(articleForm, articleData)">保存</el-button>
      </span>
    </div>
  </div>
</template>

<script setup>
import { ref, defineProps, defineEmits } from 'vue'

// eslint-disable-next-line vue/prop-name-casing, vue/require-prop-types
const propsData = defineProps(['parsed-data', 'common-config-data'])

// 定义默认的 articleData 结构
const defaultArticleData = {
  Announcemen: {
    title: '',
    url: '',
    Examyear: '',
    releasedate: ''
  },
  Examination: {
    applicationTime_time: '',
    applicationTime_start: '',
    applicationTime_end: '',
    applicationWebsite: '',
    reviewTime_time: '',
    paymentTime_time: '',
    paymentTime_start: '',
    paymentTime_end: '',
    ticketTime_time: '',
    examscore_time: '',
    examscorecalculation_name: ''
  },
  examtime: {
    examtime_Public: '',
    examtime_spec: ''
  },
  Writtensubject: {
    Writtensubject_Publicsubject: '',
    Writtensubject_Professionalsubject: '',
    Writtensubject_LanguageTest: ''
  },
  Restrictionsapplication: {
    Restrictionsapplication_name: ''
  },
  positionInformation: {
    recruitment_methods_deal: '',
    recruitment_methods: ''
  },
  positionRequireInformation: {
    workExperience: '',
    junior_college_age_requirement: '',
    undergraduate_age_requirement: '',
    master_age_requirement: '',
    doctorate_age_requirement: ''
  }
}

// 合并默认数据和传入的数据
const articleData = ref({ ...defaultArticleData, ...propsData.parsedData })
const commonConfigData = propsData.commonConfigData

const articleForm = ref({})

const emits = defineEmits(['submitArticleDataUpdate', 'dismissUpdateEditor'])

// 生成最近 5 年的年份数组
const currentYear = new Date().getFullYear()
const years = Array.from({ length: 5 }, (_, i) => `${currentYear + 1 - i}年`)

// 文章（公告）、职位数据编辑更新
// type: 1: 公告 2: 职位 3: 公告+职位
const submitArticleDataUpdate = async(refForm, data) => {
  refForm.validate(async(valid) => {
    if (valid) {
      emits('submitArticleDataUpdate', refForm, data)
    }
  })
}

// 取消文章（公告）编辑
const dismissUpdateEditor = (refForm) => {
  emits('dismissUpdateEditor', refForm)
}
</script>

<style scoped>
.article-form {
  width: 100%;
  margin: 0 auto;
}

.form-card {
  margin-bottom: 20px;
}

.button-container {
  margin-top: 10px;
  margin-right: 20px;
  display: flex;
  justify-content: flex-end;
}

::v-deep .el-form-item__label {
  display:flex;
  align-items: center;
  line-height: 1.5; /* 调整行高 */
  letter-spacing: 0px; /* 调整字间距 */
}
</style>
