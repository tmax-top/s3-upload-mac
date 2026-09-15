import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { AppSettings } from '../types'

const STORAGE_KEY = 's3-upload-mac-settings'

const defaultSettings: AppSettings = {
  parallelUploads: 3,
  chunkSize: 5 * 1024 * 1024, // 5MB
  chunkThreshold: 100 * 1024 * 1024, // 100MB
  timeout: 30000, // 30s
  retryCount: 3
}

export const useSettingsStore = defineStore('settings', () => {
  const settings = ref<AppSettings>({ ...defaultSettings })

  // 加载设置
  function loadSettings() {
    try {
      const data = localStorage.getItem(STORAGE_KEY)
      if (data) {
        settings.value = { ...defaultSettings, ...JSON.parse(data) }
      }
    } catch (e) {
      console.error('Failed to load settings:', e)
    }
  }

  // 保存设置
  function saveSettings() {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(settings.value))
    } catch (e) {
      console.error('Failed to save settings:', e)
    }
  }

  // 更新设置
  function updateSettings(updates: Partial<AppSettings>) {
    settings.value = { ...settings.value, ...updates }
    saveSettings()
  }

  // 重置为默认
  function resetToDefaults() {
    settings.value = { ...defaultSettings }
    saveSettings()
  }

  // 初始化
  loadSettings()

  return {
    settings,
    updateSettings,
    resetToDefaults,
    loadSettings
  }
})
