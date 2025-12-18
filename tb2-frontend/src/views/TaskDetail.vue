<template>
  <el-card v-if="task">
    <h3>任务 {{ task.task_id }}</h3>
    <p>车辆：{{ task.vehicle_id }}，区域：{{ task.region_id }}</p>
    <p>类型：{{ task.task_type }}，加密：{{ task.enc_scheme }}</p>
    <p>结果：{{ task.result }}，ResultHash：{{ task.result_hash }}</p>
    <p>LogsDigest：{{ task.logs_digest }}</p>

    <el-divider>参与节点</el-divider>
    <el-table :data="task.participants">
      <el-table-column prop="node_id" label="节点ID" />
      <el-table-column prop="region_id" label="区域" />
      <el-table-column prop="cpu" label="CPU" />
      <el-table-column prop="gpu" label="GPU" />
      <el-table-column prop="mem" label="内存" />
      <el-table-column label="负载">
        <template #default="{ row }">
          <el-progress :percentage="Math.round(row.load * 100)" />
        </template>
      </el-table-column>
      <el-table-column prop="score" label="评分" />
    </el-table>
  </el-card>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { useRoute } from 'vue-router'

const route = useRoute()
const task = ref(null)

onMounted(async () => {
  const res = await axios.get(`http://localhost:8000/api/tasks/${route.params.id}`)
  task.value = res.data
})
</script>
