import { describe, expect, it } from 'vitest'
import type { ApiResourceItem, ReconcilePreview } from '@/api/system-manage'
import { buildPreviewSections, previewChangeCount } from './reconcile-utils'

describe('API reconcile preview', () => {
  it('counts restored and unclassified changes and keeps their sections visible', () => {
    const item = { id: 1 } as ApiResourceItem
    const preview: ReconcilePreview = {
      fingerprint: 'snapshot',
      added: [item],
      changed: [],
      restored: [item],
      offline: [],
      unclassified: [item]
    }
    expect(previewChangeCount(preview)).toBe(3)
    expect(buildPreviewSections(preview).map((section) => section.key)).toEqual([
      'added',
      'changed',
      'restored',
      'offline',
      'unclassified'
    ])
  })
})
