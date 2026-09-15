import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { UploadTask, UploadQueueState } from '../types'

export const useUploadStore = defineStore('upload', () => {
  // 状态
  const tasks = ref<UploadTask[]>([])
  const isPaused = ref(false)

  // 计算属性
  const totalCount = computed(() => tasks.value.length)
  const completedCount = computed(() => tasks.value.filter(t => t.status === 'completed').length)
  const failedCount = computed(() => tasks.value.filter(t => t.status === 'failed').length)
  const pendingTasks = computed(() => tasks.value.filter(t => t.status === 'pending'))
  const uploadingTasks = computed(() => tasks.value.filter(t => t.status === 'uploading'))
  
  const totalSize = computed(() => tasks.value.reduce((sum, t) => sum + t.size, 0))
  const uploadedSize = computed(() => {
    return tasks.value.reduce((sum, t) => {
      if (t.status === 'completed') return sum + t.size
      return sum + (t.size * t.progress / 100)
    }, 0)
  })
  
  const overallProgress = computed(() => {
    if (totalSize.value === 0) return 0
    return Math.round(uploadedSize.value / totalSize.value * 100)
  })

  // 生成任务 ID
  function generateTaskId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2)
  }

  // 添加上传任务
  function addTask(task: Omit<UploadTask, 'id' | 'progress' | 'speed' | 'status'>): UploadTask {
    const newTask: UploadTask = {
      ...task,
      id: generateTaskId(),
      progress: 0,
      speed: 0,
      status: 'pending'
    }
    tasks.value.push(newTask)
    return newTask
  }

  // 批量添加任务
  function addTasks(taskList: Omit<UploadTask, 'id' | 'progress' | 'speed' | 'status'>[]): UploadTask[] {
    return taskList.map(t => addTask(t))
  }

  // 更新任务进度
  function updateTaskProgress(taskId: string, progress: number, speed: number) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task) {
      task.progress = progress
      task.speed = speed
      if (task.status === 'pending') {
        task.status = 'uploading'
        task.startTime = Date.now()
      }
    }
  }

  // 完成任务
  function completeTask(taskId: string) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task) {
      task.progress = 100
      task.status = 'completed'
      task.endTime = Date.now()
    }
  }

  // 任务失败
  function failTask(taskId: string, error: string) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task) {
      task.status = 'failed'
      task.error = error
      task.endTime = Date.now()
    }
  }

  // 暂停任务
  function pauseTask(taskId: string) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task && task.status === 'uploading') {
      task.status = 'paused'
    }
  }

  // 恢复任务
  function resumeTask(taskId: string) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task && task.status === 'paused') {
      task.status = 'pending'
    }
  }

  // 重试失败任务
  function retryTask(taskId: string) {
    const task = tasks.value.find(t => t.id === taskId)
    if (task && task.status === 'failed') {
      task.status = 'pending'
      task.progress = 0
      task.speed = 0
      task.error = undefined
      task.startTime = undefined
      task.endTime = undefined
    }
  }

  // 重试所有失败任务
  function retryAllFailed() {
    tasks.value
      .filter(t => t.status === 'failed')
      .forEach(t => {
        t.status = 'pending'
        t.progress = 0
        t.speed = 0
        t.error = undefined
        t.startTime = undefined
        t.endTime = undefined
      })
  }

  // 移除任务
  function removeTask(taskId: string) {
    const index = tasks.value.findIndex(t => t.id === taskId)
    if (index !== -1) {
      tasks.value.splice(index, 1)
    }
  }

  // 清空已完成任务
  function clearCompleted() {
    tasks.value = tasks.value.filter(t => t.status !== 'completed')
  }

  // 清空所有任务
  function clearAll() {
    tasks.value = []
  }

  // 暂停所有
  function pauseAll() {
    isPaused.value = true
    tasks.value
      .filter(t => t.status === 'uploading')
      .forEach(t => { t.status = 'paused' })
  }

  // 恢复所有
  function resumeAll() {
    isPaused.value = false
    tasks.value
      .filter(t => t.status === 'paused')
      .forEach(t => { t.status = 'pending' })
  }

  return {
    tasks,
    isPaused,
    totalCount,
    completedCount,
    failedCount,
    pendingTasks,
    uploadingTasks,
    totalSize,
    uploadedSize,
    overallProgress,
    addTask,
    addTasks,
    updateTaskProgress,
    completeTask,
    failTask,
    pauseTask,
    resumeTask,
    retryTask,
    retryAllFailed,
    removeTask,
    clearCompleted,
    clearAll,
    pauseAll,
    resumeAll
  }
})
