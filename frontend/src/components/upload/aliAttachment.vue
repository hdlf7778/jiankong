<template>
  <div>
    <el-upload
      :action="`${path}/attachment/upload`"
      :http-request="handleUpload"
      :before-upload="checkFile"
      :headers="{ 'x-token': userStore.token }"
      :on-error="uploadError"
      :on-success="uploadSuccess"
      class="upload-btn"
      drag
      multiple
      :limit="100"
      :file-list="fileList"
      :on-progress="uploadProcess"
      :on-remove="handleFileRemove"
      :on-preview="handleFilePreview"
    >
      <el-icon class="el-icon--upload"><upload-filled /></el-icon>
      <div class="el-upload__text">
        拖拽文件至这里 或 <em>点击上传</em>
      </div>
      <template #tip>
        <div class="el-upload__tip">
          图片超过 2M 会被压缩；一次可上传不超过 100 个文件，最多可上传 100 个文件。
        </div>
      </template>
    </el-upload>

    <el-progress :text-inside="true" :stroke-width="15" :percentage="percentage" status="success" />
  </div>

</template>

<script setup>

import { reactive, ref, defineExpose } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import ImageCompress from '@/utils/image'
import OSS from 'ali-oss'

const emit = defineEmits(['on-success'])
const propsData = defineProps(['fileData', 'fileList', 'aliAcc'])
const path = ref(import.meta.env.VITE_BASE_API)

const userStore = useUserStore()
const fullscreenLoading = ref(false)
const fileList = ref(propsData.fileList)
const fileData = ref(propsData.fileData)
const processFlag = ref(false)
const percentage = ref(0)

const checkFile = (file) => {
  // console.log(111111, file);
  fullscreenLoading.value = true
  processFlag.value = true
  const isJPG = file.type === 'image/jpeg'
  const isPng = file.type === 'image/png'
  const isGif = file.type === 'image/gif'
  const isDoc = file.type === 'application/msword'
  const isDocx = file.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
  const isXls = file.type === 'application/vnd.ms-excel'
  const isXlsx = file.type === 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
  const isPpt = file.type === 'application/vnd.ms-powerpoint'
  const isPptx = file.type === 'application/vnd.openxmlformats-officedocument.presentationml.presentation'
  const isPdf = file.type === 'application/pdf'
  const isTxt = file.type === 'text/plain'
  const isRar = file.type === 'application/x-rar'
  const isZip = file.type === 'application/zip'
  const isSwf = file.type === 'application/x-shockwave-flash'
  const is7z = file.type === 'application/x-7z-compressed'
  const isWPS = file.type === 'application/kswps' || 'application/vnd.ms-works'

  // MIME type
  const invalidType = !is7z && !isJPG && !isPng && !isGif && !isDoc && !isDocx && !isXls && !isXlsx && !isPpt && !isPptx && !isPdf && !isTxt && !isRar && !isZip && !isSwf && !isWPS
  if (invalidType) {
    ElMessage.error('文件格式错误！')
    fullscreenLoading.value = false
    return false
  }

  fullscreenLoading.value = false

  const isLt2M = file.size / 1024 < 2048
  if (!isLt2M && (isJPG || isPng || isGif)) {
    // 压缩
    const compress = new ImageCompress(file, 2048, 1920)
    return compress.compress()
  }
}

const getCurrentDate = () => {
  return dayjs().format('YYYY-MM-DD')
}

let ossClient = null
const requestParentInfo = (authetication) => {
  ossClient = new OSS({
    region: 'oss-cn-beijing',
    accessKeyId: authetication.accessKeyId || authetication.AccessKeyId,
    accessKeySecret: authetication.accessKeySecret || authetication.AccessKeySecret,
    stsToken: authetication.securityToken || authetication.SecurityToken,
    endpoint: authetication.endpoint,
    expireTime: authetication.expiration || authetication.Expiration,
    bucket: 's-eoffcn-com',
    cdnDomain: authetication.cdnDomain,
  })
}

const uploadFileList = (fileDataList, fileURLList) => {
  fileList.value = fileDataList
  fileData.value = fileURLList
}

// 自定义上传方法，用于替代el-upload默认的上传行为
const handleUpload = async(params) => {
  const file = params.file
  const fileName = file.name
  try {
    const result = await ossClient.put(`caiji/${getCurrentDate()}/${fileName}`, file)
    // 根据OSS上传结果构造符合el-upload期望的成功响应数据
    const response = {
      data: {
        url: result.url,
        filename: fileName
      }
    }
    params.onSuccess(response, file, fileList.value)
  } catch (error) {
    params.onError(error, file, fileList.value)
  }
}
const uploadSuccess = (res, file, fileLists) => {
  console.log(res, file)
  if (res != undefined) {
    res.filename = file.name
    fileData.value.push(res)
    fileList.value = fileLists
    const index = fileLists.findIndex(item => item.name === file.name)
    if (index !== -1) {
      fileList.value[index].status = 'success'
    }
    ElMessage.success('上传成功！')
    emit('on-success', fileData.value)
  }
}

const uploadError = (res, file, fileLists) => {
  ElMessage({
    type: 'error',
    message: '上传失败！'
  })
  fullscreenLoading.value = false
  fileList.value = fileLists

  const index = fileLists.findIndex(item => item.name === file.name)
  if (index !== -1) {
    fileList.value[index].status = 'error'
  }
}

const handleFileRemove = (file, fileLists) => {
  fileData.value.forEach(item => {
    item.filename = decodeURIComponent(item.filename)
  })
  file.name = decodeURIComponent(file.name)
  const index = fileData.value.findIndex(item => item.filename == file.name)
  fileData.value.splice(index, 1)
  fileList.value = fileLists
  emit('on-success', fileData.value)
}

const uploadProcess = (event, file, fileLists) => {
  let done = event.percent === 100 ? 1 : 0
  const all = fileLists.length

  fileLists.forEach((item) => {
    if (item.percentage == 100) {
      done++
    }
  })
  percentage.value = parseInt((done * 100 / all).toFixed(0))
}

// on preview
// fileData [ { data : { url: '' }, filename: '' } ]
const handleFilePreview = (file) => {
  fileData.value.forEach(item => {
    item.filename = decodeURIComponent(item.filename)
  })

  file.name = decodeURIComponent(file.name)

  const index = fileData.value.findIndex(item => item.filename == file.name)

  if (index !== -1) {
    const item = fileData.value[index]
    if (item) {
      var currentURL = item.data.url

      if (currentURL) {
        const extension = getFileExtension(currentURL)
        if (extension === 'xls' || extension === 'xlsx' || extension === 'doc' || extension === 'docx' || extension === 'ppt' || extension === 'pptx') {
          console.log(currentURL)

          var encodedURLString = encodeURIComponent(currentURL)
          console.log(encodedURLString)

          currentURL = `https://view.officeapps.live.com/op/embed.aspx?src=${encodedURLString}`
        }
        const newTab = window.open(currentURL, '_blank')
        // check new tab
        if (!newTab || newTab.closed || typeof newTab.closed === 'undefined') {
          console.log('New Tab!!!')
        }
      }
    }
  }
}

const getFileExtension = (url) => {
  const parts = url.split('.')
  if (parts.length > 0) return parts[parts.length - 1]
  return ''
}

const clearFileInfo = () => {
  fileData.value = []
  fileList.value = []
  percentage.value = 0
}

defineExpose({ clearFileInfo, requestParentInfo, uploadFileList })
</script>

<script>
export default {
  name: 'AliUploadAttachment',
  methods: {

  }
}
</script>
