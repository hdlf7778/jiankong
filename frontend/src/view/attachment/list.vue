<template>
    <div>
        <div class="gva-table-box">
            <warning-bar title="点击“附件备注”可以编辑备注内容。"/>
            <div class="gva-btn-list">
                <el-button type="primary" icon="UploadFilled" @click="openUpload" style="margin-right: 32px;">附件上传</el-button>
                <el-form ref="searchForm" :inline="true" :model="searchInfo">
                    <el-form-item label="附件名称">
                    <el-input v-model="searchInfo.filename" placeholder="请输入文件名" />
                    </el-form-item>
                    <el-form-item label="附件备注">
                    <el-input v-model="searchInfo.filenote" placeholder="请输入文件备注" />
                    </el-form-item>

                    <el-form-item>
                    <el-button type="primary" icon="search" @click="getAttachmentList">查询</el-button>
                    </el-form-item>
                </el-form>
            </div>

            <el-table
            style="width: 100%;" 
            size="small" 
            :data="list"
            @selection-change="handleSelectionChange"
            >
                <el-table-column type="selection" width="55" />
                <el-table-column prop="aid" width="70" label="id" />
                <el-table-column prop="username" width="200" label="发布人" />
                <el-table-column prop="filename" label="附件名称" min-width="300"/>
                <el-table-column prop="url" label="附件链接" min-width="300"/>
                <el-table-column prop="filenote" label="附件备注(后)" min-width="300">
                    <template #default="scope">
                        <div class="name" @click="editFileNameFunc(scope.row)">{{ scope.row.filenote }}</div>
                    </template>
                </el-table-column>
                <el-table-column prop="biaoqian" label="标签" width="100">
                <template #default="scope">
                    <el-tag
                    :type="scope.row.biaoqian === 'msmd' ? 'success' : ''"
                    disable-transitions
                    >{{ scope.row.biaoqian }}
                    </el-tag>
                </template>
                </el-table-column>
                <el-table-column prop="delStatus" label="删除状态" width="100"/>
                <el-table-column prop="addtime" label="发布时间" width="150"/>
                <el-table-column label="管理" width="150" fixed="right">
                    <template #default="scope">
                    <a :href="scope.row.url" target="_blank"><el-button icon="download" type="primary" link size="small">下载</el-button> </a>
                    <el-button icon="delete" type="danger" link size="small" @click="handleDelete(scope.row.aid)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>

            <div class="list-footer">
                <div style="display: flex;">
                    <el-button style="align-self: center;margin-left: 5px;" size="small" type="danger"  @click="handleDeleteMulti">批量删除</el-button>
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

        <el-dialog v-model="upload" style="min-height: 400px" :close-on-click-modal="false" :before-close="uploadBeforeClose">
            <el-form :model="formFile">
                <el-form-item label="是否删除">
                    <el-select v-model="formFile.isdel" placeholder="请选择" size="small">
                        <el-option
                        v-for="item in delStatus"
                        :key="item.name"
                        :label="item.name"
                        :value="item.value"
                        />
                    </el-select>
                </el-form-item>
                <el-form-item label="下线时间">
                    <el-date-picker
                        v-model="formFile.downtime"
                        type="datetime"
                        placeholder="Select date and time"
                        clearable
                    />
                </el-form-item>
                <Upload-Attachment
                    ref="uploadComponent"
                    class="upload-btn-media-library"
                    @on-success="storeUploadData"
                    :file-data="fileData"
                    :file-list="fileList"
                />

                <el-form-item>
                    <el-button type="primary" style="margin-top: 5px;" @click="submitUpload">提交</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>
    </div>
</template>

<script setup>

import { ref }  from 'vue'
import { getList, saveData, editFilepath, delFile } from '@/api/attachment'
import {formatTimeToStr} from '../../utils/date'
import { ElMessage,ElMessageBox } from 'element-plus' 
import { useUserStore } from '@/pinia/modules/user'
import UploadAttachment from '@/components/upload/attachment.vue'
import WarningBar from '@/components/warningBar/warningBar.vue'

