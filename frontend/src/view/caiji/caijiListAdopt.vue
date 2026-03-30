<template>
  <div>
    <div class="gva-search-box">
      <el-form :inline="true" :model="searchInfo">
        <el-form-item label="网站来源名">
          <el-input v-model="searchInfo.name" size="small" placeholder="网站来源名" />
        </el-form-item>

        <el-form-item label="标题">
          <el-input v-model="searchInfo.title" size="small" placeholder="标题" />
        </el-form-item>

        <el-form-item label="地区">
          <Area size="small" style="width:150px" :settings="{multiple:true,level:2}" @change="handleSearchAreaChange" />
        </el-form-item>

        <el-form-item label="考试栏目">
          <el-select
            v-model="searchInfo.typejobid"
            multiple
            collapse-tags
            collapse-tags-tooltip
            :max-collapse-tags="3"
            style="width: 160px"
            size="small"
          >
            <el-option
              v-for="item in catList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="是否发布">
          <el-select v-model="searchInfo.is_publish" size="small" clearable style="width:100px">
            <el-option
              v-for="item in isPubOption"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="发布人">
          <el-input v-model="searchInfo.publish_name" size="small" placeholder="发布人" />
        </el-form-item>

        <el-form-item label="认领人">
          <el-input v-model="searchInfo.receive_name" size="small" placeholder="认领人" />
        </el-form-item>

        <el-form-item label="采集开始时间">
          <el-date-picker
            v-model="caijiTimeStart"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>
        <el-form-item label="采集结束时间">
          <el-date-picker
            v-model="caijiTimeEnd"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>

        <el-form-item label="发布开始时间">
          <el-date-picker
            v-model="pubTimeStart"
            style="width:130px"
          />
        </el-form-item>
        <el-form-item label="发布结束时间">
          <el-date-picker
            v-model="pubTimeEnd"
            style="width:130px"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>

        <el-form-item label="认领开始时间">
          <el-date-picker
            v-model="rTimeStart"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>
        <el-form-item label="认领结束时间">
          <el-date-picker
            v-model="rTimeEnd"
            type="datetime"
            style="width:180px"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">搜索</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="gva-table-box">
      <el-table
        style="width: 100%;"
        size="small"
        :data="caijiListData"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" width="70" label="id" />
        <el-table-column prop="title" min-width="350" label="文章标题">
          <template #default="scope">
            <div class="icon-item">
              <el-link type="primary" :href="scope.row.url" target="_blank">{{ scope.row.title }}</el-link>
              <el-tooltip
                v-if="scope.row.url_md5 && scope.row.url_md5 !== '0' ? false : true"
                class="box-item"
                effect="dark"
                content="该文章来自旧采集"
                placement="top"
              >
                <el-icon style="color:rgb(255, 196, 246)"><InfoFilled /></el-icon>
              </el-tooltip>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="nodeid" label="网站ID" width="60" />
        <el-table-column prop="name" label="网站名称" width="180" />
        <el-table-column prop="area_name" label="所在地区" width="130" />
        <el-table-column prop="typename" label="考试类型" width="100" />
        <el-table-column prop="catname" label="栏目" width="100" />
        <el-table-column prop="tagname" label="标签" width="100" />
        <el-table-column prop="time" label="采集时间" width="150" />
        <el-table-column prop="add_time" label="发布时间" width="150" />
        <el-table-column prop="receive_time" label="认领时间" width="150" />
        <el-table-column prop="receive_name" label="认领人" width="100" />
        <el-table-column prop="publish_name" label="发布人" width="100" />
        <el-table-column label="管理" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" plain size="small" :disabled="scope.row.is_publish === 1 ? true : false" @click="handleEdit(scope.row)">发布</el-button>
            <el-button type="primary" plain size="small" :disabled="scope.row.is_publish === 1 ? true : false" @click="handleAdoptCancel(scope.row.id)">撤销认领</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="list-footer">
        <div style="display: flex;align-items: center;">
          <el-button type="primary" plain size="small" @click="handleEditAdopt()">修改认领栏目</el-button>
          <el-button type="danger" plain size="small" @click="handleDel()">删除</el-button>
          <el-button type="danger" plain size="small" @click="handleAdoptCancel()">撤销认领</el-button>
          <el-button type="danger" plain size="small" @click="handleDisUse()">弃用</el-button>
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
      style="min-height: 400px;width:60%"
      :close-on-click-modal="false"
      :visible.sync="isVisible"
    >
      <el-form ref="newsForm" :model="editObj" label-width="120px" :rules="formRules">
        <el-form-item v-if="catMulti" label="考试类型" prop="catid">
          <el-cascader v-model="catArr" :props="propsMulti" :options="catTree" placeholder="请选择" @change="handleCatChange" />
        </el-form-item>
        <el-form-item v-if="!catMulti" label="考试类型" prop="catid">
          <el-cascader v-model="catid" :props="props" :options="catTree" placeholder="请选择" @change="handleCatChange" />
        </el-form-item>
        <el-form-item label="地区">
          <el-cascader v-model="area" :props="props2" :options="areaTree" placeholder="请选择" @change="handleAreaChange" />
        </el-form-item>
        <el-form-item label="年份">
          <el-select v-model="editObj.year" placeholder="请选择年份" @clear="editObj.year = 0">
            <el-option
              v-for="item in years"
              :key="item.id"
              :label="item.name"
              :value="item.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input
            v-model="editObj.title"
            :show-word-limit="true"
            minlength="1"
            maxlength="200"
            placeholder="标题"
            @input="handleTitleInput('title',$event)"
            @blur="handleTitleInput('title',$event)"
          />
        </el-form-item>
        <el-form-item label="原文标题" prop="originaltitle">
          <el-input
            v-model="editObj.originaltitle"
            placeholder="原文标题"
            @input="handleTitleInput('originaltitle',$event)"
            @blur="handleTitleInput('originaltitle',$event)"
          />
        </el-form-item>
        <el-form-item label="原文链接" prop="url">
          <el-input v-model="editObj.url" placeholder="原文链接" />
        </el-form-item>
        <el-form-item label="原文发布时间" prop="add_time">
          <el-date-picker
            v-model="editObj.add_time"
            type="date"
            format="YYYY-MM-DD"
            placeholder="请选择原文发布时间"
            :disabled-date="disabledDate"
            :shortcuts="shortcuts"
          />
        </el-form-item>
        <el-form-item v-if="!catMulti" label="关键词">
          <el-input v-model="editObj.keywords" placeholder="关键词" />
        </el-form-item>
        <el-form-item label="来源" prop="copyfrom">
          <el-input v-model="editObj.copyfrom" placeholder="来源" style="width: 300px;" />
          <el-button style="margin-left: 10px;" type="primary" @click="onCheckCopyfrom">来源检测</el-button>
        </el-form-item>
        <el-form-item label="摘要">
          <el-input v-model="editObj.description" :rows="5" type="textarea" placeholder="请输入摘要内容" />
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <Editor v-model="editObj.content" api-key="no-api-key" tinymce-script-src="/tinymce/tinymce.min.js" :init="editorConfig" style="z-index:3333" />
          <div style="display: flex;padding: 0 5px;background-color: #ffcc99;border-radius: 3px;margin-top: 5px;"><el-checkbox v-model="editObj.add_introduce" label="" :checked="true" />是否截取内容 <el-input v-model="editObj.introcude_length" style="width: 50px;" /> 字符至内容摘要</div>
        </el-form-item>
        <!--上传附件组件-->
        <AliUploadAttachment
          ref="aliUploadRef"
          class="upload-btn-media-library"
          :file-data="fileData"
          :file-list="fileList"
          :edit-obj="editObj"
          @on-success="storeUploadData"
        />
        <el-form-item label="公告类型">
          <el-radio-group v-model="editObj.ggtype">
            <el-radio :label="1">否</el-radio>
            <el-radio :label="2">一般公告</el-radio>
            <el-radio :label="3">重要公告</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-show="editObj.ggtype > 1" label="公告数据" prop="zkrsnum">
          <el-input v-model.number="editObj.zkrsnum" type="number" placeholder="请输入招考人数" style="width:300px">
            <template #prepend>招考人数(必填)</template>
          </el-input> 人(只能填数字)
        </el-form-item>
        <div v-for="(v, key) in ggTimeFields" v-if="editObj.ggtype === 3">
          <el-form-item v-if="key !== 'zkrs' && key !== 'bsnr'" :label="v">
            <el-date-picker v-model="editObj[key+'_start']" type="datetime" placeholder="请输入时间节点" value-format="YYYY-MM-DD HH:mm:ss" />
            <el-date-picker v-model="editObj[key+'_end']" type="datetime" placeholder="请输入时间节点" value-format="YYYY-MM-DD HH:mm:ss" />
            <el-input v-model="editObj[key+'_content']" placeholder="请输入备注" class="gg-desc" />
          </el-form-item>
          <el-form-item v-if="key === 'bsnr'" :label="v">
            <el-input v-model="editObj.bsnr_content" :placeholder="`请输入${v}`" class="gg-desc" />
          </el-form-item>
        </div>
        <el-form-item label="发布时间">
          <el-date-picker
            v-model="inputtime"
            type="datetime"
            value-format="YYYY-MM-DD HH:mm:ss"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="onPublish(newsForm)">提交</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>

    <el-dialog v-model="showEditAdopt">
      <el-tree node-key="id" :data="catOptions" :props="catTreeProps" show-checkbox @check="check" />
      <div class="list-footer">
        <div style="display: flex;">
          <el-button style="margin-top: 15px;" type="primary" label="全选/不选" @click="handleEditAdoptSubmit()">提交</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>

