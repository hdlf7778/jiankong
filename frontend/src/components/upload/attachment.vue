<template>
    <div>
      <el-upload
        :action="`${path}/attachment/upload`"
        :before-upload="checkFile"
        :headers="{ 'x-token': userStore.token }"
        :on-error="uploadError"
        :on-success="uploadSuccess"
        class="upload-btn"
        drag
        multiple
        :limit="10"
        :file-list="fileList"
        :on-progress="uploadProcess"
        :on-remove="handleFileRemove"
      >
    <el-icon class="el-icon--upload"><upload-filled /></el-icon>
        <div class="el-upload__text">
            拖拽文件至这里 或 <em>点击上传</em>
        </div>
        <template #tip>
            <div class="el-upload__tip">
                图片超过2M会自动压缩, 一次最多上传10个文件
            </div>
        </template>
    </el-upload>

    <el-progress :text-inside="true" :stroke-width="15" :percentage="percentage" status="success" />
    </div>
  </template>
  
  <script setup>
  
  import { reactive, ref, defineExpose } from 'vue'
  import { ElMessage } from 'element-plus'
  import { useUserStore } from '@/pinia/modules/user'
  import ImageCompress from '@/utils/image'
  
  const emit = defineEmits(['on-success'])
  const propsData = defineProps(['fileData','fileList'])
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
    
    
    const isLt2M = file.size / 1024  < 2048
    if (!is7z && !isJPG && !isPng && !isGif && !isDoc && !isDocx && !isXls && !isXlsx && !isPpt && !isPptx && !isPdf && !isTxt && !isRar && !isZip && !isSwf) {
      ElMessage.error('文件格式错误！')
      fullscreenLoading.value = false
      return false
    }
    
    fullscreenLoading.value = false
    if (!isLt2M && (isJPG || isPng || isGif)) {
        // 压缩
        const compress = new ImageCompress(file, 2048, 1920)
        return compress.compress()
    }
  }
  
  const uploadSuccess = (res, file, fileLists) => {
    const { data } = res    
    if (res.code === 0) {
        // emit('on-success', data)
        
        fileData.value.push(data)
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
    const index = fileData.value.findIndex(item => item.filename == file.name)
    fileData.value.splice(index, 1)
    fileList.value = fileLists

    emit('on-success', fileData.value)
}

const uploadProcess = (event, file, fileLists) => {
    let done = event.percent === 100 ? 1 : 0
    let all = fileLists.length
    
    fileLists.forEach((item) => {
        if(item.percentage == 100) {
            done++
        }
    })
    percentage.value = parseInt((done*100/all).toFixed(0))
}

const clearFileInfo = () => {
  fileData.value = []
  fileList.value = []

  percentage.value = 0
}

defineExpose({clearFileInfo})
  
  </script>
  
  <script>
  export default {
    name: 'UploadAttachment',
    methods: {
      
    }
  }
  </script>
  