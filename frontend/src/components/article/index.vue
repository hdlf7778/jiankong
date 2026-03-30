<template>
    <div>
        <el-form ref="newsForm" :model="editObj" label-width="120px" :rules="formRules">
            <el-form-item label="考试类型" prop="catid">
                <el-cascader :props="props" :options="catTree" v-model="catid" @change="handleCatChange" placeholder="请选择" />
            </el-form-item>
            <el-form-item label="地区">
                <el-cascader :props="props2" :options="areaTree" v-model="area" @change="handleAreaChange" placeholder="请选择" />
            </el-form-item>
            <el-form-item label="年份">
                <el-select v-model="editObj.year" placeholder="请选择年份" @clear="editObj.year = 0">
                    <el-option
                    v-for="item in years"
                    :key="item.id"
                    :label="item.name"
                    :value="item.name"
                    />
                </el-select>
            </el-form-item>
            <el-form-item label="标题" prop="title">
                <el-input
                    v-model="editObj.title"
                    :show-word-limit="true"
                    minlength="1"
                    maxlength="200"
                    placeholder="标题"
                    @input="handleTitleInput('title',$event)"
                    @blur="handleTitleInput('title',$event)"
                />
            </el-form-item>
            <el-form-item label="原文标题" prop="originaltitle">
                <el-input
                    v-model="editObj.originaltitle"
                    placeholder="原文标题"
                    @input="handleTitleInput('originaltitle',$event)"
                    @blur="handleTitleInput('originaltitle',$event)"
                />
            </el-form-item>
            <el-form-item label="原文链接" prop="url">
                <el-input placeholder="原文链接" v-model="editObj.url" />
            </el-form-item>
            <el-form-item label="原文发布时间">
                <el-date-picker
                    v-model="add_time"
                    type="date"
                    format="YYYY-MM-DD"
                    value-format="YYYY-MM-DD"
                    placeholder="Pick a day"
                    :disabled-date="disabledDate"
                    :shortcuts="shortcuts"
                />
            </el-form-item>
            <el-form-item label="关键词">
                <el-input placeholder="关键词" v-model="editObj.keywords" />
            </el-form-item>
            <el-form-item label="来源" prop="copyfrom">
                <el-input placeholder="来源" v-model="editObj.copyfrom" style="width: 300px;" />
                <el-button style="margin-left: 10px;" type="primary" @click="onCheckCopyfrom">来源检测</el-button>
            </el-form-item>
            <el-form-item label="摘要">
                <el-input v-model="editObj.description" :rows="5" type="textarea" placeholder="请输入摘要内容" />
            </el-form-item>
            <el-form-item label="内容" prop="content">
                <Editor api-key="no-api-key" tinymceScriptSrc="/tinymce/tinymce.min.js" :init="editorConfig" v-model="editObj.content" style="z-index:3333"/>
                <div style="display: flex;padding: 0 5px;background-color: #ffcc99;border-radius: 3px;margin-top: 5px;"><el-checkbox v-model="editObj.add_introduce" label="" :checked="true"/>是否截取内容 <el-input v-model="editObj.introcude_length" style="width: 50px;" /> 字符至内容摘要</div>
            </el-form-item>
            <!--上传附件组件-->
          <AliUploadAttachment
              ref="aliUploadRef"
              class="upload-btn-media-library"
              @on-success="storeUploadData"
              :file-data="fileData"
              :file-list="fileList"
              :edit-obj="editObj"
          />
            <el-form-item label="公告类型">
                <el-radio-group v-model="editObj.ggtype">
                    <el-radio :label="1">否</el-radio>
                    <el-radio :label="2">一般公告</el-radio>
                    <el-radio :label="3">重要公告</el-radio>
                </el-radio-group>
            </el-form-item>
            <el-form-item label="公告数据" v-show="editObj.ggtype > 1" prop="zkrsnum">
                <el-input type="number" v-model.number="editObj.zkrsnum" placeholder="请输入招考人数" style="width:300px">
                    <template #prepend>招考人数(必填)</template>
                </el-input> 人(只能填数字)
            </el-form-item>
            <div v-if="editObj.ggtype === 3" v-for="(v, key) in ggTimeFields">
            <el-form-item v-if="key !== 'zkrs' && key !== 'bsnr'" :label="v">
                <el-date-picker v-model="editObj[key+'_start']" type="datetime" placeholder="请输入时间节点" value-format="YYYY-MM-DD HH:mm:ss" />
                <el-date-picker v-model="editObj[key+'_end']" type="datetime" placeholder="请输入时间节点" value-format="YYYY-MM-DD HH:mm:ss" />
                <el-input placeholder="请输入备注" v-model="editObj[key+'_content']" class="gg-desc" />
            </el-form-item>
            <el-form-item v-if="key === 'bsnr'" :label="v">
                <el-input :placeholder="`请输入${v}`" v-model="editObj.bsnr_content" class="gg-desc" />
            </el-form-item>
            </div>
            <el-form-item label="发布时间">
                <el-date-picker
                    v-model="inputtime"
                    type="datetime"
                    value-format="YYYY-MM-DD HH:mm:ss"
                    :clearable="false"
                />
            </el-form-item>

            <el-form-item>
                <el-button type="primary" @click="onPublish(newsForm)">提交</el-button>
            </el-form-item>
        </el-form>
    </div>