import { reactive, ref, onMounted } from 'vue'
import { getAll } from '@/api/area'
import { getYearsList } from '@/api/years'
import { getKeywordByCat } from '@/api/keyword'
import { formatTimeToStr } from '../../utils/date'
import { getTimeFields, formatGGTime } from '../../utils/ggTime'
import { getParentCat, getCatData, getCatList } from '@/api/cat'
import { useUserStore } from '@/pinia/modules/user'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteNews, getCaijiList, getCaijiContent, caijiAdopt, getNodeInfo, checkContent, publish, editCaijiAdopt } from '@/api/caiji'
import { getAliToken } from '@/api/article'
import Area from '@/components/area/area.vue'

// 富文本编辑器的插件
import Editor from '@tinymce/tinymce-vue'
import AliUploadAttachment from '@/components/upload/aliAttachment.vue'
const shortcuts = [
  {
    text: '今天',
    value: new Date(),
  },
  {
    text: '昨天',
    value: () => {
      const date = new Date()
      date.setTime(date.getTime() - 3600 * 1000 * 24)
      return date
    },
  },
  {
    text: '上周',
    value: () => {
      const date = new Date()
      date.setTime(date.getTime() - 3600 * 1000 * 24 * 7)
      return date
    },
  },
]

const disabledDate = (time) => {
  return time.getTime() > Date.now()
}

