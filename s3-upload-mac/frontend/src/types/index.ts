// AWS 账号组配置
export interface AccountGroup {
  id: string
  name: string
  accessKey: string
  secretKey: string
  region: string
  endpoint?: string // 可选，用于 S3 兼容存储
  bucket?: string // 可选，指定 Bucket（无 ListBuckets 权限时使用）
  cdnDomain?: string // 可选，CDN 域名（如：cdn.example.com）
  createdAt: number
  updatedAt: number
}

// S3 Bucket
export interface S3Bucket {
  name: string
  creationDate?: string
}

// S3 对象
export interface S3Object {
  key: string
  size: number
  lastModified: string
  etag?: string
  storageClass?: string
  isFolder: boolean
}

// S3 对象列表响应
export interface ListObjectsResponse {
  objects: S3Object[]
  prefixes: string[] // 公共前缀（文件夹）
  continuationToken?: string
  isTruncated: boolean
}

// 上传任务
export interface UploadTask {
  id: string
  fileName: string
  filePath: string // 本地路径
  s3Key: string
  size: number
  progress: number // 0-100
  speed: number // bytes/s
  status: 'pending' | 'uploading' | 'completed' | 'failed' | 'paused'
  error?: string
  startTime?: number
  endTime?: number
}

// 上传队列状态
export interface UploadQueueState {
  tasks: UploadTask[]
  totalCount: number
  completedCount: number
  failedCount: number
  totalSize: number
  uploadedSize: number
  isPaused: boolean
}

// 应用设置
export interface AppSettings {
  parallelUploads: number // 并行上传数量
  chunkSize: number // 分片大小 (bytes)
  chunkThreshold: number // 分片阈值，超过此大小使用分片上传
  timeout: number // 超时时间 (ms)
  retryCount: number // 重试次数
}

// 预览信息
export interface PreviewInfo {
  key: string
  size: number
  lastModified: string
  contentType?: string
  isImage: boolean
  previewUrl?: string
}
