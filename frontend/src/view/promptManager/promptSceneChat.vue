<template>
  <div class="chat-container">
    <!-- 消息展示区域 -->
    <div ref="messageContainer" class="message-list">
      <div
        v-for="(message, index) in messages"
        :key="index"
        :class="['message-item', message.role]"
      >
        <div class="message-content">
          <div class="message-header">
            <span class="role-tag">{{ message.role || '用户' }}</span>
            <span class="message-time">{{ message.time }}</span>
          </div>
          <div class="message-text">
            {{ message.content }}
            <div v-if="message.loading" class="loading-dots">
              <span>.</span><span>.</span><span>.</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 固定底部的输入区域 -->
    <div class="input-area">
      <div class="input-group">
        <!-- 角色输入框 -->
        <el-input
          v-model="currentAIRole"
          placeholder="请输入 AI 需要充当的角色（例如：图数据库专家）"
          class="role-input"
        />

        <!-- 内容输入框 -->
        <el-input
          v-model="userContent"
          type="textarea"
          :rows="3"
          placeholder="请输入您的问题..."
          resize="none"
          class="content-input"
          @keydown.enter.exact.prevent="sendMessage"
        />
      </div>

      <!-- 发送按钮 -->
      <el-button
        type="primary"
        :disabled="isSending || !isFormValid"
        class="send-button"
        @click="sendMessage"
      >
        {{ isSending ? '发送中...' : '发送' }}
      </el-button>
    </div>
  </div>
</template>

<script setup>

import { ref, reactive, nextTick, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { format } from 'date-fns'
import axios from 'axios'

// networking
// /b/ailab/llm/chat_standard
const chatAPIPathBase = 'http://test-yunxin-gateway.offcncloud.com'

// 消息数据
const messages = reactive([
  {
    role: 'AI 助手',
    content: '我是中公 AI 助手，尽管问！',
    time: format(new Date(), 'HH:mm')
  }
])

// 表单数据
const currentAIRole = ref('')
const userContent = ref('')
const isSending = ref(false)
const messageContainer = ref(null)

// 表单验证
const isFormValid = computed(() => {
  return currentAIRole.value.trim() && userContent.value.trim()
})

// 自动滚动到底部
const scrollToBottom = () => {
  nextTick(() => {
    if (messageContainer.value) {
      messageContainer.value.scrollTop = messageContainer.value.scrollHeight
    }
  })
}

// http method
const http = axios.create({
  baseURL: chatAPIPathBase,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 发送消息
const sendMessage = async() => {
  if (!isFormValid.value || isSending.value) return

  try {
    isSending.value = true

    // 添加用户消息
    const newMessage = {
      role: '我',
      content: userContent.value.trim(),
      time: format(new Date(), 'HH:mm')
    }
    messages.push(newMessage)

    // 添加临时响应
    const aiResponse = {
      role: `AI 助手（当前角色：${currentAIRole.value.trim()}）`,
      content: '',
      loading: true,
      time: format(new Date(), 'HH:mm')
    }
    messages.push(aiResponse)

    scrollToBottom()

    // 保存当前输入内容
    const requestData = {
      role_system_msg: currentAIRole.value.trim(),
      role_user_msg: userContent.value.trim()
    }

    // 清空内容输入框
    userContent.value = ''

    // request
    const { data } = await http.post('/b/ailab/llm/chat_standard', requestData, {})

    aiResponse.content = data.data.message
    aiResponse.loading = false
  } catch (error) {
    // error
    let errorMessage = '请求失败'
    if (error.response) {
      // unknown error
      errorMessage = `[${error.response.status}] ${error.response.data?.message || '未知错误'}`
    } else if (error.request) {
      // 请求已发出但没有响应
      errorMessage = '服务器无响应，请检查网络连接'
    }

    ElMessage.error(`消息发送失败: ${errorMessage}`)
    messages.splice(-1, 1)
  } finally {
    isSending.value = false
    scrollToBottom()
  }
}

// 初始化滚动
onMounted(scrollToBottom)
</script>

<style scoped>
.chat-container {
  margin-left: 20px;
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f5f5;
}

.message-list {
  flex: 1;
  overflow-y: auto;
  padding: 20px 20px 180px; /* 底部留出输入区域高度 */
  background: white;
}

.input-area {
  display: flex;
  gap: 10px; /* 元素间距 */
  align-items: flex-start; /* 顶部对齐 */
  position: fixed;
  margin: 0 auto;
  bottom: 20px;
  left: 200px;
  right: 0;
  max-width: 800px;
  padding: 15px 20px;
  background: #dbeafe;
  box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.05);
  border-top: 1px solid #eee;
  border-radius: 30px;
}

.input-group {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.role-input,
.content-input {
  width: 100%;
}

.content-input :deep(.el-textarea) {
  flex: 1;
}

.send-button {
  height: calc(100% - 10px);
  min-height: 116px;
  padding: 0 25px;
  white-space: nowrap;
  border-radius: 10px !important;
  background: linear-gradient(135deg, #409eff, #3375e0);
  border: none !important;
  font-size: 22px;
}

.message-item {
  margin: 15px 0;
  display: flex;

  &.AI {
    justify-content: flex-start;

    .message-content {
      background: #f5f5f5;
      border-radius: 15px 15px 15px 0;
    }
  }

  /* 用户消息样式 */
  &:not(.AI) {
    justify-content: flex-end;

    .message-content {
      background: #e3f2fd;
      border-radius: 15px 15px 0 15px;
    }
  }
}

.message-content {
  max-width: 70%;
  padding: 12px 18px;
  margin: 8px 0;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.message-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.role-tag {
  font-size: 0.9em;
  color: #666;
  font-weight: bold;
}

.message-time {
  font-size: 0.8em;
  color: #999;
}

.message-text {
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.loading-dots span {
  animation: dot-pulse 1.4s infinite;
  opacity: 0;
}

@keyframes dot-pulse {
  0%, 100% { opacity: 0; }
  50% { opacity: 1; }
}

/* 移动端适配 */
@media (max-width: 768px) {
  .message-content {
    max-width: 85%;
  }

  .send-button {
    width: 80px;
    height: auto;
    padding: 12px;
  }
}
</style>