const handleTitleInput = (field, value) => {
  if (value === undefined) return '' // 处理空值情况

  const cleaned = value.replace(/\s*\b\d{4}-\d{2}-\d{2}\b\s*/g, '').trim()

  // 先更新 reactive 对象
  if (cleaned !== editObj[field]) {
    editObj[field] = cleaned
  }

  // 关键：返回清理后的值，确保外部赋值有效
  return cleaned
}
const editorConfig = {
  language_url: '/tinymce/langs/zh_CN.js',
  language: 'zh_CN',
  promotion: false,
  branding: false,
  plugins: 'code table pagebreak image link lists advlist searchreplace',
  pagebreak_separator: '[page]',
  toolbar_mode: 'wrap',
  toolbar: 'undo redo code|fontsize fontfamily forecolor backcolor | aligncenter alignjustify alignleft alignright alignnone table | styles  blockquote | bold italic underline strikethrough hr numlist bullist indent outdent removeformat subscript superscript searchreplace pagebreak image link',
  width: '100%',
  min_height: 500,
  content_style: 'body {font-size: 14px;}',
  font_size_formats: '12px 14px 16px 18px 24px 36px 48px',
  font_family_formats: "微软雅黑='微软雅黑';宋体='宋体';黑体='黑体';仿宋='仿宋';楷体='楷体';隶书='隶书';幼圆='幼圆';Andale Mono=andale mono,times;Arial=arial,helvetica,sans-serif;Arial Black=arial black,avant garde;Book Antiqua=book antiqua,palatino;Comic Sans MS=comic sans ms,sans-serif;Courier New=courier new,courier;Georgia=georgia,palatino;Helvetica=helvetica;Impact=impact,chicago;Symbol=symbol;Tahoma=tahoma,arial,helvetica,sans-serif;Terminal=terminal,monaco;Times New Roman=times new roman,times;Trebuchet MS=trebuchet ms,geneva;Verdana=verdana,geneva;Webdings=webdings;Wingdings=wingdings",
}

const props = {
  value: 'id',
  label: 'name'
}
const propsMulti = {
  value: 'id',
  label: 'name',
  multiple: true
}
const props2 = {
  checkStrictly: true,
  value: 'areaid',
  label: 'name'
}
const isPubOption = [
  { value: 1, label: '未发布' },
  { value: 2, label: '已发布' }
]
const catTreeProps = {
  children: 'children',
  label: 'name',
}
const catMulti = ref(false)
const catArr = ref([])
const catid = ref(0)

