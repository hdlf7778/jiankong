import {formatTimeToStr} from './date'

const ggTime = {
    "500":{
        "zkrs":"招考人数",
        "bmsj":"报名时间(必填)",
        "jfqrsj":"缴费确认时间(必填)",
        "zkzdysj":"准考证打印时间(必填)",
        "bssj":"笔试时间(必填)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "1":{
        "zkrs":"招考人数",
        "bmsj":"报名时间(必填)",
        "bbmsj":"补报名时间(江苏专用)",
        "jfqrsj":"缴费确认时间(必填)",
        "zkzdysj":"准考证打印时间(必填)",
        "bssj":"笔试时间(必填)",
        "zwbmsj":"职位报名时间(上海专用)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "11":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "jfqrsj":"缴费确认时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间(必填)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "677":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "823":{
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "9":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "zgscsj":"资格审查时间",
        "bsqrsj":"笔试确认时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "12":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "jfqrsj":"缴费确认时间",
        "zkzdysj":"准考证打印时间(必填)",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "1099":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "6":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "jfqrsj":"缴费确认时间",
        "zkzdysj":"准考证打印时间(必填)",
        "bssj":"笔试时间(必填)",
        "bsnr":"笔试内容",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "766":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间(必填)",
        "mssj":"面试时间"
    },
    "7":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间(必填)",
        "mssj":"面试时间"
    },
    "1614":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "jfqrsj":"缴费确认时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "203":{
        "bmsj":"报名时间",
        "bssj":"笔试时间"
    },
    "204":{
        "bmsj":"报名时间",
        "bssj":"笔试时间"
    },
    "205":{
        "bmsj":"报名时间",
        "bssj":"笔试时间"
    },
    "1562":{
        "bmsj":"报名时间",
        "bssj":"笔试时间"
    },
    "608":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "609":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "1252":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "bssj":"笔试时间"
    },
    "5":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间(必填)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "3":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "961":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间(必填)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "10":{
        "zkrs":"招考人数",
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "mssj":"面试时间"
    },
    "865":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "bssj":"笔试时间"
    },
    "1863":{
        "bmsj":"报名时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间"
    },
    "1037":{
        "zkrs":"招考人数(必填)",
        "bmsj":"报名时间(必填)",
        "bssj":"笔试时间(必填)",
        "cjcxsj":"成绩查询时间",
        "mssj":"面试时间"
    },
    "763":{
        "bmsj":"报名时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "866":{
        "ybmsj":"网上预报名时间",
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "1945":{
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "1917":{
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间"
    },
    "857":{
        "bmsj":"报名时间",
        "bbmsj":"补报名时间",
        "jfqrsj":"缴费确认时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "1779":{
        "bmsj":"报名时间",
        "bbmsj":"补报名时间",
        "jfqrsj":"缴费确认时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "1789":{
        "bmsj":"报名时间",
        "bbmsj":"补报名时间",
        "jfqrsj":"缴费确认时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "1799":{
        "bmsj":"报名时间",
        "jfqrsj":"缴费确认时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "1809":{
        "bmsj":"报名时间",
        "bbmsj":"补报名时间",
        "jfqrsj":"缴费确认时间",
        "zgscsj":"资格审查时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    },
    "1819":{
        "bmsj":"报名时间",
        "zkzdysj":"准考证打印时间",
        "bssj":"笔试时间",
        "cjcxsj":"成绩查询时间"
    }
}
const catids = [203,609,608,857,1779,1789,1799,1809,1819,204,205,1562]

export const getTimeFields = (typeid, catid) => {
    if(catids.indexOf(catid) > -1) {
        return ggTime[catid+""]
    }
    return ggTime[typeid+""]
}

export const formatGGTime = (editObj) => {
    if (editObj.ybmsj_start) {
        editObj.ybmsj_start = parseInt((new Date(editObj.ybmsj_start)).getTime()/1000)
    }
    if (editObj.ybmsj_end) {
        editObj.ybmsj_end = parseInt((new Date(editObj.ybmsj_end)).getTime()/1000)
    }
    if (editObj.bmsj_start) {
        editObj.bmsj_start = parseInt((new Date(editObj.bmsj_start)).getTime()/1000)
    }
    if (editObj.bmsj_end) {
        editObj.bmsj_end = parseInt((new Date(editObj.bmsj_end)).getTime()/1000)
    }
    if (editObj.jfqrsj_start) {
        editObj.jfqrsj_start = parseInt((new Date(editObj.jfqrsj_start)).getTime()/1000)
    }
    if (editObj.jfqrsj_end) {
        editObj.jfqrsj_end = parseInt((new Date(editObj.jfqrsj_end)).getTime()/1000)
    }
    if (editObj.zgscsj_start) {
        editObj.zgscsj_start = parseInt((new Date(editObj.zgscsj_start)).getTime()/1000)
    }
    if (editObj.zgscsj_end) {
        editObj.zgscsj_end = parseInt((new Date(editObj.zgscsj_end)).getTime()/1000)
    }
    if (editObj.zkzdysj_start) {
        editObj.zkzdysj_start = parseInt((new Date(editObj.zkzdysj_start)).getTime()/1000)
    }
    if (editObj.zkzdysj_end) {
        editObj.zkzdysj_end = parseInt((new Date(editObj.zkzdysj_end)).getTime()/1000)
    }
    if (editObj.bssj_start) {
        editObj.bssj_start = parseInt((new Date(editObj.bssj_start)).getTime()/1000)
    }
    if (editObj.bssj_end) {
        editObj.bssj_end = parseInt((new Date(editObj.bssj_end)).getTime()/1000)
    }
    if (editObj.zwbmsj_start) {
        editObj.zwbmsj_start = parseInt((new Date(editObj.zwbmsj_start)).getTime()/1000)
    }
    if (editObj.zwbmsj_end) {
        editObj.zwbmsj_end = parseInt((new Date(editObj.zwbmsj_end)).getTime()/1000)
    }
    if (editObj.bbmsj_start) {
        editObj.bbmsj_start = parseInt((new Date(editObj.bbmsj_start)).getTime()/1000)
    }
    if (editObj.bbmsj_end) {
        editObj.bbmsj_end = parseInt((new Date(editObj.bbmsj_end)).getTime()/1000)
    }
    if (editObj.mssj_start) {
        editObj.mssj_start = parseInt((new Date(editObj.mssj_start)).getTime()/1000)
    }
    if (editObj.mssj_end) {
        editObj.mssj_end = parseInt((new Date(editObj.mssj_end)).getTime()/1000)
    }
    if (editObj.cjcxsj_start) {
        editObj.cjcxsj_start = parseInt((new Date(editObj.cjcxsj_start)).getTime()/1000)
    }
    if (editObj.cjcxsj_end) {
        editObj.cjcxsj_end = parseInt((new Date(editObj.cjcxsj_end)).getTime()/1000)
    }
    if (editObj.bsqrsj_start) {
        editObj.bsqrsj_start = parseInt((new Date(editObj.bsqrsj_start)).getTime()/1000)
    }
    if (editObj.bsqrsj_end) {
        editObj.bsqrsj_end = parseInt((new Date(editObj.bsqrsj_end)).getTime()/1000)
    }
}

export const formatGGTimeToStr = (obj, editObj) => {
    if (obj.ybmsj_start) {
        editObj.ybmsj_start = formatTimeToStr(obj.bmsj_start*1000)
    }
    if (obj.ybmsj_end) {
        editObj.ybmsj_end = formatTimeToStr(obj.ybmsj_end*1000)
    }
    if (obj.bmsj_start) {
        editObj.bmsj_start = formatTimeToStr(obj.bmsj_start*1000)
    }
    if (obj.bmsj_end) {
        editObj.bmsj_end = formatTimeToStr(obj.bmsj_end*1000)
    }
    if (obj.jfqrsj_start) {
        editObj.jfqrsj_start = formatTimeToStr(obj.jfqrsj_start*1000)
    }
    if (obj.jfqrsj_end) {
        editObj.jfqrsj_end = formatTimeToStr(obj.jfqrsj_end*1000)
    }
    if (obj.zgscsj_start) {
        editObj.zgscsj_start = formatTimeToStr(obj.zgscsj_start*1000)
    }
    if (obj.zgscsj_end) {
        editObj.zgscsj_end = formatTimeToStr(obj.zgscsj_end*1000)
    }
    if (obj.zkzdysj_start) {
        editObj.zkzdysj_start = formatTimeToStr(obj.zkzdysj_start*1000)
    }
    if (obj.zkzdysj_end) {
        editObj.zkzdysj_end = formatTimeToStr(obj.zkzdysj_end*1000)
    }
    if (obj.bssj_start) {
        editObj.bssj_start = formatTimeToStr(obj.bssj_start*1000)
    }
    if (obj.bssj_end) {
        editObj.bssj_end = formatTimeToStr(obj.bssj_end*1000)
    }
    if (obj.zwbmsj_start) {
        editObj.zwbmsj_start = formatTimeToStr(obj.zwbmsj_start*1000)
    }
    if (obj.zwbmsj_end) {
        editObj.zwbmsj_end = formatTimeToStr(obj.zwbmsj_end*1000)
    }
    if (obj.bbmsj_start) {
        editObj.bbmsj_start = formatTimeToStr(obj.bbmsj_start*1000)
    }
    if (obj.bbmsj_end) {
        editObj.bbmsj_end = formatTimeToStr(obj.bbmsj_end*1000)
    }
    if (obj.mssj_start) {
        editObj.mssj_start = formatTimeToStr(obj.mssj_start*1000)
    }
    if (obj.mssj_end) {
        editObj.mssj_end = formatTimeToStr(obj.mssj_end*1000)
    }
    if (obj.cjcxsj_start) {
        editObj.cjcxsj_start = formatTimeToStr(obj.cjcxsj_start*1000)
    }
    if (obj.cjcxsj_end) {
        editObj.cjcxsj_end = formatTimeToStr(obj.cjcxsj_end*1000)
    }
    if (obj.bsqrsj_start) {
        editObj.bsqrsj_start = formatTimeToStr(obj.bsqrsj_start*1000)
    }
    if (obj.bsqrsj_end) {
        editObj.bsqrsj_end = formatTimeToStr(obj.bsqrsj_end*1000)
    }
}