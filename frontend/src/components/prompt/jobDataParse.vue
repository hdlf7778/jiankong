<template>
  <div>
    <el-form
      ref="editFormRef"
      :model="formData"
      label-width="130px"
      layout="inline"
      :rules="rules"
      style="padding-bottom: 40px;"
    >
      <el-divider orientation="left">地区相关信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="所属省份" prop="districtInformation.province_deal">
            <el-tree-select
              v-model="formData.districtInformation.province_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="所属市（州）" prop="districtInformation.city_deal">
            <el-tree-select
              v-model="formData.districtInformation.city_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :filter-node-method="customFilter"
              placeholder="请选择"
              :check-strictly="true"
              clearable
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="所属区（县）" prop="districtInformation.county_deal">
            <el-tree-select
              v-model="formData.districtInformation.county_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :check-strictly="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">上级主管单位信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item label="主管单位" prop="unitUpInformation.competent_unit">
            <el-input v-model="formData.unitUpInformation.competent_unit" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">用人部门单位信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item label="单位名称" prop="unitInformation.unit_name">
            <el-input v-model="formData.unitInformation.unit_name" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">用人部门/科室信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item label="部门名称" prop="unitDepInformation.dep_name">
            <el-input v-model="formData.unitDepInformation.dep_name" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">职位相关信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="职位名称" prop="positionInformation.ps_name">
            <el-input v-model="formData.positionInformation.ps_name" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="职位分类" prop="positionInformation.ps_cat">
            <el-input v-model="formData.positionInformation.ps_cat" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="职位代码" prop="positionInformation.ps_code">
            <el-input v-model="formData.positionInformation.ps_code" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="职位简介" prop="positionInformation.ps_brief">
            <el-input v-model="formData.positionInformation.ps_brief" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="工作地点" prop="positionInformation.work_location_deal">
            <el-tree-select
              v-model="formData.positionInformation.work_location_deal"
              filterable
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="落户地点" prop="positionInformation.settlement_location_deal">
            <el-tree-select
              v-model="formData.positionInformation.settlement_location_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="招考人数" prop="positionInformation.recruitment_number">
            <el-input v-model="formData.positionInformation.recruitment_number" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="学段" prop="positionInformation.education_stage">
            <el-input v-model="formData.positionInformation.education_stage" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="学科" prop="positionInformation.ps_subject">
            <el-input v-model="formData.positionInformation.ps_subject" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="薪资待遇" prop="positionInformation.salary_benefits">
            <el-input v-model="formData.positionInformation.salary_benefits" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">报考要求</el-divider>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="性别要求" prop="positionRequireInformation.sex_requirement_deal">
            <el-select
              v-model="formData.positionRequireInformation.sex_requirement_deal"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.genders"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="本科年龄要求" prop="positionRequireInformation.undergraduate_age_requirement">
            <el-input v-model="formData.positionRequireInformation.undergraduate_age_requirement" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="大专年龄要求" prop="positionRequireInformation.junior_college_age_requirement">
            <el-input
              v-model="formData.positionRequireInformation.junior_college_age_requirement"
              placeholder="请输入"
            />
          </el-form-item>
          <el-form-item label="硕士年龄要求" prop="positionRequireInformation.master_age_requirement">
            <el-input v-model="formData.positionRequireInformation.master_age_requirement" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="博士年龄要求" prop="positionRequireInformation.doctorate_age_requirement">
            <el-input v-model="formData.positionRequireInformation.doctorate_age_requirement" placeholder="请输入" />
          </el-form-item>
          <el-form-item label="学历要求" prop="positionRequireInformation.education_level_requirement_deal">
            <el-select
              v-model="formData.positionRequireInformation.education_level_requirement_deal"
              :multiple="true"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.educations"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="学位要求" prop="positionRequireInformation.degree_requirement">
            <el-input v-model="formData.positionRequireInformation.degree_requirement" placeholder="请输入" />
          </el-form-item>
          <el-form-item label="学校层级" prop="positionRequireInformation.school_requirements_deal">
            <el-select
              v-model="formData.positionRequireInformation.school_requirements_deal"
              placeholder="请选择"
              :multiple="true"
              clearable
            >
              <el-option
                v-for="item in commonConfigData.schoolTier"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="学历性质要求" prop="positionRequireInformation.education_nature_requirement_deal">
            <el-select
              v-model="formData.positionRequireInformation.education_nature_requirement_deal"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.educationType"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="大专专业要求" prop="positionRequireInformation.junior_college_major_requirements_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.junior_college_major_requirements_deal"
              filterable
              :props="majorTreeProps"
              :data="dzMajorsList"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="本科专业要求" prop="positionRequireInformation.undergraduate_major_requirements_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.undergraduate_major_requirements_deal"
              filterable
              :props="majorTreeProps"
              :data="bkMajorsList"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="研究生专业要求" prop="positionRequireInformation.graduate_major_requirements_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.graduate_major_requirements_deal"
              filterable
              :props="majorTreeProps"
              :data="yjsMajorsList"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item
            label="是否允许以学位证所列专业报考"
            prop="positionRequireInformation.allow_degree_major_application"
          >
            <el-input
              v-model="formData.positionRequireInformation.allow_degree_major_application"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="民族要求" prop="positionRequireInformation.ethnicity_requirement_deal">
            <el-select
              v-model="formData.positionRequireInformation.ethnicity_requirement_deal"
              :multiple="true"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.ethnicities"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="政治面貌" prop="positionRequireInformation.political_status_deal">
            <el-select
              v-model="formData.positionRequireInformation.political_status_deal"
              :multiple="true"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.politicalAffiliations"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="户籍" prop="positionRequireInformation.household_registration_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.household_registration_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="户口" prop="positionRequireInformation.hukou_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.hukou_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="生源地" prop="positionRequireInformation.source_area_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.source_area_deal"
              :props="locationTreeProps"
              :data="treeAreaData"
              :check-strictly="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :multiple="true"
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="居住证要求" prop="positionRequireInformation.residence_permit_requirements">
            <el-input v-model="formData.positionRequireInformation.residence_permit_requirements" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="毕业生类型" prop="positionRequireInformation.graduate_type_deal">
            <el-select
              v-model="formData.positionRequireInformation.graduate_type_deal"
              :multiple="true"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.graduateTypes"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="招考范围" prop="positionRequireInformation.recruitment_scope">
            <el-input v-model="formData.positionRequireInformation.recruitment_scope" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="招录对象" prop="positionRequireInformation.recruitment_object">
            <el-input v-model="formData.positionRequireInformation.recruitment_object" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="基层工作最低年限" prop="positionRequireInformation.minimum_years_of_basework">
            <el-input v-model="formData.positionRequireInformation.minimum_years_of_basework" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="服务基层项目工作经历" prop="positionRequireInformation.grassroots_project_experience">
            <el-input v-model="formData.positionRequireInformation.grassroots_project_experience" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="外语等级" prop="positionRequireInformation.foreign_language_requirements_deal">
            <el-select
              v-model="formData.positionRequireInformation.foreign_language_requirements_deal"
              placeholder="请选择"
              :multiple="true"
              clearable
            >
              <el-option
                v-for="item in commonConfigData.languageLevel"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="资格证书要求" prop="positionRequireInformation.qualification_certificate_requirements_deal">
            <el-tree-select
              v-model="formData.positionRequireInformation.qualification_certificate_requirements_deal"
              :props="certificateTreeProps"
              :data="certificateList"
              :check-strictly="true"
              :multiple="true"
              :filter-node-method="customFilter"
              placeholder="请选择"
              clearable
              :default-expand-all="false"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="留学回国人员要求" prop="positionRequireInformation.overseas_study_returnee_requirements">
            <el-input
              v-model="formData.positionRequireInformation.overseas_study_returnee_requirements"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="非应届毕业生要求" prop="positionRequireInformation.non_graduating_students_requirements">
            <el-input
              v-model="formData.positionRequireInformation.non_graduating_students_requirements"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
        <!-- <el-col :span="12">
          <el-form-item label="招聘形式" prop="positionRequireInformation.recruitmentMethod">
            <el-select
              v-model="formData.positionRequireInformation.recruitmentMethod_deal"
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
        </el-col> -->
        <el-col :span="12">
          <el-form-item label="工作年限" prop="positionRequireInformation.workyears_deal">
            <el-select
              v-model="formData.positionRequireInformation.workyears_deal"
              placeholder="请选择"
            >
              <el-option
                v-for="item in commonConfigData.yearsOfExperience"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item
            class="input_text_area"
            label="职称要求"
            prop="positionRequireInformation.professional_title_requirements"
          >
            <el-input
              v-model="formData.positionRequireInformation.professional_title_requirements"
              type="textarea"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item label="其他要求" prop="positionRequireInformation.other_requirements">
            <el-input
              v-model="formData.positionRequireInformation.other_requirements"
              class="input_text_area"
              type="textarea"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="8">
        <el-col :span="24">
          <el-form-item label="备注" prop="positionRequireInformation.remarks">
            <el-input
              v-model="formData.positionRequireInformation.remarks"
              class="input_text_area"
              type="textarea"
              placeholder="请输入"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
      <el-divider orientation="left">考试信息</el-divider>
      <el-row :gutter="8">
        <el-col :span="12">
          <el-form-item label="考试类别" prop="examInformation.exam_category">
            <el-input v-model="formData.examInformation.exam_category" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="考试科目" prop="examInformation.exam_subjects">
            <el-input v-model="formData.examInformation.exam_subjects" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="专业测试" prop="examInformation.professional_test">
            <el-input v-model="formData.examInformation.professional_test" placeholder="请输入" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="面试人员比例" prop="examInformation.interview_ratio">
            <el-input v-model="formData.examInformation.interview_ratio" placeholder="请输入" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-divider />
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
        z-index: 10;
      "
    >
      <span class="button-container">
        <el-button @click="dismissUpdateEditor(editFormRef)">取消</el-button>
        <el-button type="primary" @click="submitJobDataUpdate(editFormRef, formData)">保存</el-button>
      </span>
    </div>
  </div>
