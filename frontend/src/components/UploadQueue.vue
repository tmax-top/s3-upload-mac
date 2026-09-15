<script lang="ts" setup>
import { 
  NCard, NText, NProgress, NButton, NIcon, NSpace, NScrollbar, 
  NDataTable, NTag, NPopconfirm 
} from 'naive-ui'
import { 
  PauseOutline, PlayOutline, RefreshOutline, TrashOutline, 
  ChevronDownOutline, ChevronUpOutline, CheckmarkCircleOutline,
  CloseCircleOutline, TimeOutline, CloudUploadOutline
} from '@vicons/ionicons5'
import { computed, ref, h, type VNode } from 'vue'
import { useUploadStore } from '../stores'
import { storeToRefs } from 'pinia'
import type { UploadTask } from '../types'

const emit = defineEmits<{
  (e: 'toggle'): void
}>()

const uploadStore = useUploadStore()
const { 
  tasks, isPaused, totalCount, completedCount, failedCount, 
  overallProgress, totalSize, uploadedSize 
} = storeToRefs(uploadStore)

// 格式化大小
function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 格式化速度
function formatSpeed(bytesPerSec: number): string {
  return formatSize(bytesPerSec) + '/s'
}

// 状态标签
function getStatusTag(status: UploadTask['status']) {
  const map = {
    pending: { type: 'default' as const, text: '等待中', icon: TimeOutline },
    uploading: { type: 'info' as const, text: '上传中', icon: CloudUploadOutline },
    completed: { type: 'success' as const, text: '已完成', icon: CheckmarkCircleOutline },
    failed: { type: 'error' as const, text: '失败', icon: CloseCircleOutline },
    paused: { type: 'warning' as const, text: '已暂停', icon: PauseOutline }
  }
  return map[status]
}

// 表格列
const columns = [
  {
    title: '文件名',
    key: 'fileName',
    ellipsis: { tooltip: true },
    width: 200
  },
  {
    title: '大小',
    key: 'size',
    width: 80,
    render(row: UploadTask) {
      return formatSize(row.size)
    }
  },
  {
    title: '进度',
    key: 'progress',
    width: 150,
    render(row: UploadTask) {
      if (row.status === 'completed') {
        return h(NProgress, { 
          type: 'line', 
          percentage: 100, 
          status: 'success',
          height: 6,
          showIndicator: false
        })
      }
      if (row.status === 'failed') {
        return h(NProgress, { 
          type: 'line', 
          percentage: row.progress, 
          status: 'error',
          height: 6,
          showIndicator: false
        })
      }
      return h(NProgress, { 
        type: 'line', 
        percentage: row.progress,
        height: 6,
        showIndicator: false
      })
    }
  },
  {
    title: '速度',
    key: 'speed',
    width: 100,
    render(row: UploadTask) {
      if (row.status !== 'uploading') return '-'
      return formatSpeed(row.speed)
    }
  },
  {
    title: '状态',
    key: 'status',
    width: 90,
    render(row: UploadTask) {
      const tag = getStatusTag(row.status)
      return h(NTag, { type: tag.type, size: 'small' }, { default: () => tag.text })
    }
  },
  {
    title: '错误信息',
    key: 'error',
    width: 180,
    render(row: UploadTask) {
      if (!row.error) return ''
      return h(NText, { depth: '3', style: 'font-size: 12px' }, { default: () => row.error })
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 100,
    render(row: UploadTask) {
      const buttons: VNode[] = []
      
      if (row.status === 'failed') {
        buttons.push(
          h(NButton, { 
            quaternary: true, 
            size: 'tiny',
            onClick: () => uploadStore.retryTask(row.id)
          }, { 
            icon: () => h(NIcon, null, { default: () => h(RefreshOutline) })
          })
        )
      }
      
      if (row.status === 'uploading') {
        buttons.push(
          h(NButton, { 
            quaternary: true, 
            size: 'tiny',
            onClick: () => uploadStore.pauseTask(row.id)
          }, { 
            icon: () => h(NIcon, null, { default: () => h(PauseOutline) })
          })
        )
      }
      
      if (row.status === 'paused') {
        buttons.push(
          h(NButton, { 
            quaternary: true, 
            size: 'tiny',
            onClick: () => uploadStore.resumeTask(row.id)
          }, { 
            icon: () => h(NIcon, null, { default: () => h(PlayOutline) })
          })
        )
      }
      
      buttons.push(
        h(NButton, { 
          quaternary: true, 
          size: 'tiny',
          onClick: () => uploadStore.removeTask(row.id)
        }, { 
          icon: () => h(NIcon, null, { default: () => h(TrashOutline) })
        })
      )
      
      return h(NSpace, { size: 0 }, { default: () => buttons })
    }
  }
]
</script>

<template>
  <div class="upload-queue">
    <!-- 头部汇总 -->
    <div class="queue-header">
      <div class="header-left">
        <NText strong>上传队列</NText>
        <NText depth="3" style="margin-left: 12px;">
          {{ completedCount }}/{{ totalCount }} 完成
          <template v-if="failedCount > 0">
            · <NText type="error">{{ failedCount }} 失败</NText>
          </template>
        </NText>
        <NProgress
          v-if="totalCount > 0"
          type="line"
          :percentage="overallProgress"
          :height="4"
          :show-indicator="false"
          style="width: 120px; margin-left: 12px;"
        />
      </div>
      
      <div class="header-right">
        <NSpace :size="4">
          <NButton
            v-if="isPaused"
            quaternary
            size="small"
            @click="uploadStore.resumeAll"
          >
            <template #icon>
              <NIcon><PlayOutline /></NIcon>
            </template>
            继续全部
          </NButton>
          <NButton
            v-else
            quaternary
            size="small"
            @click="uploadStore.pauseAll"
            :disabled="totalCount === 0"
          >
            <template #icon>
              <NIcon><PauseOutline /></NIcon>
            </template>
            暂停全部
          </NButton>
          
          <NButton
            quaternary
            size="small"
            @click="uploadStore.retryAllFailed"
            :disabled="failedCount === 0"
          >
            <template #icon>
              <NIcon><RefreshOutline /></NIcon>
            </template>
            重试失败
          </NButton>
          
          <NPopconfirm @positive-click="uploadStore.clearAll">
            <template #trigger>
              <NButton quaternary size="small" :disabled="totalCount === 0">
                <template #icon>
                  <NIcon><TrashOutline /></NIcon>
                </template>
                清空
              </NButton>
            </template>
            确定清空所有上传任务吗？
          </NPopconfirm>
          
          <NButton quaternary size="small" @click="emit('toggle')">
            <template #icon>
              <NIcon>
                <ChevronDownOutline />
              </NIcon>
            </template>
          </NButton>
        </NSpace>
      </div>
    </div>
    
    <!-- 任务列表 -->
    <div class="queue-content">
      <NDataTable
        :columns="columns"
        :data="tasks"
        :row-key="(row: UploadTask) => row.id"
        size="small"
        flex-height
        style="height: 100%;"
        :pagination="false"
      />
    </div>
  </div>
</template>

<style scoped>
.upload-queue {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.queue-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  border-bottom: 1px solid #E5E7EB;
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
}

.queue-content {
  flex: 1;
  min-height: 0;
  padding: 0 8px;
}
</style>
