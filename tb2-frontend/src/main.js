// cosmos/tb2-frontend/src/main.js
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './style.css'
import * as Icons from '@element-plus/icons-vue'

const app = createApp(App)
app.use(router)
app.use(ElementPlus)
for (const [k, c] of Object.entries(Icons)) app.component(k, c)
app.mount('#app')
