<template>
    <div>
    <div class="gva-search-box">
        <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="addWeb">新增网站</el-button>
        </div>
        <el-form :inline="true" :model="searchInfo">
            <el-form-item label="网站id">
                <el-input placeholder="网站id" v-model="searchInfo.nodeid" size="small" />
            </el-form-item>
            <el-form-item label="网站名称">
                <el-input placeholder="网站名称" v-model="searchInfo.name" size="small" />
            </el-form-item>
            <el-form-item label="备注">
                <el-input placeholder="备注" v-model="searchInfo.comment" size="small" />
            </el-form-item>

            <el-form-item label="地区">
                <el-select v-model="searchInfo.areaid" placeholder="请选择" size="small" @change="handleProvinceChange">
                    <el-option
                    v-for="item in areas"
                    :key="item.areaid"
                    :label="item.name"
                    :value="item.areaid"
                    />
                </el-select>
            </el-form-item>

            <el-form-item label="城市">
                <el-select v-model="searchInfo.cityid" placeholder="请选择" size="small" @change="handleCityChange">
                    <el-option label="请选择" :value="0" />
                    <el-option
                    v-for="item in citys"
                    :key="item.areaid"
                    :label="item.name"
                    :value="item.areaid"
                    />
                </el-select>
            </el-form-item>

            <el-form-item label="网站重要性">
                <el-select placeholder="请选择" v-model="searchInfo.flag" size="small">
                    <el-option
                        v-for="item in flagOptions"
                        :key="item.value"
                        :label="item.label"
                        :value="item.value"
                    />
                </el-select>
            </el-form-item>
            <el-form-item label="队列状态">
                <el-select placeholder="请选择" v-model="searchInfo.nodeStatus" size="small">
                    <el-option
                        v-for="item in nodeStatus"
                        :key="item.value"
                        :label="item.label"
                        :value="item.value"
                    />
                </el-select>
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

            <el-form-item label="网站类型">
                <el-select placeholder="请选择" v-model="searchInfo.type" size="small" clearable @change="handleTypeSearch">
                    <el-option
                        v-for="item in webTypes"
                        :key="item.value"
                        :label="item.title"
                        :value="item.value"
                    />
                </el-select>
            </el-form-item>

            <el-form-item label="采集开始时间">
                <div class="block">
                    <el-date-picker
                    v-model="caijiTimeStart"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
            </el-form-item>
            <el-form-item label="采集结束时间">
                <div class="block">
                    <el-date-picker
                    v-model="caijiTimeEnd"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
            </el-form-item>

            <el-form-item label="添加人">
                <el-input placeholder="添加人" v-model="searchInfo.add_username" size="small" />
            </el-form-item>

            <el-form-item label="添加开始时间">
                <div class="block">
                    <el-date-picker
                    v-model="addTimeStart"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
            </el-form-item>
            <el-form-item label="添加结束时间">
                <div class="block">
                    <el-date-picker
                    v-model="addTimeEnd"
                    type="datetime"
                    style="width:180px"
                    />
                </div>
            </el-form-item>

            <el-form-item>
                <el-button type="primary" icon="search" @click="onSubmit">搜索</el-button>
                <el-button icon="refresh" @click="onReset">重置</el-button>
                <el-button type="primary" icon="download" @click="onExport">导出</el-button>
            </el-form-item>
        </el-form>
    </div>
    <div class="gva-table-box">
        <el-table 
        :data="nodeListData" 
        style="width: 100%;" 
        size="small" 
        :cell-class-name="getRowClassName"
        @sort-change="handleSortChange"
        >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="nodeid" label="Id" width="60" sortable="custom" />
        <el-table-column prop="name" label="网站名称" width="250">
            <template #default="scope">
                <el-link type="primary" :href="scope.row.urlpage" target="_blank">{{ scope.row.name }}</el-link>
            </template>
        </el-table-column>
        <el-table-column prop="typename" label="栏目名称" width="150" />
        <el-table-column prop="areaName" label="地区" />
        <el-table-column prop="flagString" label="网站重要性" width="170">
            <template #default="scope">
                <span :style="scope.row.color">{{ scope.row.flagString }}</span>
            </template>
        </el-table-column>
        <el-table-column prop="lastdate" label="采集时间" width="100" sortable="custom" >
            <template #default="scope">
            <!-- 自定义列的内容 -->
            <div class="custom-column-collapse">
                {{ scope.row.lastdate }}
            </div>
            </template>
        </el-table-column>
        <el-table-column prop="httpstatusTips" label="网站状态" width="200" >
            <template #default="scope">
                <div class="custom-column-httpstatus">
                    <li :style="scope.row.httpstatusTipsColor">{{ scope.row.httpstatusTips }}(操作人:{{ scope.row.corr_username }}</li>
                    <li :style="scope.row.httpstatusTipsColor">操作时间:{{ scope.row.corr_time }})</li>
                </div>
            </template>
        </el-table-column>
        <el-table-column prop="node_status" label="队列状态" width="100" >
            <template #default="scope">
                <span :style="scope.row.node_color">{{ scope.row.node_status }}</span>
            </template>
        </el-table-column>
        
        <el-table-column prop="weight" label="权重" width="80" />
        <el-table-column prop="add_username" label="添加人" width="100" />
        <el-table-column prop="add_time" label="添加时间" width="100" >
            <template #default="scope">
            <!-- 自定义列的内容 -->
            <div class="custom-column-collapse">
                {{ scope.row.add_time }}
            </div>
            </template>    
        </el-table-column>
        <el-table-column prop="comment" label="备注" width="100" />
        <el-table-column label="管理" width="250" fixed="right">
            <template #default="scope">
            <el-button type="primary" plain :disabled="scope.row.node_status === '队列中'" size="small" @click="handleJoin(scope.row.nodeid, '1')">加入</el-button>
            <el-button type="primary" plain :disabled="scope.row.node_status === '等待加入队列'" size="small" @click="handleJoin(scope.row.nodeid, '0')">移除</el-button>
            <el-button type="primary" plain size="small" @click="handleEdit(scope.row.nodeid)">编辑</el-button>
            <el-button type="primary" plain size="small" @click="handleCopy(scope.row.nodeid)">复制</el-button>
            <el-button type="primary" size="small" @click="handleRun(scope.row.urlpage)">采集</el-button>
            <el-button
            size="small"
            type="danger"
            @click="handleDelete(scope.row.nodeid)">删除</el-button
            >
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

    <el-dialog v-model="edit" :close-on-click-modal="false" width="60%" 
        :visible.sync="isVisible" 
        v-if="isVisible">
        <el-form label-width="100px" :model="editObj">
            <el-form-item label="网站名称">
                <el-input placeholder="网站名称" v-model="editObj.name" />
            </el-form-item>

            <el-form-item label="网站链接">
                <el-input placeholder="网站链接" v-model="editObj.urlpage" />
            </el-form-item>

            <el-form-item label="栏目名称">
                <el-input placeholder="栏目名称" v-model="editObj.typename" />
            </el-form-item>

            <el-form-item label="地区">
                <el-cascader :props="props" clearable v-model="editObj.areaid" @change="handleAreaChange" />
            </el-form-item>

            <el-form-item label="是否备用">
                <el-radio-group v-model="editObj.disabled">
                    <el-radio :label="0" size="large">否</el-radio>
                    <el-radio :label="2" size="large">是</el-radio>
                </el-radio-group>
            </el-form-item>

            <el-form-item label="网站重要性">
                <el-radio-group v-model="editObj.flag">
                    <el-radio :label="1" size="large">A类(2小时采集一次)</el-radio>
                    <el-radio :label="2" size="large">B类(每日10、13 采集两次)</el-radio>
                    <el-radio :label="3" size="large">C类(紧急类 1小时采集一次)</el-radio>
                    <el-radio :label="4" size="large">D类(每日15点采集一次)</el-radio>
                </el-radio-group>
            </el-form-item>

            <el-form-item label="文档类型">
                <el-radio-group v-model="editObj.sourcetype" @change="handleTypeChange">
                    <el-radio v-for="dt in docType" :key="dt.value" :label="dt.value" size="large">{{ dt.title }}</el-radio>
                </el-radio-group>
            </el-form-item>

            <el-form-item label="权重">
                <el-input style="width: 100px;" placeholder="权重" v-model.number="editObj.weight" />
            </el-form-item>
            
            <el-form-item label="文档节点">
                <el-input placeholder="文档节点" v-model="editObj.range" />
            </el-form-item>

            <el-form-item label="文档内容节点">
                <el-input placeholder="文档内容节点" v-model="editObj.content_range" />
            </el-form-item>

            <el-form-item label="内容标签">
                <el-checkbox-group v-model="checkedTag" size="large">
                    <el-checkbox label="p" size="large" border />
                    <el-checkbox label="table" size="large" border />
                    <el-checkbox label="div" size="large" border />
                    <el-checkbox label="span" size="large" border />
                    <el-checkbox label="h1" size="large" border />
                </el-checkbox-group>
            </el-form-item>

            <el-form-item v-if="showJsonConf" label="接口配置">
                <el-button type="primary" @click="showJsonDialog" style="margin-bottom: 5px;">点击配置</el-button>
                <el-input v-model="editObj.json_rule" type="textarea" :rows="5" :disabled="true"/>
            </el-form-item>

            <el-form-item label="抓取规则">
                <el-input v-model="editObj.rules" type="textarea" :rows="10" />
            </el-form-item>

            <el-form-item label="网站根域名">
                <el-input placeholder="请输入网站根域名" v-model="editObj.page_base" />
            </el-form-item>

            <el-form-item label="页面编码">
                <el-input placeholder="请输入页面编码" v-model="editObj.sourcecharset" />
            </el-form-item>

            <el-form-item label="cookie设置">
                <el-input placeholder="网站cookie" v-model="editObj.cookies" />
            </el-form-item>

            <el-form-item label="备注">
                <el-input placeholder="备注" v-model="editObj.comment" />
            </el-form-item>

            <el-form-item>
                <el-button type="primary" @click="onEditSubmit">提交</el-button>
                <el-button @click="onEditReset">重置</el-button>
                <el-button @click="testRules">测试规则</el-button>
            </el-form-item>
        </el-form>
    </el-dialog>
    <el-dialog class="demo" v-model="showLoadingDialog" align-center width="300" @open="initDialog" :show-close="false" />

    <el-dialog v-model="editJsonConf">
        <el-form label-width="120px" :model="jsonObj">
            <el-form-item label="列表接口">
                <el-input placeholder="请输入列表接口" v-model="jsonObj.listUrl" />
            </el-form-item>
            
            <el-form-item label="添加headers"><el-button type="success" icon="Plus" @click="addHeaders" /></el-form-item>
            <el-form-item 
            v-for="(header, index) in headers"
            :key="index"
            :label="'Header'+(index+1)"
            :prop="'headers.'+(index+1)+'.value'"
            >

            <el-autocomplete
            style="width: 500px;"
            v-model="header.value"
            :fetch-suggestions="querySearch"
            >
            <template #prepend>
                <el-select v-model="header.key" placeholder="Select" style="width: 150px">
                    <el-option label="Host" value="Host" />
                    <el-option label="Referer" value="Referer" />
                    <el-option label="Content-Type" value="Content-Type" />
                    <el-option label="Content-Length" value="Content-Length" />
                </el-select>
            </template>
            </el-autocomplete>
            <el-button type="danger" icon="Delete" circle style="margin-left: 10px;" @click.prevent="removeHeader(header)" />
            </el-form-item>

            <el-form-item label="请求方法">
                <el-radio-group v-model="jsonObj.method" size="large">
                    <el-radio label="GET" size="large" border />
                    <el-radio label="POST" size="large" border />
                </el-radio-group>
            </el-form-item>
            <el-form-item label="添加表单参数"><el-button type="success" icon="Plus" @click="addPostParams" /></el-form-item>
            <el-form-item 
            v-for="(param, index) in postParams"
            :key="index"
            :label="'Param'+(index+1)"
            :prop="'params.'+(index+1)+'.value'"
            >

            <el-input style="width: 200px;margin-right: 10px;" placeholder="参数名" v-model="param.key" />
            <el-input style="width: 200px;" placeholder="参数值" v-model="param.value" />
            <el-button type="danger" icon="Delete" circle style="margin-left: 10px;" @click.prevent="removePostData(param)" />

            </el-form-item>
            <el-form-item label="添加JSON参数">
                <el-input type="textarea" :rows="5"  placeholder="json参数" v-model="jsonPostDataParam" @blur="checkJsonParam" />
            </el-form-item>

            <el-form-item label="列表拆解data">
                <el-input class="listData" placeholder="请输入拆解data" v-model="jsonObj.listData.data" />
            </el-form-item>
            <el-form-item label="列表拆解标题">
                <el-input class="listData" placeholder="请输入拆解title" v-model="jsonObj.listData.title" />
            </el-form-item>
            <el-form-item label="列表拆解日期">
                <el-input class="listData" placeholder="请输入拆解date" v-model="jsonObj.listData.date" />
            </el-form-item>
            <el-form-item label="列表拆解url">
                <el-input class="listData" placeholder="请输入拆解url" v-model="jsonObj.listData.url" />
            </el-form-item>
            <el-form-item label="列表拆解ID">
                <el-input class="listData" placeholder="请输入拆解id" v-model="jsonObj.listData.id" />
            </el-form-item>
            <el-form-item label="内容链接">
                <el-input placeholder="请输入内容链接" v-model="jsonObj.contentUrlShow" />
            </el-form-item>

            <el-form-item label="内容为接口">
                <el-radio-group v-model="jsonObj.contentJson" @change="contentJsonChange">
                    <el-radio :label="true">是</el-radio>
                    <el-radio :label="false">否</el-radio>
                </el-radio-group>
            </el-form-item>
            <el-form-item label="内容接口" v-if="showContentUrl">
                <el-input placeholder="请输入内容接口" v-model="jsonObj.contentUrl" />
            </el-form-item>
            <el-form-item label="内容链接" v-if="showContentUrl">
                <el-input placeholder="请输入内容链接" v-model="jsonObj.contentUrlShow" />
            </el-form-item>
            <el-form-item v-if="showContentUrl" label="添加headers"><el-button type="success" icon="Plus" @click="addContentHeaders" /></el-form-item>
            <el-form-item 
            v-for="(header, index) in contentHeaders"
            :key="index"
            :label="'Header'+(index+1)"
            :prop="'headers.'+(index+1)+'.value'"
            >

            <el-autocomplete
            style="width: 500px;"
            v-model="header.value"
            :fetch-suggestions="querySearch"
            >
            <template #prepend>
                <el-select v-model="header.key" placeholder="Select" style="width: 150px">
                    <el-option label="Host" value="Host" />
                    <el-option label="Referer" value="Referer" />
                    <el-option label="Content-Type" value="Content-Type" />
                </el-select>
            </template>
            </el-autocomplete>
            <el-button type="danger" icon="Delete" circle style="margin-left: 10px;" @click.prevent="removeContentHeader(header)" />
            </el-form-item>
            <el-form-item label="请求方法" v-if="showContentUrl">
                <el-radio-group v-model="jsonObj.contentMethod" size="large">
                    <el-radio label="GET" size="large" border />
                    <el-radio label="POST" size="large" border />
                </el-radio-group>
            </el-form-item>
            <el-form-item label="内容接口参数" v-if="showContentUrl">
                <el-input type="textarea" :rows="5"  placeholder="内容接口参数" v-model="contentPostData" @blur="checkcontentPostData" />
            </el-form-item>
            <el-form-item label="内容拆解data" v-if="showContentUrl">
                <el-input class="listData" placeholder="请输入拆解data" v-model="jsonObj.contentData.data" />
            </el-form-item>
            <el-form-item label="内容拆解content" v-if="showContentUrl">
                <el-input class="listData" placeholder="请输入拆解content" v-model="jsonObj.contentData.content" />
            </el-form-item>

            <el-form-item>
                <el-button type="primary" @click="onEditJson">提交</el-button>
            </el-form-item>
        </el-form>
    </el-dialog>
    
    <el-dialog v-model="showTest">
        <el-tabs type="border-card">
            <el-tab-pane label="列表">
                <el-table :data="showTestListData" style="width: 100%" max-height="900">
                    <el-table-column prop="title" label="标题" width="330" />
                    <el-table-column prop="url" label="链接" width="330" />
                    <el-table-column prop="date" label="日期" />
                </el-table>
            </el-tab-pane>
            <el-tab-pane label="内容">
                <el-row>
                    <el-col :span="10">当前是第 <el-input-number v-model="dataEq" :min="1" :max="10" @change="nextTest" /> 篇</el-col>
                    </el-row>
                    <el-row>
                    <el-col :span="2"><span class="mx-1">标题</span></el-col>
                    <el-col :span="22"><el-link type="primary" :href="showTestData.url">{{ showTestData.title }}</el-link></el-col>
                    </el-row>
                    <el-row>
                    <el-col :span="2"><span class="mx-1">链接</span></el-col>
                    <el-col :span="22"><span class="mx-1">{{ showTestData.url }}</span></el-col>
                    </el-row>
                    <el-row>
                    <el-col :span="2"><span class="mx-1">日期</span></el-col>
                    <el-col :span="22"><span class="mx-1">{{ showTestData.date }}</span></el-col>
                    </el-row>
                    <el-row>
                    <el-col :span="2"><span class="mx-1">内容</span></el-col>
                    <el-col :span="22"><div style="height: 800px;overflow-y: auto;" v-html="showTestData.content"></div></el-col>
                </el-row>
            </el-tab-pane>
        </el-tabs>
    </el-dialog>
    </div>
  </template>

