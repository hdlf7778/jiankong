<template>
  <div>
    <el-form
      ref="formRef"
      :model="executeData"
      :rules="executeRules"
      label-position="right"
      label-width="120px"
    >
      <el-form-item label="提示词：" prop="content">
        <el-input
          v-model="executeData.content"
          class="custom-textarea"
          style="width: 100%; height: 300px;"
          type="textarea"
          placeholder="请输入 prompt 提示词"
        />
      </el-form-item>
      <el-form-item label="提示词类型：" prop="type">
        <el-select
          v-model="executeData.type"
          clearable
          placeholder="请选择"
          style="width: 200px"
          @change="handlePromptTypeChanged"
        >
          <el-option
            v-for="item in promptTypeList"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="考试类型：" prop="exam_type">
        <el-select
          v-model="executeData.exam_type"
          clearable
          placeholder="请选择"
          style="width: 200px"
          @change="handleExamTypeChanged"
        >
          <el-option
            v-for="item in examTypeList"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item
        label="考试时间："
        prop="date"
        class="custom-date-picker"
      >
        <el-date-picker
          v-model="executeData.date"
          type="datetimerange"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          format="YYYY-MM-DD HH:mm:ss"
          value-format="YYYY-MM-DD HH:mm:ss"
          range-separator="至"
          style="height: 34px; width: 100%; max-width: 600px;"
          :default-time="defaultTimeStyle"
          :clearable="true"
        />
      </el-form-item>
      <el-form-item label="执行数据：" prop="num">
        <el-select
          v-model="executeData.num"
          clearable
          placeholder="请选择"
          style="width: 200px"
          @change="handleExecuteChanged"
        >
          <el-option
            v-for="item in executeRangeList"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
    </el-form>
    <div class="buttons-container">
      <el-button @click="handleDialogCancel(formRef)">取消</el-button>
      <el-button type="primary" @click="submitForm(formRef)">执行</el-button>
    </div>
  </div>
</template>

<script setup>

import { defineProps, ref, defineEmits } from 'vue'
import dayjs from 'dayjs'
import { useUserStore } from '@/pinia/modules/user'

// eslint-disable-next-line vue/prop-name-casing, vue/require-prop-types
const propsData = defineProps(['prompt-info', 'prompt-type-list', 'execute-range-list', 'exam-type-list'])
const executeData = ref({ ...propsData.promptInfo })

const promptTypeList = propsData.promptTypeList
const executeRangeList = propsData.executeRangeList
const examTypeList = propsData.examTypeList
const formRef = ref(null)

const userStore = useUserStore()

// add default time style
// begin: 00 : 00 : 00
// end: 23 : 59 : 59
const defaultTimeStyle = [
  new Date(2025, 1, 1, 0, 0, 0),
  new Date(2025, 2, 1, 23, 59, 59)
]

const executeRules = {
  content: [
    { required: true, message: '请输入提示词', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择提示词类型', trigger: 'change' }
  ],
  exam_type: [
    { required: true, message: '请选择考试类型', trigger: 'change' }
  ],
  date: [
    {
      required: true,
      trigger: 'change',
      validator: (rule, value, callback) => {
        if (!value) {
          return callback(new Error('请选择考试时间'))
        }
        if (value.length !== 2) {
          return callback(new Error('请选择完整的时间范围'))
        }

        const [start, end] = value.map(dayjs)

        if (start.isAfter(end)) {
          return callback(new Error('结束时间不能早于开始时间'))
        }

        if (!start.isSame(end, 'month')) {
          return callback(new Error('考试时间不能跨月'))
        }

        callback()
      }
    }
  ],
  num: [
    { required: true, message: '请选择执行数据', trigger: 'change' }
  ]
}

const emits = defineEmits(['submitPromptInfo', 'dialogDismissed'])

const handleExamTypeChanged = () => {

}

const handlePromptTypeChanged = () => {

}

const handleExecuteChanged = () => {

}

const handleDialogCancel = (newRef) => {
  emits('dialogDismissed', newRef)
  executeData.value = {}
}

const submitForm = async(newRef) => {
  console.log(newRef)
  console.log(executeData.value)

  if (newRef) {
    newRef.validate(async(valid) => {
      if (valid) {
        // add user info
        executeData.value.username = userStore.userInfo.nickName
        // emit message
        emits('submitPromptInfo', executeData.value, newRef)
      }
    })
  }
}

defineExpose({
  formRef
})

</script>

<style scoped>
:deep(.el-form-item__label) {
  text-align: right;
  justify-content: flex-end;
}

.custom-textarea ::v-deep(.el-textarea__inner) {
  height: 300px;
  resize: none;
}

.custom-date-picker :deep(.el-date-editor) {
  width: 50% !important;
}

.buttons-container {
  text-align: right;
}

.el-form-item.is-required:not(.is-no-asterisk) > .el-form-item__label:before {
  color: red;
}
</style>
