<script lang="ts" setup>
import { 
  NButton, NIcon, NInput, NSpace, NBreadcrumb, NBreadcrumbItem, 
  NDataTable, NEmpty, NSpin, NDropdown, NText, NModal, NCard, useMessage, useDialog
} from 'naive-ui'
import { 
  CloudUploadOutline, FolderOpenOutline, RefreshOutline, 
  SearchOutline, FolderOutline, DocumentOutline, ImageOutline,
  ChevronForwardOutline, AddOutline, TrashOutline
} from '@vicons/ionicons5'
import { computed, ref, watch, h, onMounted, onUnmounted } from 'vue'
import { useS3Store, useUploadStore, useAccountStore } from '../stores'
import { storeToRefs } from 'pinia'
import type { S3Object, ListObjectsResponse } from '../types'
import { 
  listObjects, listAllObjects, createFolder, selectFiles, selectFolder, 
  getFolderFiles, uploadFile, onUploadProgress, getEnvironment,
  deleteObject, deleteObjects
} from '../composables/api'

const message = useMessage()
const dialog = useDialog()
const s3Store = useS3Store()
const uploadStore = useUploadStore()
const accountStore = useAccountStore()

const { currentBucket, currentPrefix, objects, isLoadingObjects, breadcrumbs, isTruncated, selectedObject, continuationToken } = storeToRefs(s3Store)
const { currentAccount } = storeToRefs(accountStore)

// 搜索
const searchText = ref('')
const targetPrefix = ref('')

// 新建文件夹弹窗
const showNewFolderModal = ref(false)
const newFolderName = ref('')
const isCreatingFolder = ref(false)
const isDeleting = ref(false)

// 过滤后的对象列表
const filteredObjects = computed(() => {
  console.log('[filteredObjects] objects.value:', objects.value?.length, objects.value)
  if (!searchText.value) return objects.value
  const search = searchText.value.toLowerCase()
  return objects.value.filter(obj => obj.key.toLowerCase().includes(search))
})

// 表格列定义
const columns = [
  {
    title: '名称',
    key: 'key',
    ellipsis: { tooltip: true },
    render(row: S3Object) {
      const name = row.key.replace(currentPrefix.value, '').replace(/\/$/, '')
      const icon = row.isFolder ? FolderOutline : getFileIcon(row.key)
      return h('div', { 
        style: { display: 'flex', alignItems: 'center', gap: '8px' }
      }, [
        h(NIcon, { size: 18, color: row.isFolder ? '#F59E0B' : '#64748B' }, { default: () => h(icon) }),
        h(NText, null, { default: () => name })
      ])
    }
  },
  {
    title: '类型',
    key: 'type',
    width: 100,
    render(row: S3Object) {
      if (row.isFolder) return '文件夹'
      const ext = row.key.split('.').pop()?.toUpperCase() || '-'
      return ext
    }
  },
  {
    title: '大小',
    key: 'size',
    width: 100,
    render(row: S3Object) {
      if (row.isFolder) return '-'
      return formatSize(row.size)
    }
  },
  {
    title: '修改时间',
    key: 'lastModified',
    width: 180,
    render(row: S3Object) {
      if (row.isFolder) return '-'
      return formatDate(row.lastModified)
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 80,
    render(row: S3Object) {
      return h(NButton, {
        quaternary: true,
        circle: true,
        size: 'small',
        onClick: (e: Event) => {
          e.stopPropagation()
          confirmDelete(row)
        }
      }, {
        icon: () => h(NIcon, { color: '#EF4444' }, { default: () => h(TrashOutline) })
      })
    }
  }
]

// 获取文件图标
function getFileIcon(key: string) {
  const ext = key.split('.').pop()?.toLowerCase()
  const imageExts = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'bmp', 'ico']
  if (imageExts.includes(ext || '')) return ImageOutline
  return DocumentOutline
}

// 格式化文件大小
function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 格式化日期
function formatDate(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleString('zh-CN')
  } catch {
    return dateStr
  }
}

