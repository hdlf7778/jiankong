<template>
  <div>
    <div class="gva-search-box">
      <el-form :inline="true" :model="searchInfo">
        <el-form-item label="年份">
          <el-select v-model="searchInfo.year" placeholder="Select" style="width:100px">
            <el-option
              v-for="item in yearList"
              :key="item.id"
              :label="item.name"
              :value="item.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="月份">
          <el-select v-model="searchInfo.month" placeholder="Select" style="width:100px">
            <el-option
              v-for="item in monthList"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="考试类型">
          <Cat @change="handleCatChange" />
        </el-form-item>
        <el-form-item label="地区">
          <Area @change="handleAreaChange" />
        </el-form-item>
        <el-form-item label="文章 id">
          <el-input v-model="searchInfo.id" clearable size="small" placeholder="文章 id" />
        </el-form-item>
        <el-form-item label="采集 id">
          <el-input v-model="searchInfo.allccid" clearable size="small" placeholder="采集 id" />
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="searchInfo.title" clearable size="small" placeholder="标题" />
        </el-form-item>
        <el-form-item label="发布人">
          <el-input v-model="searchInfo.username" clearable size="small" placeholder="发布人" />
        </el-form-item>
        <el-form-item label="发布开始时间">
          <el-date-picker
            v-model="caijiTimeStart"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>
        <el-form-item label="发布结束时间">
          <el-date-picker
            v-model="caijiTimeEnd"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>
        <el-form-item label="公告类型">
          <el-select v-model="searchInfo.gg_type" clearable placeholder="请选择" style="width:100px" @change="handleGGChange">
            <el-option
              v-for="item in ggtypeList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="解析状态">
          <el-select v-model="searchInfo.analysis_status" clearable placeholder="请选择" style="width:100px" @change="handleParseStatusChanged">
            <el-option
              v-for="item in parseStatusList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="是否有职位表">
          <el-select v-model="searchInfo.has_attachment" clearable placeholder="请选择" style="width:100px">
            <el-option
              v-for="item in attachmentList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">搜索</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" size="small" icon="plus" @click="handleAdd()">添加文章</el-button>
      </div>
      <el-table
        style="width: 100%;"
        size="small"
        :data="list"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" width="70" label="id" />
        <el-table-column prop="allccid" width="70" label="采集id" />
        <el-table-column prop="title" min-width="500" label="文章标题">
          <template #default="scope">
            <el-link type="primary" target="_blank" @click="showPreview(scope.row)">{{ scope.row.title }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="typename" label="考试类型" width="100" />
        <el-table-column prop="catname" label="栏目" width="100" />
        <el-table-column prop="has_attachment" label="是否有职位表" width="100" align="center">
          <template #default="scope">
            {{ scope.row.has_attachment ? '是' : '否' }}
          </template>
        </el-table-column>
        <el-table-column prop="parseStatus" label="解析状态" width="100" />
        <el-table-column prop="parent_name" label="标签1" width="100" />
        <el-table-column prop="child_name" label="标签2" width="100" />
        <el-table-column prop="area_name" label="省份" width="100" />
        <el-table-column prop="city_name" label="地市" width="100" />
        <el-table-column prop="year" label="年份" width="100" />
        <el-table-column prop="username" label="发布人" width="100" />
        <el-table-column prop="receive_name" label="认领人" width="100" />
        <el-table-column prop="inputtime" label="发布时间" width="150" />
        <el-table-column prop="updatetime" label="更新时间" width="150" />
        <el-table-column prop="receive_time" label="认领时间" width="150" />
        <el-table-column label="管理" width="200" fixed="right">
          <template #default="scope">
            <el-button icon="Edit" type="primary" link size="small" @click="handleEdit(scope.row.id)">修改</el-button>
            <el-button icon="CopyDocument" type="primary" link size="small" @click="handleCopy(scope.row.id)">复制</el-button>
            <el-button icon="Delete" type="danger" link size="small" @click="handleDelete(scope.row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="list-footer">
        <div style="display: flex;">
          <!-- <el-checkbox label="全选/不选" size="large" /> -->
          <el-button style="align-self: center;margin-left: 5px;" size="small" type="danger" @click="handleDeleteMulti">批量删除</el-button>
        </div>
        <div class="pages">
          <el-pagination
            background
            small
            layout="total, sizes, prev, pager, next, jumper"
            :current-page="page"
            :total="total"
            @current-change="handlePageChange"
            @size-change="handleSizeChange"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-if="isVisible"
      v-model="edit"
      :visible.sync="isVisible"
      style="min-height: 400px;width:60%"
      :close-on-click-modal="false"
    >
      <ArticleEdit ref="articleRef" :data="articleInfo" @on-edit="handleEditSubmit" />
    </el-dialog>

    <el-dialog
      v-if="isVisible"
      v-model="add"
      :visible.sync="isVisible"
      style="min-height: 400px;width:60%"
      :close-on-click-modal="false"
    >
      <ArticleEdit ref="articleRef" :data="articleInfo" @on-add="handleAddSubmit" />
    </el-dialog>

    <el-dialog
      v-model="copy"
      style="min-height: 400px;width:60%"
      :close-on-click-modal="false"
    >
      <ArticleEdit ref="articleRef" :data="articleInfo" @on-add="handleAddSubmit" />
    </el-dialog>

    <el-dialog v-model="preview">
      <el-container class="preview">
        <el-header>{{ previewData.title }}</el-header>
        <el-main v-html="previewData.content" />
      </el-container>
    </el-dialog>
  </div>
</template>

<script setup>

import { reactive, ref } from 'vue'
import { getList, getArticleInfo, delArticle } from '@/api/article'
import { formatTimeToStr } from '../../utils/date'
import ArticleEdit from '@/components/article/index.vue'
import Cat from '@/components/cat/cat.vue'
import Area from '@/components/area/area.vue'
import { publish } from '@/api/caiji'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import { getYearsList } from '@/api/years'

const userStore = useUserStore()
const nowDate = new Date()
const month = nowDate.getMonth() + 1
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const orderKey = ref('id')
const order = ref(true)
const searchInfo = ref({ year: nowDate.getFullYear() + '', month: month >= 1 && month <= 9 ? '0' + month : '' + month })
const list = ref([])
const yearList = ref([])
const monthList = ['01', '02', '03', '04', '05', '06', '07', '08', '09', '10', '11', '12']
const ggtypeList = [{ 'id': 1, 'name': '否' }, { 'id': 2, 'name': '一般公告' }, { 'id': 3, 'name': '重要公告' }]
const parseStatusList = [{ 'id': 0, 'name': '未解析' }, { 'id': 1, 'name': '解析中' }, { 'id': 2, 'name': '已解析' }]
const attachmentList = [{ 'id': 1, 'name': '是' }, { 'id': 2, 'name': '否' }]
const articleInfo = ref({})
const edit = ref(false)
const add = ref(false)
const copy = ref(false)
const preview = ref(false)
const previewData = reactive({ 'content': '', 'title': '' })
const multipleSelection = ref([])

const caijiTimeStart = ref(null)
const caijiTimeEnd = ref(null)
const articleRef = ref(null)
const isVisible = ref(false)

const getYears = async() => {
  const r = await getYearsList()
  if (r.code === 0) {
    yearList.value = r.data
  }
}
getYears()

const getArticleList = async() => {
  const params = { ...searchInfo.value }

  if ([null, undefined, ''].includes(params.analysis_status)) {
    params.analysis_status = -1
  }

  const r = await getList({
    page: page.value,
    pageSize: pageSize.value,
    orderKey: orderKey.value,
    desc: order.value,
    ...params
  })

  if (r.code === 0) {
    list.value = r.data.list === null ? [] : r.data.list
    total.value = r.data.total
    if (r.data.total > 0) {
      list.value.forEach(item => {
        item.receive_time = item.receive_time ? formatTimeToStr(item.receive_time * 1000) : ''
        item.inputtime = formatTimeToStr(item.inputtime * 1000)
        item.updatetime = formatTimeToStr(item.updatetime * 1000)
        item.parseStatus = parseStatusList[item.analysis_status]['name']
      })
    }
  }
}
const deleteData = async(data) => {
  const r = await delArticle(data)
  if (r.code === 0) {
    ElMessage({ message: '删除成功！', type: 'success' })
    getArticleList()
  }
}
getArticleList()

// 修改
const handleEdit = (id) => {
  edit.value = true
  isVisible.value = true
  getArticleInfo({ id, year: searchInfo.value.year, month: searchInfo.value.month }).then((r) => {
    if (r.code === 0) {
      articleInfo.value = r.data
      articleInfo.value.inputtime = formatTimeToStr(articleInfo.value.inputtime * 1000)
      articleInfo.value.add_time = formatTimeToStr(articleInfo.value.add_time * 1000)
      articleInfo.value.op = 'edit'
      articleInfo.value.introcude_length = 360
    }
  })
}

// 添加
const handleAdd = () => {
  isVisible.value = true
  add.value = true
  articleInfo.value = {}
  articleInfo.value.ggtype = 1
  articleInfo.value.zkrsnum = 0
  articleInfo.value.op = 'add'
  articleInfo.value.introcude_length = 360
  articleInfo.value.inputtime = formatTimeToStr((new Date()).getTime())
  articleInfo.value.table_year = searchInfo.value.year
  articleInfo.value.table_month = searchInfo.value.month
}

// 复制
const handleCopy = (id) => {
  copy.value = true
  articleInfo.value = {}
  getArticleInfo({ id, year: searchInfo.value.year, month: searchInfo.value.month }).then((r) => {
    if (r.code === 0) {
      articleInfo.value = r.data
      articleInfo.value.inputtime = formatTimeToStr(articleInfo.value.inputtime * 1000)
      articleInfo.value.op = 'add'
      articleInfo.value.introcude_length = 360
      articleInfo.value.table_year = searchInfo.value.year
      articleInfo.value.table_month = searchInfo.value.month
    }
  })
}

// 预览
const showPreview = (obj) => {
  preview.value = true
  previewData.title = obj.title
  getArticleInfo({ id: obj.id, year: searchInfo.value.year, month: searchInfo.value.month }).then((r) => {
    if (r.code === 0) {
      previewData.content = r.data.content
    }
  })
}

// 单条数据删除
const handleDelete = (id) => {
  ElMessageBox.confirm(
    '确定删除吗？',
    'Warning',
    {
      confirmButtonText: '是',
      cancelButtonText: '否',
      type: 'warning',
    }
  ).then(() => {
    deleteData({ ids: [id], year: searchInfo.value.year, month: searchInfo.value.month })
  })
    .catch(() => {})
}

// 批量删除
const handleDeleteMulti = () => {
  if (multipleSelection.value.length === 0) {
    ElMessageBox.alert('请先勾选要删除的文章！', '')
    return
  }

  ElMessageBox.confirm(
    '确定删除吗？',
    'Warning',
    {
      confirmButtonText: '是',
      cancelButtonText: '否',
      type: 'warning',
    }
  ).then(() => {
    deleteData({ ids: multipleSelection.value, year: searchInfo.value.year, month: searchInfo.value.month })
  })
    .catch(() => {})
}

const handlePageChange = (val) => {
  page.value = val
  getArticleList()
}

const handleSizeChange = (val) => {
  pageSize.value = val
  getArticleList()
}

const handleSelectionChange = (val) => {
  multipleSelection.value = []
  val.forEach((row) => {
    multipleSelection.value.push(row.id)
  })
}

const onSubmit = () => {
  page.value = 1

  // parse string => int
  if (searchInfo.value.id) {
    searchInfo.value.id = parseInt(searchInfo.value.id, 10) || 0
  }

  // if (searchInfo.value.allccid) {
  //     searchInfo.value.allccid = parseInt(searchInfo.value.allccid, 10) || 0;
  // }

  searchInfo.value.caijiTimeStart = 0
  searchInfo.value.caijiTimeEnd = 0

  if (caijiTimeStart.value !== null) {
    searchInfo.value.caijiTimeStart = (new Date(caijiTimeStart.value)).getTime() / 1000
  }
  if (caijiTimeEnd.value !== null) {
    searchInfo.value.caijiTimeEnd = (new Date(caijiTimeEnd.value)).getTime() / 1000
  }

  getArticleList()
}

const onReset = () => {
  searchInfo.value = {}
}

// 修改文章提交事件
const handleEditSubmit = (obj) => {
  obj.table_year = searchInfo.value.year
  obj.table_month = searchInfo.value.month
  publish(obj).then((r) => {
    if (r.code === 0) {
      ElMessage({ message: '修改成功！', type: 'success' })
      articleRef.value.clearFileInfo()
      isVisible.value = false
      edit.value = false
      getArticleList()
    }
  })
}

const handleAddSubmit = (obj) => {
  obj.id = 0
  obj.username = userStore.userInfo.nickName
  publish(obj).then((r) => {
    if (r.code === 0) {
      ElMessage({ message: '添加成功！', type: 'success' })
      articleRef.value.clearFileInfo()
      isVisible.value = false
      add.value = false
      getArticleList()
    }
  })
}

// 栏目的监听
const handleCatChange = (value) => {
  if (value === null) {
    searchInfo.value.typeid = 0
    searchInfo.value.catid = 0
    searchInfo.value.parent_type = 0
    searchInfo.value.child_type = 0
  } else {
    searchInfo.value.typeid = value.length > 0 ? value[0] : 0
    searchInfo.value.catid = value.length > 1 ? value[1] : 0
    searchInfo.value.parent_type = value.length > 2 ? value[2] : 0
    searchInfo.value.child_type = value.length > 3 ? value[3] : 0
  }
}
// 地区的监听
const handleAreaChange = (value) => {
  if (value === null) {
    searchInfo.value.areaid = 0
    searchInfo.value.cityid = 0
    searchInfo.value.county = 0
  } else {
    searchInfo.value.areaid = value.length > 0 ? value[0] : 0
    searchInfo.value.cityid = value.length > 1 ? value[1] : 0
    searchInfo.value.county = value.length > 2 ? value[2] : 0
  }
}
// 公告类型的监听
const handleGGChange = (value) => {
  if (value === null) {
    searchInfo.value.ggtype = 1
  }
}

const handleParseStatusChanged = (value) => {

}

</script>

<style scoped>
.el-form--inline .el-form-item {
    margin-right: 15px;
}
</style>

<style>
.el-link {font-size: 12px;}

.list-footer {
    display: flex;
    background-color: #fff;
}

.pages {
    margin-left: auto;
    margin-right: 37px;
}

.el-checkbox {
    align-self: center;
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
