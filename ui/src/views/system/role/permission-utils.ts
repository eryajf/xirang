import type { ApiResourceItem, MenuItem } from '@/api/system-manage'

export function indexMenuTree(items: MenuItem[]) {
  const result = new Map<number, MenuItem>()
  const visit = (nodes: MenuItem[], parentId?: number) => {
    for (const item of nodes) {
      result.set(item.id, { ...item, parentId: item.parentId ?? parentId })
      if (item.children?.length) visit(item.children, item.id)
    }
  }
  visit(items)
  return result
}

export function normalizeMenuPermissionSelection(items: MenuItem[], checkedIds: number[]) {
  const menuById = indexMenuTree(items)
  const selected = new Set(checkedIds)
  for (const id of [...selected]) {
    let parentId = menuById.get(id)?.parentId
    while (parentId) {
      selected.add(parentId)
      parentId = menuById.get(parentId)?.parentId
    }
  }
  const menuIds: number[] = []
  const buttonIds: number[] = []
  for (const id of selected) {
    if (menuById.get(id)?.type === 'BUTTON') buttonIds.push(id)
    else if (menuById.has(id)) menuIds.push(id)
  }
  return { menuIds, buttonIds }
}

export function findHistoricalAssignedApis(apis: ApiResourceItem[], assignedIds: number[]) {
  const assigned = new Set(assignedIds)
  return apis.filter(
    (api) => assigned.has(api.id) && api.accessType === 'PERMISSIONED' && api.lifecycle !== 'ACTIVE'
  )
}