// 监听 Bucket 变化，加载对象
watch(currentBucket, async (bucket) => {
  if (bucket) {
    await loadObjects()
  }
}, { immediate: true })

// 监听前缀变化，加载对象
watch(currentPrefix, async () => {
  if (currentBucket.value) {
    await loadObjects()
  }
})

// 监听上传完成事件，刷新列表
function handleUploadComplete() {
  console.log('[MainContent] Upload complete, refreshing list...')
  loadObjects()
}

onMounted(() => {
  window.addEventListener('upload-complete', handleUploadComplete)
})

onUnmounted(() => {
  window.removeEventListener('upload-complete', handleUploadComplete)
})

// 加载对象列表
async function loadObjects() {
  console.log('[loadObjects] called, bucket:', currentBucket.value, 'account:', currentAccount.value?.name)
  if (!currentBucket.value || !currentAccount.value) {
    console.log('[loadObjects] skipped - no bucket or account')
    return
  }
  s3Store.isLoadingObjects = true
  try {
    const result = await listObjects(
      currentAccount.value,
      currentBucket.value,
      currentPrefix.value
    )
    console.log('[loadObjects] API result:', result)
    console.log('[loadObjects] objects count:', result.objects?.length)
    s3Store.setObjects(result)
    console.log('[loadObjects] after setObjects, store objects:', s3Store.objects.length)
  } catch (e: any) {
    console.error('Failed to load objects:', e)
    message.error('加载对象列表失败: ' + (e.message || e))
  } finally {
    s3Store.isLoadingObjects = false
  }
}

// 加载更多（分页）
async function loadMore() {
  if (!currentBucket.value || !currentAccount.value || !continuationToken.value) return
  s3Store.isLoadingObjects = true
  try {
    const result = await listObjects(
      currentAccount.value,
      currentBucket.value,
      currentPrefix.value,
      continuationToken.value
    )
    s3Store.appendObjects(result)
  } catch (e: any) {
    console.error('Failed to load more:', e)
    message.error('加载更多失败: ' + (e.message || e))
  } finally {
    s3Store.isLoadingObjects = false
  }
}

// 点击行
function handleRowClick(row: S3Object) {
  if (row.isFolder) {
    s3Store.navigateInto(row.key)
  } else {
    s3Store.selectObject(row)
  }
}

// 点击面包屑
function handleBreadcrumbClick(prefix: string) {
  s3Store.setCurrentPrefix(prefix)
}

// 上传文件
async function handleUploadFiles() {
  if (!currentAccount.value || !currentBucket.value) {
    message.warning('请先选择 Bucket')
    return
  }
  
  const env = getEnvironment()
  if (env === 'browser') {
    message.info('浏览器模式下无法选择文件，请在 Wails 应用中使用')
    return
  }
  
  try {
    const files = await selectFiles()
    if (!files || files.length === 0) return
    
    // 添加上传任务
    for (const filePath of files) {
      const fileName = filePath.split('/').pop() || filePath.split('\\').pop() || 'file'
      const prefix = targetPrefix.value || currentPrefix.value
      const s3Key = prefix + fileName
      
      uploadStore.addTask({
        fileName,
        filePath,
        s3Key,
        size: 0 // 实际大小在后端获取
      })
    }
    
    message.success(`已添加 ${files.length} 个文件到上传队列`)
    // TODO: 启动上传
  } catch (e: any) {
    message.error('选择文件失败: ' + (e.message || e))
  }
}

// 上传文件夹
async function handleUploadFolder() {
  if (!currentAccount.value || !currentBucket.value) {
    message.warning('请先选择 Bucket')
    return
  }
  
  const env = getEnvironment()
  if (env === 'browser') {
    message.info('浏览器模式下无法选择文件夹，请在 Wails 应用中使用')
    return
  }
  
  try {
    const folderPath = await selectFolder()
    if (!folderPath) return
    
    const files = await getFolderFiles(folderPath)
    if (!files || files.length === 0) {
      message.warning('文件夹为空')
      return
    }
    
    // 获取文件夹名作为前缀
    const folderName = folderPath.split('/').pop() || folderPath.split('\\').pop() || 'folder'
    const basePrefix = targetPrefix.value || currentPrefix.value
    
    // 添加上传任务
    for (const file of files) {
      const s3Key = basePrefix + folderName + '/' + file.relativePath
      
      uploadStore.addTask({
        fileName: file.name,
        filePath: file.path,
        s3Key,
        size: file.size
      })
    }
    
    message.success(`已添加 ${files.length} 个文件到上传队列`)
    // TODO: 启动上传
  } catch (e: any) {
    message.error('选择文件夹失败: ' + (e.message || e))
  }
}