</template>

<script setup>

import { reactive, ref, watch, onMounted } from 'vue'
import { getAll } from '@/api/area'
import { getKeywordByCat } from '@/api/keyword'
import { getCatData } from '@/api/cat'
import { checkContent } from '@/api/caiji'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getYearsList } from '@/api/years'
import { getTimeFields, formatGGTime, formatGGTimeToStr } from '../../utils/ggTime'
import { getAliToken } from '@/api/article'

// 富文本编辑器的插件
import Editor from '@tinymce/tinymce-vue'
import AliUploadAttachment from "@/components/upload/aliAttachment.vue";

const aliUploadRef = ref(null)

const shortcuts = [
  {
    text: '今天',
    value: new Date(),
  },
  {
    text: '昨天',
    value: () => {
      const date = new Date()
      date.setTime(date.getTime() - 3600 * 1000 * 24)
      return date
    },
  },
  {
    text: '上周',
    value: () => {
      const date = new Date()
      date.setTime(date.getTime() - 3600 * 1000 * 24 * 7)
      return date
    },
  },
]

const disabledDate = (time) => {
  return time.getTime() > Date.now()
}

const handleTitleInput = (field, value) => {
  // 处理输入事件（field为字段名，value为输入值）
  if (value !== undefined) {
    const cleaned = value.replace(/\s*\b\d{4}-\d{2}-\d{2}\b\s*/g, '').trim();
    if (cleaned !== editObj.value[field]) {
      editObj.value[field] = cleaned;
    }
    return;
  }
  
  // 处理初始化（仅传入field时，返回清理后的值）
  const originalValue = editObj.value[field] || '';
  return originalValue.replace(/\s*\b\d{4}-\d{2}-\d{2}\b\s*/g, '').trim();
};


