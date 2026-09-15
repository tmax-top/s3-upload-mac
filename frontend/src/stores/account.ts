import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { AccountGroup } from '../types'

const STORAGE_KEY = 's3-upload-mac-accounts'

export const useAccountStore = defineStore('account', () => {
  // 状态
  const accounts = ref<AccountGroup[]>([])
  const currentAccountId = ref<string | null>(null)

  // 计算属性
  const currentAccount = computed(() => {
    return accounts.value.find(a => a.id === currentAccountId.value) || null
  })

  // 从 localStorage 加载
  function loadAccounts() {
    try {
      const data = localStorage.getItem(STORAGE_KEY)
      if (data) {
        accounts.value = JSON.parse(data)
        // 自动选择第一个账号
        if (accounts.value.length > 0 && !currentAccountId.value) {
          currentAccountId.value = accounts.value[0].id
        }
      }
      
      // 开发模式下，如果没有账号，添加测试账号
      if (accounts.value.length === 0 && import.meta.env.DEV) {
        const now = Date.now()
        const testAccount: AccountGroup = {
          id: 'test-account-1',
          name: '测试账号 (香港)',
          accessKey: 'xxxxxxx',
          secretKey: 'xxxxxxx',
          region: 'ap-east-1',
          createdAt: now,
          updatedAt: now
        }
        accounts.value.push(testAccount)
        currentAccountId.value = testAccount.id
        saveAccounts()
      }
    } catch (e) {
      console.error('Failed to load accounts:', e)
    }
  }

  // 保存到 localStorage
  function saveAccounts() {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(accounts.value))
    } catch (e) {
      console.error('Failed to save accounts:', e)
    }
  }

  // 生成唯一 ID
  function generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2)
  }

  // 添加账号组
  function addAccount(account: Omit<AccountGroup, 'id' | 'createdAt' | 'updatedAt'>) {
    const now = Date.now()
    const newAccount: AccountGroup = {
      ...account,
      id: generateId(),
      createdAt: now,
      updatedAt: now
    }
    accounts.value.push(newAccount)
    saveAccounts()
    
    // 如果是第一个账号，自动选中
    if (accounts.value.length === 1) {
      currentAccountId.value = newAccount.id
    }
    
    return newAccount
  }

  // 更新账号组
  function updateAccount(id: string, updates: Partial<Omit<AccountGroup, 'id' | 'createdAt'>>) {
    const index = accounts.value.findIndex(a => a.id === id)
    if (index !== -1) {
      accounts.value[index] = {
        ...accounts.value[index],
        ...updates,
        updatedAt: Date.now()
      }
      saveAccounts()
      return accounts.value[index]
    }
    return null
  }

  // 删除账号组
  function deleteAccount(id: string) {
    const index = accounts.value.findIndex(a => a.id === id)
    if (index !== -1) {
      accounts.value.splice(index, 1)
      saveAccounts()
      
      // 如果删除的是当前选中的账号，切换到第一个
      if (currentAccountId.value === id) {
        currentAccountId.value = accounts.value[0]?.id || null
      }
      return true
    }
    return false
  }

  // 切换当前账号
  function setCurrentAccount(id: string) {
    if (accounts.value.find(a => a.id === id)) {
      currentAccountId.value = id
    }
  }

  // 初始化
  loadAccounts()

  return {
    accounts,
    currentAccountId,
    currentAccount,
    addAccount,
    updateAccount,
    deleteAccount,
    setCurrentAccount,
    loadAccounts
  }
})