</template>

<script setup>
import { ref, defineProps, defineEmits } from 'vue'
import { areaTreeDataMapings, certificateTreeDataMapings } from '@/utils/constant.js'
import { handleDataMapping, majorCodeToModelList, processSchoolTierCode2Obj, processCodeToTree } from '@/utils/dataParsedCombine.js'

// eslint-disable-next-line vue/prop-name-casing, vue/require-prop-types
const propsData = defineProps(['parsed-data', 'exam-type-list', 'area-list', 'majors-data', 'common-config-data', 'certificate-list'])
const sourceFormData = ref(handleDataMapping(JSON.parse(JSON.stringify(propsData.parsedData))))
const defaultFormData = {
  districtInformation: {
    province_deal: '',
    city_deal: '',
    county_deal: ''
  },
  unitUpInformation: {
    competent_unit: ''
  },
  unitInformation: {
    unit_name: ''
  },
  unitDepInformation: {
    dep_name: ''
  },
  positionInformation: {
    ps_name: '',
    ps_cat: '',
    ps_code: '',
    ps_brief: '',
    work_location_deal: [],
    settlement_location_deal: [],
    recruitment_number: '',
    recruitment_methods: '',
    education_stage: '',
    ps_subject: '',
    salary_benefits: ''
  },
  positionRequireInformation: {
    sex_requirement_deal: '',
    undergraduate_age_requirement: '',
    junior_college_age_requirement: '',
    master_age_requirement: '',
    doctorate_age_requirement: '',
    education_level_requirement_deal: [],
    degree_requirement: '',
    school_requirements: '', // 学校层级
    school_requirements_deal: [],
    education_nature_requirement: '', // 学历性质要求
    education_nature_requirement_deal: '',
    junior_college_major_requirements_deal: [],
    undergraduate_major_requirements_deal: [],
    graduate_major_requirements_deal: [],
    allow_degree_major_application: '',
    ethnicity_requirement_deal: [],
    political_status_deal: [],
    household_registration_deal: [],
    hukou_deal: [],
    source_area_deal: [],
    residence_permit_requirements: '',
    graduate_type_deal: [],
    recruitment_scope: '',
    recruitment_object: '',
    minimum_years_of_basework: '',
    grassroots_project_experience: '',
    foreign_language_requirements: '', // 外语等级
    foreign_language_requirements_deal: [],
    qualification_certificate_requirements: '', // 资格证书要求
    qualification_certificate_requirements_deal: [],
    overseas_study_returnee_requirements: '',
    non_graduating_students_requirements: '',
    professional_title_requirements: '',
    other_requirements: '',
    remarks: ''
  },
  examInformation: {
    exam_category: '',
    exam_subjects: '',
    professional_test: '',
    interview_ratio: ''
  }
}

