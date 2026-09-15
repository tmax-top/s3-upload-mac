<script lang="ts" setup>
import { NSelect, NButton, NIcon, NInput, NList, NListItem, NText, NEmpty, NSpin, NDivider, NPopconfirm, useMessage } from 'naive-ui'
import { AddOutline, CreateOutline, TrashOutline, RefreshOutline, FlaskOutline, FolderOutline } from '@vicons/ionicons5'
import { computed, ref, watch, nextTick } from 'vue'
import { useAccountStore, useS3Store } from '../stores'
import AccountModal from './AccountModal.vue'
import { storeToRefs } from 'pinia'
import { listBuckets, testConnection as apiTestConnection } from '../composables/api'

const message = useMessage()
const accountStore = useAccountStore()
const s3Store = useS3Store()

const { accounts, currentAccount, currentAccountId } = storeToRefs(accountStore)
const { buckets, currentBucket, isLoadingBuckets } = storeToRefs(s3Store)

// 账号选项
const accountOptions = computed(() => 
  accounts.value.map(a => ({ label: a.name, value: a.id }))
)

// 弹窗状态
const showAccountModal = ref(false)
const editingAccount = ref<any>(null)
const isTesting = ref(false)

// Bucket 搜索
const bucketSearch = ref('')
const filteredBuckets = computed(() => {
  if (!bucketSearch.value) return buckets.value
  const search = bucketSearch.value.toLowerCase()
  return buckets.value.filter(b => b.name.toLowerCase().includes(search))
})

// 切换账号时刷新 Bucket 列表
watch(currentAccountId, async (newId, oldId) => {
  if (newId && newId !== oldId) {
    // 切换账号时重置 S3 状态
    s3Store.reset()
    await loadBuckets()
  }
}, { immediate: true })

// 加载 Bucket 列表
async function loadBuckets() {
  if (!currentAccount.value) return
  
  // 先清空当前 bucket，确保重新加载
  const prevBucket = s3Store.currentBucket
  s3Store.currentBucket = null
  s3Store.objects = []
  
  // 如果账号配置了指定 Bucket，直接使用，不调用 ListBuckets
  if (currentAccount.value.bucket) {
    const bucketName = currentAccount.value.bucket
    s3Store.setBuckets([{ name: bucketName }])
    await nextTick()
    s3Store.setCurrentBucket(bucketName)
    return
  }
  
  // 否则调用 ListBuckets API
  s3Store.isLoadingBuckets = true
  try {
    const result = await listBuckets(currentAccount.value)
    s3Store.setBuckets(result)
    
    // 如果有 Bucket，自动选中第一个
    if (result.length > 0) {
      await nextTick()
      s3Store.setCurrentBucket(result[0].name)
    }
  } catch (e: any) {
    console.error('Failed to load buckets:', e)
    message.error('加载 Bucket 列表失败: ' + (e.message || e))
    // 恢复之前的 bucket
    if (prevBucket) {
      s3Store.setCurrentBucket(prevBucket)
    }
  } finally {
    s3Store.isLoadingBuckets = false
  }
}

// 选择 Bucket - 确保触发 watch
function selectBucket(name: string) {
  // 先设为 null 强制触发 watch，再设置目标 bucket
  if (s3Store.currentBucket === name) {
    s3Store.currentBucket = null
  }
  s3Store.setCurrentBucket(name)
}

// 新增账号
function openAddAccount() {
  editingAccount.value = null
  showAccountModal.value = true
}

// 编辑账号
function openEditAccount() {
  if (currentAccount.value) {
    editingAccount.value = { ...currentAccount.value }
    showAccountModal.value = true
  }
}

// 删除账号
function deleteCurrentAccount() {
  if (currentAccountId.value) {
    accountStore.deleteAccount(currentAccountId.value)
    s3Store.reset()
  }
}