const editorConfig = {
    language_url: "/tinymce/langs/zh_CN.js",
    language: "zh_CN",
    promotion: false,
    branding: false,
    plugins: 'code table pagebreak image link lists advlist searchreplace',
    pagebreak_separator:'[page]',
    toolbar_mode:'wrap',
    toolbar: 'undo redo code|fontsize fontfamily forecolor backcolor | aligncenter alignjustify alignleft alignright alignnone table | styles  blockquote | bold italic underline strikethrough hr numlist bullist indent outdent removeformat subscript superscript searchreplace pagebreak image link',
    width: '100%',
    min_height: 500,
    content_style:'body {font-size: 14px;}',
    font_size_formats: '12px 14px 16px 18px 24px 36px 48px',
    font_family_formats: "微软雅黑='微软雅黑';宋体='宋体';黑体='黑体';仿宋='仿宋';楷体='楷体';隶书='隶书';幼圆='幼圆';Andale Mono=andale mono,times;Arial=arial,helvetica,sans-serif;Arial Black=arial black,avant garde;Book Antiqua=book antiqua,palatino;Comic Sans MS=comic sans ms,sans-serif;Courier New=courier new,courier;Georgia=georgia,palatino;Helvetica=helvetica;Impact=impact,chicago;Symbol=symbol;Tahoma=tahoma,arial,helvetica,sans-serif;Terminal=terminal,monaco;Times New Roman=times new roman,times;Trebuchet MS=trebuchet ms,geneva;Verdana=verdana,geneva;Webdings=webdings;Wingdings=wingdings",
}

const aliToken = async(data) => {
    const r = await getAliToken()
    if(r.code === 0) {
        aliUploadRef.value.requestParentInfo(r.data)
    }
}

onMounted(() => {
    aliToken()
});

const emit = defineEmits(['on-edit','on-add'])

const ggTimeFields = ref({})
const catid = ref(0)
const editObj = ref({})
const inputtime = ref('')
const add_time = ref('')
const op = ref('')
const area = ref([])

// 上传数据
const fileData = ref([])
const fileList = ref([])
const storeUploadData = (data) => {
    console.log(data); 
    fileData.value = data
}

const articleInfos = defineProps({data:{type:Object,required:true}})
editObj.value = { ...articleInfos.data,title: handleTitleInput('title'),
  originaltitle: handleTitleInput('originaltitle')}
op.value = editObj.value.op
inputtime.value = editObj.value.inputtime
catid.value = editObj.value.child_type ? editObj.value.child_type : (editObj.value.parent_type ? editObj.value.parent_type : (editObj.value.catid ? editObj.value.catid : editObj.value.typeid))
const getAttachmentList = (data) => {
    let result = [];
    data = data == undefined ? [] : data;
    data.forEach(item => {
        if (item && item.url) {
            const urlObj = new URL(item.url);
            const filename = urlObj.pathname.split('/').pop();
            const decodedName = decodeURIComponent(filename);
            result.push({name: decodedName, url: item.url});
        }
    });

    return result;
} 
const getAttachment2AliList = (data) => {
    let result = [];
    data = data == undefined ? [] : data;
    data.forEach(item => {
        if (item && item.url) {
            const urlObj = new URL(item.url);
            const filename = urlObj.pathname.split('/').pop();
            console.log(filename)
            result.push({data:{url: item.url} ,filename: filename});
        }
    });

    return result;
} 

watch(articleInfos, (obj) => {
    console.log(obj)
    aliUploadRef.value.uploadFileList([], [])
    editObj.value = { ...obj.data }
    editObj.value.content = obj.data.content === undefined ? '' : obj.data.content
    editObj.value.attachment_url = obj.data.attachment_url === null ? [] : obj.data.attachment_url

    // 展示
    var filelist = getAttachmentList(editObj.value.attachment_url)
    
    // 上传
    fileData.value = getAttachment2AliList(editObj.value.attachment_url)

    aliUploadRef.value.uploadFileList(filelist, fileData.value)
    
    area.value = []
    if (editObj.value.areaid) {
        area.value.push(editObj.value.areaid)
    }
    if (editObj.value.cityid) {
        area.value.push(editObj.value.cityid)
    }
    if (editObj.value.county) {
        area.value.push(editObj.value.county)
    }
    
    inputtime.value = obj.data.inputtime
    add_time.value = obj.data.add_time

    op.value = obj.data.op

    formatGGTimeToStr(obj.data, editObj.value)

    ggTimeFields.value = getTimeFields(editObj.value.typeid, editObj.value.catid)
    catid.value = editObj.value.child_type ? editObj.value.child_type : (editObj.value.parent_type ? editObj.value.parent_type : (editObj.value.catid ? editObj.value.catid : editObj.value.typeid))
}, {deep:true})
const props = {
    value: "id",
    label: 'name'
}
const props2 = {
    checkStrictly: true,
    value: "areaid",
    label: 'name'
}
const nowDate = new Date
const years = ref([])
const getYears = async() => {
    const r = await getYearsList()
    if (r.code === 0) {
        years.value = r.data
    }
}
getYears()

