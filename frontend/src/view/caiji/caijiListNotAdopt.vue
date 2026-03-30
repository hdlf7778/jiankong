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
                <el-form-item label="地区">
                    <Area @change="handleAreaChange" style="width: 150px;" :settings="{multiple:true,level:2}" />
                </el-form-item>
                <el-form-item label="采集开始时间">
                    <el-date-picker
                    v-model="caijiTimeStart"
                    type="datetime"
                    style="width:180px"
                    />
                </el-form-item>
                <el-form-item label="采集结束时间">
                    <el-date-picker
                    v-model="caijiTimeEnd"
                    type="datetime"
                    style="width:180px"
                    />
                </el-form-item>

                <el-form-item label="发布开始时间">
                    <el-date-picker
                    v-model="pubTimeStart"
                    style="width:130px"
                    />
                </el-form-item>
                <el-form-item label="发布结束时间">
                    <el-date-picker
                    v-model="pubTimeEnd"
                    style="width:130px"
                    value-format="YYYY-MM-DD"
                    />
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
                    <div class="icon-item">
                        <el-link type="primary" :href="scope.row.url" target="_blank">{{ scope.row.title }}</el-link>
                        <el-tooltip
                            class="box-item"
                            effect="dark"
                            content="该文章来自旧采集"
                            placement="top"
                            v-if="scope.row.url_md5 && scope.row.url_md5 !== '0' ? false : true"
                        >
                        <el-icon style="color:rgb(255, 196, 246)"><InfoFilled /></el-icon>
                        </el-tooltip>
                    </div>
                </template>
                </el-table-column>
                <el-table-column prop="nodeid" label="网站ID" width="60"/>
                <el-table-column prop="name" label="网站名称" width="180"/>
                <el-table-column prop="time" label="采集时间" width="150"/>
                <el-table-column prop="add_time" label="发布时间" width="150"/>
                <el-table-column label="管理" width="150">
                    <template #default="scope">
                    <el-button type="primary" plain size="small" @click="handleAdoptSelectCat(scope.row.id)">认领</el-button>
                    <el-button type="danger" plain size="small" @click="handleAdopt(scope.row.id, 0)">弃用</el-button>
                    </template>
                </el-table-column>
            </el-table>

            <div class="list-footer">
                <div style="display: flex;align-items: center;">
                    <el-button type="primary" plain size="small" @click="handleAdoptSelectCat(0)">批量认领</el-button>
                    <el-button type="danger" plain size="small" @click="handleAdopt(0, 0)">批量弃用</el-button>
                    <el-button type="primary" plain size="small" @click="handlePush()">批量推送备用库</el-button>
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

        <el-dialog v-model="showSelectCat" width="400px" title="选择栏目">
            <el-tree node-key="id" :data="catOptions" :props="catTreeProps" show-checkbox @check="check" />
            <div class="list-footer">
                <div style="display: flex;">
                    <el-button style="margin-top: 15px;" type="primary" label="全选/不选" @click="handleAdopt(adoptID, 1)" >提交</el-button>
                </div>
            </div>
        </el-dialog>
    </div>
</template>

<script setup>

import { ref } from 'vue'
import { getCaijiList, caijiAdopt, pushBackup } from '@/api/caiji'
import { getCatData } from '@/api/cat'
import { formatTimeToStr } from '../../utils/date'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import Area from '@/components/area/area.vue'

const userStore = useUserStore()

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const caijiListData = ref([])
const orderKey = ref("id")
const order = ref(true)
const searchInfo = ref({})
const caijiTimeStart = ref(null)
const caijiTimeEnd = ref(null)
const pubTimeStart = ref(null)
const pubTimeEnd = ref(null)
const checkCatids = ref([])

const catTreeProps = {
    children: 'children',
    label: 'name',
}

const getNewsList = async() => {
    const caijiData = await getCaijiList({ adopt: false, page: page.value, pageSize: pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo.value })
    if (caijiData.code === 0) {
        total.value = caijiData.data.total
        if (total.value === 0) {
            caijiListData.value = []
            return
        }
        caijiData.data.list.forEach(item => {
            item.time = formatTimeToStr(item.time * 1000)
            item.add_time = formatTimeToStr(item.add_time * 1000, 'yyyy-MM-dd')
        })
        caijiListData.value = caijiData.data.list
    }
}
getNewsList()

const handlePageChange = (val) => {
    page.value = val
    getNewsList()
}