const userStore = useUserStore()

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const caijiListData = ref([])
const orderKey = ref('id')
const order = ref(true)
const searchInfo = ref({})

const nowDate = new Date()
const caijiTimeStart = ref(null)
const caijiTimeEnd = ref(null)
const pubTimeStart = ref(null)
const pubTimeEnd = ref(null)
const rTimeStart = ref(null)
const rTimeEnd = ref(null)
const checkIds = ref([]) // 勾选的文章对象
const checkIdsNotPub = ref([]) // 过滤掉已发布的

const isVisible = ref(false)

// 上传数据
const aliUploadRef = ref(null)
const fileData = ref([])
const fileList = ref([])
const storeUploadData = (data) => {
  console.log(data)

  fileData.value = data
}

const handleSelectionChange = (objs) => {
  checkIds.value = []
  checkIdsNotPub.value = []
  objs.forEach((item) => {
    checkIds.value.push(item.id)
    if (item.is_publish === 0) {
      checkIdsNotPub.value.push(item.id)
    }
  })
}

const years = ref([])
const getYears = async() => {
  const r = await getYearsList()
  if (r.code === 0) {
    years.value = r.data
  }
}
getYears()

const getNewsList = async() => {
  const caijiData = await getCaijiList({ adopt: 1, page: page.value, pageSize: pageSize.value, orderKey: orderKey.value, desc: order.value, ...searchInfo.value })
  if (caijiData.code === 0) {
    total.value = caijiData.data.total
    if (total.value === 0) {
      caijiListData.value = []
      return
    }
    caijiData.data.list.forEach(item => {
      item.time = formatTimeToStr(item.time * 1000)
      item.add_time = formatTimeToStr(item.add_time * 1000, 'yyyy-MM-dd')
      item.receive_time = formatTimeToStr(item.receive_time * 1000)
    })
    caijiListData.value = caijiData.data.list
  }
}
getNewsList()

const getNewsContent = async() => {
  const caijiContent = await getCaijiContent({ urlMd5: editObj.url_md5 })
  if (caijiContent.code === 0) {
    editObj.content = caijiContent.data.content
  }
}

const ggTimeFields = ref({})

// 发布页面
const area = ref([])
const aliToken = async(data) => {
  const r = await getAliToken()
  if (r.code === 0) {
    aliUploadRef.value.requestParentInfo(r.data)
  }
}

const getAttachmentList = (data) => {
  const result = []
  data.forEach(item => {
    if (item && item.url) {
      const urlObj = new URL(item.url)
      const filename = urlObj.pathname.split('/').pop()
      const decodedName = decodeURIComponent(filename)
      result.push({ name: decodedName, url: item.url })
    }
  })

  return result
}
const getAttachment2AliList = (data) => {
  const result = []
  data.forEach(item => {
    if (item && item.url) {
      const urlObj = new URL(item.url)
      const filename = urlObj.pathname.split('/').pop()
      console.log(filename)
      result.push({ data: { url: item.url }, filename: filename })
    }
  })

  return result
}