const catTree = ref([])
const getCatTree = async() => {
    const r = await getCatData()
    if(r.code === 0) {
        catTree.value = r.data
    }
    
}
getCatTree()

const areaTree = ref([])
const getAllArea = async() => {
    const r = await getAll()
    if(r.code === 0) {
        areaTree.value = r.data
    }
}
getAllArea()

const handleCatChange = (value) => {
    if(value === null) {
        editObj.value.typeid = 0
        editObj.value.catid = 0
        editObj.value.parent_type = 0
        editObj.value.child_type = 0
    } else {
        editObj.value.typeid = value[0]
        editObj.value.catid = value.length > 1 ? value[1] : 0
        editObj.value.parent_type = value.length > 2 ? value[2] : 0
        editObj.value.child_type = value.length > 3 ? value[3] : 0

        getKeywords()
        ggTimeFields.value = getTimeFields(editObj.value.typeid, editObj.value.catid)
    }
}
const handleAreaChange = (value) => {
    if(value === null) {
        editObj.value.areaid = 0
        editObj.value.cityid = 0
        editObj.value.county = 0
    } else {
        editObj.value.areaid = value[0]
        editObj.value.cityid = value.length > 1 ? value[1] : 0
        editObj.value.county = value.length > 2 ? value[2] : 0

        getKeywords()
    }
}
const getKeywords = async() => {
    const r = await getKeywordByCat({typeid:editObj.value.typeid, catid:editObj.value.catid, areaid:editObj.value.areaid})
    if (r.code === 0) {
        editObj.value.keywords = r.data.keywords
    }
}

//来源检测
const onCheckCopyfrom = async() => {
    const r = await checkContent({content:editObj.value.copyfrom, types:"9"})
    if(r.code === 0) {
        if(r.data === null) {
            ElMessage({message:"检测通过！", type:"success"})
        } else {
            let badwords = ""
            r.data.forEach((item) => {
                let types = ""
                item.Types.forEach((t) => {
                    types += t + ","
                })
                types = types.trim(",")
                badwords += item.name+"["+types+"]"
            })
            ElMessageBox.alert('含高危媒体词，请核实后再发布！', '')
        }
    }
}
 
const formRules = {
    title:[{required:true, message:'标题不能为空！',trigger: 'blur'}],
    catid:[{required:true, message:'栏目不能为空！',trigger: 'blur'}],
    content:[{required:true, message:'内容不能为空！',trigger: 'blur'}],
    originaltitle:[{required:true, message:'原标题不能为空！',trigger: 'blur'}],
    url:[{required:true, message:'原链接不能为空！',trigger: 'blur'}],
    copyfrom:[{required:true, message:'来源不能为空！',trigger: 'blur'}],
    zkrsnum:[
        {required:true, message:'招考人数不能为空！',trigger: 'blur'},
        {
        validator: (rule, value, callback) => {
            if (value === 0 && editObj.value.ggtype > 2) {
                callback(new Error('数字必须大于0！'))
            } else {
                callback()
            }
        },
        trigger: 'blur',
        }
    ],
    add_time: [
    { required: true, message: '请选择原文发布时间', trigger: 'change' },
    {
      validator: (rule, value, callback) => {
        const addTime = new Date(value);
        if (isNaN(addTime.getTime())) {
          callback(new Error('请选择有效的发布时间'));
        } else if (addTime.getFullYear() === 1970) {
          callback(new Error('发布时间不能为1970年'));
        } else {
          callback();
        }
      },
      trigger: 'change'
    }
  ]
}
const newsForm = ref(null)

