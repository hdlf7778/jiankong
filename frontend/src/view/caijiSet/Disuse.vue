<template>
    <div>
        <div class="gva-search-box">
            <el-form :inline="true" :model="searchInfo">
                <el-form-item label="排除词">
                <el-input clearable size="small" placeholder="排除词" v-model="searchInfo.name" />
                </el-form-item>

                <el-form-item>
                    <el-button type="primary" icon="search" @click="getDisUseKeywordData">搜索</el-button>
                    <el-button icon="refresh" @click="onReset">重置</el-button>
                </el-form-item>
            </el-form>
        </div>
        <div class="gva-table-box">
            <warning-bar
                title="点击“排除词名称”可以编辑内容。"
            />
            <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="handleAdd">添加排除词</el-button>
            </div>
            <el-table
                :data="disUseKeywordList"
                style="width: 100%"
                row-key="id"
                size="small"
                @selection-change="handleSelectionChange"
            >
                <el-table-column type="selection" width="55" />
                <el-table-column prop="id" label="ID" />
                <el-table-column prop="keywords" label="关键词" >
                    <template #default="scope">
                        <div class="name" @click="editKeywordsFunc(scope.row)">{{ scope.row.keywords }}</div>
                    </template>
                </el-table-column>
                <el-table-column width="100px" prop="username" label="添加人" />
                <el-table-column width="150px" prop="inputtime" label="添加时间" />
                <el-table-column width="150px" label="管理" >
                    <template #default="scope">
                    <el-button size="small" type="danger" @click="handleDelete(scope.row.id)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>

            <div class="list-footer">
                <div style="display: flex;align-items: center;">
                    <el-button size="small" type="danger" @click="handleDelete()">删除</el-button>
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
import { getDisUseList,editDisUse,addDisUse,delDisUse,getDisInfoByName } from '@/api/caiji'
import { ElMessage,ElMessageBox } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import {formatTimeToStr} from '../../utils/date'
import WarningBar from '@/components/warningBar/warningBar.vue'

const userStore = useUserStore()

const selectionData = ref([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const searchInfo = ref({})
const disUseKeywordList = ref([])
const getDisUseKeywordData = async() => {
    const r = await getDisUseList({page:page.value, pageSize:pageSize.value, orderKey:"id", desc:true, ...searchInfo.value})
    if(r.code === 0) {
        r.data.list.forEach(item => {
            item.inputtime = formatTimeToStr(item.inputtime*1000)
        })
        disUseKeywordList.value = r.data.list
        total.value = r.data.total
    }
}
getDisUseKeywordData()


const handleSizeChange = (val) => {
    pageSize.value = val
    getDisUseKeywordData()
}

const handlePageChange = (val) => {
    page.value = val
    getDisUseKeywordData()
}

const onReset = () => {
    searchInfo.value.name = ''
}

const editKeywordsFunc = (row) => {
    ElMessageBox.prompt('请输入排除词', '编辑', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputPattern: /\S/,
    inputErrorMessage: '不能为空',
    inputValue: row.keywords
  }).then(async({ value }) => {
    // console.log(row)
    const res = await editDisUse({id:row.id, keywords:value})
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '编辑成功!',
      })
      getDisUseKeywordData()
    }
  }).catch(() => {
    ElMessage({
      type: 'info',
      message: '取消修改'
    })
  })
}

// 添加
const handleAdd = () => {
    ElMessageBox.prompt('请输入排除词', '添加', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputPattern: /\S/,
    inputErrorMessage: '排除词不能为空',
    inputValue: '',
    beforeClose:(action, instance, done) => {
        if (action === 'confirm') {
            const value = instance.inputValue
            getDisInfoByName(value).then(r => {
                if (r.code === 0 && r.data.id !== 0) {
                    instance.validateError = true
                    instance.editorErrorMessage = '该排除词已添加,请重新输入'
                } else {
                    done()
                }
            })
        } else {
            done()
        }
    }
  }).then(async({ value }) => {
    let addObj = {}
    addObj.keywords = value
    addObj.username = userStore.userInfo.nickName
    addObj.Inputtime = parseInt((new Date).getTime()/1000)
    addDisUse(addObj).then(r => {
        if (r.code === 0) {
            ElMessage({
            type: 'success',
            message: '添加成功'
            })
            getDisUseKeywordData()
        }
    })
  })
}

const handleDelete = (id) => {
    let ids = []
    if (id === undefined) {
        ids = selectionData.value
    } else {
        ids.push(id)
    }
    if(ids.length === 0) {
        ElMessage({
            type: 'warning',
            message: '请选择要删除的数据'
        })
        return
    }
    ElMessageBox.confirm(
        '确认删除吗？',
        '',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
        ).then(()=>{
            delDisUse(ids).then((r) => {
                if(r.code === 0) {
                    ElMessage({
                        message:"删除成功！",
                        type:"success"
                    })
                    getDisUseKeywordData()
                }
            })
        })
        .catch(()=>{})
}

const handleSelectionChange = (value) => {
    selectionData.value = []
    value.forEach(item => {
        selectionData.value.push(item.id)
    })
}

</script>

<style scoped>
.list-footer {
    display: flex;
    background-color: #fff;
}
.pages {
    margin-left: auto;
    margin-right: 37px;
}
</style>