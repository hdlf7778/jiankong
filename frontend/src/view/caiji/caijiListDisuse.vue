<template>
    <div>
        <div class="gva-search-box">
            <el-form :inline="true" :model="searchInfo">
                <el-form-item label="标题">
                <el-input size="small" placeholder="标题" v-model="searchInfo.title" />
                </el-form-item>
                <el-form-item label="网站名称">
                <el-input size="small" placeholder="网站名称" v-model="searchInfo.name" />
                </el-form-item>
                <el-form-item label="弃用人">
                <el-input size="small" placeholder="弃用人" v-model="searchInfo.disabled_name" />
                </el-form-item>
                <el-form-item label="采集开始时间">
                <div class="block">
                    <el-date-picker
                    v-model="caijiTimeStart"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
                </el-form-item>
                <el-form-item label="采集结束时间">
                <div class="block">
                    <el-date-picker
                    v-model="caijiTimeEnd"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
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
                <el-table-column prop="title" label="文章标题">
                <template #default="scope">
                    <el-link type="primary" :href="scope.row.url" target="_blank">{{ scope.row.title }}</el-link>
                </template>
                </el-table-column>
                <el-table-column prop="nodeid" label="网站ID" width="60"/>
                <el-table-column prop="name" label="网站名称" width="180"/>
                <el-table-column prop="time" label="采集时间" width="150"/>
                <el-table-column prop="add_time" label="发布时间" width="150"/>
                <el-table-column prop="disabled_name" label="弃用人" width="150"/>
            </el-table>

            <div class="list-footer">
                <div style="display: flex;align-items: center;">
                    <el-button type="primary" plain size="small" @click="handleRecovery()">批量还原</el-button>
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
    </div>
</template>

<script setup>
import {ref} from 'vue'
import {getCaijiList, getCaijiContent, deleteNews, recovery} from '@/api/caiji'
import {formatTimeToStr} from '../../utils/date'
import { ElMessage,ElMessageBox } from 'element-plus'

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const caijiListData = ref([])
const orderKey = ref("id")
const order = ref(true)
const searchInfo = ref({})
const caijiTimeStart = ref(null)
const caijiTimeEnd = ref(null)

const getNewsList = async() => {
    const caijiData = await getCaijiList({ disuse: 1, page: page.value, pageSize: pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo.value })
    console.log(caijiData);
    if (caijiData.code === 0) {
        total.value = caijiData.data.total
        if (total.value === 0) {
            caijiListData.value = []
            return
        }
        caijiData.data.list.forEach(item => {
            item.time = formatTimeToStr(item.time * 1000)
            item.add_time = formatTimeToStr(item.add_time * 1000, 'yyyy-MM-dd')
        });
        caijiListData.value = caijiData.data.list
    }
}
getNewsList()

const getNewsContent = async() => {
    const caijiContent = await getCaijiContent({urlMd5:editObj.value.url_md5})
    console.log(caijiContent);
    if (caijiContent.code === 0) {
        editorData.value = caijiContent.data.content
    }
}

const handleDelete = async(id) => {
    console.log(id);
    const deleteRes = await deleteNews(id)
    if (deleteRes.code === 0) {
        ElMessage({
            message: deleteRes.msg,
            type: 'success',
        })
        getNewsList()
    }
}

const handleEdit = (obj) => {
    console.log(obj);
    editObj.value = obj
    edit.value = true

    getNewsContent()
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
        searchInfo.value.caijiTimeStart = (new Date(caijiTimeStart.value)).getTime()/1000
    }
    if (caijiTimeEnd.value !== null) {
        searchInfo.value.caijiTimeEnd = (new Date(caijiTimeEnd.value)).getTime()/1000
    }
    
    getNewsList()
}

const onReset = () => {
    searchInfo.value = {}
}

const edit = ref(false)
const editObj = ref({})

const selectData = ref([])
const handleSelectionChange = (data) => {
    selectData.value = []
    data.forEach((item) => {
        selectData.value.push(item.id)
    })
}

const handleRecovery = () => {
    if (selectData.value.length === 0) {
        ElMessageBox.alert('请先选择文章！', '')
        return
    }

    ElMessageBox.confirm(
        '确定恢复吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        recovery(selectData.value).then((r) => {
            if (r.code === 0) {
                ElMessage({message:"恢复成功！", type:"success"})
                getNewsList()
            }
        })
    })
    .catch(() => {
        ElMessage({message:"取消恢复！", type:"info"})
    })
}
</script>

<style scoped>
.el-checkbox {
    align-self: center;
}
.list-footer {
    display: flex;
    background-color: #fff;
}
.el-link {font-size: 12px;}

.pages {
    margin-left: auto;
    margin-right: 37px;
}
.el-form--inline .el-form-item {
    margin-right: 15px;
}
</style>

<style>
.ck-editor {
    overflow: hidden;
}
</style>