<template>
  <div>
    <div class="gva-search-box">
      <el-form :inline="true" :model="searchInfo">
        <el-form-item label="发布时间">
          <div class="block">
            <el-date-picker
              v-model="timeDefault"
              type="datetimerange"
              range-separator="To"
              start-placeholder="Start date"
              end-placeholder="End date"
            />
          </div>
        </el-form-item>
        <el-form-item label="年份">
          <el-select v-model="searchInfo.year" placeholder="Select" size="large">
            <el-option
              v-for="item in yearList"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="月份">
          <el-select v-model="searchInfo.month" placeholder="Select" size="large">
            <el-option
              v-for="item in monthList"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSearch">搜索</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="gva-table-box">
      <el-table
        style="width: 100%;"
        size="small"
        :data="list"
      >
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="total" label="总数">
          <template #default="scope">
            <span style="color:red;font-weight:bold;">{{ scope.row.total }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="n12" label="否+一般" />
        <el-table-column prop="n1" label="否" />
        <el-table-column prop="n2" label="一般公告" />
        <el-table-column prop="n3" label="重要公告" />
      </el-table>
    </div>
  </div>
</template>

<script setup>

import { ref } from 'vue'
import { getCount } from '@/api/article'

const nowDate = new Date()
const month = nowDate.getMonth() + 1
const searchInfo = ref({ year: nowDate.getFullYear() + '', month: month >= 1 && month <= 9 ? '0' + month : '' + month })
const list = ref([])
const yearList = [nowDate.getFullYear() + '', nowDate.getFullYear() - 1 + '', nowDate.getFullYear() - 2 + '', nowDate.getFullYear() - 3 + '', nowDate.getFullYear() - 4 + '']
const monthList = ['01', '02', '03', '04', '05', '06', '07', '08', '09', '10', '11', '12']

const timeDefault = ref(null)

const getArticleCount = async() => {
  const r = await getCount(searchInfo.value)
  console.log(r.data)
  if (r.code === 0) {
    if (r.data === '{}') {
      list.value = []
    } else {
      list.value = []

      Object.keys(r.data).forEach((key) => {
        const item = {}
        item.username = key
        item.n1 = r.data[key][0]
        item.n2 = r.data[key][1]
        item.n3 = r.data[key][2]
        item.total = r.data[key][0] + r.data[key][1] + r.data[key][2]
        item.n12 = r.data[key][0] + r.data[key][1]
        list.value.push(item)
      })
      list.value.sort((obj1, obj2) => {
        return obj2.total - obj1.total
      })
    }
  }
}
getArticleCount()

const onSearch = () => {
  const d = timeDefault.value
  if (d !== null) {
    const s = new Date(d[0])
    const e = new Date(d[1])
    searchInfo.value.start_time = s.getTime() / 1000
    searchInfo.value.end_time = e.getTime() / 1000
  } else {
    searchInfo.value.start_time = 0
    searchInfo.value.end_time = 0
  }

  getArticleCount()
}

const onReset = () => {
  timeDefault.value = null
  searchInfo.value = {}
}

</script>