// 合并默认数据和传入的数据
const formData = ref({ ...defaultFormData, ...sourceFormData.value })
// const formData = sourceFormData

const treeAreaData = propsData.areaList
const dzMajorsList = propsData.majorsData.dzMajorsList
const bkMajorsList = propsData.majorsData.bkMajorsList
const yjsMajorsList = propsData.majorsData.yjsMajorsList
const commonConfigData = propsData.commonConfigData
const certificateList = propsData.certificateList

const editFormRef = ref({})

const emits = defineEmits(['submitJobDataUpdate', 'dismissUpdateEditor'])

const customFilter = (inputValue, node) => {
  // 检查 inputValue 是否为 undefined 或 null
  const formattedInputValue = inputValue ? inputValue.toLowerCase() : ''
  // 检查 node.label 是否为 undefined 或 null
  const formattedNodeLabel = node.label ? node.label.toLowerCase() : ''

  return formattedNodeLabel.includes(formattedInputValue)
}

const locationTreeProps = {
  label: 'name',
  value: 'code',
  children: 'children',
}

const certificateTreeProps = {
  label: 'name',
  value: 'id',
  children: 'children',
}

const majorTreeProps = {
  label: 'major_name',
  value: 'id',
  children: 'children',
}

const dismissUpdateEditor = (refForm) => {
  emits('dismissUpdateEditor', refForm)
}

