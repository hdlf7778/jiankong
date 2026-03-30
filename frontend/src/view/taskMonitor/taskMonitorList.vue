<template>
  <div>
    <!-- 统计概览 Strip -->
    <div class="stats-strip">
      <div
        v-for="stat in statsCards"
        :key="stat.key"
        class="stats-card"
      >
        <div class="stats-number" :style="{ color: stat.color }">
          {{ statsData[stat.key] ?? 0 }}
        </div>
        <div class="stats-label">{{ stat.label }}</div>
      </div>
    </div>

    <!-- 搜索筛选区域 -->
    <div class="gva-search-box">
      <el-form :inline="true" :model="searchInfo">
        <el-form-item label="文章ID">
          <el-input
            v-model="searchInfo.articleId"
            placeholder="文章ID"
            style="width: 110px"
          />
        </el-form-item>
        <el-form-item label="文章标题">
          <el-input
            v-model="searchInfo.articleTitle"
            placeholder="文章标题"
            style="width: 160px"
          />
        </el-form-item>
        <el-form-item label="录入状态">
          <el-select
            v-model="searchInfo.entryStatus"
            clearable
            placeholder="录入状态"
            style="width: 100px"
          >
            <el-option label="待处理" :value="0" />
            <el-option label="处理中" :value="1" />
            <el-option label="成功" :value="2" />
            <el-option label="失败" :value="3" />
          </el-select>
        </el-form-item>
        <el-form-item label="公告解析">
          <el-select
            v-model="searchInfo.announcementParseStatus"
            clearable
            placeholder="公告解析"
            style="width: 100px"
          >
            <el-option label="待解析" :value="0" />
            <el-option label="处理中" :value="1" />
            <el-option label="成功" :value="2" />
            <el-option label="失败" :value="3" />
          </el-select>
        </el-form-item>
        <el-form-item label="职位解析">
          <el-select
            v-model="searchInfo.positionParseStatus"
            clearable
            placeholder="职位解析"
            style="width: 100px"
          >
            <el-option label="待解析" :value="0" />
            <el-option label="处理中" :value="1" />
            <el-option label="成功" :value="2" />
            <el-option label="失败" :value="3" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作人">
          <el-input
            v-model="searchInfo.operator"
            placeholder="操作人"
            style="width: 90px"
          />
        </el-form-item>
        <el-form-item label="考试类型">
          <el-select
            v-model="searchInfo.examType"
            clearable
            filterable
            placeholder="考试类型"
            style="width: 140px"
          >
            <el-option
              v-for="item in examTypeList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="发布开始时间">
          <el-date-picker
            v-model="searchInfo.publishStartTime"
            type="datetime"
            placeholder="发布开始时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="X"
            style="width: 195px"
          />
        </el-form-item>
        <el-form-item label="发布结束时间">
          <el-date-picker
            v-model="searchInfo.publishEndTime"
            type="datetime"
            placeholder="发布结束时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="X"
            style="width: 195px"
          />
        </el-form-item>
        <el-form-item label="任务创建开始时间">
          <el-date-picker
            v-model="searchInfo.createStartTime"
            type="datetime"
            placeholder="任务创建开始时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="X"
            style="width: 195px"
          />
        </el-form-item>
        <el-form-item label="任务创建结束时间">
          <el-date-picker
            v-model="searchInfo.createEndTime"
            type="datetime"
            placeholder="任务创建结束时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="X"
            style="width: 195px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSearch">搜索</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 工具栏 -->
    <div class="table-toolbar">
      <div class="toolbar-left">
        <span class="toolbar-title">任务列表</span>
        <span class="toolbar-count">{{ total }}</span>
      </div>
      <div class="toolbar-right">
        <el-button size="small" @click="handleBatchReparse('announcement')">批量重解公告</el-button>
        <el-button size="small" @click="handleBatchReparse('position')">批量重解职位</el-button>
        <el-button size="small" @click="getList">刷新</el-button>
      </div>
    </div>

    <!-- 任务列表表格 -->
    <el-table
      :data="tableData"
      style="width: 100%; min-width: 1600px"
      size="default"
      @selection-change="handleSelectionChange"
    >
      <el-table-column type="selection" width="34" />

      <el-table-column prop="task_id" label="任务ID" width="130">
        <template #default="{ row }">
          <span class="cell-monospace">{{ row.task_id }}</span>
        </template>
      </el-table-column>

      <el-table-column prop="article_id" label="文章ID" width="80">
        <template #default="{ row }">
          <span class="cell-link" @click="goToArticle(row.article_id)">{{ row.article_id }}</span>
        </template>
      </el-table-column>

      <el-table-column prop="article_title" label="文章标题" min-width="240">
        <template #default="{ row }">
          <span class="cell-title" @click="openDetailDialog(row)">{{ row.article_title }}</span>
        </template>
      </el-table-column>

      <el-table-column prop="exam_type_name" label="考试类型" width="100" />

      <el-table-column prop="publish_time" label="发布时间" width="100">
        <template #default="{ row }">
          <div class="cell-datetime">
            <div class="date">{{ formatDate(row.publish_time) }}</div>
            <div class="time">{{ formatTime(row.publish_time) }}</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="position_files" label="职位表" width="180">
        <template #default="{ row }">
          <div class="file-tags">
            <span
              v-for="(file, idx) in parsePositionFiles(row.position_files)"
              :key="idx"
              class="file-tag"
              :title="file.name || file"
              @click="previewFile(file.url || file)"
            >{{ file.name || file }}</span>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="entry_status" label="录入状态" width="100">
        <template #default="{ row }">
          <div>
            <span
              class="status-chip"
              :class="getStatusClass(row.entry_status)"
            >
              <span
                class="status-dot"
                :style="{ background: statusMap[row.entry_status]?.color }"
                :class="{ pulse: row.entry_status === 1 }"
              />
              {{ statusMap[row.entry_status]?.label }}
            </span>
            <div
              v-if="row.entry_status === 3"
              class="view-detail-link"
              @click="showErrorDetail('\u5F55\u5165\u5931\u8D25\u8BE6\u60C5', row.entry_error)"
            >查看详情</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="announcement_parse_status" label="公告解析" width="100">
        <template #default="{ row }">
          <div>
            <span
              class="status-chip"
              :class="getStatusClass(row.announcement_parse_status)"
            >
              <span
                class="status-dot"
                :style="{ background: parseStatusMap[row.announcement_parse_status]?.color }"
                :class="{ pulse: row.announcement_parse_status === 1 }"
              />
              {{ parseStatusMap[row.announcement_parse_status]?.label }}
            </span>
            <div
              v-if="row.announcement_parse_status === 3"
              class="view-detail-link"
              @click="showErrorDetail('\u516C\u544A\u89E3\u6790\u5931\u8D25\u8BE6\u60C5', row.announcement_parse_error)"
            >查看详情</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="position_parse_status" label="职位解析" width="100">
        <template #default="{ row }">
          <div>
            <span
              class="status-chip"
              :class="getStatusClass(row.position_parse_status)"
            >
              <span
                class="status-dot"
                :style="{ background: parseStatusMap[row.position_parse_status]?.color }"
                :class="{ pulse: row.position_parse_status === 1 }"
              />
              {{ parseStatusMap[row.position_parse_status]?.label }}
            </span>
            <div
              v-if="row.position_parse_status === 3"
              class="view-detail-link"
              @click="showErrorDetail('\u804C\u4F4D\u89E3\u6790\u5931\u8D25\u8BE6\u60C5', row.position_parse_error)"
            >查看详情</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="entry_position_count" label="录入职位数" width="80" align="center">
        <template #default="{ row }">
          <span
            class="count-cell"
            :class="row.entry_position_count > 0 ? 'green' : 'gray'"
          >{{ row.entry_position_count > 0 ? row.entry_position_count : '\u2013' }}</span>
        </template>
      </el-table-column>

      <el-table-column prop="parse_position_count" label="解析职位数" width="80" align="center">
        <template #default="{ row }">
          <span
            class="count-cell"
            :class="row.parse_position_count > 0 ? 'blue' : 'gray'"
          >{{ row.parse_position_count > 0 ? row.parse_position_count : '\u2013' }}</span>
        </template>
      </el-table-column>

      <el-table-column prop="operator" label="操作人" width="100" />

      <el-table-column prop="created_at" label="创建时间" width="100">
        <template #default="{ row }">
          <div class="cell-datetime">
            <div class="date">{{ formatDate(row.created_at) }}</div>
            <div class="time">{{ formatTime(row.created_at) }}</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column prop="updated_at" label="更新时间" width="100">
        <template #default="{ row }">
          <div class="cell-datetime">
            <div class="date">{{ formatDate(row.updated_at) }}</div>
            <div class="time">{{ formatTime(row.updated_at) }}</div>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <div class="operation-btns">
            <span class="op-btn link" @click="openDetailDialog(row)">任务详情</span>
            <span class="op-divider" />
            <span class="op-btn link" @click="goToArticle(row.article_id)">查看文章</span>
            <template v-if="row.entry_status === 3">
              <span class="op-divider" />
              <span class="op-btn danger" @click="handleReupload(row)">重新上传</span>
            </template>
            <template v-if="row.entry_status === 2">
              <span class="op-divider" />
              <span class="op-btn link" @click="handleReparse(row, 'announcement')">重解公告</span>
              <span class="op-divider" />
              <span class="op-btn link" @click="handleReparse(row, 'position')">重解职位</span>
            </template>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :page-sizes="[20, 50, 100]"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>

    <!-- 错误详情弹窗 -->
    <el-dialog v-model="errorDialogVisible" :title="errorDialogTitle" width="560px" destroy-on-close>
      <div class="error-content">{{ errorDialogContent }}</div>
    </el-dialog>

    <!-- 任务详情弹窗 -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="'\u4EFB\u52A1\u8BE6\u60C5 \u00B7 ' + detailData.task_id"
      width="840px"
      destroy-on-close
      class="detail-dialog"
    >
      <!-- 1. 基本信息区 Grid 2列 -->
      <div class="detail-section">
        <div class="section-title"><span class="indicator"></span>基本信息</div>
        <div class="info-grid">
          <div class="info-item"><span class="info-key">任务ID</span><span class="info-value">{{ detailData.task_id }}</span></div>
          <div class="info-item"><span class="info-key">文章ID</span><span class="info-value cell-link" @click="goToArticle(detailData.article_id)">{{ detailData.article_id }}</span></div>
          <div class="info-item"><span class="info-key">文章标题</span><span class="info-value">{{ detailData.article_title }}</span></div>
          <div class="info-item"><span class="info-key">考试类型</span><span class="info-value">{{ detailData.exam_type_name }}</span></div>
          <div class="info-item"><span class="info-key">发布时间</span><span class="info-value">{{ fullDateTime(detailData.publish_time) }}</span></div>
          <div class="info-item">
            <span class="info-key">职位表文件</span>
            <span class="info-value">
              <span v-for="(f, i) in parsePositionFiles(detailData.position_files)" :key="i" class="file-tag" @click="previewFile(f.ossPath)">{{ f.name }}</span>
            </span>
          </div>
          <div class="info-item"><span class="info-key">录入职位数</span><span class="info-value">{{ detailData.entry_position_count || '\u2013' }}</span></div>
          <div class="info-item"><span class="info-key">解析职位数</span><span class="info-value">{{ detailData.parse_position_count || '\u2013' }}</span></div>
          <div class="info-item"><span class="info-key">操作人</span><span class="info-value">{{ detailData.operator }}</span></div>
          <div class="info-item"><span class="info-key">创建时间</span><span class="info-value">{{ fullDateTime(detailData.created_at) }}</span></div>
          <div class="info-item"><span class="info-key">更新时间</span><span class="info-value">{{ fullDateTime(detailData.updated_at) }}</span></div>
        </div>
      </div>

      <!-- 2. 处理流程 Pipeline -->
      <div class="detail-section">
        <div class="section-title"><span class="indicator"></span>处理流程</div>
        <div class="pipeline">
          <div class="pipeline-step">
            <div class="step-num">STEP 1</div>
            <div class="step-name">职位表录入</div>
            <div class="step-status">
              <span :class="['status-chip', getStatusClass(detailData.entry_status)]">
                <span :class="['status-dot', { pulse: detailData.entry_status === 1 }]" :style="{ background: statusMap[detailData.entry_status]?.color }"></span>
                {{ statusMap[detailData.entry_status]?.label }}
              </span>
            </div>
            <div class="step-info" v-if="detailData.entry_status === 2">录入 {{ detailData.entry_position_count }} 条</div>
            <div class="step-info step-warn" v-if="detailData.entry_status === 3">需重新上传</div>
          </div>
          <div class="pipeline-divider"></div>
          <div class="pipeline-step">
            <div class="step-num">STEP 2</div>
            <div class="step-name">公告解析</div>
            <div class="step-status">
              <span :class="['status-chip', getStatusClass(detailData.announcement_parse_status, true)]">
                <span :class="['status-dot', { pulse: detailData.announcement_parse_status === 1 }]" :style="{ background: parseStatusMap[detailData.announcement_parse_status]?.color }"></span>
                {{ parseStatusMap[detailData.announcement_parse_status]?.label }}
              </span>
            </div>
            <div class="step-info" v-if="detailData.announcement_prompt_exec_id">执行ID: {{ detailData.announcement_prompt_exec_id }}</div>
          </div>
          <div class="pipeline-divider"></div>
          <div class="pipeline-step">
            <div class="step-num">STEP 3</div>
            <div class="step-name">职位解析</div>
            <div class="step-status">
              <span :class="['status-chip', getStatusClass(detailData.position_parse_status, true)]">
                <span :class="['status-dot', { pulse: detailData.position_parse_status === 1 }]" :style="{ background: parseStatusMap[detailData.position_parse_status]?.color }"></span>
                {{ parseStatusMap[detailData.position_parse_status]?.label }}
              </span>
            </div>
            <div class="step-info" v-if="detailData.position_prompt_exec_id">执行ID: {{ detailData.position_prompt_exec_id }}</div>
            <div class="step-info" v-if="detailData.position_parse_status === 2">解析 {{ detailData.parse_position_count }} 条</div>
          </div>
        </div>
      </div>

      <!-- 3. 报错详情 (仅失败时显示) -->
      <div class="detail-section" v-if="detailData.entry_status === 3 || detailData.announcement_parse_status === 3 || detailData.position_parse_status === 3">
        <div class="section-title"><span class="indicator" style="background:#DC2626"></span>报错详情</div>
        <div class="error-block" v-if="detailData.entry_status === 3 && detailData.entry_error">
          <div class="error-label">录入报错</div>
          <div class="error-text">{{ detailData.entry_error }}</div>
        </div>
        <div class="error-block" v-if="detailData.announcement_parse_status === 3 && detailData.announcement_parse_error">
          <div class="error-label">公告解析报错</div>
          <div class="error-text">{{ detailData.announcement_parse_error }}</div>
        </div>
        <div class="error-block" v-if="detailData.position_parse_status === 3 && detailData.position_parse_error">
          <div class="error-label">职位解析报错</div>
          <div class="error-text">{{ detailData.position_parse_error }}</div>
        </div>
      </div>

      <!-- 4. 状态变更时间线 -->
      <div class="detail-section" v-if="detailLogs.length > 0">
        <div class="section-title"><span class="indicator"></span>状态变更记录</div>
        <div class="timeline">
          <div class="timeline-item" v-for="(log, idx) in detailLogs" :key="idx">
            <div class="timeline-dot" :style="{ borderColor: getLogColor(log.status) }"></div>
            <div class="timeline-content">
              <div class="timeline-time">{{ fullDateTime(log.created_at) }}</div>
              <div class="timeline-desc">{{ getLogDesc(log) }}</div>
              <div class="timeline-error" v-if="log.status === 3 && log.error_reason">{{ log.error_reason }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部按钮 -->
      <template #footer>
        <el-button v-if="detailData.entry_status === 3" type="primary" @click="handleReupload(detailData); detailDialogVisible = false">跳转重新上传</el-button>
        <el-button v-if="detailData.entry_status === 2" type="primary" @click="detailDialogVisible = false; handleReparse(detailData, 'announcement')">重新解析公告</el-button>
        <el-button v-if="detailData.entry_status === 2" type="primary" @click="detailDialogVisible = false; handleReparse(detailData, 'position')">重新解析职位</el-button>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 重新解析弹窗（单个） -->
    <el-dialog
      v-model="reparseDialogVisible"
      :title="reparseType === 'announcement' ? '\u91CD\u65B0\u89E3\u6790\u516C\u544A' : '\u91CD\u65B0\u89E3\u6790\u804C\u4F4D'"
      width="680px"
      destroy-on-close
    >
      <!-- 基本信息 -->
      <div class="info-grid" style="margin-bottom: 16px;">
        <div class="info-item"><span class="info-key">任务ID</span><span class="info-value">{{ reparseData.task_id }}</span></div>
        <div class="info-item"><span class="info-key">文章ID</span><span class="info-value">{{ reparseData.article_id }}</span></div>
        <div class="info-item"><span class="info-key">文章标题</span><span class="info-value">{{ reparseData.article_title }}</span></div>
        <div class="info-item"><span class="info-key">考试类型</span><span class="info-value">{{ reparseData.exam_type_name }}</span></div>
      </div>

      <!-- 提示词编辑区 -->
      <div class="prompt-editor">
        <div class="prompt-header">
          <span class="prompt-label">提示词</span>
          <span class="prompt-exec-id">{{ reparseType === 'announcement' ? reparseData.announcement_prompt_exec_id : reparseData.position_prompt_exec_id }}</span>
        </div>
        <el-input
          v-model="reparsePromptContent"
          type="textarea"
          :rows="8"
          class="prompt-textarea"
        />
      </div>

      <!-- 修改警告条 -->
      <div class="prompt-warning" v-if="isPromptModified">
        提示词已修改，将使用编辑后的版本执行本次解析（不覆盖原模板）
      </div>

      <!-- 底部说明 -->
      <div class="prompt-tip">默认使用上一次的提示词，修改仅影响本次解析。</div>

      <template #footer>
        <el-button @click="reparseDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitReparse" :loading="reparseLoading">确认解析</el-button>
      </template>
    </el-dialog>

    <!-- 批量重新解析弹窗 -->
    <el-dialog
      v-model="batchReparseDialogVisible"
      :title="''"
      width="700px"
      destroy-on-close
    >
      <!-- Hero区 -->
      <div class="batch-hero">
        <div :class="['batch-icon', batchReparseType === 'announcement' ? 'icon-announcement' : 'icon-position']">
          <svg width="28" height="28" viewBox="0 0 24 24" fill="none" :stroke="batchReparseType === 'announcement' ? '#059669' : '#2563EB'" stroke-width="2"><path d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"/></svg>
        </div>
        <div class="batch-title">确认对 {{ batchValidTasks.length }} 个任务重新解析{{ batchReparseType === 'announcement' ? '公告' : '职位' }}？</div>
        <div class="batch-desc">以下任务将使用各自上一次的提示词重新执行解析，解析结果将覆盖之前数据。</div>
      </div>

      <!-- 任务清单 -->
      <div class="batch-task-list">
        <div class="batch-table-header">
          <span class="col-task-id">任务ID</span>
          <span class="col-exam-type">考试类型</span>
          <span class="col-title">文章标题</span>
          <span class="col-exec-id">执行ID</span>
        </div>
        <div class="batch-table-row" v-for="task in batchValidTasks" :key="task.task_id">
          <span class="col-task-id cell-monospace">{{ task.task_id }}</span>
          <span class="col-exam-type">{{ task.exam_type_name }}</span>
          <span class="col-title">{{ task.article_title }}</span>
          <span class="col-exec-id cell-monospace" style="color:#2563EB">{{ batchReparseType === 'announcement' ? task.announcement_prompt_exec_id : task.position_prompt_exec_id }}</span>
        </div>
      </div>

      <!-- 底部提示 -->
      <div class="batch-footer-tip">
        <strong>注意：</strong>解析结果将覆盖之前数据。如需自定义提示词，请对单个任务分别操作。
      </div>

      <template #footer>
        <el-button @click="batchReparseDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitBatchReparse" :loading="batchReparseLoading">确认重新解析</el-button>
      </template>
    </el-dialog>

  </div>
</template>

<script>
export default {
  name: 'TaskMonitorList'
}
</script>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { getTaskMonitorList, getTaskMonitorStats, getTaskMonitorDetail, reparseTask, batchReparseTask } from '@/api/taskMonitor'
import { ElMessage } from 'element-plus'
import { postExamTypeList } from '@/api/prompt'
import { useRouter } from 'vue-router'

const router = useRouter()

// Search filter state
const searchInfo = reactive({
  articleId: '',
  articleTitle: '',
  entryStatus: undefined,
  announcementParseStatus: undefined,
  positionParseStatus: undefined,
  operator: '',
  examType: undefined,
  publishStartTime: '',
  publishEndTime: '',
  createStartTime: '',
  createEndTime: ''
})

const examTypeList = ref([])

// Table data
const tableData = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const selectedRows = ref([])

// Error dialog
const errorDialogVisible = ref(false)
const errorDialogTitle = ref('')
const errorDialogContent = ref('')

// Get list
const getList = async () => {
  const raw = {
    page: page.value,
    page_size: pageSize.value,
    article_id: searchInfo.articleId ? Number(searchInfo.articleId) : undefined,
    article_title: searchInfo.articleTitle || undefined,
    entry_status: searchInfo.entryStatus,
    announcement_parse_status: searchInfo.announcementParseStatus,
    position_parse_status: searchInfo.positionParseStatus,
    operator: searchInfo.operator || undefined,
    exam_type: searchInfo.examType || undefined,
    publish_start_time: searchInfo.publishStartTime ? Number(searchInfo.publishStartTime) : undefined,
    publish_end_time: searchInfo.publishEndTime ? Number(searchInfo.publishEndTime) : undefined,
    create_start_time: searchInfo.createStartTime ? Number(searchInfo.createStartTime) : undefined,
    create_end_time: searchInfo.createEndTime ? Number(searchInfo.createEndTime) : undefined,
  }
  const params = {}
  Object.keys(raw).forEach(key => {
    if (raw[key] !== undefined && raw[key] !== null && raw[key] !== '') {
      params[key] = raw[key]
    }
  })
  const res = await getTaskMonitorList(params)
  if (res.code === 0 && res.data) {
    tableData.value = res.data.list || []
    total.value = res.data.total || 0
  }
}

const onSearch = () => {
  page.value = 1
  getList()
}

const onReset = () => {
  Object.keys(searchInfo).forEach(key => {
    if (typeof searchInfo[key] === 'number' || searchInfo[key] === undefined) {
      searchInfo[key] = undefined
    } else {
      searchInfo[key] = ''
    }
  })
  onSearch()
}

const getExamTypeList = async () => {
  const res = await postExamTypeList()
  if (res.code === 0) {
    examTypeList.value = res.data.list === null ? [] : res.data.list
  }
}

// Pagination
const handleSizeChange = (val) => { pageSize.value = val; getList() }
const handleCurrentChange = (val) => { page.value = val; getList() }

// Selection
const handleSelectionChange = (rows) => { selectedRows.value = rows }

// Format time from unix seconds
const formatDate = (timestamp) => {
  if (!timestamp) return ''
  const d = new Date(timestamp * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}
const formatTime = (timestamp) => {
  if (!timestamp) return ''
  const d = new Date(timestamp * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// Status helpers
const statusMap = {
  0: { label: '\u5F85\u5904\u7406', color: '#C8C8D4' },
  1: { label: '\u5904\u7406\u4E2D', color: '#2563EB' },
  2: { label: '\u6210\u529F', color: '#059669' },
  3: { label: '\u5931\u8D25', color: '#DC2626' }
}
const parseStatusMap = {
  0: { label: '\u5F85\u89E3\u6790', color: '#C8C8D4' },
  1: { label: '\u5904\u7406\u4E2D', color: '#2563EB' },
  2: { label: '\u6210\u529F', color: '#059669' },
  3: { label: '\u5931\u8D25', color: '#DC2626' }
}

const getStatusClass = (status) => {
  const map = { 0: 'pending', 1: 'processing', 2: 'success', 3: 'fail' }
  return map[status] || 'pending'
}

// Error detail
const showErrorDetail = (title, content) => {
  errorDialogTitle.value = title
  errorDialogContent.value = content || '\u65E0\u9519\u8BEF\u4FE1\u606F'
  errorDialogVisible.value = true
}

// Navigation
const goToArticle = (articleId) => {
  router.push({ path: '/article/articleList', query: { id: articleId } })
}

// File preview
const previewFile = (ossPath) => {
  const url = `https://view.officeapps.live.com/op/embed.aspx?src=${encodeURIComponent(ossPath)}`
  window.open(url, '_blank')
}

// Parse position files JSON
const parsePositionFiles = (filesStr) => {
  if (!filesStr) return []
  try { return JSON.parse(filesStr) } catch { return [] }
}

// Detail dialog state
const detailDialogVisible = ref(false)
const detailData = reactive({})
const detailLogs = ref([])

const openDetailDialog = async (row) => {
  const res = await getTaskMonitorDetail({ task_id: row.task_id })
  if (res.code === 0 && res.data) {
    Object.assign(detailData, res.data)
    detailLogs.value = res.data.logs || []
    detailDialogVisible.value = true
  }
}

const fullDateTime = (timestamp) => {
  if (!timestamp) return '\u2013'
  const d = new Date(timestamp * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

const getLogColor = (status) => {
  const map = { 0: '#C8C8D4', 1: '#2563EB', 2: '#059669', 3: '#DC2626' }
  return map[status] || '#C8C8D4'
}

const operationTypeMap = { entry: '\u804C\u4F4D\u8868\u5F55\u5165', announcement_parse: '\u516C\u544A\u89E3\u6790', position_parse: '\u804C\u4F4D\u89E3\u6790' }
const getLogDesc = (log) => {
  const opName = operationTypeMap[log.operation_type] || log.operation_type
  const statusLabel = (log.status === 2 ? '\u6210\u529F' : log.status === 3 ? '\u5931\u8D25' : log.status === 1 ? '\u5F00\u59CB\u5904\u7406' : '\u521B\u5EFA')
  return `${opName} \u2014 ${statusLabel}${log.operator ? ' (\u64CD\u4F5C\u4EBA: ' + log.operator + ')' : ''}`
}
// Single reparse state
const reparseDialogVisible = ref(false)
const reparseData = reactive({})
const reparseType = ref('')
const reparsePromptContent = ref('')
const reparseOriginalContent = ref('')
const reparseLoading = ref(false)
const isPromptModified = computed(() => reparsePromptContent.value !== reparseOriginalContent.value)

const handleReparse = (row, type) => {
  Object.assign(reparseData, row)
  reparseType.value = type
  const content = type === 'announcement' ? (row.announcement_prompt_content || '') : (row.position_prompt_content || '')
  reparsePromptContent.value = content
  reparseOriginalContent.value = content
  reparseDialogVisible.value = true
}

const submitReparse = async () => {
  reparseLoading.value = true
  try {
    const params = {
      task_id: reparseData.task_id,
      type: reparseType.value
    }
    if (isPromptModified.value) {
      params.prompt_content = reparsePromptContent.value
    }
    const res = await reparseTask(params)
    if (res.code === 0) {
      ElMessage.success('\u5DF2\u63D0\u4EA4\u91CD\u65B0\u89E3\u6790')
      reparseDialogVisible.value = false
      getList()
    }
  } finally {
    reparseLoading.value = false
  }
}

// Batch reparse state
const batchReparseDialogVisible = ref(false)
const batchReparseType = ref('')
const batchValidTasks = ref([])
const batchReparseLoading = ref(false)

const handleBatchReparse = (type) => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('\u8BF7\u5148\u52FE\u9009\u9700\u8981\u64CD\u4F5C\u7684\u4EFB\u52A1')
    return
  }
  const validTasks = selectedRows.value.filter(r => r.entry_status === 2)
  if (validTasks.length === 0) {
    ElMessage.warning('\u6240\u9009\u4EFB\u52A1\u4E2D\u6CA1\u6709\u5F55\u5165\u6210\u529F\u7684\uFF0C\u65E0\u6CD5\u91CD\u65B0\u89E3\u6790')
    return
  }
  batchReparseType.value = type
  batchValidTasks.value = validTasks
  batchReparseDialogVisible.value = true
}

const submitBatchReparse = async () => {
  batchReparseLoading.value = true
  try {
    const res = await batchReparseTask({
      task_ids: batchValidTasks.value.map(t => t.task_id),
      type: batchReparseType.value
    })
    if (res.code === 0) {
      ElMessage.success('\u5DF2\u63D0\u4EA4\u6279\u91CF\u91CD\u65B0\u89E3\u6790')
      batchReparseDialogVisible.value = false
      getList()
    }
  } finally {
    batchReparseLoading.value = false
  }
}
const handleReupload = (row) => { goToArticle(row.article_id) }

// Stats data
const statsData = reactive({
  totalCount: 0,
  entrySuccessCount: 0,
  entryFailCount: 0,
  parseSuccessCount: 0,
  parseFailCount: 0
})

const statsCards = [
  { key: 'totalCount', label: '\u4ECA\u65E5\u4EFB\u52A1\u603B\u6570', color: '#1A1A2E' },
  { key: 'entrySuccessCount', label: '\u5F55\u5165\u6210\u529F', color: '#059669' },
  { key: 'entryFailCount', label: '\u5F55\u5165\u5931\u8D25', color: '#DC2626' },
  { key: 'parseSuccessCount', label: '\u89E3\u6790\u6210\u529F', color: '#2563EB' },
  { key: 'parseFailCount', label: '\u89E3\u6790\u5931\u8D25', color: '#D97706' }
]

// Fetch stats
const fetchStats = async () => {
  const res = await getTaskMonitorStats({})
  if (res.code === 0 && res.data) {
    Object.assign(statsData, res.data)
  }
}

onMounted(() => {
  fetchStats()
  getExamTypeList()
  getList()
})
</script>

<style scoped lang="scss">
.stats-strip {
  display: flex;
  gap: 1px;
  background: #E6E8F0;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06);
  margin-bottom: 20px;
}

.stats-card {
  flex: 1;
  background: #fff;
  padding: 20px 24px;
  cursor: pointer;
  transition: background 0.2s;

  &:hover {
    background: #F8F9FC;
  }
}

.stats-number {
  font-size: 32px;
  font-weight: 700;
  font-family: 'SF Mono', 'Monaco', 'Inconsolata', 'Fira Mono', 'Droid Sans Mono', monospace;
  letter-spacing: -1px;
  line-height: 1.1;
}

.stats-label {
  font-size: 12px;
  font-weight: 400;
  color: #9898AC;
  margin-top: 6px;
}

.table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  border-bottom: 1px solid #F0F1F6;
}
.toolbar-title {
  font-size: 15px;
  font-weight: 600;
  color: #1A1A2E;
}
.toolbar-count {
  display: inline-block;
  font-size: 12px;
  font-weight: 500;
  color: #9898AC;
  background: #F0F1F6;
  border-radius: 10px;
  padding: 2px 8px;
  margin-left: 8px;
}
.cell-monospace {
  font-family: monospace;
  font-size: 11px;
  color: #9898AC;
}
.cell-link {
  color: #2563EB;
  cursor: pointer;
  font-weight: 500;
  &:hover { text-decoration: underline; }
}
.cell-title {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: #2563EB;
  cursor: pointer;
  font-weight: 500;
  font-size: 13px;
}
.cell-datetime {
  font-family: monospace;
  font-size: 11.5px;
  line-height: 1.6;
  .date { color: #9898AC; }
  .time { color: #C8C8D4; }
}
.status-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    display: inline-block;
  }
  .status-dot.pulse {
    animation: pulse 1.4s infinite;
  }

  &.success { background: rgba(5,150,105,0.06); color: #059669; border: 1px solid rgba(5,150,105,0.2); }
  &.fail { background: rgba(220,38,38,0.05); color: #DC2626; border: 1px solid rgba(220,38,38,0.18); }
  &.processing { background: rgba(37,99,235,0.06); color: #2563EB; border: 1px solid rgba(37,99,235,0.18); }
  &.pending { background: rgba(200,200,212,0.1); color: #C8C8D4; border: 1px solid rgba(200,200,212,0.2); }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.view-detail-link {
  font-size: 11.5px;
  color: #DC2626;
  cursor: pointer;
  text-decoration: underline;
  margin-top: 2px;
}

.file-tags {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.file-tag {
  display: inline-block;
  padding: 2px 8px;
  background: #F0F1F6;
  border: 1px solid #E6E8F0;
  border-radius: 4px;
  font-size: 11px;
  color: #2563EB;
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
  &:hover {
    background: rgba(37,99,235,0.06);
    border-color: rgba(37,99,235,0.18);
  }
}

.count-cell {
  font-family: monospace;
  font-weight: 600;
  text-align: center;
  &.green { color: #059669; }
  &.blue { color: #2563EB; }
  &.gray { color: #C8C8D4; }
}

.operation-btns {
  display: flex;
  align-items: center;
  gap: 0;
  .op-btn {
    font-size: 13px;
    cursor: pointer;
    padding: 0 6px;
    &.link { color: #2563EB; }
    &.danger { color: #DC2626; }
    &:hover { text-decoration: underline; }
  }
  .op-divider {
    width: 1px;
    height: 12px;
    background: #E6E8F0;
  }
}

.error-content {
  font-family: monospace;
  font-size: 12.5px;
  color: #991B1B;
  line-height: 1.7;
  white-space: pre-wrap;
  max-height: 60vh;
  overflow-y: auto;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  padding: 14px 24px;
}

// Detail dialog styles
.detail-section {
  margin-bottom: 24px;
}
.section-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #1A1A2E;
  margin-bottom: 14px;
  display: flex;
  align-items: center;
  .indicator {
    width: 3px;
    height: 14px;
    background: #2563EB;
    border-radius: 2px;
    margin-right: 8px;
  }
}
.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  row-gap: 12px;
  column-gap: 24px;
}
.info-item {
  display: flex;
  .info-key {
    font-size: 12.5px;
    color: #9898AC;
    min-width: 90px;
    flex-shrink: 0;
  }
  .info-value {
    font-size: 13.5px;
    font-weight: 500;
    color: #1A1A2E;
  }
}
.pipeline {
  display: flex;
  background: #F8F9FC;
  border: 1px solid #F0F1F6;
  border-radius: 8px;
}
.pipeline-step {
  flex: 1;
  padding: 18px 14px;
  text-align: center;
}
.pipeline-divider {
  width: 1px;
  background: #E6E8F0;
  align-self: center;
  height: 60%;
}
.step-num {
  font-size: 10px;
  font-weight: 600;
  color: #C8C8D4;
  letter-spacing: 0.5px;
}
.step-name {
  font-size: 13px;
  font-weight: 600;
  color: #1A1A2E;
  margin: 4px 0;
}
.step-info {
  font-size: 11px;
  color: #9898AC;
  max-width: 180px;
  margin: 4px auto 0;
}
.step-warn { color: #DC2626; }

.error-block {
  background: rgba(220,38,38,0.05);
  border: 1px solid rgba(220,38,38,0.18);
  border-radius: 8px;
  padding: 14px 18px;
  margin-bottom: 12px;
}
.error-label {
  font-size: 12px;
  font-weight: 600;
  color: #DC2626;
  margin-bottom: 6px;
}
.error-text {
  font-family: monospace;
  font-size: 12.5px;
  color: #991B1B;
  line-height: 1.7;
  white-space: pre-wrap;
  max-height: 200px;
  overflow-y: auto;
}

.timeline {
  position: relative;
  padding-left: 24px;
  &::before {
    content: '';
    position: absolute;
    left: 7px;
    top: 5px;
    bottom: 5px;
    width: 1.5px;
    background: #E6E8F0;
  }
}
.timeline-item {
  position: relative;
  padding-bottom: 20px;
  &:last-child { padding-bottom: 0; }
}
.timeline-dot {
  position: absolute;
  left: -24px;
  top: 5px;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid;
  background: #fff;
}
.timeline-time {
  font-family: monospace;
  font-size: 11.5px;
  color: #9898AC;
  margin-bottom: 2px;
}
.timeline-desc {
  font-size: 13px;
  color: #1A1A2E;
}
.timeline-error {
  font-size: 12px;
  color: #DC2626;
  background: rgba(220,38,38,0.05);
  padding: 6px 10px;
  border-radius: 4px;
  margin-top: 4px;
  line-height: 1.6;
}

// Single reparse dialog
.prompt-editor {
  background: #F0F1F6;
  border: 1px solid #E6E8F0;
  border-radius: 8px;
  margin: 10px 0 6px;
  overflow: hidden;
}
.prompt-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 14px;
  border-bottom: 1px solid #F0F1F6;
}
.prompt-label {
  font-size: 12px;
  font-weight: 500;
  color: #9898AC;
}
.prompt-exec-id {
  font-family: monospace;
  font-size: 11px;
  color: #C8C8D4;
}
.prompt-textarea :deep(.el-textarea__inner) {
  min-height: 160px !important;
  font-family: monospace;
  font-size: 12.5px;
  color: #5A5A72;
  line-height: 1.7;
  border: none;
  background: transparent;
  &:focus { background: rgba(37,99,235,0.02); }
}
.prompt-warning {
  font-size: 11.5px;
  color: #D97706;
  background: rgba(217,119,6,0.06);
  border: 1px solid rgba(217,119,6,0.2);
  border-radius: 4px;
  padding: 6px 10px;
  line-height: 1.5;
  margin-bottom: 6px;
}
.prompt-tip {
  font-size: 12px;
  color: #9898AC;
  margin-top: 6px;
}

// Batch reparse dialog
.batch-hero {
  text-align: center;
  padding: 8px 0 20px;
}
.batch-icon {
  width: 56px;
  height: 56px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 12px;
  &.icon-announcement { background: linear-gradient(135deg, rgba(5,150,105,0.12), rgba(5,150,105,0.04)); }
  &.icon-position { background: linear-gradient(135deg, rgba(37,99,235,0.12), rgba(37,99,235,0.04)); }
}
.batch-title {
  font-size: 16px;
  font-weight: 600;
  color: #1A1A2E;
  margin-bottom: 6px;
}
.batch-desc {
  font-size: 13px;
  color: #9898AC;
  line-height: 1.6;
}
.batch-task-list {
  border: 1px solid #E6E8F0;
  border-radius: 8px;
  margin-bottom: 20px;
  overflow: hidden;
}
.batch-table-header {
  display: flex;
  background: #F8F9FC;
  padding: 8px 16px;
  border-bottom: 1px solid #E6E8F0;
  font-size: 11px;
  font-weight: 600;
  color: #9898AC;
  text-transform: uppercase;
}
.batch-table-row {
  display: flex;
  padding: 10px 16px;
  border-bottom: 1px solid #F0F1F6;
  align-items: center;
  &:last-child { border-bottom: none; }
  &:hover { background: rgba(37,99,235,0.06); }
}
.col-task-id { width: 130px; font-size: 12px; }
.col-exam-type { width: 100px; font-size: 12px; color: #5A5A72; }
.col-title { flex: 1; font-size: 13px; font-weight: 500; color: #1A1A2E; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.col-exec-id { width: 80px; text-align: right; font-size: 12px; }
.batch-footer-tip {
  font-size: 12px;
  color: #9898AC;
  background: #F8F9FC;
  border: 1px solid #F0F1F6;
  border-radius: 6px;
  padding: 12px 16px;
  line-height: 1.7;
  strong { color: #1A1A2E; }
}
</style>
