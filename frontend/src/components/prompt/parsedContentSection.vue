<template>
  <div>
    <div class="subtitle">{{ title }}</div>
    <div class="content">
      <div v-for="(pair, index) in data" :key="index" class="row">
        <div class="left-col">{{ pair.left }}</div>
        <div class="right-col">{{ pair.right }}</div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  props: {
    title: {
      type: String,
      required: true
    },
    data: {
      type: Array,
      required: true
    }
  }
}
</script>

<style scoped>
.subtitle {
  font-size: 14px;
  font-weight: 700;
  color: #303133;
  line-height: 1.6;
}

.content {
  width: 100%;
  font-size: 14px;
  color: #303133;
  line-height: 1.2;
  white-space: pre-wrap;
  margin-top: 12px;
}

.row {
  display: flex;
  margin-bottom: 6px; /* 行间距 */
}

/* 左右列样式 */
.left-col, .right-col {
  flex: 1; /* 各占50%宽度 */
  text-align: left; /* 强制左对齐 */
  word-break: break-word; /* 允许长单词换行 */
  padding-right: 20px; /* 右侧留白避免拥挤 */
  box-sizing: border-box; /* 确保内边距包含在宽度内 */
}
</style>
