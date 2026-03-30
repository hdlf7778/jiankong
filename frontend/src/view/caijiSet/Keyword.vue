<template>
    <div>
        <div class="gva-table-box">
            <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="handleAdd">添加关键词</el-button>
            </div>
            <el-table
                :data="keywordList"
                style="width: 100%"
                row-key="id"
                size="small"
            >
                <el-table-column prop="id" label="ID" />
                <el-table-column prop="typeid" label="考试类型ID" />
                <el-table-column prop="catid" label="栏目ID" />
                <el-table-column width="700" prop="keywords" label="关键词" />
                <el-table-column label="管理" >
                    <template #default="scope">
                    <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
                    <el-button size="small" type="danger" @click="handleDelete(scope.row.id)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>

            <div class="list-footer">
                <div style="display: flex;">
                    <el-checkbox label="全选/不选" size="large" />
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

        <el-dialog v-model="addKeyword" :close-on-click-modal="false" width="60%">
            <el-form label-width="100px" :model="addObj">
                <el-form-item label="栏目名称">
                    <el-cascader :props="props" :options="catTree" clearable v-model="catid" @change="handleCatChange" placeholder="请选择" />
                </el-form-item>
                <el-form-item label="关键词">
                    <el-input placeholder="关键词" v-model.number="addObj.keywords" />
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" @click="onAdd">提交</el-button>
                    <el-button @click="onAddReset">重置</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>
    </div>
</template>

<script setup>
import {reactive, ref} from 'vue'
import { getKeywordList,saveKeyword,deleteKeyword } from '@/api/keyword'
import { getCatData } from '@/api/cat'
import { ElMessage,ElMessageBox } from 'element-plus'

const props = {
    checkStrictly: true,
    value: "id",
    label: 'name'
}

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const searchInfo = reactive({
    orderKey:"id",
    desc:true
})
const keywordList = ref([])
const getKeywordData = async(f) => {
    console.log(f);
    const r = await getKeywordList({page:page.value, pageSize:pageSize.value, orderKey:"id", desc:true})
    console.log(r.data)
    if(r.code === 0) {
        keywordList.value = r.data.list
        total.value = r.data.total
    }
    
}
getKeywordData()


const handleSizeChange = (val) => {
    pageSize.value = val
    getKeywordData()
}

const handlePageChange = (val) => {
    page.value = val
    getKeywordData()
}

const addKeyword = ref(false)
const addObj = reactive({
    keywords:"",
    typeid:0,
    catid:0,
    id:0
})

// 编辑
const handleEdit = (obj) => {
    addKeyword.value = true
    addObj.keywords = obj.keywords
    addObj.id = obj.id
    addObj.typeid = obj.typeid
    addObj.catid = obj.catid

    catid.value = []
    catid.value.push(obj.typeid)
    catid.value.push(obj.catid)
}
// 添加
const handleAdd = () => {
    addKeyword.value = true

    catid.value = []
    addObj.id = 0
    addObj.typeid = 0
    addObj.catid = 0
    addObj.keywords = ""
}

const catid = ref([])
const catTree = ref([])
const getCatTree = async() => {
    const r = await getCatData()
    if(r.code === 0) {
        catTree.value = r.data
    }
}
getCatTree()

const handleCatChange = (val) => {
    if(val === null) {
        addObj.typeid = 0
        addObj.catid = 0
    } else {
        addObj.typeid = val[0]
        addObj.catid = val.length === 1 ? 0 : val[1]
    }
}
const onAddReset = () => {
    catid.value = []
    addObj.keywords = ""
    addObj.typeid = 0
    addObj.catid = 0
}
const onAdd = () => {
    saveKeyword(addObj).then((r) => {
        if(r.code === 0) {
            ElMessage({
                message:"操作成功！",
                type:"success"
            })
            addKeyword.value = false
            getKeywordData()
        }
    })
}

const handleDelete = (id) => {
    ElMessageBox.confirm(
            '确认删除吗？',
            '',
            {
            confirmButtonText: '是',
            cancelButtonText: '否',
            type: 'warning',
            }
            ).then(()=>{
                deleteKeyword(id).then((r) => {
                    if(r.code === 0) {
                        ElMessage({
                            message:"删除成功！",
                            type:"success"
                        })
                        getKeywordData()
                    }
                })
            })
            .catch(()=>{})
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