<script lang="ts" setup>
import { NModal, NCard, NForm, NFormItem, NInputNumber, NButton, NSpace, NDivider, NText } from 'naive-ui'
import { useSettingsStore } from '../stores'
import { storeToRefs } from 'pinia'
import { ref, watch } from 'vue'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
}>()

const settingsStore = useSettingsStore()
const { settings } = storeToRefs(settingsStore)

// 临时表单数据
const formData = ref({ ...settings.value })

// 监听 settings 变化同步表单
watch(() => props.show, (val) => {
  if (val) {
  formData.value = { ...settings.value }
  }
})

// 关闭
function handleClose() {
  emit('update:show', false)
}

// 保存
function handleSave() {
  settingsStore.updateSettings(formData.value)
  handleClose()
}

// 重置
function handleReset() {
  settingsStore.resetToDefaults()
  formData.value = { ...settings.value }
}

// 格式化大小显示
function formatMB(bytes: number): number {
  return Math.round(bytes / (1024 * 1024))
}
</script>

<template>
  <NModal :show="show" @update:show="emit('update:show', $event)">
    <NCard
      title="设置"
      :bordered="false"
      size="medium"
      style="width: 480px;"
      :closable="true"
      @close="handleClose"
    >
      <NForm label-placement="left" label-width="140" :model="formData">
        <NDivider title-placement="left">上传设置</NDivider>
        
        <NFormItem label="并行上传数量">
          <NInputNumber 
            v-model:value="formData.parallelUploads" 
            :min="1" 
            :max="10"
            style="width: 100%;"
          />
          <template #feedback>
            <NText depth="3" style="font-size: 12px;">同时上传的文件数量，建议 3-5 个</NText>
          </template>
        </NFormItem>
        
        <NFormItem label="分片阈值 (MB)">
          <NInputNumber 
            v-model:value="formData.chunkThreshold"
            :min="5"
            :max="1024"
            :step="5"
            style="width: 100%;"
            :format="(v: number | null) => v ? `${Math.round(v / (1024 * 1024))} MB` : ''"
            :parse="(v: string) => {
              const n = parseInt(v.replace(' MB', ''))
              return isNaN(n) ? 0 : n * 1024 * 1024
            }"
          />
          <template #feedback>
            <NText depth="3" style="font-size: 12px;">超过此大小的文件将使用分片上传</NText>
          </template>
        </NFormItem>
        
        <NFormItem label="分片大小 (MB)">
          <NInputNumber 
            v-model:value="formData.chunkSize"
            :min="5"
            :max="100"
            :step="5"
            style="width: 100%;"
            :format="(v: number | null) => v ? `${Math.round(v / (1024 * 1024))} MB` : ''"
            :parse="(v: string) => {
              const n = parseInt(v.replace(' MB', ''))
              return isNaN(n) ? 0 : n * 1024 * 1024
            }"
          />
          <template #feedback>
            <NText depth="3" style="font-size: 12px;">每个分片的大小，建议 5-20 MB</NText>
          </template>
        </NFormItem>
        
        <NDivider title-placement="left">网络设置</NDivider>
        
        <NFormItem label="超时时间 (秒)">
          <NInputNumber 
            v-model:value="formData.timeout"
            :min="10"
            :max="300"
            :step="10"
            style="width: 100%;"
            :format="(v: number | null) => v ? `${v / 1000} 秒` : ''"
            :parse="(v: string) => {
              const n = parseInt(v.replace(' 秒', ''))
              return isNaN(n) ? 0 : n * 1000
            }"
          />
        </NFormItem>
        
        <NFormItem label="重试次数">
          <NInputNumber 
            v-model:value="formData.retryCount"
            :min="0"
            :max="10"
            style="width: 100%;"
          />
        </NFormItem>
      </NForm>
      
      <template #footer>
        <NSpace justify="space-between">
          <NButton @click="handleReset">恢复默认</NButton>
          <NSpace>
            <NButton @click="handleClose">取消</NButton>
            <NButton type="primary" @click="handleSave">保存</NButton>
          </NSpace>
        </NSpace>
      </template>
    </NCard>
  </NModal>
</template>
