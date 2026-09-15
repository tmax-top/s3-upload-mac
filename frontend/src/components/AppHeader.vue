<script lang="ts" setup>
import { NButton, NIcon, NText } from 'naive-ui'
import { SettingsOutline } from '@vicons/ionicons5'
import { ref } from 'vue'
import SettingsModal from './SettingsModal.vue'

const showSettings = ref(false)
</script>

<template>
  <div class="header-container">
    <!-- Logo 与标题 -->
    <div class="header-left">
      <div class="logo">
        <svg width="32" height="32" viewBox="0 0 32 32" fill="none">
          <rect width="32" height="32" rx="8" fill="#2563EB"/>
          <path d="M8 16L14 22L24 10" stroke="white" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
      </div>
      <NText strong class="title">S3 Upload Mac</NText>
    </div>
    
    <!-- 右侧操作 -->
    <div class="header-right">
      <NButton quaternary circle @click="showSettings = true">
        <template #icon>
          <NIcon :size="20">
            <SettingsOutline />
          </NIcon>
        </template>
      </NButton>
    </div>
    
    <!-- 设置弹窗 -->
    <SettingsModal v-model:show="showSettings" />
  </div>
</template>

<style scoped>
.header-container {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo {
  display: flex;
  align-items: center;
}

.title {
  font-size: 18px;
  color: #1E293B;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
