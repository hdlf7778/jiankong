<template>
  <div>
    <div>
      <el-form :inline="true" :model="searchInfo">
        <el-form-item label="考试类型">
          <el-select
            v-model="searchInfo.exam_type"
            clearable
            placeholder="请选择"
            style="width:160px"
            @change="handleExamChanged"
          >
            <el-option
              v-for="item in examTypeList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="提示词类型">
          <el-select
            v-model="searchInfo.type"
            clearable
            placeholder="请选择"
            style="width:120px"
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
        <el-form-item label="解析状态">
          <el-select
            v-model="searchInfo.phase_status"
            clearable
            placeholder="请选择"
            style="width:120px"
            @change="handleParseStatusChanged"
          >
            <el-option
              v-for="item in parseStatusList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="入库状态">
          <el-select
            v-model="searchInfo.db_status"
            clearable
            placeholder="请选择"
            style="width:120px"
            @change="handleDBStatusChanged"
          >
            <el-option
              v-for="item in dbStatusList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-form-item>
            <el-button type="primary" icon="search" @click="onSubmit">查询</el-button>
            <el-button icon="refresh" @click="onReset">重置</el-button>
          </el-form-item>
        </el-form-item>
      </el-form>
    </div>

    <div class="gva-btn-list">
      <el-button type="primary" size="large" @click="addPromptHandler">执行提示词</el-button>
    </div>
    <el-table
      style="width: 100%;"
      size="default"
      :data="promptList"
    >
      <el-table-column prop="id" label="执行 ID" width="100" align="center" />
      <el-table-column prop="content" label="提示词" width="500" align="left">
        <template #default="{ row }">
          <!-- 气泡弹出框 -->
          <el-popover
            placement="top-start"
            width="500"
            trigger="hover"
          >
            <template #reference>
              <!-- 内容容器 -->
              <div class="content-preview">
                {{ row.content }}
              </div>
            </template>

            <!-- 气泡内容 -->
            <div class="full-content">
              {{ row.content }}
            </div>
          </el-popover>
        </template>
      </el-table-column>
      <el-table-column prop="promptType" label="提示词类型" width="120" align="center" />
      <el-table-column prop="examType" label="考试类型" width="100" align="center" />
      <el-table-column prop="date" label="考试年月" width="100" align="center">
        <template #default="scope">
          <div class="date-cell">
            {{ scope.row.date.join('\n') }}
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="executeRange" label="执行数据" width="100" align="center" />
      <el-table-column prop="parseStatus" label="解析状态" width="100" align="center" />
      <el-table-column prop="dbStatus" label="入库状态" width="100" align="center" />
      <el-table-column prop="creator" label="执行人" width="100" align="center" />
      <el-table-column prop="updated_at" label="执行时间" width="150" align="center" />
      <el-table-column label="操作" width="200" fixed="right" align="center">
        <!--
        数据未解析、解析中，【解析数据】【入库】按钮置灰显示，【删除】可以操作；
        数据已解析，若未入库，【解析数据】【入库】【删除】按钮可点击；若入库中和已入库，则【删除】置灰，【入库】【解析数据】可以操作。
        即：
        解析数据 disabled：未解析 || 解析中
        入库 disabled：未解析 || 解析中
        删除 disabled：已解析 && (入库中 || 已入库)

        20250522 changelog
        【入库】不管解析状态了，只看入库状态，只要点击过入库，就不能点了，除此之外的任何情况都可以点击入库。

        20251014 changelog - 杨璐
        【解析数据】不再做限制，完全放开
        -->
        <template #default="scope">
          <!-- 解析数据按钮 -->
          <el-button
            type="primary"
            link
            size="small"
            @click="handleDataParse(scope.row.id, scope.row.promptType, scope.row.date, scope.row.db_status)"
          >
            解析数据
          </el-button>

          <!-- 入库按钮 -->
          <el-button
            type="primary"
            link
            size="small"
            :disabled="scope.row.db_status != 1"
            @click="handleWriteToDB(scope.row.id)"
          >
            入库
          </el-button>

          <!-- 删除按钮 -->
          <el-button
            type="danger"
            link
            size="small"
            :disabled="scope.row.phase_status === 3 && scope.row.db_status !== 1"
            @click="handleDelete(scope.row.id)"
          >
            删除
          </el-button>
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
    <!-- 执行提示词弹框 -->
    <el-dialog
      v-if="isVisible"
      v-model="promptAdd"
      title="执行提示词"
      style="min-height: 400px; width: 60%"
      :close-on-click-modal="false"
    >
      <promptEditor
        :prompt-info="promptInfo"
        :prompt-type-list="promptTypeList"
        :execute-range-list="executeRangeList"
        :exam-type-list="examTypeList"
        @submitPromptInfo="submitPromptInfo"
        @dialogDismissed="dialogDismissed"
      />
    </el-dialog>
    <!-- 提示词入库弹框 -->
    <el-dialog
      v-if="writeToDBVisible"
      v-model="writeToDBVisible"
      title="入库"
      style="min-height: 150px; width: 20%"
      :close-on-click-modal="false"
      custom-class="custom-dialog"
    >
      <div>
        <span>您确定将当前解析数据入库吗？</span>
        <div class="flex-container">
          <el-button @click="cancelWriteToDB">取消</el-button>
          <el-button type="primary" @click="confirmWriteToDB">入库</el-button>
        </div>
      </div>
    </el-dialog>
    <!-- 删除提示词弹框 -->
    <el-dialog
      v-if="delPromptVisible"
      v-model="delPromptVisible"
      title="删除提示"
      style="min-height: 150px; width: 20%"
      :close-on-click-modal="false"
      custom-class="custom-dialog"
    >
      <div>
        <span>您确定删除该条数据吗？</span>
        <div class="flex-container">
          <el-button @click="cancelDelete">取消</el-button>
          <el-button type="danger" @click="confirmPromptDelete">删除</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>

