<script lang="ts" setup>
import { NCard, NText, NDescriptions, NDescriptionsItem, NButton, NIcon, NEmpty, NImage, NSpace, NSpin, NTooltip, NModal } from 'naive-ui'
import { DownloadOutline, CopyOutline, DocumentOutline, ImageOutline, LinkOutline, CloseOutline, ExpandOutline, OpenOutline } from '@vicons/ionicons5'
import { computed, ref, watch } from 'vue'
import { useS3Store, useAccountStore } from '../stores'
import { storeToRefs } from 'pinia'
import { useMessage } from 'naive-ui'
import { getPresignedUrl, downloadFile, getEnvironment, headObject } from '../composables/api'

const message = useMessage()
const s3Store = useS3Store()
const accountStore = useAccountStore()

const { selectedObject, currentBucket } = storeToRefs(s3Store)
const { currentAccount } = storeToRefs(accountStore)

// 预览 URL
const previewUrl = ref<string>('')
const isLoadingPreview = ref(false)
const isDownloading = ref(false)

// 全屏预览
const showFullscreenPreview = ref(false)

// 对象元信息
const objectMetadata = ref<{ contentType: string } | null>(null)
const isLoadingMetadata = ref(false)

// 是否是图片
const isImage = computed(() => {
  if (!selectedObject.value) return false
  const ext = selectedObject.value.key.split('.').pop()?.toLowerCase()
  return ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'bmp', 'ico'].includes(ext || '')
})

// 文件名
const fileName = computed(() => {
  if (!selectedObject.value) return ''
  return selectedObject.value.key.split('/').pop() || selectedObject.value.key
})

// 监听选中对象变化，加载预览和元信息
watch(selectedObject, async (obj) => {
  previewUrl.value = ''
  objectMetadata.value = null
  
  if (!obj || obj.isFolder) return
  
  // 加载元信息（通过后端 HeadObject API 获取 Content-Type）
  if (currentAccount.value && currentBucket.value) {
    isLoadingMetadata.value = true
    try {
      console.log('[Preview] Calling headObject for:', obj.key)
      const meta = await headObject(
        currentAccount.value,
        currentBucket.value,
        obj.key
      )
      console.log('[Preview] headObject result:', meta)
      // Go 返回 PascalCase: ContentType
      if (meta.ContentType) {
        objectMetadata.value = { contentType: meta.ContentType }
      }
    } catch (e) {
      console.error('Failed to get metadata:', e)
    } finally {
      isLoadingMetadata.value = false
    }
  }
  
  // 加载预览 URL（仅图片）
  if (isImage.value && currentAccount.value && currentBucket.value) {
    isLoadingPreview.value = true
    try {
      previewUrl.value = await getPresignedUrl(
        currentAccount.value,
        currentBucket.value,
        obj.key,
        60
      )
    } catch (e) {
      console.error('Failed to get preview URL:', e)
    } finally {
      isLoadingPreview.value = false
    }
  }
}, { immediate: true })

// 格式化大小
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

// 获取文件类型
function getFileType(key: string): string {
  const ext = key.split('.').pop()?.toLowerCase()
  const typeMap: Record<string, string> = {
    jpg: '图片 (JPEG)',
    jpeg: '图片 (JPEG)',
    png: '图片 (PNG)',
    gif: '图片 (GIF)',
    webp: '图片 (WebP)',
    svg: '图片 (SVG)',
    pdf: 'PDF 文档',
    doc: 'Word 文档',
    docx: 'Word 文档',
    xls: 'Excel 表格',
    xlsx: 'Excel 表格',
    txt: '文本文件',
    json: 'JSON 文件',
    xml: 'XML 文件',
    html: 'HTML 文件',
    css: 'CSS 文件',
    js: 'JavaScript 文件',
    ts: 'TypeScript 文件',
    zip: '压缩文件',
    rar: '压缩文件',
    mp4: '视频文件',
    mp3: '音频文件'
  }
  return typeMap[ext || ''] || (ext?.toUpperCase() || '未知') + ' 文件'
}