const path = ref(import.meta.env.VITE_BASE_API+"/uploads/file")

const userStore = useUserStore()
const nowDate = new Date
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const orderKey = ref("aid")
const order = ref(true)
const searchInfo = ref({})
const list = ref([])
const upload = ref(false)
const delStatus = [{name:'是', value:1}, {name:'否', value:2}]
const formFile = ref({isdel:2})
const tagList = {msmd:'面试名单'}

const getAttachmentList = async() => {
    const r = await getList({page: page.value, pageSize: pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo.value})
    if(r.code === 0) {
        list.value = r.data.list === null ? [] : r.data.list
        total.value = r.data.total
        if(r.data.total > 0) {
            list.value.forEach(item => {
                item.addtime = item.addtime ? formatTimeToStr(item.addtime * 1000) : ''
                item.delStatus = item.isdel === 1 ? '是' : '否'
                item.biaoqian = tagList[item.biaoqian]
                if(item.url === '' || item.url === undefined) {
                    let ext = item.filepath.split('.')[1]
                    if(ext === 'jpg' || ext === 'jpeg' || ext === 'png' || ext === 'png' || ext === 'bmp') {
                        item.url = 'http://pics.offcn.com'+item.filepath
                    } else {
                        item.url = 'http://files.offcn.com'+item.filepath
                    }
                }
            })
        }
    }
}
getAttachmentList()

const multipleSelection = ref([])
const handleSelectionChange = (val) => {
    multipleSelection.value = []
    val.forEach((row) => {
        multipleSelection.value.push(row.aid)
    })
}
const handleDeleteMulti = () => {
    if(multipleSelection.value.length == 0) {
        ElMessageBox.alert('请先勾选要删除的文章！', '')
        return
    }

    handleDelete()
}
const handleDelete = (aid) => {
    let ids = aid === undefined ? multipleSelection.value : [aid]
    ElMessageBox.confirm(
        '确定删除吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        delFile(ids).then((r) => {
            if(r.code === 0) {
                ElMessage.success("删除附件成功！")
                getAttachmentList()
            }
        })
    })
    .catch(() => {})
}

const handlePageChange = (val) => {
    page.value = val
    getAttachmentList()
}

const handleSizeChange = (val) => {
    pageSize.value = val
    getAttachmentList()
}

// 修改附件的备注名称
const editFileNameFunc = (val) => {
    ElMessageBox.prompt('请输入文件备注', '编辑', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputPattern: /\S/,
    inputErrorMessage: '不能为空',
    inputValue: val.filepath
  }).then(async({ value }) => {
    // console.log(row)
    const res = await editFilepath({aid:val.aid, filenote:value})
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '编辑成功!',
      })
      getAttachmentList()
    }
  }).catch(() => {
    ElMessage({
      type: 'info',
      message: '取消修改'
    })
  })
}

const fileData = ref([])
const fileList = ref([])
const uploadComponent = ref(null)

// 打开附件上传页面
const openUpload = () => {
    upload.value = true
    if (uploadComponent.value) {
        uploadComponent.value.clearFileInfo()
    }
    
}

const storeUploadData = (data) => {
    fileData.value = data
}

// 提交上传文件数据
const submitUpload = () => {
    formFile.value.file_data = fileData.value
    formFile.value.addtime = parseInt(nowDate.getTime()/1000)
    formFile.value.username = userStore.userInfo.nickName+"("+userStore.userInfo.userName+"--"+userStore.userInfo.ID+")"
    formFile.value.biaoqian = "msmd"

    saveData(formFile.value).then((r) => {
        if(r.code === 0) {
            ElMessage.success("提交成功！")
            upload.value = false
            fileData.value = []
            fileList.value = []
            uploadComponent.value.clearFileInfo()

            getAttachmentList()
        }
    })
}

const uploadBeforeClose = (done) => {
    fileData.value = []
    fileList.value = []
    uploadComponent.value.clearFileInfo()
    done()
}

</script>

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

.upload-btn-media-library {
  margin-left: 20px;
}
</style>