import promptEditor from '@/components/prompt/promptEditor.vue'
import { postPromptList, postExamTypeList, postExecPrompt, postDelPrompt, postWriteToDB } from '../../api/prompt'
import { filterNullValues } from '@/utils/commonHandler.js'
import { ref } from 'vue'
import { ElMessage, ElSelect, ElOption } from 'element-plus'
import { useRouter } from 'vue-router'

const router = useRouter()

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const examTypeList = ref([])
const searchInfo = ref({})
const promptList = ref([])
const promptInfo = ref({ content: '', type: '', exam_type: '', username: '', date: [], num: '' })
const writeToDBPromptId = ref(0)
const delPromptId = ref(0)

const isVisible = ref(false)
const promptAdd = ref(false)
const writeToDBVisible = ref(false)
const delPromptVisible = ref(false)

// enum value
const promptTypeList = [
  { 'id': 1, 'name': '公告提示词' },
  { 'id': 2, 'name': '职位提示词' }
]

const parseStatusList = [
  { 'id': 1, 'name': '未解析' },
  { 'id': 2, 'name': '解析中' },
  { 'id': 3, 'name': '已解析' }
]

// 入库状态 1:未入库 2:入库中 3: 执行入库 4:入库完成
const dbStatusList = [
  { 'id': 1, 'name': '未入库' },
  { 'id': 2, 'name': '入库中' },
  { 'id': 3, 'name': '执行入库' },
  { 'id': 4, 'name': '入库完成' }
]

const executeRangeList = [
  { 'id': 1, 'name': '10 条' },
  { 'id': 2, 'name': '100 条' },
  { 'id': 3, 'name': '全部' }
]

/**
 * 获取考试类型
 */
const getExamTypeList = async() => {
  const examTypes = await postExamTypeList()
  if (examTypes.code === 0) {
    examTypeList.value = examTypes.data.list === null ? [] : examTypes.data.list
  }
}

getExamTypeList()

/**
 * 获取提示词列表
 */
const getPromptList = async() => {
  const prompt = await postPromptList({ page: page.value, page_size: pageSize.value, ...filterNullValues(searchInfo.value) })
  if (prompt.code === 0) {
    promptList.value = prompt.data.list === null ? [] : prompt.data.list
    total.value = prompt.data.total

    // data combine
    if (total.value > 0) {
      promptList.value.forEach(item => {
        item.promptType = getNameInList(item.type, promptTypeList)
        item.examType = getNameInList(item.exam_type, examTypeList.value)
        item.parseStatus = getNameInList(item.phase_status, parseStatusList)
        item.executeRange = getNameInList(item.num, executeRangeList)
        item.dbStatus = getNameInList(item.db_status, dbStatusList)
      })
    }
  }
}

getPromptList()

// find value
const getNameInList = (id, list) => {
  const item = list.find(item => item.id === id)
  return item ? item.name : ''
}

// exam changed
const handleExamChanged = (value) => {
  searchInfo.value.exam_type = value === '' ? null : value
}

// prompt type changed
const handlePromptTypeChanged = (value) => {
  searchInfo.value.type = value === '' ? null : value
}

// prompt parse status changed
const handleParseStatusChanged = (value) => {
  searchInfo.value.phase_status = value === '' ? null : value
}

// db status changed
const handleDBStatusChanged = (value) => {
  searchInfo.value.db_status = value === '' ? null : value
}

const onReset = () => {
  searchInfo.value = {}
}

