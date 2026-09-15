import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { S3Bucket, S3Object, ListObjectsResponse } from '../types'

export const useS3Store = defineStore('s3', () => {
  // 状态
  const buckets = ref<S3Bucket[]>([])
  const currentBucket = ref<string | null>(null)
  const currentPrefix = ref<string>('')
  const objects = ref<S3Object[]>([])
  const continuationToken = ref<string | null>(null)
  const isTruncated = ref(false)
  const isLoadingBuckets = ref(false)
  const isLoadingObjects = ref(false)
  const selectedObject = ref<S3Object | null>(null)

  // 面包屑导航
  const breadcrumbs = computed(() => {
    if (!currentPrefix.value) return []
    const parts = currentPrefix.value.split('/').filter(Boolean)
    const crumbs: { label: string; prefix: string }[] = []
    let accumulated = ''
    for (const part of parts) {
      accumulated += part + '/'
      crumbs.push({ label: part, prefix: accumulated })
    }
    return crumbs
  })

  // 设置当前 Bucket
  function setCurrentBucket(bucket: string | null) {
    currentBucket.value = bucket
    currentPrefix.value = ''
    objects.value = []
    continuationToken.value = null
    isTruncated.value = false
    selectedObject.value = null
  }

  // 设置当前前缀（目录）
  function setCurrentPrefix(prefix: string) {
    currentPrefix.value = prefix
    objects.value = []
    continuationToken.value = null
    isTruncated.value = false
    selectedObject.value = null
  }

  // 导航到父目录
  function navigateUp() {
    if (!currentPrefix.value) return
    const parts = currentPrefix.value.split('/').filter(Boolean)
    parts.pop()
    setCurrentPrefix(parts.length > 0 ? parts.join('/') + '/' : '')
  }

  // 进入文件夹
  function navigateInto(folderKey: string) {
    setCurrentPrefix(folderKey)
  }

  // 设置 Bucket 列表
  function setBuckets(list: S3Bucket[]) {
    buckets.value = list
  }

  // 设置对象列表（替换）
  function setObjects(response: ListObjectsResponse) {
    console.log('[s3Store.setObjects] received:', response)
    console.log('[s3Store.setObjects] objects array:', response.objects)
    objects.value = response.objects
    continuationToken.value = response.continuationToken || null
    isTruncated.value = response.isTruncated
    console.log('[s3Store.setObjects] after update, objects.value:', objects.value.length)
  }

  // 追加对象（分页加载更多）
  function appendObjects(response: ListObjectsResponse) {
    objects.value.push(...response.objects)
    continuationToken.value = response.continuationToken || null
    isTruncated.value = response.isTruncated
  }

  // 选择对象
  function selectObject(obj: S3Object | null) {
    selectedObject.value = obj
  }

  // 清空状态
  function reset() {
    buckets.value = []
    currentBucket.value = null
    currentPrefix.value = ''
    objects.value = []
    continuationToken.value = null
    isTruncated.value = false
    selectedObject.value = null
  }

  return {
    buckets,
    currentBucket,
    currentPrefix,
    objects,
    continuationToken,
    isTruncated,
    isLoadingBuckets,
    isLoadingObjects,
    selectedObject,
    breadcrumbs,
    setCurrentBucket,
    setCurrentPrefix,
    navigateUp,
    navigateInto,
    setBuckets,
    setObjects,
    appendObjects,
    selectObject,
    reset
  }
})