const handleEdit = (obj) => {
  isVisible.value = true
  console.log(obj)
  resetEditObj()
  editObj.ggtype = 1
  editObj.title = handleTitleInput('title', obj.title || '')
  editObj.originaltitle = handleTitleInput('originaltitle', obj.title || '')

  editObj.url = obj.url
  editObj.url_md5 = obj.url_md5
  editObj.add_introduce = true
  editObj.introcude_length = 360
  editObj.allccid = obj.id
  editObj.username = userStore.userInfo.nickName
  editObj.year = nowDate.getFullYear()
  inputtime.value = formatTimeToStr((new Date()).toLocaleString())

  const r_time = new Date(obj.receive_time)
  editObj.receive_time = r_time.getTime() / 1000
  editObj.receive_name = obj.receive_name

  const a_time = new Date(obj.add_time)
  console.log(a_time.getTime() / 1000);
  
  editObj.add_time = a_time.getTime()

  if (obj.typejobid === 0 && obj.typejobids && obj.typejobids.indexOf(',') > -1) {
    // 栏目多选
    catid.value = 0
    catMulti.value = true
    const typejobids = obj.typejobids.split(',')
    const allcatid = obj.allcatid.split(',')
    const allparenttype = obj.allparenttype.split(',')
    for (let i = 0; i < typejobids.length; i++) {
      const catItem = []
      catItem.push(parseInt(typejobids[i]))
      if (allcatid[i] !== undefined && allcatid[i]) {
        catItem.push(parseInt(allcatid[i]))
      }
      if (allparenttype[i] !== undefined && allparenttype[i] !== '0' && allparenttype[i]) {
        catItem.push(parseInt(allparenttype[i]))
      }
      catArr.value.push(catItem)
    }

    // 多选的公告节点使用通用模版
    ggTimeFields.value = {
      'bmsj': '报名时间',
      'jfqrsj': '缴费确认时间',
      'zkzdysj': '准考证打印时间',
      'bssj': '笔试时间',
      'mssj': '面试时间'
    }
  } else if (obj.typejobid) {
    catid.value = obj.typejobid
    getCatInfo(obj.typejobid)
    catArr.value = []
    catMulti.value = false
  } else {
    editObj.typeid = parseInt(obj.typejobids)
    editObj.catid = parseInt(obj.allcatid)
    editObj.parent_type = obj.allparenttype !== '' ? parseInt(obj.allparenttype) : 0
    catid.value = editObj.parent_type === 0 ? editObj.catid : editObj.parent_type
    catArr.value = []
    catMulti.value = false

    ggTimeFields.value = getTimeFields(editObj.typeid, editObj.catid)
  }

  getNodeData(obj.nodeid)
  getNewsContent()
  edit.value = true
  aliToken()
  setTimeout(() => {
    const attachment_url = obj.attachment_url === null ? [] : obj.attachment_url
    var fileList = getAttachmentList(attachment_url)
    fileData.value = getAttachment2AliList(attachment_url)
    console.log(aliUploadRef)
    aliUploadRef.value.uploadFileList(fileList, fileData.value)
  }, 1000)
}

const handlePageChange = (val) => {
  page.value = val
  getNewsList()
}

const handleSizeChange = (val) => {
  pageSize.value = val
  getNewsList()
}

const onSubmit = () => {
  page.value = 1

  searchInfo.value.caijiTimeStart = 0
  searchInfo.value.caijiTimeEnd = 0
  if (caijiTimeStart.value !== null) {
    searchInfo.value.caijiTimeStart = (new Date(caijiTimeStart.value)).getTime() / 1000
  }
  if (caijiTimeEnd.value !== null) {
    searchInfo.value.caijiTimeEnd = (new Date(caijiTimeEnd.value)).getTime() / 1000
  }

  searchInfo.value.pubTimeStart = 0
  searchInfo.value.pubTimeEnd = 0
  if (pubTimeStart.value !== null) {
    searchInfo.value.pubTimeStart = (new Date(pubTimeStart.value)).getTime() / 1000
  }
  if (pubTimeEnd.value !== null) {
    searchInfo.value.pubTimeEnd = (new Date(pubTimeEnd.value + ' 23:59:59')).getTime() / 1000
  }

  searchInfo.value.rTimeStart = 0
  searchInfo.value.rTimeEnd = 0
  if (rTimeStart.value !== null) {
    searchInfo.value.rTimeStart = (new Date(rTimeStart.value)).getTime() / 1000
  }
  if (rTimeEnd.value !== null) {
    searchInfo.value.rTimeEnd = (new Date(rTimeEnd.value)).getTime() / 1000
  }

  getNewsList()
}

const onReset = () => {
  searchInfo.value = {}
  caijiTimeStart.value = null
  caijiTimeEnd.value = null
  pubTimeStart.value = null
  pubTimeEnd.value = null
  rTimeStart.value = null
  rTimeEnd.value = null
  searchArea.value = []
}

const edit = ref(false)
const editObj = reactive({
  typeid: 0,
  catid: 0,
  parent_type: 0,
  child_type: 0,
  areaid: 0,
  cityid: 0,
  county: 0,
  year: 0,
  ggtype: 1,
  title: '',
  originaltitle: '',
  url: '',
  keywords: '',
  copyfrom: '',
  content: '',
  zkrsnum: 0,
  inputtime: 0,
  attachments: ''
})
const resetEditObj = () => {
  var ggTimeFields = ['zkrsnum', 'ybmsj_start', 'ybmsj_end', 'bmsj_start', 'bmsj_end', 'jfqrsj_start', 'jfqrsj_end', 'zgscsj_start', 'zgscsj_end', 'zkzdysj_start', 'zkzdysj_end', 'bssj_start', 'bssj_end', 'zwbmsj_start', 'zwbmsj_end', 'bbmsj_start', 'bbmsj_end', 'cjcxsj_start', 'cjcxsj_end', 'mssj_start', 'mssj_end', 'cjcxsj_start', 'cjcxsj_end', 'bsqrsj_start', 'bsqrsj_end']
  var ggContentFields = ['ybmsj_content', 'bmsj_content', 'jfqrsj_content', 'zgscsj_content', 'zkzdysj_content', 'bssj_content', 'zwbmsj_content', 'bbmsj_content', 'mssj_content', 'cjcxsj_content', 'bsqrsj_content', 'bsnr_content']
  Object.keys(editObj).forEach((key) => {
    if (ggTimeFields.indexOf(key) > -1) {
      editObj[key] = 0
    }
    if (ggContentFields.indexOf(key) > -1) {
      editObj[key] = ''
    }
    if (key === 'cat_multi') {
      delete editObj.cat_multi
    }
  })
  catArr.value = []
}