const onSubmit = () => {
  page.value = 1
  getPromptList()
}

const handlePageChanged = (value) => {
  page.value = value
  getPromptList()
}

const handleSizeChanged = (value) => {
  pageSize.value = value
  getPromptList()
}

// 数据解析
const handleDataParse = (id, type, date, dbStatus) => {
  router.push({
    name: 'articleDataParse',
    query: {
      id: id,
      type: type,
      date: date[0],
      dbStatus: dbStatus
    }
  })
}

// 展示入库弹窗
const handleWriteToDB = (id) => {
  writeToDBVisible.value = true
  writeToDBPromptId.value = id
}

// 关闭入库弹窗
const cancelWriteToDB = () => {
  writeToDBVisible.value = false
  writeToDBPromptId.value = 0
}

// 执行入库操作
const confirmWriteToDB = async() => {
  var idToWrite = writeToDBPromptId.value
  const result = await postWriteToDB({ id: idToWrite })

  if (result.code === 0) {
    writeToDBVisible.value = false
    ElMessage({ message: '入库成功！', type: 'success' })

    // 入库刷新页面
    getPromptList()
  }
}

// 展示删除弹框
const handleDelete = (id) => {
  delPromptVisible.value = true
  delPromptId.value = id
}

// 关闭删除弹窗
const cancelDelete = () => {
  delPromptVisible.value = false
  delPromptId.value = 0
}

// 执行删除提示词
const confirmPromptDelete = async() => {
  var idToDelte = delPromptId.value
  const delData = await postDelPrompt({ id: idToDelte })

  if (delData.code === 0) {
    delPromptVisible.value = false
    ElMessage({ message: '删除成功！', type: 'success' })

    // 删除成功之后刷新列表
    getPromptList()
  }
}

// 执行（添加）提示词弹窗
const addPromptHandler = () => {
  isVisible.value = true
  promptAdd.value = true
}

// 提交提示词表单
const submitPromptInfo = async(data, newRef) => {
  console.log('接收到子组件的数据:', data)

  // 提交数据
  try {
    const result = await postExecPrompt(data)
    if (result.code === 0) {
      ElMessage({ message: '执行成功！', type: 'success' })

      // 清空表单
      dialogDismissed(newRef)

      // 关闭对话框
      isVisible.value = false
      promptAdd.value = false

      // 刷新列表
      getPromptList()
    } else {
      ElMessage({ message: '执行失败：' + result.message, type: 'error' })
    }
  } catch (error) {
    ElMessage({ message: '执行失败：' + error.message, type: 'error' })
  }
}

const dialogDismissed = (newRef) => {
  isVisible.value = false
  if (!newRef) return
  newRef.resetFields()
}

</script>

<style scoped>
.el-form--inline .el-form-item {
  margin-left: 15px;
  margin-right: 15px;
}

.flex-container {
  display: flex;
  justify-content: space-evenly;
}

:deep(.el-table) {
  --row-line-height: 3px;

  /* 表格单元格内容样式 */
  .el-table__body td .cell {
    line-height: calc(16px + var(--row-line-height)); /* 基础行高 + 间距 */
    padding: 5px 0; /* 调整单元格内边距 */
    white-space: pre-line; /* 保留换行符效果 */
  }

  .el-table__header th {
    text-align: center;
  }

  /* 日期单元格特殊处理 */
  .date-cell {
    line-height: calc(16px + var(--row-line-height));
    white-space: pre-line;
  }

  /* 按钮链接行高适配 */
  .el-button--small.is-link {
    line-height: calc(16px + var(--row-line-height));
  }
}

.custom-dialog {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}

/* 设置按钮与 <span> 标签的间距以及按钮整体居中 */
.flex-container {
  margin-top: 50px;
  display: flex;
  justify-content: center;
  gap: 10px; /* 按钮之间的间距 */
}

/* 内容预览样式 */
.content-preview {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3; /* 限制3行 */
  line-clamp: 3;
  overflow: hidden;
  line-height: 1.5;
  max-height: calc(1.5em * 3); /* 行高×行数 */
  word-break: break-all;
  cursor: pointer;
}

/* 气泡完整内容样式 */
.full-content {
  white-space: pre-line; /* 保留换行 */
  max-height: 300px;
  overflow-y: auto;
  padding: 8px;
}
</style>

<style>
.list-footer {
  display: flex;
  background-color: #fff;
}

.pages {
  margin-left: auto;
  margin-right: 37px;
}

.preview .el-main p {
  display: block;
  margin-block-start: 1em;
  margin-block-end: 1em;
  margin-inline-start: 0px;
  margin-inline-end: 0px;
}

.preview .el-header {
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
