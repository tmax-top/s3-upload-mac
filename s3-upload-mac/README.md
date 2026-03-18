# S3 Upload Mac

跨平台的 S3 管理与文件上传工具，基于 Wails + Vue 3 + TypeScript 开发。

## 功能特性

- **多账号管理** - 支持添加多个 S3 兼容存储账号
- **文件浏览** - 列出 Bucket、文件夹导航、文件预览
- **文件上传** - 支持拖拽上传、文件夹上传、进度显示
- **文件下载** - 预签名 URL 下载
- **批量操作** - 批量删除文件/文件夹
- **分片上传** - 大文件自动分片上传
- **调试功能** - 内置请求日志查看

## 支持的存储

- Amazon S3


## 技术栈

- **后端**: Go + Wails v2
- **前端**: Vue 3 + TypeScript + Naive UI + Pinia
- **SDK**: AWS SDK for Go

## 环境要求

- Go 1.22+
- Node.js 18+
- Wails CLI

## 开发

```bash
# 安装依赖
go mod download
cd frontend && npm install

# 开发模式
wails dev

# 构建
wails build
```

## 使用说明

### 添加账号

1. 点击左侧边栏顶部的账号选择器
2. 点击"新增账号"
3. 填写配置信息：
   - 账号名称（自定义）
   - Access Key
   - Secret Key
   - Region（如：ap-east-1）
   - Endpoint（可选，S3 兼容存储需要填写）
   - 指定 Bucket（可选，只有特定 bucket 权限时使用）
   - CDN 域名（可选，用于生成直链）

### 上传文件

- 拖拽文件到右侧文件列表区域
- 或点击工具栏"上传文件"按钮
- 支持多文件同时上传
- 大文件自动使用分片上传

### 调试

点击底部"调试"栏可以查看所有 S3 请求日志，方便排查问题。

## 安全说明

- 凭据存储在本地 localStorage 中，不会发送到任何服务器
- 应用完全离线运行，不包含任何遥测或统计功能
- 建议仅在使用可信网络时操作生产环境数据

## 开源协议

MIT License
