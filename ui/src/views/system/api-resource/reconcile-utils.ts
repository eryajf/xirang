import type { ReconcilePreview } from '@/api/system-manage'

export function buildPreviewSections(preview?: ReconcilePreview) {
  return [
    { key: 'added', label: '新增', records: preview?.added || [] },
    { key: 'changed', label: '元数据变更', records: preview?.changed || [] },
    { key: 'restored', label: '重新上线', records: preview?.restored || [] },
    { key: 'offline', label: '已下线', records: preview?.offline || [] },
    { key: 'unclassified', label: '未分类', records: preview?.unclassified || [] }
  ]
}

export function previewChangeCount(preview?: ReconcilePreview) {
  return buildPreviewSections(preview).reduce((total, section) => total + section.records.length, 0)
}
