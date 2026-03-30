<template>
    <div>
        <div class="gva-search-box">
            <el-form :inline="true" :model="searchInfo">
                <el-form-item label="网站ID">
                <el-input size="small" placeholder="网站ID" v-model.number="searchInfo.nodeid" />
                </el-form-item>
                <el-form-item label="网站状态">
                    <el-select placeholder="请选择" v-model="searchInfo.httpstatus" size="small">
                    <el-option
                        v-for="item in webStatus"
                        :key="item.value"
                        :label="item.title"
                        :value="item.value"
                    />
                    </el-select>
                </el-form-item>
                <el-form-item label="日期">
                <div class="block">
                    <el-date-picker
                    v-model="dateDefault"
                    type="date"
                    range-separator="To"
                    start-placeholder="Start date"
                    end-placeholder="End date"
                    value-format="YYYY-MM-DD"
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
            :data="statData"
            @sort-change="handleSortChange"
            >
            <el-table-column prop="nodeid" width="70" label="网站id" />
            <el-table-column prop="name" label="网站名称" >
                <template #default="scope">
                <el-link type="primary" :href="scope.row.url" target="_blank">{{ scope.row.name }}</el-link>
            </template>
            </el-table-column>
            <el-table-column prop="fail" label="请求失败次数" sortable="custom" />
            <el-table-column prop="date" label="日期" />
            <el-table-column prop="httpstatus" label="网站状态" />
            <el-table-column prop="updated_at" label="更新时间" />
            <el-table-column prop="info" label="失败信息" class-name="info" />
            </el-table>
            <div class="list-footer" style="display: flex;">
                <div class="pages" style="margin-left: auto;margin-right: 37px;">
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
import {ref, reactive} from 'vue'
import {getCountStat} from '@/api/stat'
import {formatTimeToStr} from '../../utils/date'

const nowDate = new Date()
const today = formatTimeToStr(new Date(nowDate.getFullYear(), nowDate.getMonth(), nowDate.getDate()), "yyyy-MM-dd")
const dateDefault = ref(today)

const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const orderKey = ref("updated_at")
const order = ref(true)
const statData = ref([])
const searchInfo = reactive({
    date:today,
    nodeid:0
})
const webStatus = [
    {value:0, title:'请选择'},
    {value:97, title:'规则错误'},
    {value:96, title:'网站请求失败'},
    {value:7, title:'200 空白页'},
    {value:2, title:'403 Forbidden 禁止访问'},
    {value:1, title:'404找不到页面'},
    {value:8, title:'页面解析失败'},
]
const webStatusTips = {98:'规则正确',97:'规则错误',96:'网站请求失败',7:'200 空白页',2:'403 Forbidden 禁止访问',1:'404找不到页面',8:'页面解析失败'}

const getList = async() => {
    const res = await getCountStat({page:page.value, pageSize:pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo})
    total.value = res.data.total
    if(res.code === 0) {
        statData.value = res.data.list
        statData.value.forEach(item => {
            item.httpstatus = webStatusTips[item.httpstatus] !== undefined ? webStatusTips[item.httpstatus] : ''
        })
    }
}
getList()

const onSubmit = () => {
    searchInfo.date = dateDefault.value
    getList()
}
const onReset = () => {
    searchInfo.date = today
    searchInfo.nodeid = 0
}

const handlePageChange = (val) => {
    page.value = val
    getList()
}

const handleSizeChange = (val) => {
    pageSize.value = val
    getList()
}
const handleSortChange = (sortObj) => {
    orderKey.value = sortObj.prop
    if(sortObj.order === 'descending') {
        order.value = true
    }else {
        order.value = false
    }
    getList()
}

</script>

<style scoped>
.el-link {
    font-size: 12px;
}
</style>

<style>
.el-table__cell .cell {
    max-height: 300px;
    overflow: auto;
}
</style>