const catList = ref([])
const getCatlistByPid = async(pid) => {
  const r = await getCatList(pid)
  if (r.code === 0) {
    catList.value = r.data
  }
}
getCatlistByPid(0)

const handleCatChange = (value) => {
  if (!catMulti.value) {
    if (value === null) {
      editObj.typeid = 0
      editObj.catid = 0
      editObj.parent_type = 0
      editObj.child_type = 0
    } else {
      editObj.typeid = value[0]
      editObj.catid = value.length > 1 ? value[1] : 0
      editObj.parent_type = value.length > 2 ? value[2] : 0
      editObj.child_type = value.length > 3 ? value[3] : 0

      getKeyword(editObj.areaid, editObj.catid, editObj.typeid)

      ggTimeFields.value = getTimeFields(editObj.typeid, editObj.catid)
    }
  } else {
    catArr.value = value
    // 多选的公告节点使用通用模版
    ggTimeFields.value = {
      'bmsj': '报名时间',
      'jfqrsj': '缴费确认时间',
      'zkzdysj': '准考证打印时间',
      'bssj': '笔试时间',
      'mssj': '面试时间'
    }
  }
}
const handleAreaChange = (value) => {
  if (value === null) {
    editObj.areaid = 0
    editObj.cityid = 0
    editObj.county = 0
  } else {
    editObj.areaid = value[0]
    editObj.cityid = value.length > 1 ? value[1] : 0
    editObj.county = value.length > 2 ? value[2] : 0

    if (!catMulti.value) {
      getKeyword(editObj.areaid, editObj.catid, editObj.typeid)
    }
  }
}

const catTree = ref([])
const getCatTree = async() => {
  const r = await getCatData()
  if (r.code === 0) {
    catTree.value = r.data
  }
}
getCatTree()

const areaTree = ref([])
const getAllArea = async() => {
  const r = await getAll()
  if (r.code === 0) {
    areaTree.value = r.data
  }
}
getAllArea()

const getNodeData = async(nodeid) => {
  area.value = []
  const r = await getNodeInfo({ nodeid })
  if (r.code === 0) {
    area.value.push(r.data.areaid, r.data.cityid)
    editObj.areaid = r.data.areaid
    editObj.cityid = r.data.cityid
    editObj.county = 0
    editObj.copyfrom = r.data.name

    if (!catMulti.value) {
      getKeyword(editObj.areaid, editObj.catid, editObj.typeid) // 根据地区和栏目获取关键词
    }
  }
}

const getCatInfo = async(typejobid) => {
  const r = await getParentCat(typejobid)
  if (r.code === 0) {
    editObj.typeid = r.data[0].id
    editObj.catid = r.data.length > 1 ? r.data[1].id : 0
    editObj.parent_type = r.data.length > 2 ? r.data[2].id : 0
  }
}

const getKeyword = async(areaid, catid, typeid) => {
  const r = await getKeywordByCat({ areaid, catid: catid, typeid: typeid })
  if (r.code === 0) {
    editObj.keywords = r.data.keywords
  }
}

const attachmentURLList = (data) => {
  const result = []
  data.forEach(item => {
    if (item && item.data && item.data.url) {
      result.push(item.data.url)
    }
  })

  return result
}

