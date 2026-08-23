import { describe, expect, it } from 'vitest'
import type { ApiResourceItem, MenuItem } from '@/api/system-manage'
import { findHistoricalAssignedApis, normalizeMenuPermissionSelection } from './permission-utils'

describe('role permission utilities', () => {
  it('keeps page and button permissions separate while adding ancestors', () => {
    const menus: MenuItem[] = [
      {
        id: 1,
        type: 'DIRECTORY',
        title: 'System',
        sort: 1,
        status: 'ENABLED',
        children: [
          {
            id: 2,
            type: 'PAGE',
            title: 'Users',
            sort: 1,
            status: 'ENABLED',
            children: [{ id: 3, type: 'BUTTON', title: 'Create', sort: 1, status: 'ENABLED' }]
          }
        ]
      }
    ]
    expect(normalizeMenuPermissionSelection(menus, [3])).toEqual({
      menuIds: [2, 1],
      buttonIds: [3]
    })
  })

  it('retains only assigned non-active permissioned APIs as history', () => {
    const base = { code: '', name: '', group: '', method: 'GET', path: '' }
    const apis: ApiResourceItem[] = [
      { ...base, id: 1, accessType: 'PERMISSIONED', lifecycle: 'OFFLINE' },
      { ...base, id: 2, accessType: 'PERMISSIONED', lifecycle: 'ACTIVE' },
      { ...base, id: 3, accessType: 'PUBLIC', lifecycle: 'ACTIVE' }
    ]
    expect(findHistoricalAssignedApis(apis, [1, 2, 3]).map((item) => item.id)).toEqual([1])
  })
})
