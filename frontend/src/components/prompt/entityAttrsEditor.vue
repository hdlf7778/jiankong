<template>
  <div>
    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px">
      <el-form-item label="实体名称" prop="entityName">
        <el-input v-model="form.entityName" placeholder="请输入" />
      </el-form-item>
      <el-form-item label="实体含义" prop="entityMeaning">
        <el-input v-model="form.entityMeaning" placeholder="请输入" type="textarea" :rows="3" />
      </el-form-item>
      <el-form-item label="属性设置">
        <!-- 包裹属性区域的容器 -->
        <div class="attribute-container">
          <el-form v-for="(attr, index) in form.attributes" :key="index" :model="attr">
            <!-- 单个属性项的容器 -->
            <div class="attribute-item">
              <div class="attribute-header">
                <el-row>
                  <el-col :span="18">
                    <el-form-item label="属性名称" prop="attrName">
                      <el-input v-model="attr.attrName" placeholder="请输入" />
                    </el-form-item>
                  </el-col>
                  <el-col :span="6">
                    <el-form-item>
                      <el-button v-if="index === 0" type="primary" @click="addAttribute">添加属性</el-button>
                      <el-button v-else type="danger" @click="removeAttribute(index)">删除</el-button>
                    </el-form-item>
                  </el-col>
                </el-row>
              </div>
              <el-row>
                <el-col :span="18">
                  <el-form-item label="属性展示名" prop="attrDisplayName">
                    <el-input v-model="attr.attrDisplayName" placeholder="请输入" />
                  </el-form-item>
                  <el-form-item label="属性值" prop="attrValue">
                    <el-input v-model="attr.attrValue" placeholder="请输入，多个属性值使用';'区分" type="textarea" :rows="3" />
                  </el-form-item>
                </el-col>
              </el-row>
            </div>
          </el-form>
        </div>
      </el-form-item>
    </el-form>
    <div>
      <span class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveEntity">保存</el-button>
      </span>
    </div>
  </div>
</template>

<script setup>
import { ref, defineEmits } from 'vue'
import { ElMessage } from 'element-plus'
const emits = defineEmits(['handleAddEntity'])

// 控制对话框显示
const dialogVisible = ref(false)
// 表单数据
const form = ref({
  entityName: '',
  entityMeaning: '',
  attributes: [
    {
      attrName: '',
      attrDisplayName: '',
      attrValue: ''
    }
  ]
})
// 表单引用
const formRef = ref(null)
// 表单验证规则
const rules = {
  entityName: [
    { required: true, message: '请输入实体名称', trigger: 'blur' }
  ],
  attributes: [
    {
      validator: (rule, value, callback) => {
        if (value.length > 0 && value.some(attr => !attr.attrName)) {
          callback(new Error('属性名称不能为空'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 添加属性
const addAttribute = () => {
  form.value.attributes.push({
    attrName: '',
    attrDisplayName: '',
    attrValue: ''
  })
}

// 删除属性
const removeAttribute = (index) => {
  if (form.value.attributes.length > 1) {
    form.value.attributes.splice(index, 1)
  } else {
    ElMessage.warning('至少保留一个属性')
  }
}

// 保存实体
const saveEntity = () => {
  formRef.value.validate((valid) => {
    if (valid) {
      console.log('保存的数据', form.value)
      // 调用父组件的添加实体方法请求接口
      emits('handleAddEntity', form.value)
      // 这里可以添加实际保存逻辑，比如发送 API 请求
      dialogVisible.value = false
    } else {
      ElMessage.error('表单验证失败，请检查输入')
    }
  })
}
</script>

  <style scoped>
  .attribute-container {
    display: flex;
    flex-direction: column;
    gap: 16px; /* 设置属性项之间的垂直间距 */
  }

  .attribute-item {
    /* 去掉边框相关样式 */
    /* border: 1px solid #e4e7ed; */
    border-radius: 4px;
    padding: 16px;
    /* box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); */
  }

  .attribute-header {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .attribute-header .el-form-item {
    margin-bottom: 0;
  }

  /* 为输入框和按钮添加间距 */
  .el-form-item {
    margin-bottom: 25px;
  }

  .el-button {
    margin-right: 10px;
  }

  /* 调整按钮所在列与输入框列的间距 */
  .attribute-header .el-col:nth-child(2) {
    padding-left: 20px;
  }
  </style>