// 复制 S3 Key
function copyKey() {
  if (!selectedObject.value) return
  navigator.clipboard.writeText(selectedObject.value.key)
  message.success('已复制到剪贴板')
}

// 复制 S3 URI
function copyUri() {
  if (!selectedObject.value || !currentBucket.value) return
  const uri = `s3://${currentBucket.value}/${selectedObject.value.key}`
  navigator.clipboard.writeText(uri)
  message.success('已复制到剪贴板')
}

// 生成 HTTP 访问 URL
const httpUrl = computed(() => {
  if (!selectedObject.value || !currentBucket.value || !currentAccount.value) return ''
  
  const key = selectedObject.value.key
  
  // 如果配置了 CDN 域名，使用 CDN URL
  if (currentAccount.value.cdnDomain) {
    const cdnDomain = currentAccount.value.cdnDomain.replace(/^https?:\/\//, '').replace(/\/$/, '')
    return `https://${cdnDomain}/${key}`
  }
  
  // 否则使用 S3 默认 URL
  const region = currentAccount.value.region
  const bucket = currentBucket.value
  
  // 中国区域使用 amazonaws.com.cn
  const domain = region.startsWith('cn-') ? 'amazonaws.com.cn' : 'amazonaws.com'
  // S3 URL 格式：https://bucket-name.s3.region.amazonaws.com/key
  return `https://${bucket}.s3.${region}.${domain}/${key}`
})

// 复制 HTTP URL
function copyHttpUrl() {
  if (!httpUrl.value) return
  navigator.clipboard.writeText(httpUrl.value)
  message.success('已复制到剪贴板')
}

// 在浏览器中打开 URL
function openUrlInBrowser() {
  if (!httpUrl.value) return
  ;(window as any).go.main.App.OpenInBrowser(httpUrl.value)
}

// 下载
async function handleDownload() {
  if (!selectedObject.value || !currentAccount.value || !currentBucket.value) return
  
  isDownloading.value = true
  try {
    const savePath = await downloadFile(currentAccount.value, currentBucket.value, selectedObject.value.key)
    if (savePath) {
      message.success('文件已保存到: ' + savePath)
    }
  } catch (e: any) {
    message.error('下载失败: ' + (e.message || e))
  } finally {
    isDownloading.value = false
  }
}
</script>

<template>
  <div class="preview-panel">
    <!-- 空状态 -->
    <div v-if="!selectedObject" class="empty-state">
      <NEmpty description="选择文件查看详情">
        <template #icon>
          <NIcon :size="48" color="#CBD5E1">
            <DocumentOutline />
          </NIcon>
        </template>
      </NEmpty>
    </div>
    
    <!-- 文件详情 -->
    <template v-else>
      <!-- 预览区域 -->
      <div class="preview-area">
        <NSpin :show="isLoadingPreview">
          <template v-if="isImage && previewUrl">
            <NImage
              :src="previewUrl"
              :alt="fileName"
              object-fit="contain"
              style="max-width: 100%; max-height: 200px;"
              :preview-disabled="true"
            />
          </template>
          <template v-else>
            <div class="file-icon-large">
              <NIcon :size="64" color="#64748B">
                <DocumentOutline />
              </NIcon>
            </div>
          </template>
        </NSpin>
      </div>
      
      <!-- 查看大图按钮 -->
      <div v-if="isImage && previewUrl" class="preview-actions">
        <NButton size="small" @click="showFullscreenPreview = true">
          <template #icon>
            <NIcon><ExpandOutline /></NIcon>
          </template>
          查看大图
        </NButton>
      </div>
      
      <!-- 文件名 -->
      <NText strong class="file-name" :title="fileName">{{ fileName }}</NText>
      
      <!-- 操作按钮 -->
      <NSpace justify="center" style="margin: 12px 0;">
        <NButton size="small" @click="handleDownload" :loading="isDownloading">
          <template #icon>
            <NIcon><DownloadOutline /></NIcon>
          </template>
          下载
        </NButton>
        <NButton size="small" @click="copyKey">
          <template #icon>
            <NIcon><CopyOutline /></NIcon>
          </template>
          复制 Key
        </NButton>
      </NSpace>
      
      <!-- 元信息 -->
      <NCard size="small" title="文件信息">
        <NDescriptions :column="1" label-placement="left" size="small">
          <NDescriptionsItem label="类型">
            {{ getFileType(selectedObject.key) }}
          </NDescriptionsItem>
          <NDescriptionsItem label="大小">
            {{ formatSize(selectedObject.size) }}
          </NDescriptionsItem>
          <NDescriptionsItem label="修改时间">
            {{ formatDate(selectedObject.lastModified) }}
          </NDescriptionsItem>
          <NDescriptionsItem label="Content-Type">
            <NSpin :show="isLoadingMetadata" size="small">
              <NText v-if="objectMetadata?.contentType" style="font-size: 12px;">
                {{ objectMetadata.contentType }}
              </NText>
              <NText v-else depth="3" style="font-size: 12px;">
                -
              </NText>
            </NSpin>
          </NDescriptionsItem>
          <NDescriptionsItem label="Key">
            <NText code style="word-break: break-all; font-size: 11px;">
              {{ selectedObject.key }}
            </NText>
          </NDescriptionsItem>
          <NDescriptionsItem v-if="selectedObject.etag" label="ETag">
            <NText code style="font-size: 11px;">
              {{ selectedObject.etag }}
            </NText>
          </NDescriptionsItem>
        </NDescriptions>
      </NCard>
      
      <!-- HTTP URL -->
      <NCard size="small" title="访问地址" style="margin-top: 12px;">
        <div class="url-section">
          <NText v-if="currentAccount?.cdnDomain" type="success" depth="3" style="font-size: 11px; margin-bottom: 4px; display: block;">
            使用 CDN: {{ currentAccount.cdnDomain }}
          </NText>
          <div class="url-content">
            <NText code style="word-break: break-all; font-size: 11px; flex: 1;">
              {{ httpUrl }}
            </NText>
            <NTooltip trigger="hover">
              <template #trigger>
                <NButton quaternary circle size="tiny" @click="openUrlInBrowser">
                  <template #icon>
                    <NIcon :size="14"><OpenOutline /></NIcon>
                  </template>
                </NButton>
              </template>
              在浏览器打开
            </NTooltip>
            <NTooltip trigger="hover">
              <template #trigger>
                <NButton quaternary circle size="tiny" @click="copyHttpUrl">
                  <template #icon>
                    <NIcon :size="14"><CopyOutline /></NIcon>
                  </template>
                </NButton>
              </template>
              复制 URL
            </NTooltip>
          </div>
        </div>
      </NCard>
      
      <!-- 全屏预览弹窗 -->
      <NModal
        v-model:show="showFullscreenPreview"
        preset="card"
        title="图片预览"
        style="width: 90vw; max-width: 1200px;"
        :mask-closable="true"
        :closable="true"
      >
        <div class="fullscreen-preview">
          <NImage
            :src="previewUrl"
            :alt="fileName"
            object-fit="contain"
            style="width: 100%; height: 70vh;"
          />
        </div>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="showFullscreenPreview = false">关闭</NButton>
            <NButton type="primary" @click="handleDownload" :loading="isDownloading">
              <template #icon>
                <NIcon><DownloadOutline /></NIcon>
              </template>
              下载
            </NButton>
          </NSpace>
        </template>
      </NModal>
    </template>
  </div>
</template>

<style scoped>
.preview-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.preview-actions {
  text-align: center;
  margin-bottom: 8px;
}

.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-area {
  background: #F8FAFC;
  border-radius: 8px;
  padding: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 150px;
  margin-bottom: 12px;
}

.file-icon-large {
  display: flex;
  align-items: center;
  justify-content: center;
}

.file-name {
  text-align: center;
  display: block;
  word-break: break-all;
  font-size: 14px;
  margin-bottom: 8px;
}

.url-section {
  display: flex;
  flex-direction: column;
}

.url-content {
  display: flex;
  align-items: flex-start;
  gap: 4px;
}
</style>