const handleSizeChange = (val) => {
    pageSize.value = val
    getNewsList()
}

const handleAreaChange = (value) => {
    if (value === null) {
        searchInfo.value.areaids = []
    } else {
        let province = []
        value.forEach(item => {
            if (item.length === 1) {
                province.push(item[0])
            }
        })
        for (let i = 0; i < value.length; i++) {
            if (value[i].length > 1 && province.indexOf(value[i][0]) > -1) {
                value.splice(i, 1)
            }
        }
        searchInfo.value.areaids = value
    }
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

    searchInfo.value.pubTimeStart = 0
    searchInfo.value.pubTimeEnd = 0
    if (pubTimeStart.value !== null) {
        searchInfo.value.pubTimeStart = (new Date(pubTimeStart.value)).getTime()/1000
    }
    if (pubTimeEnd.value !== null) {
        searchInfo.value.pubTimeEnd = (new Date(pubTimeEnd.value+" 23:59:59")).getTime()/1000
    }
    
    getNewsList()
}

// 批量选择
const checkIds = ref([])
const handleSelectionChange = (objs) => {
    checkIds.value = []
    objs.forEach((item) => {
        checkIds.value.push(item.id)
    })
}

const showSelectCat = ref(false)
const catOptions = ref([])
const adoptID = ref(0)
// 认领 打开选择栏目的页面
const handleAdoptSelectCat = (id) => {
    if(id === 0 && checkIds.value.length === 0) {
        ElMessageBox.alert('请先选择文章', '', {
            autofocus: false,
            type: 'warning',
            confirmButtonText: '',
            showConfirmButton: false,
            callback:()=>{}
        })
        return
    }
    adoptID.value = id
    
    showSelectCat.value = true
    getCatData().then((r) => {
        if (r.code === 0) {
            catOptions.value = r.data
        }
    })
}

// 弃用操作
const handleAdopt = (id, status) => {
    const now = parseInt(new Date().getTime()/1000)
    const ids = []
    if(id === 0) {
        ids.push(...checkIds.value)
    } else {
        ids[0] = id
    }
    
    if (status === 1) {
        caijiAdopt({id:ids,adopt:1,adopt_time:now,adopt_user:userStore.userInfo.nickName,typejobids:checkCatids.value}).then((r) => {
            if (r.code === 0) {
                ElMessage({message:"认领成功！", type:"success"})
                getNewsList()
                showSelectCat.value = false
            }
        })
    } else {
        ElMessageBox.confirm(
            '确定弃用吗？',
            'Warning',
            {
            confirmButtonText: '是',
            cancelButtonText: '否',
            type: 'warning',
            }
        ).then(() => {
            caijiAdopt({id:ids,disuse:1,disuse_user:userStore.userInfo.nickName}).then((r) => {
                if (r.code === 0) {
                    ElMessage({message:"弃用成功！", type:"success"})
                    getNewsList()
                }
            })
        })
        .catch(() => {
            ElMessage({message:"取消弃用！", type:"info"})
        })
    }
}

const handlePush = () => {
    if (checkIds.value.length === 0) {
        ElMessageBox.alert('请先选择文章', '', {
            autofocus: false,
            type: 'warning',
            confirmButtonText: '',
            showConfirmButton: false,
            callback:()=>{}
        })
        return
    }

    pushBackup(checkIds.value).then((r) => {
        if (r.code === 0) {
            ElMessage({message:"推送成功！", type:"success"})
            getNewsList()
        }
    })
}

const onReset = () => {
    searchInfo.value = {}
    caijiTimeDefault.value = []
    pubTimeDefault.value = []
}

// 认领弹窗里的栏目选择
const check = (value, obj) => {
    checkCatids.value = obj.checkedKeys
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
.el-form--inline .el-form-item {
    margin-right: 15px;
}
.el-link {font-size: 12px;}

.pages {
    margin-left: auto;
    margin-right: 37px;
}

.el-cascader-menu__wrap.el-scrollbar__wrap {
    height: 350px;
}

</style>

<style>
.ck-editor {
    overflow: hidden;
}
.cat>.cell {
    line-height: 18px;
}
</style>

<style scoped lang="scss">

.icon-item {
    display: flex;
    align-items: center;
    .el-icon{
        margin-left: 8px;
    }
}

.box-item {
    width: 110px;
    margin-top: 10px;
}

</style>