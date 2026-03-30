<template>
    <div class="gva-table-box">
        <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="add">添加年份</el-button>
        </div>
        <el-table
            :data="list"
            style="width: 100%"
            row-key="id"
            size="small"
        >
            <el-table-column prop="id" label="ID" />
            <el-table-column prop="name" label="年份" />
            <el-table-column prop="disabled" label="状态" >
                <template #default="scope">
                    <span :style="scope.row.color">{{ scope.row.status }}</span>
                </template>
            </el-table-column>
            <el-table-column prop="add_time" label="添加时间" />
            <el-table-column prop="add_username" label="添加人" />
            <el-table-column width="100" label="管理" >
                <template #default="scope">
                <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
                </template>
            </el-table-column>
        </el-table>
    
        <el-dialog v-model="addFlag" :close-on-click-modal="false" width="60%" @close="handleClose">
            <el-form ref="formRef" label-width="100px" :model="addObj" :rules="formRules">
                <el-form-item label="年份" prop="name">
                    <el-input placeholder="年份" required v-model="addObj.name"/>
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
                    <el-button @click="onAddReset(formRef)">重置</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>
    </div>
    </template>
    
    <script setup>
    import {getYearsList, addYear, isExistName, editYear} from '@/api/years'
    import {formatTimeToStr} from '../../utils/date'
    import { useUserStore } from '@/pinia/modules/user'
    import { ElMessageBox, ElMessage } from 'element-plus'
    import {ref} from 'vue'

    const userStore = useUserStore()
    
    const list = ref([])
    const getYears = async() => {
        const yearList = await getYearsList()
        if(yearList.code === 0) {
            yearList.data.forEach(element => {
                element.add_time = formatTimeToStr(element.add_time * 1000)
                if (element.disabled) {
                    element.color = "color:#F56C6C"
                    element.status = "已禁用"
                } else {
                    element.color = "color: #1E9FFF"
                    element.status = "使用中"
                }
            })
            list.value = yearList.data
        }
    }
    getYears()
    
    const addFlag = ref(false)
    const addObj = ref({})
    const formRef = ref(null)
    const checkNameIsExist = async(rule, value, callback) => {
        if (!value) {
            return callback(new Error("年份不能为空！"))
        }
        
        if (!oldRow.value.name || (oldRow.value.name && oldRow.value.name !== value)) {
            const exist = await isExistName(value)
            if (exist.code === 0) {
                return callback(exist.data === true ? new Error("年份已存在！") : "")
            }
        }
    }
    const formRules = {
        name:[{ validator: checkNameIsExist, trigger: 'blur' }]
    }
    const add = () => {
        addFlag.value = true
    }
    const onAdd = () => {
        if (addObj.value.id) {
            return onEdit()
        }
        addObj.value.add_username = userStore.userInfo.nickName
        addYear(addObj.value).then((r) => {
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
                    addFlag.value = false
                    getYears()
                    addObj.value = {}
                })
            }
        })
    }
    const onEdit = async() => {
        const r = await editYear(addObj.value)
        if (r.code === 0) {
            oldRow.value = addObj.value = {}
            addFlag.value = false
            ElMessage({message:"修改成功！", type:"success"})
        }
    }
    const onAddReset = (formEl) => {
        addObj.value = {}
        formEl.resetFields()
    }
    
    const oldRow = ref({})
    const handleEdit = (row) => {
        addObj.value.id = row.id
        addObj.value.name = row.name
        addObj.value.disabled = row.disabled
        
        addFlag.value = true
        oldRow.value = row
    }

    const handleClose = () => {
        onAddReset(formRef.value)
        oldRow.value = {}
    }
    
    </script>
    