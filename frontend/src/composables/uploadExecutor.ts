/**
 * 上传执行器
 * 监听上传队列，自动执行上传任务
 */

import { watch, onUnmounted, ref } from 'vue'
import { useUploadStore } from '../stores/upload'
import { useSettingsStore } from '../stores/settings'
import { useAccountStore } from '../stores/account'
import { useS3Store } from '../stores/s3'
import { uploadFile, onUploadProgress, getEnvironment } from './api'

// 执行器状态
const isRunning = ref(false)
const activeUploads = ref<Set<string>>(new Set())

/**
 * 启动上传执行器
 */
export function useUploadExecutor() {
  const uploadStore = useUploadStore()
  const settingsStore = useSettingsStore()
  const accountStore = useAccountStore()
  const s3Store = useS3Store()

  // 注册进度事件监听
  let unsubscribeProgress: (() => void) | null = null
  let refreshPending = false

  // 刷新对象列表（防抖 + 延迟等待 S3 一致性）
  function scheduleRefresh() {
    if (refreshPending) return
    refreshPending = true
    // 延迟 2 秒刷新，等待 S3 最终一致性
    setTimeout(() => {
      refreshPending = false
      // 触发刷新事件
      window.dispatchEvent(new CustomEvent('upload-complete'))
    }, 2000)
  }

  function setupProgressListener() {
    unsubscribeProgress = onUploadProgress((progress: any) => {
      if (progress.taskId) {
        uploadStore.updateTaskProgress(
          progress.taskId,
          progress.percentage,
          progress.speed
        )
        
        // 上传完成
        if (progress.percentage >= 100) {
          uploadStore.completeTask(progress.taskId)
          activeUploads.value.delete(progress.taskId)
          // 触发刷新
          scheduleRefresh()
          // 尝试执行下一个任务
          processQueue()
        }
      }
    })
  }

  /**
   * 处理队列，执行待处理任务
   */
  async function processQueue() {
    if (uploadStore.isPaused) return
    
    const maxParallel = settingsStore.settings.parallelUploads
    const currentActive = activeUploads.value.size
    
    // 检查是否可以启动更多任务
    if (currentActive >= maxParallel) return
    
    // 获取待处理任务
    const pendingTasks = uploadStore.pendingTasks
    const slotsAvailable = maxParallel - currentActive
    const tasksToStart = pendingTasks.slice(0, slotsAvailable)
    
    if (tasksToStart.length === 0) return

    // 检查当前账号和 bucket
    const account = accountStore.currentAccount
    const bucket = s3Store.currentBucket
    
    if (!account || !bucket) {
      console.warn('[UploadExecutor] No account or bucket selected')
      return
    }

    // 启动任务
    for (const task of tasksToStart) {
      if (activeUploads.value.has(task.id)) continue
      
      activeUploads.value.add(task.id)
      uploadStore.updateTaskProgress(task.id, 0, 0) // 标记为 uploading
      
      // 执行上传
      executeUpload(task.id, task.filePath, task.s3Key, account, bucket)
    }
  }

  /**
   * 执行单个上传任务
   */
  async function executeUpload(
    taskId: string,
    localPath: string,
    s3Key: string,
    account: any,
    bucket: string
  ) {
    try {
      console.log(`[UploadExecutor] Starting upload: ${localPath} -> ${s3Key}`)
      
      await uploadFile(account, bucket, taskId, localPath, s3Key)
      
      // 如果是浏览器模式（Mock），手动完成任务
      if (getEnvironment() === 'browser') {
        // 模拟进度更新
        for (let i = 0; i <= 100; i += 20) {
          await new Promise(r => setTimeout(r, 200))
          uploadStore.updateTaskProgress(taskId, i, 1024 * 100)
        }
        uploadStore.completeTask(taskId)
        activeUploads.value.delete(taskId)
        processQueue()
      }
      
    } catch (error: any) {
      console.error(`[UploadExecutor] Upload failed:`, error)
      uploadStore.failTask(taskId, error.message || 'Upload failed')
      
      // 发送调试日志
      window.dispatchEvent(new CustomEvent('s3-debug', {
        detail: { type: 'error', message: `上传失败: ${error.message}`, data: error }
      }))
      
      activeUploads.value.delete(taskId)
      processQueue()
    }
  }

  /**
   * 监听队列变化
   */
  function startWatching() {
    if (isRunning.value) return
    isRunning.value = true
    
    setupProgressListener()
    
    // 监听待处理任务
    watch(
      () => uploadStore.pendingTasks.length,
      () => {
        if (!uploadStore.isPaused) {
          processQueue()
        }
      },
      { immediate: true }
    )
    
    // 监听暂停状态
    watch(
      () => uploadStore.isPaused,
      (paused) => {
        if (!paused) {
          processQueue()
        }
      }
    )
  }

  /**
   * 停止监听
   */
  function stopWatching() {
    isRunning.value = false
    if (unsubscribeProgress) {
      unsubscribeProgress()
      unsubscribeProgress = null
    }
  }

  // 组件卸载时清理
  onUnmounted(() => {
    stopWatching()
  })

  return {
    isRunning,
    activeUploads,
    startWatching,
    stopWatching,
    processQueue
  }
}

/**
 * 获取执行器状态
 */
export function getExecutorState() {
  return {
    isRunning: isRunning.value,
    activeCount: activeUploads.value.size
  }
}
