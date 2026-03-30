<template>
    <div>
        <div class="gva-search-box">
            <el-form :inline="true" :model="searchInfo">
                <el-form-item label="认领词">
                <el-input clearable size="small" placeholder="认领词" v-model="searchInfo.name" />
                </el-form-item>
                <el-form-item label="认领词类型">
                    <el-select v-model="searchInfo.type" size="small" clearable style="width:100px" >
                    <el-option
                        v-for="item in types"
                        :key="item.value"
                        :label="item.label"
                        :value="item.value"
                    />
                    </el-select>
                </el-form-item>
                <el-form-item label="考试栏目">
                    <Cat @change="handleCatChangeSearch" :catValue="searchCat" />
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" icon="search" @click="getKeywordData">搜索</el-button>
                    <el-button icon="refresh" @click="onResetSearch">重置</el-button>
                </el-form-item>
            </el-form>
        </div>
        <div class="gva-table-box">
            <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="handleAdd">添加认领词</el-button>
            </div>
            <el-table
                :data="keywordList"
                style="width: 100%"
                row-key="id"
                size="small"
            >
                <el-table-column width="60" prop="listorder" label="排序" >
                    <template #default="scope">
                        <el-input size="small" v-model="scope.row.listorder" @blur="handleSort(scope.row)" />
                    </template>
                </el-table-column>
                <el-table-column width="100" prop="ID" label="ID" />
                <el-table-column width="200" prop="name" label="关键词" />
                <el-table-column width="100" prop="typeString" label="类型" >
                    <template #default="scope">
                    <el-tag :type="scope.row.tagColor">{{ scope.row.typeString }}</el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="cat_name" label="绑定栏目" />
                <el-table-column width="200" label="管理" >
                    <template #default="scope">
                        <el-button type="primary" plain size="small" @click="handleCopy(scope.row)">复制</el-button>
                        <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
                        <el-button size="small" type="danger" @click="handleDelete(scope.row.ID)">删除</el-button>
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
                    <el-input placeholder="关键词" v-model="addObj.name" />
                </el-form-item>
                <el-form-item label="类型" >
                    <el-radio-group v-model="addObj.type" @change="handleTypeChange">
                    <el-radio label="1">栏目词</el-radio>
                    <el-radio label="2">项目词</el-radio>
                    <el-radio label="3">组合词</el-radio>
                    </el-radio-group>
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
import { getKeywordList,addWord,editWord,delWord,listorder } from '@/api/adoptWord'
import { getCatData,getParentCat } from '@/api/cat'
import { ElMessage,ElMessageBox } from 'element-plus'
import Cat from '@/components/cat/cat.vue'

const props = {
    checkStrictly: true,
    value: "id",
    label: 'name',
    multiple:true,
    // disabled:'pro'
}

const types = [
    {value:"1", label:"栏目词"},
    {value:"2", label:"项目词"},
    {value:"3", label:"组合词"},
]
const searchCat = ref(0)


const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const searchInfo = ref({})
const keywordList = ref([])
const getKeywordData = async(f) => {
    const r = await getKeywordList({page:page.value, pageSize:pageSize.value, orderKey:"listorder,id", desc:true, ...searchInfo.value})
    if(r.code === 0) {
        keywordList.value = r.data.list
        total.value = r.data.total

        keywordList.value.forEach(item => {
            if (item.type === '1') {
                item.typeString = '栏目词'
                item.tagColor = 'success'
            } else if (item.type === '2') {
                item.typeString = '项目词'
                item.tagColor = 'warning'
            } else if (item.type === '3') {
                item.typeString = '组合词'
                item.tagColor = 'danger'
            }
        })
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
const addObj = ref({
    catid:[],
    type:'1'
})

const getParentCatList = async(cid) => {
    const r = await getParentCat(cid)
    if (r.code === 0) {
        let pCat = []
        r.data.forEach(item => {
            pCat.push(item.id)
        })
        catid.value.push(pCat)
    }
}

// 编辑
const handleEdit = (obj) => {
    addKeyword.value = true
    addObj.value.name = obj.name
    addObj.value.id = obj.ID
    
    catid.value = []
    catids.value = []
    obj.AdoptRelates.forEach(item => {
        getParentCatList(item.catid)
        catids.value.push(item.catid)
    })
    addObj.value.catid = catids.value
    addObj.value.type = obj.type
}
//复制
const handleCopy = (obj) => {
    addKeyword.value = true
    addObj.value.name = obj.name
    addObj.value.id = 0
    
    catid.value = []
    catids.value = []
    obj.AdoptRelates.forEach(item => {
        getParentCatList(item.catid)
        catids.value.push(item.catid)
    })
    addObj.value.catid = catids.value
    addObj.value.type = obj.type
}
// 添加
const handleAdd = () => {
    addKeyword.value = true
    onAddReset()
    addObj.value.id = 0
}

const catid = ref([])
const catTree = ref([])
const getCatTree = async() => {
    const r = await getCatData()
    if(r.code === 0) {
        catTree.value = r.data
        editTree(catTree.value, '1')
    }
}
getCatTree()

const editTree = (data, flag) => {
    data.forEach((item) => {
        if (flag === '1') {
            if (item.pro === '1') {
                item.disabled = true    
            } else {
                item.disabled = false
            }
        } 

        if (flag === '2' || flag === '3') {
            if (item.pro === '0') {
                item.disabled = true    
            } else {
                item.disabled = false
            }
        }

        if (item.children) {
            editTree(item.children, flag)
        }
    })
}

const catids = ref([])
const handleCatChange = (val) => {
    catids.value = []
    if(val === null) {
        addObj.value.catid = []
    } else {
        val.forEach(item => {
            catids.value.push(item[item.length-1])
        })
        addObj.value.catid = catids.value
    }
}
const onAddReset = () => {
    catid.value = []
    addObj.value.name = ""
    addObj.value.type = '1'
    addObj.value.catid = []
}
const onAdd = () => {
    if (addObj.value.id) {
        editWord(addObj.value).then((r) => {
            if(r.code === 0) {
                ElMessage({
                    message:"操作成功！",
                    type:"success"
                })
                addKeyword.value = false
                getKeywordData()
            }
        })
    }else {
        addWord(addObj.value).then((r) => {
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
}

const handleDelete = (id) => {
    let ids = []
    ids.push(id)
    ElMessageBox.confirm(
            '确认删除吗？',
            '',
            {
            confirmButtonText: '是',
            cancelButtonText: '否',
            type: 'warning',
            }
            ).then(()=>{
                delWord(ids).then((r) => {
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

const handleTypeChange = (item) => {
    editTree(catTree.value, item)
    catid.value = []
}

const handleCatChangeSearch = (item) => {
    if (item === null) {
        searchInfo.value.catid = []
    } else {
        searchInfo.value.catid = [item[item.length-1]]
    }
}

const onResetSearch = () => {
    searchInfo.value = {}
    searchCat.value = 0
}

const handleSort = (val) => {
    listorder({'listorder':parseInt(val.listorder), 'ID':val.ID}).then(r => {
        if (r.code === 0) {
            ElMessage({type:'success','message':'操作成功'})
            getKeywordData()
        }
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