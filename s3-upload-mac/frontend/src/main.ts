import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'

// 创建 Pinia 实例
const pinia = createPinia()

// 创建应用
const app = createApp(App)

// 使用 Pinia
app.use(pinia)

// 挂载
app.mount('#app')
