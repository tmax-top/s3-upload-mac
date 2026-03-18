<script lang="ts" setup>
import { NConfigProvider, NMessageProvider, NDialogProvider, NLayout, NLayoutHeader, NLayoutSider, NLayoutContent, zhCN, dateZhCN } from 'naive-ui'
import AppHeader from './components/AppHeader.vue'
import Sidebar from './components/Sidebar.vue'
import MainContent from './components/MainContent.vue'
import PreviewPanel from './components/PreviewPanel.vue'
import UploadQueue from './components/UploadQueue.vue'
import DebugPanel from './components/DebugPanel.vue'
import { ref, onMounted } from 'vue'
import { useUploadExecutor } from './composables/uploadExecutor'

const showPreview = ref(true)
const showUploadQueue = ref(true)

// 启动上传执行器
const { startWatching } = useUploadExecutor()
onMounted(() => {
  startWatching()
})
</script>

<template>
  <NConfigProvider :locale="zhCN" :date-locale="dateZhCN">
    <NMessageProvider>
      <NDialogProvider>
        <NLayout class="app-layout" position="absolute">
          <!-- 顶部 Header -->
          <NLayoutHeader bordered class="app-header">
            <AppHeader />
          </NLayoutHeader>
          
          <!-- 主体区域 -->
          <NLayout has-sider position="absolute" style="top: 56px; bottom: 0;">
            <!-- 左侧边栏：账号组与 Bucket -->
            <NLayoutSider
              bordered
              :width="240"
              :native-scrollbar="false"
              content-style="padding: 12px;"
            >
              <Sidebar />
            </NLayoutSider>
            
            <!-- 中间区域 -->
            <NLayout 
              position="absolute" 
              :style="{ 
                left: '240px', 
                top: '56px', 
                right: 0, 
                bottom: (showUploadQueue ? 200 : 52) + 40 + 'px' 
              }"
            >
              <!-- 上半部分：内容区 + 预览面板 -->
              <NLayout has-sider sider-placement="right" position="absolute" style="top: 0; bottom: 0;">
                <!-- 主内容区 -->
                <NLayoutContent :native-scrollbar="false" content-style="padding: 16px; height: 100%; display: flex; flex-direction: column;">
                  <MainContent />
                </NLayoutContent>
                
                <!-- 右侧预览面板 -->
                <NLayoutSider
                  bordered
                  :width="320"
                  :collapsed-width="0"
                  :collapsible="true"
                  show-trigger="bar"
                  :collapsed="!showPreview"
                  @update:collapsed="showPreview = !$event"
                  :native-scrollbar="false"
                  content-style="padding: 12px;"
                >
                  <PreviewPanel />
                </NLayoutSider>
              </NLayout>
            </NLayout>
            
            <!-- 底部上传队列 -->
            <div class="upload-queue-container" :class="{ collapsed: !showUploadQueue }">
              <UploadQueue @toggle="showUploadQueue = !showUploadQueue" />
            </div>
            
            <!-- 底部调试面板 -->
            <div class="debug-container">
              <DebugPanel />
            </div>
          </NLayout>
        </NLayout>
      </NDialogProvider>
    </NMessageProvider>
  </NConfigProvider>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body, #app {
  width: 100%;
  height: 100%;
  font-family: 'Inter', 'Noto Sans SC', -apple-system, BlinkMacSystemFont, sans-serif;
}

.app-layout {
  background: #F8FAFC;
}

.app-header {
  height: 56px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  background: #FFFFFF;
}

.upload-queue-container {
  position: absolute;
  bottom: 40px;
  left: 240px;
  right: 0;
  height: 200px;
  background: #FFFFFF;
  transition: height 0.2s ease;
  z-index: 1;
}

.upload-queue-container.collapsed {
  height: 52px;
}

.debug-container {
  position: absolute;
  bottom: 0;
  left: 240px;
  right: 0;
  height: 40px;
  background: #fff;
  z-index: 10;
}
</style>
