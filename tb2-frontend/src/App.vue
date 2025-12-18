<template>
  <el-config-provider namespace="el">
    <div class="app-root">
      <el-container class="app-layout">
        <el-header class="app-header">
          <div class="app-title">
            <span class="title-main">{{ titleMain }}</span>
            <span class="title-sub">{{ titleSub }}</span>
          </div>
          <el-menu
            class="app-menu"
            mode="horizontal"
            :default-active="activePath"
            background-color="#0b1220"
            text-color="#9fb4ff"
            active-text-color="#ffffff"
            @select="onMenuSelect"
          >
            <el-menu-item index="/nodes">
              <el-icon><cpu-icon /></el-icon>
              <span>节点算力</span>
            </el-menu-item>

            <el-menu-item index="/schedule">
              <el-icon><data-board-icon /></el-icon>
              <span>算力调度</span>
            </el-menu-item>

            <el-menu-item index="/schedule-flow">
              <el-icon><share-icon /></el-icon>
              <span>调度可视化</span>
            </el-menu-item>

            <el-menu-item index="/vehicles">
              <el-icon><truck-icon /></el-icon>
              <span>车辆跨域</span>
            </el-menu-item>

            <el-menu-item index="/params">
              <el-icon><setting-icon /></el-icon>
              <span>可信参数</span>
            </el-menu-item>
          </el-menu>
        </el-header>

        <el-main class="app-main">
          <router-view />
        </el-main>
      </el-container>
    </div>
  </el-config-provider>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Cpu as cpuIcon,
  DataAnalysis as dataBoardIcon,
  Share as shareIcon,
  Van as truckIcon,
  Setting as settingIcon,
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()

const activePath = computed(() => route.path)

// 调度可视化页和 TB2 其它页面使用不同标题
const titleMain = computed(() => {
  if (route.path === '/schedule-flow') {
    return '算力调度可视化'
  }
  return 'TB2 可信调度与协同控制台'
})

const titleSub = computed(() => {
  if (route.path === '/schedule-flow') {
    return 'Cloud-Edge Scheduling Demo'
  }
  return 'TBGaaS · Cloud-Edge Collaboration'
})

const onMenuSelect = (path) => {
  if (path !== route.path) {
    router.push(path)
  }
}
</script>

<style scoped>
.app-root {
  min-height: 100vh;
  background: radial-gradient(circle at top, #182848 0, #050816 55%, #02030a 100%);
  color: #e5f1ff;
}

.app-layout {
  min-height: 100vh;
}

.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 64px;
  padding: 0 32px;
  background: linear-gradient(90deg, #050816 0, #111827 40%, #111827 100%);
  border-bottom: 1px solid #1f2937;
}

.app-title {
  display: flex;
  flex-direction: column;
}

.title-main {
  font-size: 18px;
  font-weight: 600;
  color: #ffffff;
}

.title-sub {
  margin-top: 2px;
  font-size: 12px;
  color: #8ea4cc;
}

.app-menu {
  border-bottom: none;
  background-color: transparent;
}

.app-main {
  padding: 16px 24px 24px;
}
</style>