// 测试连接
async function handleTestConnection() {
  if (!currentAccount.value) return
  isTesting.value = true
  try {
    await apiTestConnection(currentAccount.value)
    const scope = currentAccount.value.bucket
      ? `（桶级权限 · ${currentAccount.value.bucket}）`
      : '（账号级权限 · ListBuckets）'
    message.success('连接成功！' + scope, { duration: 4000 })
  } catch (e: any) {
    // 后端返回的文案已自带原因，这里不再拼「连接失败」前缀，避免误导
    message.error(e.message || String(e), { duration: 8000 })
  } finally {
    isTesting.value = false
  }
}

// 保存账号
function handleAccountSave(data: any) {
  if (editingAccount.value) {
    accountStore.updateAccount(editingAccount.value.id, data)
  } else {
    accountStore.addAccount(data)
  }
  showAccountModal.value = false
}
</script>

<template>
  <div class="sidebar-container">
    <!-- 账号组选择 -->
    <div class="section">
      <div class="section-header">
        <NText strong>账号组</NText>
        <div class="section-actions">
          <NButton quaternary size="small" @click="openAddAccount">
            <template #icon>
              <NIcon><AddOutline /></NIcon>
            </template>
          </NButton>
        </div>
      </div>
      
      <NSelect
        v-model:value="currentAccountId"
        :options="accountOptions"
        placeholder="选择账号组"
        size="small"
        style="margin-bottom: 8px;"
      />
      
      <div class="account-actions" v-if="currentAccount">
        <NButton quaternary size="tiny" @click="openEditAccount">
          <template #icon>
            <NIcon :size="14"><CreateOutline /></NIcon>
          </template>
          编辑
        </NButton>
        <NButton quaternary size="tiny" @click="handleTestConnection" :loading="isTesting">
          <template #icon>
            <NIcon :size="14"><FlaskOutline /></NIcon>
          </template>
          测试
        </NButton>
        <NPopconfirm @positive-click="deleteCurrentAccount">
          <template #trigger>
            <NButton quaternary size="tiny" type="error">
              <template #icon>
                <NIcon :size="14"><TrashOutline /></NIcon>
              </template>
              删除
            </NButton>
          </template>
          确定删除账号组 "{{ currentAccount.name }}" 吗？
        </NPopconfirm>
      </div>
    </div>
    
    <NDivider style="margin: 12px 0;" />
    
    <!-- Bucket 列表 -->
    <div class="section bucket-section">
      <div class="section-header">
        <NText strong>Bucket 列表</NText>
        <NButton quaternary size="small" @click="loadBuckets" :loading="isLoadingBuckets">
          <template #icon>
            <NIcon><RefreshOutline /></NIcon>
          </template>
        </NButton>
      </div>
      
      <NInput
        v-model:value="bucketSearch"
        placeholder="搜索 Bucket..."
        size="small"
        clearable
        style="margin-bottom: 8px;"
      />
      
      <NSpin :show="isLoadingBuckets">
        <div class="bucket-list">
          <NEmpty v-if="filteredBuckets.length === 0 && !isLoadingBuckets" description="暂无 Bucket" />
          <div
            v-for="bucket in filteredBuckets"
            :key="bucket.name"
            class="bucket-item"
            :class="{ active: currentBucket === bucket.name }"
            @click="selectBucket(bucket.name)"
          >
            <NIcon :size="16" class="bucket-icon">
              <FolderOutline />
            </NIcon>
            <NText class="bucket-name" :title="bucket.name">{{ bucket.name }}</NText>
          </div>
        </div>
      </NSpin>
    </div>
    
    <!-- 账号编辑弹窗 -->
    <AccountModal
      v-model:show="showAccountModal"
      :account="editingAccount"
      @save="handleAccountSave"
    />
  </div>
</template>

<style scoped>
.sidebar-container {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.section {
  flex-shrink: 0;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.section-actions {
  display: flex;
  gap: 4px;
}

.account-actions {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.bucket-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.bucket-list {
  flex: 1;
  overflow-y: auto;
  min-height: 100px;
}

.bucket-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.bucket-item:hover {
  background-color: #F1F5F9;
}

.bucket-item.active {
  background-color: #E0E7FF;
  color: #2563EB;
}

.bucket-icon {
  flex-shrink: 0;
  color: #64748B;
}

.bucket-item.active .bucket-icon {
  color: #2563EB;
}

.bucket-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}
</style>
