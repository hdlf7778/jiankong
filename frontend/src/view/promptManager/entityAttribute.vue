<template>
  <div>
    <el-button type="primary" @click="handleShowAddEntry">添加实体</el-button>
    <el-table
      style="width: 100%;"
      size="small"
      :data="promptList"
    >
      <el-table-column prop="id" label="实体 ID" width="100" />
      <el-table-column prop="content" label="实体名称" width="100" />
      <el-table-column prop="promptType" label="实体含义" width="220" />
      <el-table-column prop="exam_type" label="属性信息" width="200" />
      <el-table-column prop="year" label="关系信息" width="200" />
      <el-table-column prop="executeRange" label="创建人" width="100" />
      <el-table-column prop="parseStatus" label="创建时间" width="100" />
      <el-table-column label="操作" width="200" fixed="right" header-align="center">
        <template #default="scope">
          <el-button type="primary" link size="small" @click="handleDataParse(scope.row.id)">编辑</el-button>
          <el-button type="primary" link size="small" @click="handleWriteToDB(scope.row.id)">关系</el-button>
          <el-button type="danger" link size="small" @click="handleDelete(scope.row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-dialog
      v-if="isEntryVisible"
      v-model="isEntryVisible"
      title="新增实体"
      style="min-height: 400px; width:60%"
      :close-on-click-modal="false"
      @handleAddEntity="handleAddEntity"
    >
      <EntityAttrsEditor />
    </el-dialog>
    <el-dialog
      v-if="isEntityRelationVisible"
      v-model="isEntityRelationVisible"
      title="关系"
      style="min-height: 400px; width:60%"
      :close-on-click-modal="false"
      @handleSaveEntityRelation="handleSaveEntityRelation"
    >
      <EntityRelationEditor />
    </el-dialog>
    <el-dialog
      v-model="isDelVisible"
      title="删除数据"
      width="30%"
      align-center
    >
      <span>您确定删除该条数据吗？</span>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="isDelVisible = false">取消</el-button>
          <el-button type="primary" @click="handleDelEntity">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import EntityAttrsEditor from '@/components/prompt/entityAttrsEditor.vue'
import EntityRelationEditor from '@/components/prompt/entityRelation.vue'
const isEntryVisible = ref(false)
const isEntityRelationVisible = ref(false)
const isDelVisible = ref(false)
const entityAttributData = ref({})
const entityRelationData = ref({})
const delEntityId = ref(0)
const handleShowAddEntry = () => {
  isEntryVisible.value = true
  // isEntityRelationVisible.value = true
  // isDelVisible.value = true
}

// 点击删除按钮弹出删除弹框
const handleDelete = (id) => {
  isDelVisible.value = true
  delEntityId.value = id
}
// 添加实体
const handleAddEntity = () => {
  // 请求接口
}
// 保存关系
const handleSaveEntityRelation = () => {
  // 请求接口
}
// 点击弹框的确认删除实体
const handleDelEntity = () => {
  console.log(delEntityId)
}
</script>
<style>
</style>