// 文章发布提交
const onPublish = async(formEl) => {
  if (editObj.ggtype > 2 && !checkGGField()) {
    return
  }

  if (editObj.add_time) {
    const addTime = new Date(editObj.add_time)
    const year = addTime.getFullYear()

    if (year === 1970) {
      ElMessage({
        message: '发布时间不能为1970年',
        type: 'error'
      })
      return // 不允许提交
    }
  } else {
    ElMessage({
      message: '请选择发布时间',
      type: 'warning'
    })
    return
  }

  editObj.year += '' // 年份转字符串
  editObj.add_time = parseInt((new Date(editObj.add_time)).getTime() / 1000)
  const pubTime = inputtime.value !== null && inputtime.value ? new Date(inputtime.value) : new Date()
  editObj.inputtime = parseInt(pubTime.getTime() / 1000)
  editObj.attachments = attachmentURLList(fileData.value)
  if (catArr.value.length > 0) {
    editObj.cat_multi = catArr.value
  }

  // 转换公告节点的时间格式
  formatGGTime(editObj)

  await formEl.validate((valid, fields) => {
    if (valid) {
      publish(editObj).then((r) => {
        if (r.code === 0) {
          isVisible.value = false
          aliUploadRef.value.clearFileInfo()
          ElMessage({ message: '发布成功！', type: 'success' })
          fileData.value = []
          fileList.value = []
          edit.value = false
          getNewsList()
        }
      })
    } else {
      let message = ''
      for (const key in fields) {
        message = fields[key][0]['message']
        break
      }
      ElMessage({ message: message, type: 'error' })
    }
  })
}

const inputtime = ref(formatTimeToStr((new Date()).toLocaleString()))

// 来源检测
const onCheckCopyfrom = async() => {
  const r = await checkContent({ content: editObj.copyfrom, types: '9' })
  if (r.code === 0) {
    if (r.data === null) {
      ElMessage({ message: '检测通过！', type: 'success' })
    } else {
      let badwords = ''
      r.data.forEach((item) => {
        let types = ''
        item.Types.forEach((t) => {
          types += t + ','
        })
        types = types.trim(',')
        badwords += item.name + '[' + types + ']'
      })
      ElMessageBox.alert('含高危媒体词，请核实后再发布！', '')
    }
  }
}

// 校验公告的时间字段正确性
const checkGGField = () => {
  if (!editObj.zkrsnum) {
    ElMessageBox.alert('招考人数不能为空', '', {
      autofocus: false,
      type: 'warning',
      confirmButtonText: '',
      showConfirmButton: false,
      callback: () => {}
    })
    return false
  }

  var start = 0
  var end = 0
  var gg_content = ''
  for (const key in ggTimeFields.value) {
    if (key !== 'zkrs' && key !== 'bsnr') {
      start = editObj[key + '_start'] === undefined ? 0 : parseInt((new Date(editObj[key + '_start'])).getTime())
      end = editObj[key + '_end'] === undefined ? 0 : parseInt((new Date(editObj[key + '_end'])).getTime())
      gg_content = editObj[key + '_content'] === undefined ? '' : editObj[key + '_content']

      if (end && !start) {
        showAlert(ggTimeFields.value[key] + ' 起始时间不能为空')
        return false
      }

      if (start && end && start > end) {
        showAlert(ggTimeFields.value[key] + ' 起始时间不能大于结束时间')
        return false
      }

      // 校验必填项
      if (ggTimeFields.value[key].indexOf('必填') > -1 && !start && !end && !gg_content) {
        showAlert(ggTimeFields.value[key] + ' 不能为空')
        return false
      }
    }
  }

  return true
}

const showAlert = (message) => {
  ElMessageBox.alert(message, '', {
    autofocus: false,
    type: 'warning',
    confirmButtonText: '',
    showConfirmButton: false,
    callback: () => {}
  })
}

const formRules = {
  title: [{ required: true, message: '标题不能为空！', trigger: 'blur' }],
  catid: [{ required: true, message: '栏目不能为空！', trigger: 'blur' }],
  content: [{ required: true, message: '内容不能为空！', trigger: 'blur' }],
  originaltitle: [{ required: true, message: '原标题不能为空！', trigger: 'blur' }],
  url: [{ required: true, message: '原链接不能为空！', trigger: 'blur' }],
  copyfrom: [{ required: true, message: '来源不能为空！', trigger: 'blur' }],
  zkrsnum: [
    { required: true, message: '招考人数不能为空！', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value === 0 && editObj.ggtype > 2) {
          callback(new Error('招考人数必须大于0！'))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    }
  ],
}
const newsForm = ref(null)

const searchArea = ref([])
// 搜索地区的change
const handleSearchAreaChange = (areas) => {
  if (areas === null) {
    searchInfo.value.areaids = []
  } else {
    const province = []
    areas.forEach(item => {
      if (item.length === 1) {
        province.push(item[0])
      }
    })
    for (let i = 0; i < areas.length; i++) {
      if (areas[i].length > 1 && province.indexOf(areas[i][0]) > -1) {
        areas.splice(i, 1)
      }
    }
    searchInfo.value.areaids = areas
  }
}

