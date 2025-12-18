import { createRouter, createWebHistory } from 'vue-router'

import Nodes from '../views/Nodes.vue'
import Schedule from '../views/Schedule.vue'
import ScheduleFlow from '../views/ScheduleFlow.vue'
import Vehicles from '../views/Vehicles.vue'
import Params from '../views/Params.vue'

const routes = [
  {
    path: '/',
    redirect: '/nodes',
  },
  {
    path: '/nodes',
    name: 'Nodes',
    component: Nodes,
    meta: { title: '节点算力与信誉' },
  },
  {
    path: '/schedule',
    name: 'Schedule',
    component: Schedule,
    meta: { title: '算力调度总览' },
  },
  {
    path: '/schedule-flow',
    name: 'ScheduleFlow',
    component: ScheduleFlow,
    meta: { title: '调度过程可视化' },
  },
  {
    path: '/vehicles',
    name: 'Vehicles',
    component: Vehicles,
    meta: { title: '跨域上下文与可信状态' },
  },
  {
    path: '/params',
    name: 'Params',
    component: Params,
    meta: { title: '可信参数配置' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
