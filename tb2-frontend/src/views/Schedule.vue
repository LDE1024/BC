<template>
  <div class="page-schedule">
    <!-- 顶部统计卡片 -->
    <el-row :gutter="16" class="summary-row">
      <el-col :span="6">
        <el-card class="summary-card">
          <div class="summary-title">节点总数</div>
          <div class="summary-value">{{ nodes.length }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="summary-card">
          <div class="summary-title">协同任务数</div>
          <div class="summary-value">{{ tasks.length }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="summary-card">
          <div class="summary-title">平均节点负载</div>
          <div class="summary-value">{{ avgLoadDisplay }}</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="summary-card">
          <div class="summary-title">平均节点信誉</div>
          <div class="summary-value">{{ avgReputationDisplay }}</div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" class="content-row">
      <!-- 左侧：协同任务列表 -->
      <el-col :span="12">
        <el-card class="panel-card" header="协同任务列表">
          <el-table
            :data="tasks"
            height="520"
            stripe
            border
            highlight-current-row
            :loading="loadingTasks"
            @row-click="onTaskClick"
          >
            <el-table-column prop="task_id" label="任务 ID" min-width="160" />
            <el-table-column prop="vehicle_id" label="车辆 ID" min-width="100" />
            <el-table-column prop="region_id" label="区域" min-width="80" />
            <el-table-column prop="participants_count" label="参与节点数" width="110" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag
                  size="small"
                  :type="row.status === 'SUCCESS' ? 'success' : row.status === 'FAILED' ? 'danger' : 'info'"
                >
                  {{ row.status || 'UNKNOWN' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="time" label="时间" min-width="180" />
          </el-table>
        </el-card>
      </el-col>

      <!-- 右侧：算力调度视图 -->
      <el-col :span="12">
        <el-card class="panel-card" header="算力调度视图">
          <div v-if="selectedTask">
            <div class="task-info">
              <div class="task-line">
                <span class="label">当前任务：</span>
                <span class="value">{{ selectedTask.task_id }}</span>
              </div>
              <div class="task-line">
                <span class="label">车辆：</span>
                <span class="value">{{ selectedTask.vehicle_id }}（{{ selectedTask.region_id }}）</span>
              </div>
              <div class="task-line">
                <span class="label">参与节点：</span>
                <span class="value">
                  {{ (selectedTask.participants || []).join(', ') || '无' }}
                </span>
              </div>
            </div>

            <el-table
              :data="nodesForSelectedTask"
              height="460"
              stripe
              border
              :loading="loadingNodes"
            >
              <el-table-column prop="node_id" label="节点 ID" min-width="120" />
              <el-table-column prop="region_id" label="区域" width="90" />
              <el-table-column prop="cpu" label="CPU" width="80" />
              <el-table-column prop="gpu" label="GPU" width="80" />
              <el-table-column prop="mem" label="内存(G)" width="90" />
              <el-table-column prop="load" label="负载" width="90">
                <template #default="{ row }">
                  <el-progress
                    :percentage="Math.round(row.load * 100)"
                    :stroke-width="10"
                    :status="row.load < 0.6 ? 'success' : row.load < 0.85 ? 'warning' : 'exception'"
                    :show-text="false"
                  />
                  <span class="progress-text">{{ (row.load * 100).toFixed(0) }}%</span>
                </template>
              </el-table-column>
              <el-table-column prop="reputation" label="信誉" width="80" />
              <el-table-column prop="score" label="综合得分" width="100">
                <template #default="{ row }">
                  {{ row.score.toFixed(1) }}
                </template>
              </el-table-column>
              <el-table-column label="是否参与" width="90">
                <template #default="{ row }">
                  <el-tag
                    size="small"
                    :type="row.selected ? 'success' : 'info'"
                  >
                    {{ row.selected ? '已选中' : '未参与' }}
                  </el-tag>
                </template>
              </el-table-column>
            </el-table>
          </div>
          <div v-else class="empty-box">
            <el-empty description="请在左侧选择一条协同任务" />
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8000/api'

const nodes = ref([])
const tasks = ref([])
const loadingNodes = ref(false)
const loadingTasks = ref(false)
const selectedTask = ref(null)
const refreshTimer = ref(null)

const fetchNodes = async () => {
  loadingNodes.value = true
  try {
    const res = await axios.get(`${API_BASE}/nodes`)
    nodes.value = res.data || []
  } catch (e) {
    console.error(e)
    ElMessage.error('获取节点列表失败')
  } finally {
    loadingNodes.value = false
  }
}

const fetchTasks = async () => {
  loadingTasks.value = true
  try {
    const res = await axios.get(`${API_BASE}/tasks`)
    tasks.value = res.data || []
  } catch (e) {
    console.error(e)
    ElMessage.error('获取协同任务失败')
  } finally {
    loadingTasks.value = false
  }
}

const onTaskClick = (row) => {
  selectedTask.value = row
}

// 选中任务下的节点视图：把所有节点按“是否参与 + score”排序
const nodesForSelectedTask = computed(() => {
  if (!selectedTask.value) return []
  const participants = new Set(selectedTask.value.participants || [])
  return nodes.value
    .map((n) => ({
      ...n,
      selected: participants.has(n.node_id),
    }))
    .sort((a, b) => {
      if (a.selected !== b.selected) {
        return a.selected ? -1 : 1 // 已选中的排前面
      }
      return b.score - a.score
    })
})

const avgLoadDisplay = computed(() => {
  if (!nodes.value.length) return '--'
  const s = nodes.value.reduce((acc, n) => acc + (n.load || 0), 0)
  return `${((s / nodes.value.length) * 100).toFixed(0)}%`
})

const avgReputationDisplay = computed(() => {
  if (!nodes.value.length) return '--'
  const s = nodes.value.reduce((acc, n) => acc + (n.reputation || 0), 0)
  return s ? (s / nodes.value.length).toFixed(1) : '--'
})

onMounted(() => {
  fetchNodes()
  fetchTasks()
  refreshTimer.value = setInterval(() => {
    fetchNodes()
    fetchTasks()
  }, 10000)
})

onBeforeUnmount(() => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
    refreshTimer.value = null
  }
})
</script>

<style scoped>
.page-schedule {
  padding: 16px;
  color: #e5f1ff;
}

.summary-row {
  margin-bottom: 16px;
}

.summary-card {
  background: #12223d;
  border: 1px solid #1f3354;
}

.summary-title {
  font-size: 13px;
  color: #8ea4cc;
}

.summary-value {
  margin-top: 8px;
  font-size: 24px;
  font-weight: 600;
  color: #ffffff;
}

.content-row {
  margin-top: 8px;
}

.panel-card {
  height: 500px;
  background: #101a30;
  border: 1px solid #1f3354;
}

.task-info {
  margin-bottom: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  background: #151f36;
  border: 1px solid #243556;
  font-size: 13px;
}

.task-line {
  margin-bottom: 4px;
}

.task-line .label {
  color: #8ea4cc;
  margin-right: 4px;
}

.task-line .value {
  color: #e5f1ff;
}

.progress-text {
  margin-left: 4px;
  font-size: 12px;
  color: #8ea4cc;
}

.empty-box {
  padding-top: 80px;
}
</style>
