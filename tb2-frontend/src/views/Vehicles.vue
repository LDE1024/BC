<template>
  <div class="page">
    <div class="toolbar">
      <div class="title-group">
        <div class="eyebrow">TB2 车辆可信</div>
        <div class="headline">跨域上下文与可信状态</div>
      </div>
      <div class="filters">
        <el-input
          v-model="vehicleId"
          size="small"
          placeholder="输入车辆 ID"
          style="width:200px"
          @keyup.enter="loadDetail"
        />
        <el-button size="small" type="primary" @click="loadDetail">
          <el-icon><Search /></el-icon> 查询
        </el-button>
        <el-select v-model="regionFilter" size="small" placeholder="区域" clearable style="width:120px">
          <el-option v-for="r in regionOptions" :key="r" :label="r" :value="r" />
        </el-select>
        <el-select v-model="identityFilter" size="small" placeholder="身份状态" clearable style="width:130px">
          <el-option label="ACTIVE" value="ACTIVE" />
          <el-option label="PENDING" value="PENDING" />
          <el-option label="REVOKED/EXPIRED" value="BAD" />
        </el-select>
        <el-button size="small" @click="loadCrossVehicles">
          <el-icon><Refresh /></el-icon> 刷新列表
        </el-button>
      </div>
    </div>

    <el-card shadow="hover" class="panel">
      <div class="panel-title"><el-icon><Tickets /></el-icon> 车辆详情</div>
      <div class="detail-card">
        <div class="detail-block">
          <div class="label">可信等级</div>
          <el-tag size="small" :type="identityTag(viewDetail.trust_level)">{{ viewDetail.trust_level }}</el-tag>
          <div class="muted">更新时间：{{ displayTime(viewDetail.updated_at, true) }}</div>
        </div>
        <div class="detail-block">
          <div class="label">区域 / 道路</div>
          <div class="muted">当前区域：{{ viewDetail.current_region }}</div>
          <div class="muted">最近道路：{{ viewDetail.last_road_id }}</div>
        </div>
        <div class="detail-block">
          <div class="label">身份上下文</div>
          <div class="muted">
            状态：
            <el-tag size="small" :type="identityTag(viewDetail.identity_status)">{{ viewDetail.identity_status }}</el-tag>
          </div>
          <div class="muted">来源域：{{ viewDetail.home_chain_id }}</div>
          <div class="muted">时间：{{ viewDetail.identity_updated_at }}</div>
        </div>
      </div>
    </el-card>

    <el-row :gutter="10" class="metrics">
      <el-col :span="8" :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-a"><el-icon><Van /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">跨域车辆</div>
            <div class="metric-value">{{ crossVehicles.length }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8" :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-b"><el-icon><CircleCheck /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">身份 ACTIVE</div>
            <div class="metric-value">{{ activeCount }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8" :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
        <el-card shadow="hover" class="metric-card">
          <div class="metric-icon metric-c"><el-icon><Location /></el-icon></div>
          <div class="metric-body">
            <div class="metric-label">覆盖区域数</div>
            <div class="metric-value">{{ regionCount }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="hover" class="panel panel-fill">
      <div class="panel-title"><el-icon><Compass /></el-icon> 已跨域车辆列表</div>
      <div class="table-scroll">
        <el-table
          :data="filteredCross"
          size="small"
          class="vehicles-table"
          height="100%"
          @row-click="openDetail"
        >
          <el-table-column prop="vehicle_id" label="车辆ID" min-width="140" show-overflow-tooltip />
          <el-table-column prop="source_region" label="起始区域" width="100" />
          <el-table-column prop="current_region" label="终点区域" width="100" />
          <el-table-column prop="last_road_id" label="最近道路" min-width="120" show-overflow-tooltip />
          <el-table-column label="身份状态" width="110">
            <template #default="{ row }">
              <el-tag size="small" :type="identityTag(row.identity_status)">{{ row.identity_status || 'UNKNOWN' }}</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>

    <el-drawer v-model="drawerVisible" title="车辆任务与身份" size="40%">
      <div v-if="detail" class="vehicle-detail-drawer">
        <div class="detail-row">
          <span class="detail-label">车辆ID</span>
          <span class="detail-value primary">{{ detail.vehicle_id }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">可信等级</span>
          <span class="detail-value primary">{{ detail.trust_level || 'UNKNOWN' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">区域</span>
          <span class="detail-value">{{ detail.current_region || '-' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">最近道路</span>
          <span class="detail-value">{{ detail.last_road_id || '-' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">身份状态</span>
          <el-tag
            size="small"
            :type="identityTag(detail.identity?.status)"
            class="identity-tag"
          >
            {{ detail.identity?.status || 'UNKNOWN' }}
          </el-tag>
        </div>
        <div class="detail-row">
          <span class="detail-label">身份来源域</span>
          <span class="detail-value">{{ detail.identity?.home_chain_id || '-' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">身份更新时间</span>
          <span class="detail-value">{{ detail.identity?.updated_at || '-' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">参与任务</span>
          <span class="detail-value primary">{{ detail.tasks?.length || 0 }}</span>
        </div>
        <div class="task-list" v-if="detail.tasks?.length">
          <div v-for="t in detail.tasks" :key="t.task_id" class="task-chip">
            <div class="chip-top">
              <span class="task-id">{{ t.task_id }}</span>
              <el-tag size="small" :type="statusTag(t.status)">{{ t.status || '未知' }}</el-tag>
            </div>
            <div class="muted">区域：{{ t.region_id || '-' }} · 节点：{{ t.participants_count ?? 0 }}</div>
            <div class="muted">时间：{{ displayTime(t.time) }}</div>
          </div>
        </div>
      </div>
      <div v-else class="empty">未选中车辆</div>
    </el-drawer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import axios from 'axios'
import {
  Refresh,
  Search,
  Van,
  CircleCheck,
  Location,
  Tickets,
  Compass,
} from '@element-plus/icons-vue'

const vehicleId = ref('')
const detail = ref(null)
const crossVehicles = ref([])
const regionFilter = ref('')
const identityFilter = ref('')
const drawerVisible = ref(false)
const refreshTimer = ref(null)

const regionOptions = computed(() => {
  const set = new Set(crossVehicles.value.map(v => v.current_region).filter(Boolean))
  return Array.from(set)
})

const activeCount = computed(
  () => crossVehicles.value.filter(v => (v.identity_status || '').toUpperCase() === 'ACTIVE').length,
)
const regionCount = computed(() => regionOptions.value.length)

const filteredCross = computed(() => {
  return crossVehicles.value.filter(v => {
    const matchesRegion = regionFilter.value ? v.current_region === regionFilter.value : true
    const status = (v.identity_status || '').toUpperCase()
    const matchesStatus = identityFilter.value
      ? identityFilter.value === 'BAD'
        ? ['REVOKED', 'EXPIRED'].includes(status)
        : status === identityFilter.value
      : true
    return matchesRegion && matchesStatus
  })
})

function identityTag(status) {
  const s = (status || '').toUpperCase()
  if (s === 'ACTIVE') return 'success'
  if (s === 'PENDING') return 'warning'
  if (s === 'REVOKED' || s === 'EXPIRED' || s === 'INVALID') return 'danger'
  return 'info'
}

function statusTag(status) {
  const s = (status || '').toUpperCase()
  if (s === 'FINISHED') return 'success'
  if (s === 'RUNNING') return 'warning'
  if (s === 'FAILED' || s === 'ERROR') return 'danger'
  return 'info'
}

const viewDetail = computed(() => {
  const d = detail.value
  return {
    trust_level: (d?.trust_level || 'UNKNOWN').toUpperCase(),
    updated_at: d?.updated_at || '-',
    current_region: d?.current_region || '-',
    last_road_id: d?.last_road_id || '-',
    identity_status: (d?.identity?.status || 'UNKNOWN').toUpperCase(),
    home_chain_id: d?.identity?.home_chain_id || '-',
    identity_updated_at: d?.identity?.updated_at || '-',
  }
})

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

async function loadDetail() {
  if (!vehicleId.value) return
  try {
    const res = await axios.get(`http://localhost:8000/api/vehicles/${vehicleId.value}`)
    detail.value = res.data
  } catch (e) {
    console.error('fetch vehicle detail failed', e)
    detail.value = null
  }
}

async function loadCrossVehicles() {
  try {
    const res = await axios.get('http://localhost:8000/api/vehicles/cross-region')
    crossVehicles.value = res.data || []
  } catch (e) {
    console.error('fetch cross vehicles failed', e)
    crossVehicles.value = []
  }
}

function openDetail(row) {
  vehicleId.value = row.vehicle_id
  loadDetail()
  drawerVisible.value = true
}

onMounted(() => {
  loadCrossVehicles()
  refreshTimer.value = setInterval(loadCrossVehicles, 10000)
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
  padding: 8px;
  min-height: 64px;
}

.metric-icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: #fff;
  font-size: 16px;
}

.metric-a {
  background: linear-gradient(135deg, #4f8bff, #3e63ff);
}
.metric-b {
  background: linear-gradient(135deg, #50c878, #2da45c);
}
.metric-c {
  background: linear-gradient(135deg, #ff9f7a, #ff6a3d);
}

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

.panel-fill {
  display: flex;
  flex-direction: column;
  height: 260px;
}

.panel-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  margin-bottom: 8px;
}

.vehicles-table {
  --el-table-border-color: var(--tb-border);
  word-break: break-all;
}

.table-scroll {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.table-scroll :deep(.el-table__body-wrapper) {
  flex: 1;
  max-height: 200px;
  overflow-y: auto;
  overflow-x: hidden;
}

.detail-card {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 10px;
}

.detail-block {
  padding: 10px;
  border: 1px solid var(--tb-border);
  border-radius: 8px;
  background: #0b111f;
  min-height: 110px;
}

.label {
  font-weight: 600;
  margin-bottom: 4px;
}

.muted {
  font-size: 12px;
  color: var(--tb-text-sub);
}

.task-list {
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* 抽屉：浅色背景 + 黑色文字 */
:deep(.el-drawer__body) {
  background: #f9fafb;
  color: #111827;
}

.vehicle-detail-drawer {
  padding-right: 8px;
  color: #111827;
}

.detail-row {
  display: flex;
  align-items: center;
  padding: 6px 0;
  border-bottom: 1px solid #e5e7eb;
}

.detail-label {
  min-width: 88px;
  font-size: 13px;
  color: #6b7280;
  font-weight: 500;
}

.detail-value {
  margin-left: 8px;
  font-size: 14px;
  color: #111827;
}

.detail-value.primary {
  font-size: 16px;
  font-weight: 700;
  color: #000000;
}

.identity-tag {
  margin-left: 8px;
}

.task-chip {
  padding: 8px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #ffffff;
  color: #111827;
}

.chip-top {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}

.task-chip .task-id {
  font-size: 13px;
  color: #000000;
  font-weight: 600;
}

.task-chip .muted {
  font-size: 12px;
  color: #6b7280;
}

.empty {
  color: var(--tb-text-sub);
  font-size: 12px;
  padding: 6px 0;
}
</style>
