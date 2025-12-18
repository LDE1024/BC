<template>
  <div class="page">
    <div class="toolbar">
      <div class="title-group">
        <div class="eyebrow">算力调度演示</div>
        <div class="headline">调度过程可视化面板</div>
      </div>
    </div>

    <el-row :gutter="12" class="top-row">
      <!-- 左侧：协同任务列表 -->
      <el-col :span="10">
        <el-card class="panel" shadow="hover">
          <div class="panel-title">
            <el-icon><Tickets /></el-icon>
            <span>协同任务列表（点击查看调度过程）</span>
          </div>
          <el-table
            :data="tasks"
            size="small"
            height="360"
            stripe
            border
            highlight-current-row
            :loading="loadingTasks"
            @row-click="onTaskClick"
          >
            <el-table-column prop="task_id" label="任务 ID" min-width="160" show-overflow-tooltip />
            <el-table-column prop="vehicle_id" label="车辆 ID" width="80" />
            <el-table-column prop="region_id" label="区域" width="70" />
            <el-table-column prop="participants_count" label="参与节点数" width="90" />
            <el-table-column prop="status" label="状态" width="90">
              <template #default="{ row }">
                <el-tag
                  size="small"
                  :type="row.status === 'SUCCESS' || row.status === 'FINISHED'
                    ? 'success'
                    : row.status === 'FAILED'
                      ? 'danger'
                      : 'info'"
                >
                  {{ row.status || 'UNKNOWN' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="time" label="时间" min-width="150" />
          </el-table>
        </el-card>
      </el-col>

      <!-- 右侧：调度步骤可视化 -->
      <el-col :span="14">
        <el-card class="panel" shadow="hover">
          <div class="panel-title">
            <el-icon><Compass /></el-icon>
            <span>调度过程</span>
          </div>

          <div v-if="selectedTask" class="task-header">
            <div class="task-line">
              <span class="label">任务 ID：</span>
              <span class="value strong">{{ selectedTask.task_id }}</span>
            </div>
            <div class="task-line">
              <span class="label">车辆 / 区域：</span>
              <span class="value">{{ selectedTask.vehicle_id }} · 区域 {{ selectedTask.region_id }}</span>
            </div>
            <div class="task-line">
              <span class="label">参与节点：</span>
              <span class="value">
                {{ (selectedTask.participants || []).join(', ') || '无' }}
              </span>
            </div>
          </div>
          <div v-else class="empty-tip">请先在左侧选择一条任务</div>

          <!-- 调度步骤：用三块卡片替代 step 组件 -->
          <div v-if="selectedTask" class="steps-stack">
            <!-- STEP 1 -->
            <div class="step-block step-edge">
              <div class="step-header">
                <div class="step-index edge">STEP 1</div>
                <div class="step-main">
                  <div class="step-title">本区域边缘节点（RSU）优先</div>
                  <div class="step-subtitle">
                    同区域 RSU 按
                    <code>有效算力 = (CPU + 2×GPU + MEM/4) × (1 − 负载)</code>
                    排序，作为首选候选集合。
                  </div>
                </div>
              </div>
              <div class="node-chips">
                <div
                  v-for="n in stepNodes.localEdges"
                  :key="n.node_id"
                  :class="['node-chip', { selected: n.selected }]"
                >
                  <div class="chip-top">
                    <span class="node-id">{{ n.node_id }}</span>
                    <el-tag size="small" :type="n.selected ? 'success' : 'info'">
                      {{ n.selected ? '本次选中' : '候选' }}
                    </el-tag>
                  </div>
                  <div class="node-meta">
                    CPU {{ n.cpu }}/{{ n.effCPU }} ·
                    GPU {{ n.gpu }}/{{ n.effGPU }} ·
                    MEM {{ n.mem }}/{{ n.effMem }}
                  </div>
                  <div class="node-score-row">
                    <span>综合得分</span>
                    <b>{{ n.score.toFixed(1) }}</b>
                  </div>
                </div>
                <div v-if="!stepNodes.localEdges.length" class="step-empty">
                  当前区域没有 RSU 节点，或本次任务未使用边缘节点。
                </div>
              </div>
            </div>

            <!-- STEP 2 -->
            <div class="step-block step-cloud">
              <div class="step-header">
                <div class="step-index cloud">STEP 2</div>
                <div class="step-main">
                  <div class="step-title">本区域云节点补充</div>
                  <div class="step-subtitle">
                    若仅靠 RSU 有效算力不足，则引入同区域 CLOUD 节点，以相同规则排序补充算力。
                  </div>
                </div>
              </div>
              <div class="node-chips">
                <div
                  v-for="n in stepNodes.localClouds"
                  :key="n.node_id"
                  :class="['node-chip', { selected: n.selected }]"
                >
                  <div class="chip-top">
                    <span class="node-id">{{ n.node_id }}</span>
                    <el-tag size="small" :type="n.selected ? 'success' : 'info'">
                      {{ n.selected ? '本次选中' : '候选' }}
                    </el-tag>
                  </div>
                  <div class="node-meta">
                    CPU {{ n.cpu }}/{{ n.effCPU }} ·
                    GPU {{ n.gpu }}/{{ n.effGPU }} ·
                    MEM {{ n.mem }}/{{ n.effMem }}
                  </div>
                  <div class="node-score-row">
                    <span>综合得分</span>
                    <b>{{ n.score.toFixed(1) }}</b>
                  </div>
                </div>
                <div v-if="!stepNodes.localClouds.length" class="step-empty">
                  当前区域没有云节点，或本次任务未使用云节点。
                </div>
              </div>
            </div>

            <!-- STEP 3 -->
            <div class="step-block step-cross">
              <div class="step-header">
                <div class="step-index cross">STEP 3</div>
                <div class="step-main">
                  <div class="step-title">本区域不足时引入跨域节点</div>
                  <div class="step-subtitle">
                    若本区域所有节点总有效算力仍不足，则在满足约束的前提下，引入其他区域节点作为备份资源。
                  </div>
                </div>
              </div>
              <div class="node-chips">
                <div
                  v-for="n in stepNodes.backup"
                  :key="n.node_id"
                  :class="['node-chip', 'backup', { selected: n.selected }]"
                >
                  <div class="chip-top">
                    <span class="node-id">{{ n.node_id }}</span>
                    <el-tag size="small" :type="n.selected ? 'success' : 'info'">
                      {{ n.selected ? '本次选中' : '备份' }}
                    </el-tag>
                  </div>
                  <div class="node-meta">
                    区域 {{ n.region_id }} · 类型 {{ n.type }}
                  </div>
                  <div class="node-score-row">
                    <span>综合得分</span>
                    <b>{{ n.score.toFixed(1) }}</b>
                  </div>
                </div>
                <div v-if="!stepNodes.backup.length" class="step-empty">
                  本任务未使用跨域节点，本区域资源已满足需求。
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import axios from 'axios'
import { Tickets, Compass } from '@element-plus/icons-vue'

const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8000/api'

const nodes = ref([])
const tasks = ref([])
const selectedTask = ref(null)
const loadingTasks = ref(false)
const refreshTimer = ref(null)

const fetchNodes = async () => {
  try {
    const res = await axios.get(`${API_BASE}/nodes`)
    nodes.value = (res.data || []).map(n => {
      const type = n.node_id.startsWith('cloud') ? 'CLOUD' : 'RSU'
      const cpu = n.cpu || 0
      const gpu = n.gpu || 0
      const mem = n.mem || 0
      const load = n.load || 0
      const effRate = Math.max(0, 1 - load)
      let effCPU = Math.ceil(cpu * effRate)
      let effGPU = Math.ceil(gpu * effRate)
      let effMem = Math.ceil(mem * effRate)
      if (effCPU === 0 && cpu > 0) effCPU = 1
      if (effGPU === 0 && gpu > 0) effGPU = 1
      if (effMem === 0 && mem > 0) effMem = 1
      const capScore = cpu + 2 * gpu + mem / 4
      const score = capScore * effRate
      return {
        ...n,
        type,
        effCPU,
        effGPU,
        effMem,
        score,
      }
    })
  } catch (e) {
    console.error(e)
    nodes.value = []
  }
}

const fetchTasks = async () => {
  loadingTasks.value = true
  try {
    const res = await axios.get(`${API_BASE}/tasks`)
    tasks.value = res.data || []
  } catch (e) {
    console.error(e)
    tasks.value = []
  } finally {
    loadingTasks.value = false
  }
}

const onTaskClick = (row) => {
  selectedTask.value = row
}

const stepNodes = computed(() => {
  if (!selectedTask.value) {
    return {
      localEdges: [],
      localClouds: [],
      backup: [],
    }
  }
  const region = selectedTask.value.region_id
  const participants = new Set(selectedTask.value.participants || [])
  const localEdges = []
  const localClouds = []
  const backup = []

  for (const n of nodes.value) {
    const selected = participants.has(n.node_id)
    const baseInfo = {
      node_id: n.node_id,
      region_id: n.region_id,
      type: n.type,
      cpu: n.cpu,
      gpu: n.gpu,
      mem: n.mem,
      effCPU: n.effCPU,
      effGPU: n.effGPU,
      effMem: n.effMem,
      load: n.load,
      score: n.score,
      selected,
    }
    if (n.region_id === region && n.type === 'RSU') {
      localEdges.push(baseInfo)
    } else if (n.region_id === region && n.type === 'CLOUD') {
      localClouds.push(baseInfo)
    } else {
      backup.push(baseInfo)
    }
  }

  localEdges.sort((a, b) => b.score - a.score)
  localClouds.sort((a, b) => b.score - a.score)
  backup.sort((a, b) => b.score - a.score)

  return { localEdges, localClouds, backup }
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
.page {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #1a2235, #0e1424);
  border: 1px solid var(--tb-border);
  border-radius: 10px;
  padding: 10px 12px;
}

.title-group .eyebrow {
  font-size: 12px;
  color: #8aa1d4;
}

.title-group .headline {
  font-size: 18px;
  font-weight: 700;
}

.top-row {
  margin-top: 4px;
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

.task-header {
  padding: 8px 10px;
  border-radius: 8px;
  background: #0b111f;
  border: 1px solid var(--tb-border);
  margin-bottom: 8px;
}

.task-line {
  font-size: 13px;
  margin-bottom: 4px;
}

.task-line .label {
  color: #9ca3af;
  margin-right: 4px;
}

.task-line .value {
  color: #e5f1ff;
}

.task-line .value.strong {
  font-weight: 600;
}

.empty-tip {
  font-size: 13px;
  color: #9ca3af;
  padding: 8px 0;
}

.steps-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 6px;
}

.step-block {
  border-radius: 12px;
  padding: 10px 12px;
  background: radial-gradient(circle at top left, rgba(59,130,246,0.18), transparent 60%),
              #050814;
  border: 1px solid #1f2937;
  box-shadow: 0 10px 28px rgba(0,0,0,0.65);
}

.step-edge {
  border-left: 4px solid #22c55e;
}

.step-cloud {
  border-left: 4px solid #38bdf8;
}

.step-cross {
  border-left: 4px solid #f97316;
}

.step-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
}

.step-index {
  width: 56px;
  text-align: center;
  font-size: 11px;
  font-weight: 600;
  border-radius: 999px;
  padding: 3px 0;
  text-transform: uppercase;
  border: 1px solid rgba(148,163,184,0.6);
}

.step-index.edge {
  background: rgba(22,163,74,0.15);
  border-color: rgba(74,222,128,0.7);
  color: #bbf7d0;
}

.step-index.cloud {
  background: rgba(37,99,235,0.2);
  border-color: rgba(96,165,250,0.8);
  color: #bfdbfe;
}

.step-index.cross {
  background: rgba(251,113,133,0.18);
  border-color: rgba(251,146,60,0.8);
  color: #fed7aa;
}

.step-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.step-title {
  font-size: 13px;
  font-weight: 600;
}

.step-subtitle {
  font-size: 12px;
  color: #9ca3af;
}

.step-subtitle code {
  background: #111827;
  padding: 1px 4px;
  border-radius: 4px;
  font-size: 11px;
}

.node-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}

.node-chip {
  min-width: 190px;
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--tb-border);
  background: #020617;
  font-size: 11px;
  color: #e5f1ff;
}

.node-chip.backup {
  border-style: dashed;
  border-color: #4b5563;
}

.node-chip.selected {
  border-color: #22c55e;
  box-shadow: 0 0 8px rgba(34,197,94,0.5);
}

.chip-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2px;
}

.node-id {
  font-weight: 600;
  color: #f9fafb;
}

.node-meta {
  font-size: 11px;
  color: #9ca3af;
}

.node-score-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 2px;
  font-size: 11px;
  color: #cbd5f5;
}

.node-score-row b {
  color: #facc15;
  font-weight: 600;
}

.step-empty {
  font-size: 12px;
  color: #9ca3af;
  padding: 4px 0;
}
</style>