const catOptions = ref([])
const showEditAdopt = ref(false)
const handleEditAdopt = () => {
  if (checkIds.value.length === 0) {
    ElMessageBox.alert('请先选择文章', '', {
      autofocus: false,
      type: 'warning',
      confirmButtonText: '',
      showConfirmButton: false,
      callback: () => {}
    })
    return
  }

  showEditAdopt.value = true
  getCatData().then((r) => {
    if (r.code === 0) {
      catOptions.value = r.data
    }
  })
}

const handleEditAdoptSubmit = () => {
  if (checkCatids.value.length === 0) {
    ElMessageBox.alert('请选择认领的栏目', '', {
      autofocus: false,
      type: 'warning',
      confirmButtonText: '',
      showConfirmButton: false,
      callback: () => {}
    })
    return
  }
  editCaijiAdopt({ id: checkIds.value, typejobids: checkCatids.value }).then((r) => {
    if (r.code === 0) {
      ElMessage({
        message: '修改成功！',
        type: 'success'
      })
      showEditAdopt.value = false
      getNewsList()
    }
  })
}

const checkCatids = ref([])
const check = (value, obj) => {
  checkCatids.value = obj.checkedKeys
}

// 删除文章
const handleDel = () => {
  ElMessageBox.confirm(
    '确定删除吗？',
    'Warning',
    {
      confirmButtonText: '是',
      cancelButtonText: '否',
      type: 'warning',
    }
  ).then(() => {
    if (checkIds.value.length === 0) {
      ElMessageBox.alert('请先选择要删除的文章', '', {
        autofocus: false,
        type: 'warning',
        confirmButtonText: '',
        showConfirmButton: false,
        callback: () => {}
      })
      return
    }
    deleteNews(checkIds.value).then((r) => {
      if (r.code === 0) {
        ElMessage({ message: '删除成功！', type: 'success' })
        getNewsList()
      }
    })
  })
    .catch(() => {
      ElMessage({ message: '取消删除！', type: 'info' })
    })
}

// 撤销认领
const handleAdoptCancel = (id) => {
  ElMessageBox.confirm(
    '确定撤销吗？',
    'Warning',
    {
      confirmButtonText: '是',
      cancelButtonText: '否',
      type: 'warning',
    }
  ).then(() => {
    let idArr = []
    if (id !== undefined) {
      idArr.push(id)
    } else {
      idArr = checkIdsNotPub.value
    }

    if (idArr.length === 0) {
      ElMessageBox.alert('请先选择要撤销的文章', '', {
        autofocus: false,
        type: 'warning',
        confirmButtonText: '',
        showConfirmButton: false,
        callback: () => {}
      })
      return
    }
    caijiAdopt({ id: idArr, adopt: 0 }).then((r) => {
      if (r.code === 0) {
        ElMessage({
          message: '撤销成功！',
          type: 'success'
        })
        getNewsList()
      }
    })
  })
    .catch(() => {
      ElMessage({ message: '取消撤销！', type: 'info' })
    })
}

// 弃用
const handleDisUse = () => {
  ElMessageBox.confirm(
    '确定弃用吗？',
    'Warning',
    {
      confirmButtonText: '是',
      cancelButtonText: '否',
      type: 'warning',
    }
  ).then(() => {
    if (checkIdsNotPub.value.length === 0) {
      ElMessageBox.alert('请先选择要弃用的文章', '', {
        autofocus: false,
        type: 'warning',
        confirmButtonText: '',
        showConfirmButton: false,
        callback: () => {}
      })
      return
    }
    caijiAdopt({ id: checkIdsNotPub.value, disuse: 1, disuse_user: userStore.userInfo.nickName }).then((r) => {
      if (r.code === 0) {
        ElMessage({ message: '弃用成功！', type: 'success' })
        getNewsList()
      }
    })
  })
    .catch(() => {
      ElMessage({ message: '取消弃用！', type: 'info' })
    })
}
</script>

<style scoped>

#el-popper-container-2404 .el-cascader-menu__wrap.el-scrollbar__wrap {
    height: 350px;
}
.el-checkbox {
    align-self: center;
}
.list-footer {
    display: flex;
    background-color: #fff;
}
.el-form--inline .el-form-item {
    margin-right: 15px;
}

.pages {
    margin-left: auto;
    margin-right: 37px;
}

.gg-desc {
    margin-top: 5px;
}

</style>

<style>
.tox-tinymce-aux{z-index:99999 !important;}
.el-link {font-size: 12px;}
</style>
