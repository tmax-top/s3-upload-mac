/**
 * API 适配层
 * - Wails 环境：调用 Go 绑定
 * - 浏览器环境：调用开发服务器 HTTP API（真实 S3 数据）
 */

import type { AccountGroup, S3Bucket, S3Object, ListObjectsResponse } from '../types'

// 检测是否在 Wails 环境中运行
const isWailsEnv = typeof window !== 'undefined' && 'go' in window

// 开发服务器地址
const DEV_API_BASE = 'http://localhost:8080/api'

// AccountConfig 用于后端
interface AccountConfig {
  accessKey: string
  secretKey: string
  region: string
  endpoint?: string
  // 指定 Bucket：后端 TestConnection 据此决定走桶级探测还是 ListBuckets
  bucket?: string
}

// 从 AccountGroup 转换为 AccountConfig
function toAccountConfig(account: AccountGroup): AccountConfig {
  return {
    accessKey: account.accessKey,
    secretKey: account.secretKey,
    region: account.region,
    endpoint: account.endpoint,
    bucket: account.bucket
  }
}

// 调试日志
function debugLog(type: 'request' | 'response' | 'error' | 'info', message: string, data?: any) {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('s3-debug', {
      detail: { type, message, data }
    }))
  }
}

// HTTP POST 请求
async function httpPost<T>(endpoint: string, data: any): Promise<T> {
  const response = await fetch(`${DEV_API_BASE}${endpoint}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data)
  })
  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: response.statusText }))
    throw new Error(error.error || 'Request failed')
  }
  return response.json()
}

/**
 * 测试连接
 */
export async function testConnection(account: AccountGroup): Promise<void> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    return (window as any).go.main.App.TestConnection(config)
  }
  // HTTP API
  await httpPost('/test-connection', toAccountConfig(account))
}

/**
 * 列出 Bucket
 */
export async function listBuckets(account: AccountGroup): Promise<S3Bucket[]> {
  debugLog('request', `ListBuckets`, { region: account.region })
  
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    try {
      const result = await (window as any).go.main.App.ListBuckets(config)
      debugLog('response', `ListBuckets 成功: ${result.length} buckets`, result)
      return result.map((b: any) => ({
        name: b.name,
        creationDate: b.creationDate
      }))
    } catch (e: any) {
      debugLog('error', `ListBuckets 失败: ${e.message}`, e)
      throw e
    }
  }
  // HTTP API
  return httpPost<S3Bucket[]>('/list-buckets', toAccountConfig(account))
}

/**
 * 列出对象
 */
export async function listObjects(
  account: AccountGroup,
  bucket: string,
  prefix: string,
  continuationToken?: string,
  maxKeys: number = 100
): Promise<ListObjectsResponse> {
  debugLog('request', `ListObjects: ${bucket}/${prefix}`, { continuationToken, maxKeys })
  
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    try {
      const result = await (window as any).go.main.App.ListObjects(
        config, bucket, prefix, continuationToken || '', maxKeys
      )
      debugLog('response', `ListObjects 成功: ${result.objects.length} 对象`, result)
      return {
        objects: result.objects.map((obj: any) => ({
          key: obj.key,
          size: obj.size,
          lastModified: obj.lastModified,
          etag: obj.etag,
          storageClass: obj.storageClass,
          isFolder: obj.isFolder
        })),
        prefixes: result.prefixes || [],
        continuationToken: result.continuationToken,
        isTruncated: result.isTruncated
      }
    } catch (e: any) {
      debugLog('error', `ListObjects 失败: ${e.message}`, e)
      throw e
    }
  }
  // HTTP API
  return httpPost<ListObjectsResponse>('/list-objects', {
    config: toAccountConfig(account),
    bucket,
    prefix,
    continuationToken: continuationToken || '',
    maxKeys
  })
}

/**
 * 递归列出所有对象（用于删除文件夹）
 */
export async function listAllObjects(
  account: AccountGroup,
  bucket: string,
  prefix: string,
  continuationToken?: string,
  maxKeys: number = 1000
): Promise<ListObjectsResponse> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    const result = await (window as any).go.main.App.ListAllObjects(
      config, bucket, prefix, continuationToken || '', maxKeys
    )
    return {
      objects: result.objects.map((obj: any) => ({
        key: obj.key,
        size: obj.size,
        lastModified: obj.lastModified,
        etag: obj.etag,
        storageClass: obj.storageClass,
        isFolder: obj.isFolder
      })),
      prefixes: result.prefixes || [],
      continuationToken: result.continuationToken,
      isTruncated: result.isTruncated
    }
  }
  // HTTP API
  return httpPost<ListObjectsResponse>('/list-all-objects', {
    config: toAccountConfig(account),
    bucket,
    prefix,
    continuationToken: continuationToken || '',
    maxKeys
  })
}

/**
 * 获取预签名 URL
 */
export async function getPresignedUrl(
  account: AccountGroup,
  bucket: string,
  key: string,
  expireMinutes: number = 60
): Promise<string> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    return (window as any).go.main.App.GetPresignedURL(config, bucket, key, expireMinutes)
  }
  // HTTP API
  const result = await httpPost<{ url: string }>('/presigned-url', {
    config: toAccountConfig(account),
    bucket,
    key,
    expireMinutes
  })
  return result.url
}

/**
 * 获取对象元信息
 */
export interface HeadObjectResult {
  ContentType: string
  ContentLength: number
  LastModified: string
  ETag: string
  StorageClass: string
}

export async function headObject(
  account: AccountGroup,
  bucket: string,
  key: string
): Promise<HeadObjectResult> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    return (window as any).go.main.App.HeadObject(config, bucket, key)
  }
  // HTTP API
  const result = await httpPost<HeadObjectResult>('/head-object', {
    config: toAccountConfig(account),
    bucket,
    key
  })
  return result
}

/**
 * 删除对象
 */
export async function deleteObject(account: AccountGroup, bucket: string, key: string): Promise<void> {
  debugLog('request', `DeleteObject: ${bucket}/${key}`)
  
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    try {
      await (window as any).go.main.App.DeleteObject(config, bucket, key)
      debugLog('response', `DeleteObject 成功: ${key}`)
    } catch (e: any) {
      debugLog('error', `DeleteObject 失败: ${e.message}`, e)
      throw e
    }
    return
  }
  // HTTP API
  await httpPost('/delete-object', {
    config: toAccountConfig(account),
    bucket,
    key
  })
}

/**
 * 批量删除对象
 */
export async function deleteObjects(account: AccountGroup, bucket: string, keys: string[]): Promise<void> {
  debugLog('request', `DeleteObjects: ${bucket}`, { keys })
  
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    try {
      await (window as any).go.main.App.DeleteObjects(config, bucket, keys)
      debugLog('response', `DeleteObjects 成功: ${keys.length} 个文件`)
    } catch (e: any) {
      debugLog('error', `DeleteObjects 失败: ${e.message}`, e)
      throw e
    }
    return
  }
  await httpPost('/delete-objects', {
    config: toAccountConfig(account),
    bucket,
    keys
  })
}

/**
 * 创建文件夹
 */
export async function createFolder(account: AccountGroup, bucket: string, prefix: string): Promise<void> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    return (window as any).go.main.App.CreateFolder(config, bucket, prefix)
  }
  // HTTP API
  await httpPost('/create-folder', {
    config: toAccountConfig(account),
    bucket,
    prefix
  })
}

/**
 * 选择文件（打开文件选择对话框）
 * 仅 Wails 环境可用
 */
export async function selectFiles(): Promise<string[]> {
  if (isWailsEnv) {
    return (window as any).go.main.App.SelectFiles()
  }
  console.warn('[API] selectFiles 仅在 Wails 环境可用')
  return []
}

/**
 * 选择文件夹
 * 仅 Wails 环境可用
 */
export async function selectFolder(): Promise<string> {
  if (isWailsEnv) {
    return (window as any).go.main.App.SelectFolder()
  }
  console.warn('[API] selectFolder 仅在 Wails 环境可用')
  return ''
}

/**
 * 获取文件夹下的所有文件
 */
export interface FileInfo {
  path: string
  name: string
  size: number
  isDir: boolean
  relativePath: string
}

export async function getFolderFiles(folderPath: string): Promise<FileInfo[]> {
  if (isWailsEnv) {
    return (window as any).go.main.App.GetFolderFiles(folderPath)
  }
  console.warn('[API] getFolderFiles 仅在 Wails 环境可用')
  return []
}

/**
 * 上传文件
 */
export interface UploadFileRequest {
  taskId: string
  localPath: string
  s3Key: string
  bucket: string
  config: AccountConfig
}

export async function uploadFile(
  account: AccountGroup,
  bucket: string,
  taskId: string,
  localPath: string,
  s3Key: string
): Promise<void> {
  debugLog('request', `UploadFile: ${localPath} -> ${bucket}/${s3Key}`, { taskId })
  
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    const req: UploadFileRequest = {
      taskId,
      localPath,
      s3Key,
      bucket,
      config
    }
    try {
      await (window as any).go.main.App.UploadFile(req)
      debugLog('response', `UploadFile 成功: ${s3Key}`)
    } catch (e: any) {
      debugLog('error', `UploadFile 失败: ${e.message}`, e)
      throw e
    }
    return
  }
  console.warn('[API] uploadFile 仅在 Wails 环境可用')
}

/**
 * 下载文件
 */
export async function downloadFile(account: AccountGroup, bucket: string, key: string): Promise<string> {
  if (isWailsEnv) {
    const config = toAccountConfig(account)
    return (window as any).go.main.App.DownloadFile(config, bucket, key)
  }
  // 浏览器模式：返回预签名 URL
  return getPresignedUrl(account, bucket, key)
}

/**
 * 注册上传进度事件监听
 */
export function onUploadProgress(callback: (progress: any) => void): () => void {
  if (isWailsEnv && (window as any).runtime) {
    return (window as any).runtime.EventsOn('upload-progress', callback)
  }
  return () => {}
}

/**
 * 检测运行环境
 */
export function getEnvironment(): 'wails' | 'browser' {
  return isWailsEnv ? 'wails' : 'browser'
}
