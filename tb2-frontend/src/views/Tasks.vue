<template>
  <div class="page">
    <div class="toolbar">
      <div class="title-group">
        <div class="eyebrow">TB2 协同调度</div>
        <div class="headline">协同任务与算力调度总览</div>
      </div>
      <div class="filters">
        <el-select v-model="statusFilter" size="small" placeholder="状态" clearable style="width:120px">
          <el-option label="进行中" value="RUNNING" />
          <el-option label="已完成" value="FINISHED" />
          <el-option label="失败" value="FAILED" />
        </el-select>
        <el-select v-model="regionFilter" size="small" placeholder="区域" clearable style="width:120px">
          <el-option v-for="r in regionOptions" :key="r" :label="r" :value="r" />
        </el-select>
        <el-button size="small" @click="loadTasks">
          <el-icon><Refresh /></el-icon> 刷新
        </el-button>
      </div>
    </div>

    <el-row :gutter="10" class="metrics">
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-a"><el-icon><DataAnalysis /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">任务总数</div>
            <div class="metric-value">{{ tasks.length }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-b"><el-icon><Timer /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">进行中</div>
            <div class="metric-value">{{ runningCount }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-c"><el-icon><CircleCheck /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">已完成</div>
            <div class="metric-value">{{ finishedCount }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-d"><el-icon><User /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">平均参与节点</div>
            <div class="metric-value">{{ avgParticipants.toFixed(1) }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="10" class="content-row">
      <el-col :span="10" :xs="24" :sm="24" :md="10" :lg="10" :xl="9">
        <el-card shadow="hover" class="panel even-panel">
          <div class="panel-title"><el-icon><Flag /></el-icon> 最新一条</div>
          <div class="panel-body-fill">
            <div v-if="recent5.length" class="recent-list recent-scroll">
              <div
                v-for="t in recent5"
                :key="t.task_id"
                class="recent-item"
                @click="openDetail(t)"
              >
                <div class="recent-top">
                  <span class="task-id">{{ t.task_id }}</span>
                  <el-tag size="small" :type="statusType(t.status)">{{ t.status || '未知' }}</el-tag>
                </div>
                <div class="recent-meta">
                  <span><el-icon><Van /></el-icon>{{ t.vehicle_id || '-' }}</span>
                  <span><el-icon><Location /></el-icon>{{ t.region_id || '-' }}</span>
                  <span><el-icon><User /></el-icon>{{ t.participants_count ?? '-' }}</span>
                  <span><el-icon><Clock /></el-icon>{{ displayTime(t.time) }}</span>
                </div>
                <div class="recent-participants" v-if="t.participants?.length">
                  <el-tag v-for="p in t.participants" :key="p" size="small" effect="dark" class="chip">{{ p }}</el-tag>
                </div>
              </div>
            </div>
            <div v-else class="empty">暂无任务数据</div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="14" :xs="24" :sm="24" :md="14" :lg="14" :xl="15">
        <el-card shadow="hover" class="panel even-panel">
          <div class="panel-title"><el-icon><Operation /></el-icon> 协同任务明细</div>
          <div class="panel-body-fill">
            <div class="table-scroll">
            <el-table
              :data="filteredTasks"
              size="small"
              class="tasks-table"
              height="100%"
            >
                <el-table-column prop="task_id" label="任务ID" min-width="180" show-overflow-tooltip />
                <el-table-column prop="vehicle_id" label="车辆" width="100" />
                <el-table-column prop="region_id" label="区域" width="90" />
                <el-table-column
                  prop="participants"
                  label="参与节点"
                  min-width="140"
                  show-overflow-tooltip
                  :formatter="formatParticipants"
                />
                <el-table-column prop="participants_count" label="数量" width="70" />
                <el-table-column prop="time" label="时间" min-width="140">
                  <template #default="{ row }">{{ displayTime(row.time) }}</template>
                </el-table-column>
                <el-table-column label="状态" width="90">
                  <template #default="{ row }">
                    <el-tag size="small" :type="statusType(row.status)">{{ row.status || '未知' }}</el-tag>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-drawer v-model="drawerVisible" title="任务详情" size="40%">
      <div v-if="currentTask">
        <div class="detail-row"><span>任务ID</span><b>{{ currentTask.task_id }}</b></div>
        <div class="detail-row"><span>车辆</span><b>{{ currentTask.vehicle_id }}</b></div>
        <div class="detail-row"><span>区域</span><b>{{ currentTask.region_id }}</b></div>
        <div class="detail-row">
          <span>状态</span>
          <el-tag size="small" :type="statusType(currentTask.status)">{{ currentTask.status || '未知' }}</el-tag>
        </div>
        <div class="detail-row"><span>时间</span><b>{{ displayTime(currentTask.time, true) }}</b></div>
        <div class="detail-row">
          <span>参与节点 ({{ currentTask.participants_count ?? 0 }})</span>
          <div class="detail-chips">
            <el-tag
              v-for="p in currentTask.participants || []"
              :key="p"
              size="small"
              effect="dark"
              class="chip"
            >{{ p }}</el-tag>
          </div>
        </div>
      </div>
      <div v-else class="empty">未选中任务</div>
    </el-drawer>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import axios from 'axios'
import {
  Refresh,
  DataAnalysis,
  Timer,
  CircleCheck,
  User,
  Flag,
  Operation,
  Van,
  Location,
  Clock,
} from '@element-plus/icons-vue'

const tasks = ref([])
const statusFilter = ref('')
const regionFilter = ref('')
const drawerVisible = ref(false)
const currentTask = ref(null)

const recent5 = computed(() => tasks.value.slice(0, 1))
const runningCount = computed(() => tasks.value.filter(t => (t.status || '').toUpperCase() === 'RUNNING').length)
const finishedCount = computed(() => tasks.value.filter(t => (t.status || '').toUpperCase() === 'FINISHED').length)
const avgParticipants = computed(() => {
  if (!tasks.value.length) return 0
  const vals = tasks.value.map(t => Number(t.participants_count) || 0).filter(v => !Number.isNaN(v))
  if (!vals.length) return 0
  return vals.reduce((s, v) => s + v, 0) / vals.length
})

const regionOptions = computed(() => {
  const set = new Set(tasks.value.map(t => t.region_id).filter(Boolean))
  return Array.from(set)
})

const filteredTasks = computed(() => {
  return tasks.value.filter(t => {
    const s = (t.status || '').toUpperCase()
    const matchesStatus = statusFilter.value ? s === statusFilter.value : true
    const matchesRegion = regionFilter.value ? t.region_id === regionFilter.value : true
    return matchesStatus && matchesRegion
  })
})

function statusType(status) {
  const s = (status || '').toUpperCase()
  if (s === 'FINISHED') return 'success'
  if (s === 'RUNNING') return 'warning'
  if (s === 'FAILED' || s === 'ERROR') return 'danger'
  return 'info'
}

function formatParticipants(row) {
  if (!row.participants) return ''
  if (Array.isArray(row.participants)) return row.participants.join(', ')
  return String(row.participants)
}

function displayTime(time, full = false) {
  if (!time) return '-'
  const d = new Date(time)
  if (Number.isNaN(d.getTime())) return time
  if (full) return d.toISOString()
  const now = Date.now()
  const diff = now - d.getTime()
  const minutes = Math.floor(diff / 60000)
  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  const days = Math.floor(hours / 24)
  return `${days} 天前`
}

async function loadTasks() {
  try {
    const res = await axios.get('http://localhost:8000/api/tasks')
    tasks.value = res.data || []
  } catch (e) {
    console.error('fetch tasks failed', e)
    tasks.value = []
  }
}

function openDetail(row) {
  currentTask.value = row
  drawerVisible.value = true
}

onMounted(() => {
  loadTasks()
})
</script>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #1a2235, #0e1424);
  border: 1px solid var(--tb-border);
  border-radius: 10px;
  padding: 12px 14px;
}

.title-group .eyebrow {
  font-size: 12px;
  color: #8aa1d4;
}

.title-group .headline {
  font-size: 18px;
  font-weight: 700;
}

.filters {
  display: flex;
  gap: 8px;
  align-items: center;
}

.metrics {
  margin-top: 2px;
}

.metric-card {
  display: flex;
  align-items: center;
  gap: 10px;
  background: #0f1626;
  border: 1px solid var(--tb-border);
  box-shadow: 0 4px 18px rgba(79, 139, 255, 0.08), 0 0 24px rgba(79, 139, 255, 0.04);
  position: relative;
  overflow: hidden;
}

.metric-icon {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: #fff;
  font-size: 18px;
}

.metric-a { background: linear-gradient(135deg, #4f8bff, #3e63ff); }
.metric-b { background: linear-gradient(135deg, #ff9f7a, #ff6a3d); }
.metric-c { background: linear-gradient(135deg, #50c878, #2da45c); }
.metric-d { background: linear-gradient(135deg, #8c7bff, #5f4bff); }

.metric-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.metric-label {
  font-size: 12px;
  color: var(--tb-text-sub);
}

.metric-value {
  font-size: 20px;
  font-weight: 700;
}

.content-row {
  margin-top: 2px;
}

.panel {
  background: #0f1626;
  border: 1px solid var(--tb-border);
}

.panel-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  margin-bottom: 8px;
}

.recent-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.recent-item {
  padding: 10px;
  border: 1px solid var(--tb-border);
  border-radius: 8px;
  background: #0b111f;
  cursor: pointer;
  word-break: break-all;
}

.recent-item:hover {
  border-color: #4f8bff;
}

.recent-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.task-id {
  font-weight: 600;
  color: #c8ddff;
  word-break: break-all;
}

.recent-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 12px;
  color: var(--tb-text-sub);
  word-break: break-all;
}

.recent-meta .el-icon {
  margin-right: 4px;
}

.recent-participants {
  margin-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.chip {
  background: #1f2a44;
  border: 1px solid var(--tb-border);
}

.even-panel {
  height: 200px;
  display: flex;
  flex-direction: column;
}

.panel-body-fill {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.recent-scroll {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  padding-right: 4px;
}

.table-scroll {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.table-scroll :deep(.el-table__body-wrapper) {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.tasks-table {
  --el-table-border-color: var(--tb-border);
  word-break: break-all;
}

.empty {
  color: var(--tb-text-sub);
  font-size: 12px;
  padding: 6px 0;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  border-bottom: 1px solid var(--tb-border);
}

.detail-row span {
  color: var(--tb-text-sub);
}

.detail-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  justify-content: flex-end;
}
</style>
