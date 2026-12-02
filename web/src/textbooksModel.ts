export const TEXTBOOK_STAGES = [
  '小学',
  '小学（五•四学制）',
  '初中',
  '初中（五•四学制）',
  '高中',
  '大学',
  '习题与教辅',
  '自定义',
] as const

export const STAGE_COLORS: Record<string, string> = {
  '小学': 'green',
  '小学（五•四学制）': 'cyan',
  '初中': 'blue',
  '初中（五•四学制）': 'geekblue',
  '高中': 'purple',
  '大学': 'volcano',
  '习题与教辅': 'gold',
  '自定义': 'default',
}

export function stageColor(stage: string): string {
  return STAGE_COLORS[stage] || 'teal'
}

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let val = bytes
  let idx = 0
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024
    idx++
  }
  return `${val >= 10 || idx === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[idx]}`
}

export function computeReadingPercent(currentPage: number, totalPages: number): number {
  if (!Number.isFinite(totalPages) || totalPages <= 0) return 0
  if (!Number.isFinite(currentPage) || currentPage <= 0) return 0
  const pct = Math.round((currentPage / totalPages) * 100)
  return Math.max(0, Math.min(100, pct))
}

export function buildPdfViewerSrc(blobUrl: string, page?: number): string {
  if (!blobUrl) return ''
  const cleanPage = Number.isFinite(page) && (page || 0) >= 1 ? Math.floor(page as number) : 1
  return `${blobUrl}#page=${cleanPage}&view=FitH`
}

export function cacheStatusMeta(cacheStatus: string): { label: string; color: string } {
  switch (cacheStatus) {
    case 'cached':
      return { label: '已本地缓存', color: 'success' }
    case 'remote_only':
      return { label: '云端待按需下载', color: 'processing' }
    default:
      return { label: '本地文件缺失', color: 'warning' }
  }
}

export function validateUploadPdfInput(file: { name: string; size: number } | null | undefined, maxBytes = 100 * 1024 * 1024): string | null {
  if (!file) return '请选择要上传的 PDF 教材文件'
  if (!file.name.toLowerCase().endsWith('.pdf')) return '仅支持 .pdf 格式文件'
  if (file.size <= 0) return '上传的 PDF 文件不能为空'
  if (file.size > maxBytes) return 'PDF 文件大小不能超过 100 MiB'
  return null
}

export function formatReadingProgressLabel(currentPage: number, totalPages: number): string {
  const cur = Math.max(1, Number.isFinite(currentPage) ? Math.floor(currentPage) : 1)
  if (Number.isFinite(totalPages) && totalPages > 0) {
    return `第 ${cur} / ${Math.floor(totalPages)} 页`
  }
  return `第 ${cur} 页`
}
