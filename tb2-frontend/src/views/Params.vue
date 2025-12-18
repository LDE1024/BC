<template>
  <div>
    <!-- 上半部分：三个参数小卡片 -->
    <el-row :gutter="12" class="params-top">
      <el-col :span="8">
        <el-card shadow="hover" class="params-card">
          <div class="params-card-title">车辆可信等级阈值</div>
          <div class="params-metric">
            <div class="value">
              {{ params?.min_vehicle_trust_level || '-' }}
            </div>
            <div class="label">
              低于该动态可信等级的车辆无法发起协同任务。
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card shadow="hover" class="params-card">
          <div class="params-card-title">边缘节点信誉下限</div>
          <div class="params-metric">
            <div class="value">
              {{ params?.min_edge_reputation ?? '-' }}
            </div>
            <div class="label">
              信誉值低于该阈值的边缘节点不会参与算力调度。
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card shadow="hover" class="params-card">
          <div class="params-card-title">信誉信息最大有效期</div>
          <div class="params-metric">
            <div class="value">
              {{ maxAgeMinutes }} 分钟
            </div>
            <div class="label">
              超出该时间窗口的信誉记录在调度时将被视为过期。
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 下半部分：原始参数视图 -->
    <el-card shadow="hover" class="params-raw-card">
      <div class="params-card-title">可信调度与信任策略参数原始视图</div>
      <el-table v-if="params" :data="[params]" style="width:100%">
        <el-table-column
          prop="min_vehicle_trust_level"
          label="MinVehicleTrustLevel"
        />
        <el-table-column
          prop="min_edge_reputation"
          label="MinEdgeReputation"
        />
        <el-table-column
          prop="max_reputation_age_seconds"
          label="MaxReputationAgeSeconds"
        />
      </el-table>
      <div v-else class="params-empty">
        尚未加载策略参数，后端 /api/params/trust 未返回数据。
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import axios from 'axios'

const params = ref(null)

const maxAgeMinutes = computed(() => {
  if (!params.value || !params.value.max_reputation_age_seconds) return '-'
  const sec = Number(params.value.max_reputation_age_seconds) || 0
  return (sec / 60).toFixed(1)
})

onMounted(async () => {
  try {
    const res = await axios.get('http://localhost:8000/api/params/trust')
    params.value = res.data
  } catch (e) {
    console.error('fetch trust params failed', e)
  }
})
</script>

<style scoped>
.params-top {
  margin-bottom: 12px;
}

.params-card {
  height: 100%;
}

.params-card-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 6px;
}

.params-metric .value {
  font-size: 18px;
  font-weight: 600;
  color: #e5f0ff;
  margin-bottom: 4px;
}

.params-metric .label {
  font-size: 11px;
  color: var(--tb-text-sub);
}

.params-raw-card {
  margin-top: 4px;
}

.params-empty {
  font-size: 12px;
  color: var(--tb-text-sub);
}
</style>