const attachmentURLList = (data) => {
    let result = [];
    data.forEach(item => {
        if (item && item.data && item.data.url) {
            result.push(item.data.url);
        }
    });

    return result;
} 

// 文章发布提交
const onPublish = async(formEl) => {
    console.log('-------------editObj-------------');
    
    if (add_time.value) {
  // 使用 ref 的值创建 Date 对象
  const addTime = new Date(add_time.value)
  
  // 检查日期是否有效（避免无效日期字符串导致的问题）
  if (isNaN(addTime.getTime())) {
    ElMessage({
      message: '请选择有效的发布时间',
      type: 'error'
    })
    return
  }
  
  const year = addTime.getFullYear()
  console.log(year)

  if (year === 1970) {
    ElMessage({
      message: '发布时间不能为1970年',
      type: 'error'
    })
    return // 不允许提交
  }
} else {
  ElMessage({
    message: '请选择发布时间',
    type: 'warning'
  })
  return
}
    
    if (editObj.value.ggtype > 2 && !checkGGField()) {
        return
    }

    let pubTime = new Date(inputtime.value)
    editObj.value.inputtime = pubTime.getTime()/1000
    let addTime = new Date(add_time.value)
    editObj.value.add_time = addTime.getTime()/1000
    delete editObj.value.attachment_url
    delete editObj.value.attachment_type    
    editObj.value.attachments = attachmentURLList(fileData.value)
    formatGGTime(editObj.value)

    await formEl.validate((valid, fields) => {
        if (valid) {
            if (op.value === 'edit') {
                editObj.value.updatetime = Date.parse(new Date())/1000
                emit('on-edit', editObj.value)
            } else {
                emit('on-add', editObj.value)
            }
        } else {
            let message = ''
            for (let key in fields) {
                message = fields[key][0]['message']
                break
            }
            ElMessage({message:message, type:"error"})
        }
    })
}

// 校验公告的时间字段正确性
const checkGGField = () => {
    if (!editObj.value.zkrsnum) {
        ElMessageBox.alert('招考人数不能为空', '', {
            autofocus: false,
            type: 'warning',
            confirmButtonText: '',
            showConfirmButton: false,
            callback:()=>{}
        })
        return false
    }

    var start = 0
    var end = 0
    var gg_content = ''
    for (let key in ggTimeFields.value) {
        if (key !== "zkrs" && key !== "bsnr") {
            start = editObj.value[key+"_start"] === undefined ? 0 : parseInt((new Date(editObj.value[key+"_start"])).getTime()/1000)
            end = editObj.value[key+"_end"] === undefined ? 0 : parseInt((new Date(editObj.value[key+"_end"])).getTime()/1000)
            gg_content = editObj.value[key+"_content"] === undefined ? '' : editObj.value[key+"_content"]

            if (end && !start) {
                showAlert(ggTimeFields.value[key] + " 起始时间不能为空")
                return false
            }

            if (start && end && start > end) {
                showAlert(ggTimeFields.value[key] + " 起始时间不能大于结束时间")
                return false
            }

            // 校验必填项
            if (ggTimeFields.value[key].indexOf("必填") > -1 && !start && !end && !gg_content) {
                showAlert(ggTimeFields.value[key] + " 不能为空")
                return false
            }
        }
    }

    return true
}

const showAlert = (message) => {
    ElMessageBox.alert(message, '', {
        autofocus: false,
        type: 'warning',
        confirmButtonText: '',
        showConfirmButton: false,
        callback:()=>{}
    })
}

const clearFileInfo = () => {
  fileData.value = []
  fileList.value = []
}

defineExpose({clearFileInfo})
</script>

<script>

export default {
  name: 'ArticleEdit',
  methods: {

  }
}
</script>


<style>
.tox-tinymce-aux{z-index:99999 !important;}
.el-link {font-size: 12px;}
</style>