<script setup>
import { getNodeList, getNodeInfo, saveNodeInfo, testRule, joinList, deleteNode, manualCaiji, exportNodeList } from '@/api/caiji'
import { getProvinceList, getCityList } from '@/api/area'
import { formatTimeToStr } from '../../utils/date'
import { reactive, ref } from 'vue'
import { ElLoading, ElMessageBox, ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'

const userStore = useUserStore()

const queryTips = reactive([
{"value":"text/plain"},
{"value":"application/json"},
{"value":"application/x-www-form-urlencoded"},
])
const querySearch = (queryString, cb) => {
    const r = queryString ? queryTips.filter((item) => {
        return item.value.indexOf(queryString) > -1
    }) : []
    cb(r)
}

const initDialog = () => {
  // 用服务生成一个el-loading实例，包括了自定义svg的指令如何在服务中使用
  showLoading.value = ElLoading.service({ target: '.demo', text: '加载中...', lock:true })
}

// 修改地区级联设置
const props = {
    lazy: true,
    checkStrictly: true,
    lazyLoad(node, resolve) {
        getCityList(node.value).then((r) => {
            if(r.code === 0) {
                r.data.forEach((item) => {
                    item.value = item.areaid
                    item.label = item.name
                    item.leaf = node.level >= 1
                })
                resolve(r.data)
            }
        })
        
    }
}
const handleAreaChange = (areas) => {
    if (areas === null) {
        editObj.value.cityid = 0
        editObj.value.areaid = 0
    } else {
        editObj.value.areaid = areas[0]
        editObj.value.cityid = 0
        if(areas.length > 1) {
            editObj.value.cityid = areas[1]
        }
    }
}
const handleTypeSearch = (value) => {
    if(value === '') {
        console.log(5555);
        searchInfo.type = 0
    }
}

const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const nodeListData = ref([])
const orderKey = ref("nodeid")
const order = ref(false)
const searchInfo = ref({"nodeStatus":-1})

const edit = ref(false)
const editObj = ref({node_status:"0"})
const editArea = ref(null) // 存储修改地区的值

const checkedTag = ref([])

const isVisible = ref(false)

// 网站重要性选项
const flagOptions = [
  {
    value: 0,
    label: '请选择',
  },
  {
    value: 1,
    label: 'A类(2小时采集一次)',
  },
  {
    value: 2,
    label: 'B类(每日10、13 采集两次)',
  },
  {
    value: 3,
    label: 'C类(紧急类 1小时采集一次)',
  },
  {
    value: 4,
    label: 'D类(每日15点采集一次)',
  },
]
// 队列状态选项
const nodeStatus = [
  {
    value: -1,
    label: '请选择',
  },
  {
    value: 0,
    label: '等待加入队列',
  },
  {
    value: 1,
    label: '队列中',
  },
]
//网站状态选项
const webStatus = [
    {value:0, title:'请选择'},
    {value:98, title:'规则正确'},
    {value:97, title:'规则错误'},
    {value:96, title:'网站请求失败'},
    {value:7, title:'200 空白页'},
    {value:2, title:'403 Forbidden 禁止访问'},
    {value:1, title:'404找不到页面'},
    {value:8, title:'页面解析失败'},
]
const webStatusTips = {98:'规则正确',97:'规则错误',96:'网站请求失败',7:'200 空白页',2:'403 Forbidden 禁止访问',1:'404找不到页面',8:'页面解析失败'}
//文档类型
const docType = [
    { value:1,title:'html类型, 数据在标签里' },
    { value:5,title:'html类型, li行数据在script' },
    { value:6,title:'html类型, ul块数据在script' },
    { value:2,title:'xml类型, 数据在recordset里' },
    { value:3,title:'json类型, 数据在js调用的接口里' },
    { value:4,title:'jsp类型, 数据在js请求的jsp接口里' },
]
//网站类型
const webTypes = [
    {value:1, title:"html类型,数据在标签里"},
    {value:2, title:"xml类型,数据在recordset里"},
    {value:3, title:"json类型,数据在js调用的接口里"},
    {value:4, title:"jsp类型,数据在js请求的jsp接口里"},
    {value:5, title:"html类型,li行数据在script"},
    {value:6, title:"html类型,ul块数据在script"},
]

const citys = ref([])
const areas = ref([])
const getProvicneList = async() => {
    const areaRes = await getProvinceList()
    console.log(areaRes);
    if (areaRes.code === 0) {
        areas.value = areaRes.data
    }
}
getProvicneList()

const getCity = async(areaid) => {
    const cityRes = await getCityList(areaid)
    if (cityRes.code === 0) {
        citys.value = cityRes.data
    }
}
const handleProvinceChange = () => {
    searchInfo.value.cityid = 0
    getCity(searchInfo.value.areaid)
}
const handleCityChange = () => {
    console.log(searchInfo.value.cityid);
}

const exportNode = async() => {

}

const getWebList = async() => {
    const nodeData = await getNodeList({ page: page.value, pageSize: pageSize.value, orderKey:orderKey.value, desc:order.value, ...searchInfo.value })
    if (nodeData.code === 0) {
        console.log(nodeData);
        total.value = nodeData.data.total
        if (total.value === 0) {
            nodeListData.value = []
            return
        }
        nodeData.data.list.forEach(item => {
            item.lastdate = formatTimeToStr(item.lastdate * 1000)
            if(item.node_status === 0) {
                item.node_status = "等待加入队列"
                item.node_color = "color:#F56C6C"
            } else {
                item.node_status = "队列中"
                item.node_color = "color: #009688"
            }
            switch(item.flag) {
                case 1: {
                    item.flagString = "A类(2小时采集一次)"
                    item.color = "color:#F56C6C"
                    break
                }
                case 2: {
                    item.flagString = "B类(每日10、13 采集两次)"
                    item.color = "color: #009688"
                    break
                }
                case 3: {
                    item.flagString = "C类(紧急类 1小时采集一次)"
                    item.color = "color: #1E9FFF"
                    break
                }
                case 4: {
                    item.flagString = "D类(每日15点采集一次)"
                    item.color = "color: #67C23A"
                    break
                }
            }
            
            if (item.corr_time) {
                item.corr_time = formatTimeToStr(item.corr_time*1000)
            } else {
                item.corr_time = ''
            }
            item.httpstatusTips = webStatusTips[item.httpstatus] ? webStatusTips[item.httpstatus] : '未知错误'
            item.httpstatusTipsColor = item.httpstatus === 98 ? 'color: #009688' : 'color:#F56C6C'
            item.add_time = item.add_time > 0 ? formatTimeToStr(item.add_time * 1000) : ''
        });
        nodeListData.value = nodeData.data.list
    }
}
getWebList()

const handlePageChange = (val) => {
    page.value = val
    getWebList()
}

const handleSizeChange = (val) => {
    pageSize.value = val
    getWebList()
}

const handleSortChange = (sortObj) => {
    console.log(sortObj);
    orderKey.value = sortObj.prop
    if(sortObj.order === 'descending') {
        order.value = true
    }else {
        order.value = false
    }

    getWebList()
}

const onSubmit = () => {
    page.value = 1

    searchInfo.value.lastDateStart = 0
    searchInfo.value.lastDateEnd = 0
    if (caijiTimeStart.value !== null) {
        searchInfo.value.lastDateStart = (new Date(caijiTimeStart.value)).getTime()/1000
    }
    if (caijiTimeEnd.value !== null) {
        searchInfo.value.lastDateEnd = (new Date(caijiTimeEnd.value)).getTime()/1000
    }
    
    searchInfo.value.add_time_start = 0
    searchInfo.value.add_time_end = 0
    if (addTimeStart.value !== null) {
        searchInfo.value.add_time_start = (new Date(addTimeStart.value)).getTime()/1000
    }
    if (addTimeEnd.value !== null) {
        searchInfo.value.add_time_end = (new Date(addTimeEnd.value)).getTime()/1000
    }
    
    getWebList()
}

const onReset = () => {
    searchInfo.value = {"nodeStatus":-1}
    caijiTimeDefault.value = null
    addTimeDefault.value = null
}

// 编辑的提交方法
const onEditSubmit = async() => {
    editObj.value.content_tag = checkedTag.value.join(",")
    const saveRes = await saveNodeInfo(editObj.value)
    if(saveRes.code === 0) {
        ElMessage({"message":"更新成功", "type":"success"})
        edit.value = false
        isVisible.value = false
        getWebList()
    }
}
const onEditReset = () => {
    editObj.value = {node_status:"0"}
}

// 编辑
const handleEdit = (nodeid) => {
    dataEq.value = 1
    isVisible.value = true
    getNodeInfo({nodeid}).then((r) => {
        const nodeInfo = r.data
        if(r.code === 0) {
            edit.value = true

            editObj.value = {}
            editObj.value = nodeInfo
            if(nodeInfo.add_userid === 0) {
                editObj.value.add_userid = userStore.userInfo.ID
                editObj.value.add_username = userStore.userInfo.nickName
                editObj.value.add_time = Date.parse(new Date())/1000
            }
            editArea.value = nodeInfo.cityid > 0 ? nodeInfo.cityid : nodeInfo.areaid
            if(nodeInfo.content_tag) {
                checkedTag.value = nodeInfo.content_tag.split(',')
            }
            showJsonConf.value = editObj.value.sourcetype === 4 || editObj.value.sourcetype === 3 ? true : false;
            
            headers.value = []
            postParams.value = []
            jsonPostDataParam.value = ''
            contentMethod.value = ''
            contentHeaders.value = []
            contentPostData.value = ''

            resetJsonObj()
            if(editObj.value.json_rule.length > 0) {
                const jsonObjData = JSON.parse(editObj.value.json_rule)
                jsonObj.listUrl = jsonObjData.listUrl
                jsonObj.contentJson = jsonObjData.contentJson
                jsonObj.listData = jsonObjData.listData
                jsonObj.contentData = jsonObjData.contentData === undefined ? {data:'',content:''} : jsonObjData.contentData
                jsonObj.contentUrl = jsonObjData.contentUrl === undefined ? '' : jsonObjData.contentUrl
                jsonObj.contentUrlShow = jsonObjData.contentUrlShow === undefined ? '' : jsonObjData.contentUrlShow
                jsonObj.method = jsonObjData.method === undefined ? 'GET' : jsonObjData.method
                if(jsonObjData.headers !== undefined) {
                    for(let k in jsonObjData.headers) {
                        headers.value.push({key:k, value:jsonObjData.headers[k]})
                    }
                }
                if (jsonObjData.postData !== undefined) {
                    for (let k in jsonObjData.postData) {
                        postParams.value.push({key:k, value:jsonObjData.postData[k]})
                    }
                }

                if (jsonObjData.postJsonData !== undefined) {
                    jsonObj.postJsonData = jsonObjData.postJsonData
                    jsonPostDataParam.value = JSON.stringify(jsonObjData.postJsonData)
                }

                if(jsonObjData.contentMethod !== undefined ) {
                    jsonObj.contentMethod = jsonObjData.contentMethod
                }

                if(jsonObjData.contentHeaders !== undefined) {
                    for(let k in jsonObjData.contentHeaders) {
                        contentHeaders.value.push({key:k, value:jsonObjData.contentHeaders[k]})
                    }
                }
                
                if (jsonObjData.contentPostData !== undefined) {
                    jsonObj.contentPostData = jsonObjData.contentPostData
                    contentPostData.value = JSON.stringify(jsonObjData.contentPostData)
                }
            }

            console.log(editObj.value)
        }
    })
}
// 复制
const handleCopy = (nodeid) => {
    getNodeInfo({nodeid}).then((r) => {
        const nodeInfo = r.data
        if(r.code === 0) {
            edit.value = true
            editObj.value = nodeInfo
            editObj.value.node_status = "0"
            editObj.value.httpstatus = 0
            editObj.value.nodeid = 0
            editObj.value.corr_time = Date.parse(new Date())/1000
            editObj.value.corr_userid = userStore.userInfo.ID
            editObj.value.corr_username = userStore.userInfo.nickName
            editArea.value = nodeInfo.cityid > 0 ? nodeInfo.cityid : nodeInfo.areaid
            checkedTag.value = nodeInfo.content_tag.split(',')
            showJsonConf.value = editObj.value.sourcetype === 4 || editObj.value.sourcetype === 3 ? true : false;
        }
    })
}

const handleJoin = async(nodeid, status) => {
    const joinRes = await joinList({nodeid, status})
    if (joinRes.code === 0) {
        ElMessage({
            message: joinRes.msg,
            type: 'success',
        })
        getWebList()
    }
}

const handleDelete = (nodeid) => {
    ElMessageBox.confirm(
        '确定删除吗？',
        'Warning',
        {
        confirmButtonText: '是',
        cancelButtonText: '否',
        type: 'warning',
        }
    ).then(() => {
        deleteNode(nodeid).then((r) => {
            if (r.code === 0) {
                ElMessage({
                    message: "删除成功",
                    type: 'success',
                })
                getWebList()
            }
        })
    })
    .catch(() => {})
}

const dataEq = ref(1)
const showLoading = ref({})
const showLoadingDialog = ref(false)
const showTest = ref(false)
const testRuleObj = {}
const showTestData = ref({})
const showTestListData = ref([])
const testRules = async() => {
    showLoadingDialog.value = true

    testRuleObj.url = editObj.value.urlpage
    testRuleObj.range = editObj.value.range
    testRuleObj.type = editObj.value.sourcetype
    testRuleObj.content_range = editObj.value.content_range
    testRuleObj.content_tag = checkedTag.value.join(',')
    testRuleObj.rules = editObj.value.rules
    testRuleObj.json_rule = editObj.value.json_rule
    testRuleObj.jsp_url = editObj.value.jsp_url
    testRuleObj.base_url = editObj.value.page_base
    testRuleObj.charset = editObj.value.sourcecharset
    testRuleObj.nodeid = editObj.value.nodeid
    testRuleObj.data_eq = dataEq.value - 1
    testRuleObj.cookies = editObj.value.cookies
    const testRes = await testRule(testRuleObj)
    
    if (testRes.code === 0) {
        showLoadingDialog.value = false
        showLoading.value.close()
        showTest.value = true
        showTestData.value = testRes.data.content
        showTestListData.value = testRes.data.list

        //如果能测试到标题和链接 则判定为规则正确
        if (testRes.data.list.length > 0) {
            editObj.value.httpstatus = 98
            editObj.value.corr_username = userStore.userInfo.nickName
            editObj.value.corr_userid = userStore.userInfo.ID
            const d = new Date()
            editObj.value.corr_time = Date.parse(new Date())/1000
        } else {
            editObj.value.httpstatus = 97
        }
    }
}
const nextTest = (val) => {
    dataEq.value = val
    showTest.value = false
    testRules()
}

//是否展示接口配置
const showJsonConf = ref(false)
//文档类型的切换
const handleTypeChange = (val) => {
    if (val === 3 || val === 4) {
        showJsonConf.value = true
    } else {
        showJsonConf.value = false  
    }
}

const caijiTimeStart = ref(null)
const caijiTimeEnd = ref(null)
const addTimeStart = ref(null)
const addTimeEnd = ref(null)

//增加网站
const addWeb = () => {
    edit.value = true
    editObj.value = {node_status:"0"}
    headers.value = []
    postParams.value = []
    
    jsonObj.listUrl = ''
    jsonObj.headers = {}
    jsonObj.contentJson = false
    jsonObj.postData = {}
    jsonObj.contentUrl = ''
    jsonObj.contentUrlShow = ''
    jsonObj.listData = {}
    jsonObj.contentData = {}
}

const jsonObj = reactive({
    listUrl:'',
    headers:{},
    contentJson:false,
    contentUrl:'',
    contentUrlShow:'',
    listData:{},
    contentData:{}
})
const editJsonConf = ref(false)
const showJsonDialog = () => {
    editJsonConf.value = true
    showContentUrl.value = false
    if (jsonObj.contentJson) {
        showContentUrl.value = true
    }
}
const resetJsonObj = () => {
    jsonObj.listUrl = ''
    jsonObj.headers = {}
    jsonObj.contentJson = false
    jsonObj.contentUrl = ''
    jsonObj.contentUrlShow = ''
    jsonObj.listData = {}
    jsonObj.contentData = {}
    
    if(jsonObj.hasOwnProperty("postData")) {
        delete jsonObj.postData
    }
    if(jsonObj.hasOwnProperty("postJsonData")) {
        delete jsonObj.postJsonData
    }
}
const contentPostData = ref("")
const contentMethod = ref('')

const headers = ref([])
const addHeaders = () => {
    headers.value.push({key:'',value:""})
}
const contentHeaders = ref([])
const addContentHeaders = () => {
    contentHeaders.value.push({key:'',value:""})
}

const postParams = ref([])
const addPostParams = () => {
    postParams.value.push({key:"",value:""})
}

const showContentUrl = ref(false)
const contentJsonChange = (status) => {
    showContentUrl.value = status
}

const jsonPostDataParam = ref('')
const onEditJson = () => {
    jsonObj.headers = {}
    if(headers.value.length > 0) {
        headers.value.forEach((item) => {
            jsonObj.headers[item.key] = item.value
        })
    }
    
    if(postParams.value.length > 0) {
        jsonObj.postData = {}
        postParams.value.forEach((item) => {
            jsonObj.postData[item.key] = item.value
        })
    }

    if(contentHeaders.value) {
        jsonObj.contentHeaders = {}
        contentHeaders.value.forEach((item) => {
            jsonObj.contentHeaders[item.key] = item.value
        })
    }

    if(jsonObj.contentJson === false) {
        if(jsonObj.hasOwnProperty("contentMethod")) {
            delete jsonObj.contentMethod
        }
        if(jsonObj.hasOwnProperty("contentPostData")) {
            delete jsonObj.contentPostData
        }
    }


    const jsonStr = JSON.stringify(jsonObj)
    editObj.value.json_rule = jsonStr
    editJsonConf.value = false
}

const removeHeader = (header) => {
    const index = headers.value.indexOf(header)
    if (index > -1) {
        headers.value.splice(index, 1)
    }
}
const removeContentHeader = (header) => {
    const index = contentHeaders.value.indexOf(header)
    if (index > -1) {
        contentHeaders.value.splice(index, 1)
    }
}

const removePostData = (param) => {
    const index = postParams.value.indexOf(param)
    if (index > -1) {
        postParams.value.splice(index, 1)
    }
}

const checkJsonParam = () => {
    if(jsonPostDataParam.value) {
        try {
            jsonObj.postJsonData = JSON.parse(jsonPostDataParam.value)
        } catch (error) {
            ElMessageBox.alert(
                'JSON格式错误！如果content-type不是application/json，忽略该提示!',
                'Warning',
                {
                confirmButtonText: 'OK',
                callback:()=>{
                    jsonObj.postJsonData = jsonPostDataParam.value
                }
                }
            )
        }
    }
}
const checkcontentPostData = () => {
    if (contentPostData.value) {
        try {
            jsonObj.contentPostData = JSON.parse(contentPostData.value)
        } catch (error) {
            ElMessage({"message":error, "type":"error"})
        }
    }else if(jsonObj.hasOwnProperty("contentPostData")) {
        delete jsonObj.contentPostData
    }
}

const getRowClassName = () => {
    return 'set-row'
}

// 手动采集
const handleRun = (url) => {
    showLoadingDialog.value = true
    manualCaiji(url).then((r) => {
        ElMessage({"message":r.msg, "type":"success"})
        showLoadingDialog.value = false
    })
}

//导出数据
const onExport = async() => {
    const res = await exportNodeList({orderKey:orderKey.value, desc:order.value, ...searchInfo.value })
    const aEle = document.createElement("a"); // 创建a标签
    const href = window.URL.createObjectURL(res.data); // 创建下载的链接
    aEle.href = href;
    aEle.download = "采集网站.xlsx"; // 下载后文件名
    document.body.appendChild(aEle);
    aEle.click(); // 点击下载
    document.body.removeChild(aEle); // 下载完成移除元素
    window.URL.revokeObjectURL(href); // 释放掉blob对象
}

</script>

<style scoped>
.el-link {
    font-size: 12px;
}
.el-form--inline .el-form-item {
    margin-right: 15px;
}
.el-button + .el-button {
    margin-left: 5px;
}

.el-checkbox {
    align-self: center;
}

.list-footer {
    display: flex;
    background-color: #fff;
}

.pages {
    margin-left: auto;
    margin-right: 37px;
}

.search-box {
    background-color: #fff;
}

.listData {
    width: 150px;
}

</style>

<style>

.custom-column-collapse {
    width: 70px;
}

.custom-column-httpstatus {
    width: 200px;
}

.set-row .cell {
    line-height: 26px !important;
    min-height: 26px !important;
}

</style>