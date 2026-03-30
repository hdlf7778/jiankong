<template>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="add">添加栏目</el-button>
      </div>
        <el-table
            :data="tree"
            style="width: 100%"
            row-key="id"
            size="small"
        >
            <el-table-column prop="id" label="ID" />
            <el-table-column prop="name" label="栏目名称" />
            <el-table-column prop="tid" label="对应考试类型ID" />
            <el-table-column prop="ordid" label="排序" />
            <el-table-column label="管理" width="300">
                <template #default="scope">
                <el-button type="primary" plain  size="small" @click="handleAddChild(scope.row.id)">添加子栏目</el-button>
                <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
                <el-button size="small" type="danger" @click="handleDelete(scope.row.id)">删除</el-button>
                <el-button size="small" type="warning" @click="handleAdopt(scope.row.id)">弃用</el-button>
                </template>
            </el-table-column>
        </el-table>

        <el-dialog v-model="addChild" :close-on-click-modal="false" width="60%">
            <el-form label-width="120px" :model="addChildObj">
                <el-form-item label="上级栏目">
                    <el-cascader :props="props" clearable v-model="addChildObj.pid" @change="handleParentChange" placeholder="作为一级栏目" />
                </el-form-item>
                <el-form-item label="栏目名称">
                    <el-input placeholder="栏目名称" v-model="addChildObj.name" />
                </el-form-item>
                <el-form-item label="对应考试栏目ID">
                    <el-input placeholder="对应考试栏目ID" v-model.number="addChildObj.tid" />
                    <span style="color:#E6A23C">只有一级栏目需要添加</span>
                </el-form-item>
                <el-form-item label="排序">
                    <el-input placeholder="排序" v-model.number="addChildObj.ordid" />
                </el-form-item>
                
                <el-form-item>
                    <el-button type="primary" @click="onAddChildSubmit">提交</el-button>
                    <el-button @click="onAddChildReset">重置</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>
    </div>
</template>

<script setup>

import { getCatData,getCatList,saveCat,deleteCat,hide } from '@/api/cat'
import { ElMessageBox, ElMessage } from 'element-plus'
import {ref} from 'vue'

const props = {
    lazy: true,
    checkStrictly: true,
    lazyLoad(node, resolve) {
        
        getCatList(node.value).then((r) => {
            if(r.code === 0) {
                r.data.forEach((item) => {
                    item.value = item.id
                    item.label = item.name
                    item.leaf = node.level >= 2
                })
                resolve(r.data)
            }
        })
        
    }
}


const tree = ref([])
const getCat = async() => {
    const cats = await getCatData()
    console.log(cats);
    if (cats.code === 0) {
        tree.value = cats.data
    }
}
getCat()

const addChild = ref(false)
const addChildObj = ref({id:0, pid:0, ordid:0})
const catsChild = ref([])

const onAddChildSubmit = () => {
    console.log(addChildObj.value);
    saveCat(addChildObj.value).then((r) => {
        if (r.code === 0) {
            ElMessage({message:"删除成功！",type:"success"})
            addChild.value = false
            getCat()
        }
    })
}
const handleAddChild = (pid) => {
    addChild.value = true
    addChildObj.value = {id:0, pid:pid, ordid:0}
}
const add = () => {
    addChild.value = true
    addChildObj.value = {id:0, pid:0, ordid:0}
    getCatChildren(0)
}

const handleParentChange = (parent) => {
    if (parent === null) {
        addChildObj.value.pid = 0
    } else {
        addChildObj.value.pid = parent[parent.length-1]
    }
    
}

const getCatChildren = async(pid) => {
    const res = await getCatList(pid)
    if(res.code === 0) {
        catsChild.value = res.data
    }
}

const handleEdit = (row) => {
    addChild.value = true
    addChildObj.value = row
}

//删除一个栏目
const handleDelete = (id) => {
    ElMessageBox.confirm(
        '确定要删除一个栏目吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        deleteCat(id).then((r) => {
            if(r.code === 0) {
                ElMessage({message:"删除成功！",type:"success"})
                getCat()
            }
        })
    })
    .catch(() => {})
}

const handleAdopt = (id) => {
    ElMessageBox.confirm(
        '确定要弃用吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        hide(id).then((r) => {
            if(r.code === 0) {
                ElMessage({message:"弃用成功！",type:"success"})
                getCat()
            }
        })
    })
    .catch(() => {
        ElMessage({message:"取消弃用！",type:"info"})
    })
}

const onAddChildReset = () => {
    addChildObj.value = ref({id:0, pid:0, ordid:0})
}

</script>

<style scoped>
.el-button + .el-button {
    margin-left: 5px;
}
</style>