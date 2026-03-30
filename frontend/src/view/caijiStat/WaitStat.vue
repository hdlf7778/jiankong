<template>
    <div>
        <div class="gva-search-box">
            <el-form :inline="true" :model="searchInfo">
                <el-form-item label="网站ID">
                <el-input size="small" placeholder="网站ID" v-model.number="searchInfo.nodeid" />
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
            <el-table-column prop="name" label="网站名称" />
            <el-table-column prop="wait_time" label="抓取消耗时间(毫秒)" sortable="custom" />
            <el-table-column prop="date" label="日期" />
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
import {getTimeStat} from '@/api/stat'
import {formatTimeToStr} from '../../utils/date'

const nowDate = new Date()
const today = formatTimeToStr(new Date(nowDate.getFullYear(), nowDate.getMonth(), nowDate.getDate()), "yyyy-MM-dd")
const dateDefault = ref(today)

const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const orderKey = ref("wait_time")
const order = ref(true)
const statData = ref([])
const searchInfo = reactive({
    date:today,
    nodeid:0
})
const getList = async() => {
    const res = await getTimeStat({page:page.value, pageSize:pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo})
    total.value = res.data.total
    if(res.code === 0) {
        statData.value = res.data.list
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