// 新建文件夹
async function handleCreateFolder() {
  showNewFolderModal.value = true
  newFolderName.value = ''
}

// 确认新建文件夹
async function confirmCreateFolder() {
  if (!newFolderName.value.trim()) {
    message.warning('请输入文件夹名称')
    return
  }
  
  if (!currentAccount.value || !currentBucket.value) {
    message.warning('请先选择 Bucket')
    return
  }
  
  isCreatingFolder.value = true
  try {
    const prefix = currentPrefix.value + newFolderName.value.trim()
    await createFolder(currentAccount.value, currentBucket.value, prefix)
    message.success('文件夹创建成功')
    showNewFolderModal.value = false
    // 刷新列表
    await loadObjects()
  } catch (e: any) {
    message.error('创建文件夹失败: ' + (e.message || e))
  } finally {
    isCreatingFolder.value = false
  }
}

// 刷新
function handleRefresh() {
  loadObjects()
}

// 确认删除
function confirmDelete(obj: S3Object) {
  const name = obj.key.replace(currentPrefix.value, '').replace(/\/$/, '')
  const isFolder = obj.isFolder
  
  dialog.warning({
    title: isFolder ? '删除文件夹' : '删除文件',
    content: isFolder 
      ? `确定要删除文件夹 "${name}" 吗？这将删除该文件夹及其所有内容。`
      : `确定要删除文件 "${name}" 吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      await handleDelete(obj)
    }
  })
}

// 执行删除
async function handleDelete(obj: S3Object) {
  if (!currentAccount.value || !currentBucket.value) return
  
  isDeleting.value = true
  try {
    if (obj.isFolder) {
      // 删除文件夹：使用 listAllObjects 递归列出所有子对象，然后批量删除
      const allKeys: string[] = []
      let token: string | undefined = undefined
      
      // 递归列出文件夹下所有对象（不使用 delimiter）
      do {
        const result: ListObjectsResponse = await listAllObjects(
          currentAccount.value!,
          currentBucket.value,
          obj.key,
          token,
          1000
        )
        for (const item of result.objects) {
          allKeys.push(item.key)
        }
        token = result.continuationToken
      } while (token)
      
      if (allKeys.length > 0) {
        await deleteObjects(currentAccount.value, currentBucket.value, allKeys)
      }
      
      message.success(`已删除文件夹及 ${allKeys.length} 个对象`)
    } else {
      // 删除单个文件
      await deleteObject(currentAccount.value, currentBucket.value, obj.key)
      message.success('文件已删除')
    }
    
    // 如果删除的是当前选中的对象，清除选中
    if (selectedObject.value?.key === obj.key) {
      s3Store.selectObject(null)
    }
    
    // 刷新列表
    await loadObjects()
  } catch (e: any) {
    message.error('删除失败: ' + (e.message || e))
  } finally {
    isDeleting.value = false
  }
}
</script>

<template>
  <div class="main-content">
    <!-- 无 Bucket 选中时的空状态 -->
    <div v-if="!currentBucket" class="empty-state">
      <NEmpty description="请在左侧选择一个 Bucket">
        <template #icon>
          <NIcon :size="64" color="#CBD5E1">
            <FolderOpenOutline />
          </NIcon>
        </template>
      </NEmpty>
    </div>
    
    <!-- 有 Bucket 选中时显示内容 -->
    <template v-else>
      <!-- 操作栏 -->
      <div class="toolbar">
        <NSpace>
          <NDropdown
            trigger="click"
            :options="[
              { label: '上传文件', key: 'files' },
              { label: '上传文件夹', key: 'folder' }
            ]"
            @select="(key: string) => key === 'files' ? handleUploadFiles() : handleUploadFolder()"
          >
            <NButton type="primary">
              <template #icon>
                <NIcon><CloudUploadOutline /></NIcon>
              </template>
              上传
            </NButton>
          </NDropdown>
          
          <NButton @click="handleCreateFolder">
            <template #icon>
              <NIcon><AddOutline /></NIcon>
            </template>
            新建文件夹
          </NButton>
          
          <NButton @click="handleRefresh" :loading="isLoadingObjects">
            <template #icon>
              <NIcon><RefreshOutline /></NIcon>
            </template>
            刷新
          </NButton>
        </NSpace>
        
        <NSpace>
          <NInput
            v-model:value="targetPrefix"
            placeholder="目标前缀（可选）"
            style="width: 200px;"
            size="small"
          />
          <NInput
            v-model:value="searchText"
            placeholder="搜索..."
            style="width: 180px;"
            size="small"
            clearable
          >
            <template #prefix>
              <NIcon><SearchOutline /></NIcon>
            </template>
          </NInput>
        </NSpace>
      </div>
      
      <!-- 面包屑导航 -->
      <div class="breadcrumb-bar">
        <NBreadcrumb>
          <NBreadcrumbItem @click="s3Store.setCurrentPrefix('')">
            <NIcon><FolderOutline /></NIcon>
            {{ currentBucket }}
          </NBreadcrumbItem>
          <NBreadcrumbItem
            v-for="crumb in breadcrumbs"
            :key="crumb.prefix"
            @click="handleBreadcrumbClick(crumb.prefix)"
          >
            {{ crumb.label }}
          </NBreadcrumbItem>
        </NBreadcrumb>
      </div>
      
      <!-- 对象列表 -->
      <div class="object-list">
        <NSpin :show="isLoadingObjects" class="object-list-spin">
        <NDataTable
            :columns="columns"
            :data="filteredObjects"
            :row-key="(row: S3Object) => row.key"
            :row-props="(row: S3Object) => ({
              style: { cursor: 'pointer' },
              class: selectedObject?.key === row.key ? 'selected-row' : '',
              onClick: () => handleRowClick(row)
            })"
            striped
            size="small"
            flex-height
            class="object-table"
          />
        </NSpin>
        
        <!-- 加载更多 -->
        <div v-if="isTruncated" class="load-more">
          <NButton text @click="loadMore">
            <NIcon><ChevronForwardOutline /></NIcon>
            加载更多
          </NButton>
        </div>
      </div>
    </template>
    
    <!-- 新建文件夹弹窗 -->
    <NModal v-model:show="showNewFolderModal">
      <NCard title="新建文件夹" style="width: 400px;" :bordered="false" closable @close="showNewFolderModal = false">
        <NInput v-model:value="newFolderName" placeholder="请输入文件夹名称" @keyup.enter="confirmCreateFolder" />
        <template #footer>
          <NSpace justify="end">
            <NButton @click="showNewFolderModal = false">取消</NButton>
            <NButton type="primary" :loading="isCreatingFolder" @click="confirmCreateFolder">创建</NButton>
          </NSpace>
        </template>
      </NCard>
    </NModal>
  </div>
</template>

<style scoped>
.main-content {
  height: 100%;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
}

.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  flex-shrink: 0;
}

.breadcrumb-bar {
  padding: 8px 12px;
  background: #F8FAFC;
  border-radius: 6px;
  margin-bottom: 12px;
  flex-shrink: 0;
}

.breadcrumb-bar :deep(.n-breadcrumb-item) {
  cursor: pointer;
}

.object-list {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.object-list-spin {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.object-list-spin :deep(.n-spin-container) {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.object-list-spin :deep(.n-spin-content) {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.object-table {
  flex: 1;
  min-height: 0;
}

.load-more {
  text-align: center;
  padding: 12px;
  flex-shrink: 0;
}

:deep(.selected-row) {
  background-color: #E0E7FF !important;
}
</style>
