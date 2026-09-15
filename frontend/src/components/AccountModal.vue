<script lang="ts" setup>
import { NModal, NCard, NForm, NFormItem, NInput, NSelect, NButton, NSpace, useMessage } from 'naive-ui'
import { ref, watch, computed } from 'vue'
import type { AccountGroup } from '../types'

const props = defineProps<{
  show: boolean
  account: Partial<AccountGroup> | null
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'save', data: Omit<AccountGroup, 'id' | 'createdAt' | 'updatedAt'>): void
}>()

const message = useMessage()

// 表单数据
const formData = ref({
  name: '',
  accessKey: '',
  secretKey: '',
  region: 'ap-east-1',
  endpoint: '',
  bucket: '',
  cdnDomain: ''
})

// 区域选项
const regionOptions = [
  { label: '香港 (ap-east-1)', value: 'ap-east-1' },
  { label: '东京 (ap-northeast-1)', value: 'ap-northeast-1' },
  { label: '首尔 (ap-northeast-2)', value: 'ap-northeast-2' },
  { label: '新加坡 (ap-southeast-1)', value: 'ap-southeast-1' },
  { label: '悉尼 (ap-southeast-2)', value: 'ap-southeast-2' },
  { label: '孟买 (ap-south-1)', value: 'ap-south-1' },
  { label: '北京 (cn-north-1)', value: 'cn-north-1' },
  { label: '宁夏 (cn-northwest-1)', value: 'cn-northwest-1' },
  { label: '弗吉尼亚北部 (us-east-1)', value: 'us-east-1' },
  { label: '俄亥俄 (us-east-2)', value: 'us-east-2' },
  { label: '加利福尼亚北部 (us-west-1)', value: 'us-west-1' },
  { label: '俄勒冈 (us-west-2)', value: 'us-west-2' },
  { label: '法兰克福 (eu-central-1)', value: 'eu-central-1' },
  { label: '爱尔兰 (eu-west-1)', value: 'eu-west-1' },
  { label: '伦敦 (eu-west-2)', value: 'eu-west-2' }
]

// 是否编辑模式
const isEdit = computed(() => !!props.account?.id)

// 标题
const title = computed(() => isEdit.value ? '编辑账号组' : '新增账号组')

// 监听 account 变化，填充表单
watch(() => props.account, (val) => {
  if (val) {
    formData.value = {
      name: val.name || '',
      accessKey: val.accessKey || '',
      secretKey: val.secretKey || '',
      region: val.region || 'ap-east-1',
      endpoint: val.endpoint || '',
      bucket: val.bucket || '',
      cdnDomain: val.cdnDomain || ''
    }
  } else {
    formData.value = {
      name: '',
      accessKey: '',
      secretKey: '',
      region: 'ap-east-1',
      endpoint: '',
      bucket: '',
      cdnDomain: ''
    }
  }
}, { immediate: true })

// 关闭弹窗
function handleClose() {
  emit('update:show', false)
}

// 保存
function handleSave() {
  // 验证
  if (!formData.value.name.trim()) {
    message.warning('请输入账号组名称')
    return
  }
  if (!formData.value.accessKey.trim()) {
    message.warning('请输入 Access Key')
    return
  }
  if (!formData.value.secretKey.trim()) {
    message.warning('请输入 Secret Key')
    return
  }
  if (!formData.value.bucket.trim()) {
    message.warning('请输入指定 Bucket')
    return
  }
  
  emit('save', {
    name: formData.value.name.trim(),
    accessKey: formData.value.accessKey.trim(),
    secretKey: formData.value.secretKey.trim(),
    region: formData.value.region,
    endpoint: formData.value.endpoint.trim() || undefined,
    bucket: formData.value.bucket.trim(),
    cdnDomain: formData.value.cdnDomain.trim() || undefined
  })
}
</script>

<template>
  <NModal :show="show" @update:show="emit('update:show', $event)">
    <NCard
      :title="title"
      :bordered="false"
      size="medium"
      style="width: 480px;"
      :closable="true"
      @close="handleClose"
    >
      <NForm label-placement="left" label-width="100" :model="formData">
        <NFormItem label="名称" required>
          <NInput v-model:value="formData.name" placeholder="如：生产环境、测试账号" />
        </NFormItem>
        <NFormItem label="Access Key" required>
          <NInput v-model:value="formData.accessKey" placeholder="AKIA..." />
        </NFormItem>
        <NFormItem label="Secret Key" required>
          <NInput
            v-model:value="formData.secretKey"
            type="password"
            show-password-on="click"
            placeholder="Secret Key"
          />
        </NFormItem>
        <NFormItem label="Region" required>
          <NSelect v-model:value="formData.region" :options="regionOptions" />
        </NFormItem>
        <NFormItem label="自定义端点">
          <NInput v-model:value="formData.endpoint" placeholder="可选，用于 S3 兼容存储" />
        </NFormItem>
        <NFormItem label="指定 Bucket" required>
          <NInput v-model:value="formData.bucket" placeholder="如：bjs-s3-mdm-prod-community-app" />
          <template #feedback>
            必填。填写后只在该 Bucket 内浏览/上传/删除，连接测试走桶级探测，无需 s3:ListAllMyBuckets 权限。
          </template>
        </NFormItem>
        <NFormItem label="CDN 域名">
          <NInput v-model:value="formData.cdnDomain" placeholder="可选，如：cdn.example.com" />
        </NFormItem>
      </NForm>
      
      <template #footer>
        <NSpace justify="end">
          <NButton @click="handleClose">取消</NButton>
          <NButton type="primary" @click="handleSave">保存</NButton>
        </NSpace>
      </template>
    </NCard>
  </NModal>
</template>
