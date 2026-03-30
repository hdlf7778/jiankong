<template>
<div class="gva-table-box">
    <div class="gva-btn-list">
    <el-button type="primary" icon="plus" @click="add">添加考试类型</el-button>
    </div>
    <el-table
        :data="typeData"
        style="width: 100%"
        row-key="id"
        size="small"
    >
        <el-table-column prop="id" label="ID" />
        <el-table-column prop="name" label="栏目名称" />
        <el-table-column prop="disabled" label="状态" >
            <template #default="scope">
                <span :style="scope.row.color">{{ scope.row.status }}</span>
            </template>
        </el-table-column>
        <el-table-column label="管理" >
            <template #default="scope">
            <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row.id)">删除</el-button>
            </template>
        </el-table-column>
    </el-table>

    <el-dialog v-model="addTypeFlag" :close-on-click-modal="false" width="60%">
        <el-form label-width="100px" :model="addObj">
            <el-form-item label="栏目名称">
                <el-input placeholder="栏目名称" required v-model="addObj.name" />
            </el-form-item>
            <el-form-item label="排序">
                <el-input placeholder="排序" v-model.number="addObj.sort" />
            </el-form-item>
            <el-form-item label="使用状态">
                <el-switch
                    v-model="addObj.disabled"
                    active-text="启用"
                    inactive-text="禁用"
                    :active-value="0"
                    :inactive-value="1"
                />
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
import {getType, addType, delType} from '@/api/type'
import { ElMessageBox, ElMessage } from 'element-plus'
import {ref} from 'vue'

const typeData = ref([])
const getTypeJob = async() => {
    const typeDataRes = await getType()
    if(typeDataRes.code === 0) {
        typeDataRes.data.forEach(element => {
            if (element.disabled) {
                element.color = "color:#F56C6C"
                element.status = "已禁用"
            } else {
                element.color = "color: #1E9FFF"
                element.status = "使用中"
            }
        })
        typeData.value = typeDataRes.data
    }
}
getTypeJob()

const addTypeFlag = ref(false)
const addObj = ref({
    name: "",
    sort: 0,
    disabled: 0
})
const add = () => {
    addTypeFlag.value = true
}
const onAdd = () => {
    addType(addObj.value).then((r) => {
        if (r.code === 0) {
            ElMessageBox.confirm(
                '操作成功！是否继续添加？',
                '',
                {
                confirmButtonText: '是',
                cancelButtonText: '否',
                type: 'success',
                }
            )
            .then(() => {})
            .catch(() => {
                addTypeFlag.value = false
                getTypeJob()
            })
        }
    })
}
const onAddReset = () => {
    addObj.value = {
        id:0,
        name: "",
        sort: 0,
        disabled: 0
    }
}

const handleDelete = (id) => {
    ElMessageBox.confirm(
        '确认删除考试类型？',
        '',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'success',
        }
    )
    .then(() => {
        delType(id).then((r) => {
            if (r.code === 0) {
                ElMessage({"message":r.msg, "type":"success"})
                getTypeJob()
            }
        })
    })
    .catch(() => {})
}

const handleEdit = (row) => {
    addObj.value.id = row.id
    addObj.value.name = row.name
    addObj.value.sort = row.sort
    addObj.value.disabled = row.disabled
    
    addTypeFlag.value = true
}

</script>