const { areaFieldMappings, areaValueMappings } = areaTreeDataMapings
const { certificateFieldMappings, certificateValueMappings } = certificateTreeDataMapings

const submitJobDataUpdate = async(refForm, data) => {
  refForm.validate(async(valid) => {
    if (valid) {
      // 工作地点
      if (data.positionInformation.work_location_deal.length > 0) {
        const objs = processCodeToTree(
          data.positionInformation.work_location_deal,
          treeAreaData,
          areaFieldMappings,
          areaValueMappings,
          '')
        data.positionInformation.work_location_deal = objs
      }
      // 落户地点
      if (data.positionInformation.settlement_location_deal.length > 0) {
        const objs = processCodeToTree(
          data.positionInformation.settlement_location_deal,
          treeAreaData,
          areaFieldMappings,
          areaValueMappings,
          '')
        data.positionInformation.settlement_location_deal = objs
      }
      // 大专专业
      if (data.positionRequireInformation.undergraduate_major_requirements_deal.length > 0) {
        data.positionRequireInformation.undergraduate_major_requirements_deal = majorCodeToModelList(data.positionRequireInformation.undergraduate_major_requirements_deal, dzMajorsList)
      }
      // 本科专业
      if (data.positionRequireInformation.junior_college_major_requirements_deal.length > 0) {
        data.positionRequireInformation.junior_college_major_requirements_deal = majorCodeToModelList(data.positionRequireInformation.junior_college_major_requirements_deal, bkMajorsList)
      }
      // 研究生专业
      if (data.positionRequireInformation.graduate_major_requirements_deal.length > 0) {
        data.positionRequireInformation.graduate_major_requirements_deal = majorCodeToModelList(data.positionRequireInformation.graduate_major_requirements_deal, yjsMajorsList)
      }
      // 户籍
      if (data.positionRequireInformation.household_registration_deal.length > 0) {
        const objs = processCodeToTree(
          data.positionRequireInformation.household_registration_deal,
          treeAreaData,
          areaFieldMappings,
          areaValueMappings,
          '')
        data.positionRequireInformation.household_registration_deal = objs
      }
      // 户口
      if (data.positionRequireInformation.hukou_deal.length > 0) {
        const objs = processCodeToTree(
          data.positionRequireInformation.hukou_deal,
          treeAreaData,
          areaFieldMappings,
          areaValueMappings,
          '')
        data.positionRequireInformation.hukou_deal = objs
      }
      // 生源地
      if (data.positionRequireInformation.source_area_deal.length > 0) {
        const objs = processCodeToTree(
          data.positionRequireInformation.source_area_deal,
          treeAreaData,
          areaFieldMappings,
          areaValueMappings,
          '')
        data.positionRequireInformation.source_area_deal = objs
      }
      // 学校层级
      if (data.positionRequireInformation.school_requirements_deal) {
        const objs = processSchoolTierCode2Obj(data.positionRequireInformation.school_requirements_deal, commonConfigData.schoolTier)
        data.positionRequireInformation.school_requirements_deal = objs
      }

      // fieldsValue.phase_data.positionRequireInformation.qualification_certificate_requirements_deal = processCodeToTree(fieldsValue.phase_data.positionRequireInformation.qualification_certificate_requirements_deal, dataList.certificateList, fieldMappings, valueMappings);
      if (data.positionRequireInformation.qualification_certificate_requirements_deal.length > 0) {
        const objs = processCodeToTree(data.positionRequireInformation.qualification_certificate_requirements_deal, certificateList, certificateFieldMappings, certificateValueMappings, '/')
        console.log('资格证书要求', objs)
        data.positionRequireInformation.qualification_certificate_requirements_deal = objs
      }
      // 外语等级
      if (data.positionRequireInformation.foreign_language_requirements_deal) {
        const objs = processSchoolTierCode2Obj(data.positionRequireInformation.foreign_language_requirements_deal, commonConfigData.languageLevel)
        data.positionRequireInformation.foreign_language_requirements_deal = objs
      }
      emits('submitJobDataUpdate', refForm, data)
    }
  })
}
const rules = {
  'positionInformation.ps_name': [
    { required: true, message: '职位名称为必填项', trigger: 'blur' },
  ],
}
</script>

<style scoped>
::v-deep .el-form-item__label {
  display: flex;
  align-items: center;
  line-height: 1.5; /* 调整行高 */
  letter-spacing: 0px; /* 调整字间距 */
}

.input_text_area ::v-deep(.el-textarea__inner) {
  height: 100px;
  resize: none;
}

::v-deep .el-form-item .el-tree-select {
  size: 100%;
}

</style>
