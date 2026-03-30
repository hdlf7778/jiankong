<template>
  <el-form ref="formRef" :model="formData">
    <div>与Announcement具体的实体：</div>
    <div
      v-for="(relationItem, index) in relationItems"
      :key="index"
      class="relation-item"
    >
      <!-- 选择已有实体 -->
      <el-form-item class="select-entity-item">
        <el-select
          v-model="relationItem.entity1"
          class="select-entity"
          placeholder="请选择已有实体"
        >
          <!-- 这里只是示例选项，实际应用中可从后端获取数据填充 -->
          <el-option label="实体1" value="entity1" />
          <el-option label="实体2" value="entity2" />
        </el-select>
      </el-form-item>

      <!-- 输入关系类型 -->
      <el-form-item class="relation-type-item">
        <el-input
          v-model="relationItem.relationType"
          class="relation-type"
          placeholder="请输入关系类型，多100个字符不显示"
          :maxlength="100"
        />
      </el-form-item>

      <!-- 添加/删除关系按钮 -->
      <div class="relation-action">
        <el-button v-if="index === 0" type="text" @click="addRelation">添加关系</el-button>
        <el-button v-if="index > 0" type="text" @click="removeRelation(index)">删除关系</el-button>
      </div>
    </div>
    <div>
      <span class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveEntity">保存</el-button>
      </span>
    </div>
  </el-form>
</template>

<script setup>
import { ref } from 'vue'
const emits = defineEmits(['handleSaveEntityRelation'])

// 表单引用
const formRef = ref(null)
// 控制对话框显示隐藏（这里虽然代码没体现对话框，但可用于后续扩展）
const dialogVisible = ref(false)
// 存储关系项数组，每个对象包含实体和关系类型
const relationItems = ref([{ entity1: '', relationType: '' }])
// 表单数据，这里简单绑定关系项数组
const formData = ref({ relationItems: relationItems.value })

// 添加关系项
const addRelation = () => {
  relationItems.value.push({ entity1: '', relationType: '' })
}

// 删除关系项
const removeRelation = (index) => {
  relationItems.value.splice(index, 1)
}

// 保存关系数据，这里只是简单打印，实际可进行API调用
const saveEntity = () => {
  console.log('保存的关系数据:', relationItems.value)
  emits('handleSaveEntityRelation', relationItems.value)
  // 示例：调用API保存数据
  // axios.post('/api/save-relations', relationItems.value)
  //  .then(response => {
  //     // 处理成功响应
  //   })
  //  .catch(error => {
  //     // 处理错误
  //   });
  dialogVisible.value = false
}
</script>

  <style scoped>
  .relation-item {
    display: flex;
  }

  /* 选择已有实体占 20% 宽度 */
  .select-entity-item {
    flex: 0 0 20%; /* 不伸缩，固定 20% 宽度 */
    margin-right: 10px;
  }

  /* 输入框占 50% 宽度 */
  .relation-type-item {
    flex: 0 0 70%; /* 不伸缩，固定 50% 宽度 */
    margin-right: 10px;
  }

  /* 添加/删除关系按钮占剩余空间 */
  .relation-action {
    flex: 1; /* 占据剩余空间 */
    display: flex;
    width: 100%;
    height: 100%;
    text-align: right; /* 按钮靠右 */
  }

  /* 调整选择框和输入框的宽度 */
  .select-entity {
    width: 100%; /* 占满父容器宽度 */
  }

  .relation-type {
    width: 100%; /* 占满父容器宽度 */
  }
  </style>
