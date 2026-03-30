<template>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="add">新增一级地区</el-button>
      </div>
        <el-table
            :data="tree"
            style="width: 100%"
            row-key="areaid"
            lazy
            :load="load"
            :tree-props="{ children: 'children', hasChildren: 'child' }"
            size="small"
        >
            <el-table-column prop="areaid" label="ID" />
            <el-table-column prop="name" label="地区名称" />
            <el-table-column prop="table_prefix" label="简称" />
            <el-table-column prop="citycode" label="城市代码" />
            <el-table-column label="管理" >
                <template #default="scope">
                <el-button type="primary" plain  size="small" @click="handleAddChild(scope.row.areaid)">添加子地区</el-button>
                <el-button type="primary" plain size="small" @click="handleEdit(scope.row)">编辑</el-button>
                <el-button size="small" type="danger" @click="handleDelete(scope.row.areaid, scope.row.parentid)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>

        <el-dialog v-model="addChild" :close-on-click-modal="false" width="60%">
            <el-form label-width="100px" :model="addChildObj">
                <el-form-item label="地区名称">
                    <el-input placeholder="地区名称" v-model="addChildObj.name" />
                </el-form-item>
                <el-form-item label="表前缀名称">
                    <el-input placeholder="表前缀名称" v-model="addChildObj.table_prefix" />
                </el-form-item>
                <el-form-item label="排序">
                    <el-input placeholder="排序" v-model.number="addChildObj.sort" />
                </el-form-item>
                <el-form-item label="城市代码">
                    <el-input placeholder="城市代码" v-model="addChildObj.citycode" />
                </el-form-item>
                <el-form-item label="使用状态">
                    <el-switch
                        v-model="addChildObj.disabled"
                        active-text="启用"
                        inactive-text="禁用"
                        :active-value="0"
                        :inactive-value="2"
                    />
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" @click="onAddChildSubmit">提交</el-button>
                    <el-button @click="onAddChildReset">重置</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>

        <el-dialog v-model="edit" :close-on-click-modal="false" width="60%">
            <el-form label-width="100px" :model="addChildObj">
                <el-form-item label="地区名称">
                    <el-input placeholder="地区名称" v-model="addChildObj.name" />
                </el-form-item>
                <el-form-item label="表前缀名称">
                    <el-input placeholder="表前缀名称" v-model="addChildObj.table_prefix" />
                </el-form-item>
                <el-form-item label="排序">
                    <el-input placeholder="排序" v-model.number="addChildObj.sort" />
                </el-form-item>
                <el-form-item label="城市代码">
                    <el-input placeholder="城市代码" v-model="addChildObj.citycode" />
                </el-form-item>
                <el-form-item label="使用状态">
                    <el-switch
                        v-model="addChildObj.disabled"
                        active-text="启用"
                        inactive-text="禁用"
                        :active-value="0"
                        :inactive-value="2"
                    />
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" @click="onEditSubmit">提交</el-button>
                    <el-button @click="onAddChildReset">重置</el-button>
                </el-form-item>
            </el-form>
        </el-dialog>
    </div>
</template>

<script setup>

import {getProvinceList, getCityList, addArea, delArea, editArea} from '@/api/area'
import { ElMessageBox, ElMessage } from 'element-plus'
import {ref} from 'vue'

const tree = ref([])
const getProvince = async() => {
    const areas = await getProvinceList()
    console.log(areas);
    if (areas.code === 0) {
        tree.value = areas.data
    }
}
getProvince()

const edit = ref(false)
const addChild = ref(false)
const addChildObj = ref({sort:0})
const nodeMap = new Map()

const load = (row, treeNode, reslove) => {
    console.log(row);
    nodeMap.set(row.areaid, {row, treeNode, reslove})
    getCityList(row.areaid).then((result) => {
        if(result.code === 0) {
            reslove(result.data)
        }
        
    })
}

const onAddChildSubmit = () => {
    console.log(addChildObj.value);
    addArea(addChildObj.value).then((r) => {
        if (r.code === 0) {
            ElMessageBox.confirm(
            '添加成功！是否继续添加？',
            '',
            {
            confirmButtonText: '是',
            cancelButtonText: '否',
            type: 'success',
            }
        )
        .then(() => {})
        .catch(() => {
            addChild.value = false
            const pid = addChildObj.value.parentid
            if (nodeMap.get(pid)) {
                const {row, treeNode, reslove} = nodeMap.get(pid)
                load(row, treeNode, reslove)
            }
            getProvince()
        })
        }
    })
}
const handleAddChild = (areaid) => {
    addChild.value = true
    addChildObj.value.parentid = areaid
}
const add = () => {
    addChild.value = true
    addChildObj.value = {parentid:0,sort:0}
}

const handleEdit = (row) => {
    edit.value = true
    addChildObj.value = row
}

const onEditSubmit = () => {
    editArea(addChildObj.value).then((r) => {
        if(r.code === 0) {
            ElMessageBox.confirm(
            '修改成功！是否继续修改？',
            '',
            {
            confirmButtonText: '是',
            cancelButtonText: '否',
            type: 'success',
            }
            ).then(()=>{})
            .catch(()=>{
                edit.value = false
                if(nodeMap.get(addChildObj.value.parentid)) {
                    const {row, treeNode, reslove} = nodeMap.get(addChildObj.value.parentid)
                    load(row, treeNode, reslove)
                }
            })
            getProvince()
        }
    })
}

//删除一个地区
const handleDelete = (areaid, pid) => {
    ElMessageBox.confirm(
        '确定要删除一个地区吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        delArea(areaid).then((r) => {
            if(r.code === 0) {
                ElMessage({message:"删除成功！",type:"success"})
                if(pid === 0) {
                    getProvince()
                } else if(nodeMap.get(pid)) {
                    const {row, treeNode, reslove} = nodeMap.get(pid)
                    load(row, treeNode, reslove)
                }
            }
        })
    })
    .catch(() => {})
}

const onAddChildReset = () => {
    addChildObj.value = {sort:0}
}

</script>