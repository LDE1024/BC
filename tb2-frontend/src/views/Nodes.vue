<template>
  <div class="page">
    <div class="toolbar">
      <div class="title-group">
        <div class="eyebrow">TB2 节点镜像</div>
        <div class="headline">算力与信誉总览</div>
      </div>
      <div class="filters">
        <el-select v-model="regionFilter" size="small" placeholder="区域" clearable style="width:130px">
          <el-option v-for="r in regionOptions" :key="r" :label="r" :value="r" />
        </el-select>
        <el-select v-model="repFilter" size="small" placeholder="信誉" clearable style="width:130px">
          <el-option label="高 (>=80)" value="HIGH" />
          <el-option label="中 (60-79)" value="MEDIUM" />
          <el-option label="低 (<60)" value="LOW" />
        </el-select>
        <el-button size="small" @click="loadNodes">
          <el-icon><Refresh /></el-icon> 刷新
        </el-button>
      </div>
    </div>

    <el-row :gutter="10" class="metrics">
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-a"><el-icon><Cpu /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">节点总数</div>
            <div class="metric-value">{{ nodes.length }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-b"><el-icon><CircleCheck /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">高信誉 (>=80)</div>
            <div class="metric-value">{{ highRepCount }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-c"><el-icon><TrendCharts /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">平均负载</div>
            <div class="metric-value">{{ avgLoad.toFixed(2) }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6" :xs="12" :sm="12" :md="6" :lg="6" :xl="6">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-d"><el-icon><Medal /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">平均信誉</div>
            <div class="metric-value">{{ avgRep.toFixed(1) }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="hover" class="panel">
      <div class="panel-title"><el-icon><Monitor /></el-icon> 节点明细</div>
      <div class="table-scroll">
        <el-table
          :data="filteredNodes"
          size="small"
          class="nodes-table"
          height="100%"
          @row-click="openDetail"
        >
          <el-table-column prop="node_id" label="节点ID" min-width="160" show-overflow-tooltip />
          <el-table-column prop="region_id" label="区域" width="100" />
          <el-table-column prop="cpu" label="CPU" width="70" />
          <el-table-column prop="gpu" label="GPU" width="70" />
          <el-table-column prop="mem" label="内存" width="80" />
          <el-table-column label="负载" min-width="120">
            <template #default="{ row }">
              <el-progress :percentage="toPercent(row.load)" :stroke-width="6" :show-text="false" />
              <span class="muted">{{ (row.load || 0).toFixed(2) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="信誉" min-width="110">
            <template #default="{ row }">
              <el-tag size="small" :type="repType(row.reputation)">{{ row.reputation }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="score" label="调度评分" width="110" />
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import axios from 'axios'
import {
  Refresh,
  Cpu,
  CircleCheck,
  TrendCharts,
  Medal,
  Monitor,
} from '@element-plus/icons-vue'

const nodes = ref([])
const regionFilter = ref('')
const repFilter = ref('')
const drawerVisible = ref(false)
const current = ref(null)
const refreshTimer = ref(null)

const regionOptions = computed(() => {
  const set = new Set(nodes.value.map(n => n.region_id).filter(Boolean))
  return Array.from(set)
})

const highRepCount = computed(() => nodes.value.filter(n => toRepLevel(n.reputation) === 'HIGH').length)
const avgLoad = computed(() => {
  if (!nodes.value.length) return 0
  const sum = nodes.value.reduce((s, n) => s + (Number(n.load) || 0), 0)
  return sum / nodes.value.length
})
const avgRep = computed(() => {
  if (!nodes.value.length) return 0
  const sum = nodes.value.reduce((s, n) => s + (Number(n.reputation) || 0), 0)
  return sum / nodes.value.length
})

const filteredNodes = computed(() => {
  return nodes.value.filter(n => {
    const matchesRegion = regionFilter.value ? n.region_id === regionFilter.value : true
    const level = toRepLevel(n.reputation)
    const matchesRep = repFilter.value ? level === repFilter.value : true
    return matchesRegion && matchesRep
  })
})

function toPercent(load) {
  const v = Math.max(0, Math.min(1, Number(load) || 0))
  return Math.round(v * 100)
}

function toRepLevel(rep) {
  const v = Number(rep) || 0
  if (v >= 80) return 'HIGH'
  if (v >= 60) return 'MEDIUM'
  return 'LOW'
}

function repType(rep) {
  const lvl = toRepLevel(rep)
  if (lvl === 'HIGH') return 'success'
  if (lvl === 'MEDIUM') return 'warning'
  return 'danger'
}

async function loadNodes() {
  try {
    const res = await axios.get('http://localhost:8000/api/nodes')
    nodes.value = res.data || []
  } catch (e) {
    console.error('fetch nodes failed', e)
    nodes.value = []
  }
}

function openDetail(row) {
  current.value = row
  drawerVisible.value = true
}

onMounted(() => {
  loadNodes()
  // 自动刷新：每 10 秒更新一次节点列表
  refreshTimer.value = setInterval(loadNodes, 10000)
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
  gap: 12px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: linear-gradient(135deg, #172036, #0d1324);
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
.metric-b { background: linear-gradient(135deg, #50c878, #2da45c); }
.metric-c { background: linear-gradient(135deg, #ff9f7a, #ff6a3d); }
.metric-d { background: linear-gradient(135deg, #8c7bff, #5f4bff); }

.metric-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metric-label {
  font-size: 12px;
  color: var(--tb-text-sub);
}

.metric-value {
  font-size: 20px;
  font-weight: 700;
}

.panel {
  background: #0f1626;
  border: 1px solid var(--tb-border);
}

.table-scroll {
  max-height: 320px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.table-scroll :deep(.el-table__body-wrapper) {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.panel-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  margin-bottom: 8px;
}

.nodes-table {
  --el-table-border-color: var(--tb-border);
  word-break: break-all;
}

.muted {
  font-size: 12px;
  color: var(--tb-text-sub);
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
</style>
