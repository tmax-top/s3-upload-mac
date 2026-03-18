<script lang="ts" setup>
import { NButton, NIcon, NSwitch, NSpace, NText, NEmpty } from 'naive-ui'
import { BugOutline, TrashOutline, ChevronDownOutline, ChevronUpOutline } from '@vicons/ionicons5'
import { ref, computed, onMounted, onUnmounted } from 'vue'

const STORAGE_KEY = 's3-upload-debug'
const MAX_LOGS = 100

interface LogEntry {
  id: number
  time: string
  type: 'request' | 'response' | 'error' | 'info'
  message: string
  data?: any
}

const logs = ref<LogEntry[]>([])
const enabled = ref(false)
const expanded = ref(false)
let logId = 0

function addLog(type: LogEntry['type'], message: string, data?: any) {
  if (!enabled.value) return
  
  logs.value.unshift({
    id: ++logId,
    time: new Date().toLocaleTimeString(),
    type,
    message,
    data
  })
  
  if (logs.value.length > MAX_LOGS) {
    logs.value = logs.value.slice(0, MAX_LOGS)
  }
}

function clearLogs() {
  logs.value = []
}

function toggle() {
  expanded.value = !expanded.value
}

function getTypeColor(type: LogEntry['type']) {
  const colors = {
    request: 'info',
    response: 'success',
    error: 'error',
    info: 'default'
  }
  return colors[type]
}

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved) {
    enabled.value = JSON.parse(saved)
  }
  
  window.addEventListener('s3-debug', ((e: CustomEvent) => {
    addLog(e.detail.type, e.detail.message, e.detail.data)
  }) as EventListener)
})

onUnmounted(() => {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(enabled.value))
})

defineExpose({ addLog, enabled })
</script>

<template>
  <div class="debug-panel" :class="{ expanded }">
    <div class="debug-header" @click="toggle">
      <NSpace align="center" :size="8">
        <NIcon><BugOutline /></NIcon>
        <NText>调试</NText>
        <NText depth="3" v-if="logs.length">({{ logs.length }})</NText>
      </NSpace>
      
      <NSpace align="center" @click.stop>
        <NSwitch v-model:value="enabled" size="small" />
        <NButton quaternary size="tiny" @click.stop="clearLogs">
          <template #icon><NIcon><TrashOutline /></NIcon></template>
        </NButton>
        <NButton quaternary size="tiny">
          <template #icon>
            <NIcon>
              <ChevronUpOutline v-if="expanded" />
              <ChevronDownOutline v-else />
            </NIcon>
          </template>
        </NButton>
      </NSpace>
    </div>
    
    <div v-if="expanded" class="debug-content">
        <NEmpty v-if="logs.length === 0" description="暂无日志" style="padding: 20px;" />
        <div v-else class="log-list">
          <div v-for="log in logs" :key="log.id" class="log-item">
            <span class="log-time">{{ log.time }}</span>
            <NText :type="getTypeColor(log.type)" class="log-type">[{{ log.type }}]</NText>
            <span class="log-msg">{{ log.message }}</span>
            <details v-if="log.data" class="log-data">
              <summary>详情</summary>
              <pre>{{ typeof log.data === 'string' ? log.data : JSON.stringify(log.data, null, 2) }}</pre>
            </details>
          </div>
        </div>
    </div>
  </div>
</template>

<style scoped>
.debug-panel {
  background: #fff;
  border-top: 1px solid #e5e7eb;
  overflow: visible;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  cursor: pointer;
  user-select: none;
  height: 40px;
}

.debug-header:hover {
  background: #f9fafb;
}

.debug-content {
  position: absolute;
  bottom: 100%;
  left: 0;
  right: 0;
  background: #fff;
  border: 1px solid #e5e7eb;
  border-bottom: none;
  border-radius: 4px 4px 0 0;
  max-height: 250px;
  overflow: auto;
  box-shadow: 0 -4px 6px -1px rgba(0, 0, 0, 0.1);
}

.log-list {
  padding: 8px;
  font-size: 12px;
  font-family: monospace;
}

.log-item {
  padding: 4px 8px;
  border-bottom: 1px solid #f3f4f6;
}

.log-time {
  color: #9ca3af;
  margin-right: 8px;
}

.log-type {
  margin-right: 8px;
  font-weight: 500;
}

.log-msg {
  color: #374151;
}

.log-data {
  margin-top: 4px;
  font-size: 11px;
}

.log-data summary {
  cursor: pointer;
  color: #6b7280;
}

.log-data pre {
  background: #f3f4f6;
  padding: 8px;
  margin-top: 4px;
  border-radius: 4px;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
