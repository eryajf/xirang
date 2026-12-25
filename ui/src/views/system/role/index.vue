<template>
  <div class="system-management-page">
    <SystemPageHeader title="角色管理" description="配置角色基础信息以及菜单、按钮和 API 权限。">
      <template #actions>
        <ElButton v-auth="'role:create'" type="primary" @click="openEditor()">新增角色</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard v-show="showSearchBar" class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="handleSearch">
        <ElFormItem label="关键词">
          <ElInput v-model="searchForm.keyword" clearable placeholder="角色名称或编码" />
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton type="primary" native-type="submit">查询</ElButton>
          <ElButton @click="handleReset">重置</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ArtTableHeader
        v-model:columns="columnChecks"
        v-model:showSearchBar="showSearchBar"
        :loading="loading"
        @refresh="refreshData"
      />
      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        row-key="id"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      />
    </ElCard>

    <ElDialog
      v-model="editorVisible"
      class="system-dialog"
      :title="form.id ? '编辑角色' : '新增角色'"
    >
      <ElForm ref="roleFormRef" :model="form" :rules="roleRules" label-width="90px">
        <ElFormItem label="角色名称" prop="name">
          <ElInput v-model="form.name" />
        </ElFormItem>
        <ElFormItem label="角色编码" prop="code">
          <ElInput v-model="form.code" :disabled="Boolean(form.id)" />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model="form.description" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElRadioGroup v-model="form.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem label="数据范围" prop="dataScope">
          <ElSelect v-model="form.dataScope">
            <ElOption label="全部数据" value="ALL" />
            <ElOption label="本部门及子部门" value="DEPARTMENT_AND_CHILDREN" />
            <ElOption label="仅本部门" value="DEPARTMENT" />
            <ElOption label="仅本人" value="SELF" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="editorVisible = false">取消</ElButton>
        <ElButton
          v-auth="form.id ? 'role:update' : 'role:create'"
          type="primary"
          :loading="savingRole"
          @click="saveRole"
        >
          保存
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="permissionVisible"
      class="system-dialog system-dialog--wide"
      :title="`角色授权 · ${selectedRole?.name || ''}`"
    >
      <ElTabs v-model="activeTab" v-loading="loadingPermissions">
        <ElTabPane label="菜单与按钮" name="menu">
          <div class="flex items-center justify-between gap-2 mb-3">
            <ElAlert
              title="页面与其按钮权限一起保存；并发修改会提示重新加载。"
              type="info"
              :closable="false"
              class="flex-1"
            />
            <ElSpace>
              <ElButton size="small" @click="toggleSelectAllMenus(true)">全选</ElButton>
              <ElButton size="small" @click="toggleSelectAllMenus(false)">清空</ElButton>
            </ElSpace>
          </div>
          <div class="system-permission-scroll">
            <ElTree
              ref="menuTreeRef"
              :data="menus"
              node-key="id"
              show-checkbox
              check-strictly
              default-expand-all
              :props="{ label: 'title', children: 'children' }"
            />
          </div>
          <div class="mt-4 text-right">
            <ElButton
              v-auth="'role:menu-permissions'"
              type="primary"
              :loading="savingMenuPermissions"
              @click="saveMenuPermissions"
            >
              保存菜单权限
            </ElButton>
          </div>
        </ElTabPane>
        <ElTabPane label="API 权限" name="api">
          <ElAlert
            v-if="historicalAssignedApis.length"
            :title="`保留了 ${historicalAssignedApis.length} 个待审核、停用或已下线接口的历史授权；这些接口当前不会放行。`"
            type="warning"
            :closable="false"
            class="mb-3"
          />
          <div class="flex flex-wrap items-center gap-2 mb-3">
            <ElInput
              v-model="apiKeyword"
              clearable
              placeholder="筛选接口名称、路径或方法"
              style="width: 240px"
            />
            <ElSelect v-model="apiGroup" clearable placeholder="按分组筛选" style="width: 160px">
              <ElOption v-for="group in apiGroups" :key="group" :label="group" :value="group" />
            </ElSelect>
            <span class="text-xs text-g-500">已选 {{ selectedApiIds.size }} 项</span>
          </div>
          <div class="system-permission-scroll">
            <ElTable
              ref="apiTableRef"
              :data="filteredAssignableApis"
              row-key="id"
              max-height="460"
              @select="onApiRowSelect"
              @select-all="onApiSelectAll"
            >
              <ElTableColumn type="selection" width="48" />
              <ElTableColumn prop="group" label="分组" width="120" />
              <ElTableColumn prop="name" label="名称" min-width="160" />
              <ElTableColumn prop="method" label="方法" width="90" />
              <ElTableColumn prop="path" label="路径" min-width="240" />
            </ElTable>
          </div>
          <div class="mt-4 text-right">
            <ElButton
              v-auth="'role:api-permissions'"
              type="primary"
              :loading="savingApiPermissions"
              @click="saveApiPermissions"
            >
              保存 API 权限
            </ElButton>
          </div>
        </ElTabPane>
      </ElTabs>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { h } from 'vue'
  import { ElButton, ElMessageBox, ElTag, type FormInstance, type FormRules } from 'element-plus'
  import {
    createRole,
    deleteRole,
    fetchApiResources,
    fetchGetMenuList,
    fetchGetRoleList,
    fetchRolePermissions,
    updateRole,
    updateRoleApiPermissions,
    updateRoleMenuPermissions,
    type ApiResourceItem,
    type MenuItem,
    type PermissionSnapshot,
    type RoleItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useAuth } from '@/hooks/core/useAuth'
  import { useTable } from '@/hooks/core/useTable'
  import { findHistoricalAssignedApis, normalizeMenuPermissionSelection } from './permission-utils'

  defineOptions({ name: 'SystemRole' })

  const { hasAuth } = useAuth()
  const showSearchBar = ref(true)
  const searchForm = reactive({ keyword: '' })
  const loadingPermissions = ref(false)
  const savingRole = ref(false)
  const savingMenuPermissions = ref(false)
  const savingApiPermissions = ref(false)
  const editorVisible = ref(false)
  const permissionVisible = ref(false)
  const selectedRole = ref<RoleItem>()
  const permissions = ref<PermissionSnapshot>()
  const menus = ref<MenuItem[]>([])
  const apis = ref<ApiResourceItem[]>([])
  const selectedApiIds = ref<Set<number>>(new Set())
  const apiKeyword = ref('')
  const apiGroup = ref('')
  const roleFormRef = ref<FormInstance>()
  const menuTreeRef = ref()
  const apiTableRef = ref()
  const activeTab = ref('menu')
  const dataScopeText: Record<RoleItem['dataScope'], string> = {
    ALL: '全部数据',
    DEPARTMENT_AND_CHILDREN: '本部门及子部门',
    DEPARTMENT: '仅本部门',
    SELF: '仅本人'
  }
  const roleRules: FormRules = {
    name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }],
    code: [{ required: true, message: '请输入角色编码', trigger: 'blur' }]
  }

  function dataScopeLabel(value: unknown) {
    return dataScopeText[value as RoleItem['dataScope']] || String(value || '')
  }

  const {
    columns,
    columnChecks,
    data,
    loading,
    pagination,
    getData,
    replaceSearchParams,
    resetSearchParams,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: fetchGetRoleList,
      apiParams: { current: 1, size: 20 },
      columnsFactory: () => [
        { prop: 'name', label: '角色名称', minWidth: 140 },
        { prop: 'code', label: '角色编码', minWidth: 150 },
        { prop: 'description', label: '描述', minWidth: 180, showOverflowTooltip: true },
        {
          prop: 'dataScope',
          label: '数据范围',
          minWidth: 140,
          formatter: (row: RoleItem) => dataScopeLabel(row.dataScope)
        },
        {
          prop: 'status',
          label: '状态',
          width: 90,
          formatter: (row: RoleItem) =>
            h(ElTag, { type: row.status === 'ENABLED' ? 'success' : 'info' }, () =>
              row.status === 'ENABLED' ? '启用' : '停用'
            )
        },
        {
          prop: 'isSystem',
          label: '类型',
          width: 90,
          formatter: (row: RoleItem) => (row.isSystem ? '系统' : '普通')
        },
        {
          prop: 'operation',
          label: '操作',
          width: 200,
          fixed: 'right',
          formatter: (row: RoleItem) => {
            if (row.isSystem) return null
            return h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('role:menu-permissions') || hasAuth('role:api-permissions')
                ? h(
                    ElButton,
                    {
                      link: true,
                      type: 'primary',
                      loading: loadingPermissions.value && selectedRole.value?.id === row.id,
                      onClick: () => openPermissions(row)
                    },
                    () => '授权'
                  )
                : null,
              hasAuth('role:update')
                ? h(ElButton, { link: true, onClick: () => openEditor(row) }, () => '编辑')
                : null,
              hasAuth('role:delete')
                ? h(
                    ElButton,
                    { link: true, type: 'danger', onClick: () => remove(row) },
                    () => '删除'
                  )
                : null
            ])
          }
        }
      ]
    }
  })

  const emptyForm = () => ({
    id: 0,
    name: '',
    code: '',
    description: '',
    status: 'ENABLED',
    dataScope: 'ALL' as RoleItem['dataScope']
  })
  const form = reactive(emptyForm())
  const assignableApis = computed(() =>
    apis.value.filter((api) => api.accessType === 'PERMISSIONED' && api.lifecycle === 'ACTIVE')
  )
  const apiGroups = computed(() =>
    Array.from(new Set(assignableApis.value.map((api) => api.group).filter(Boolean)))
  )
  const filteredAssignableApis = computed(() => {
    const keyword = apiKeyword.value.trim().toLowerCase()
    return assignableApis.value.filter((api) => {
      if (apiGroup.value && api.group !== apiGroup.value) return false
      if (!keyword) return true
      return (
        api.name.toLowerCase().includes(keyword) ||
        api.path.toLowerCase().includes(keyword) ||
        api.method.toLowerCase().includes(keyword)
      )
    })
  })
  const historicalAssignedApis = computed(() => {
    return findHistoricalAssignedApis(apis.value, permissions.value?.api?.apiResourceIds || [])
  })

  async function syncApiTableSelection() {
    await nextTick()
    if (!apiTableRef.value) return
    apiTableRef.value.clearSelection()
    for (const api of filteredAssignableApis.value) {
      if (selectedApiIds.value.has(api.id)) {
        apiTableRef.value.toggleRowSelection(api, true)
      }
    }
  }

  watch([apiKeyword, apiGroup], () => {
    if (permissionVisible.value) void syncApiTableSelection()
  })

  function onApiRowSelect(selection: ApiResourceItem[], row: ApiResourceItem) {
    const next = new Set(selectedApiIds.value)
    if (selection.some((item) => item.id === row.id)) next.add(row.id)
    else next.delete(row.id)
    selectedApiIds.value = next
  }

  function onApiSelectAll(selection: ApiResourceItem[]) {
    const next = new Set(selectedApiIds.value)
    if (selection.length > 0) {
      for (const api of filteredAssignableApis.value) next.add(api.id)
    } else {
      for (const api of filteredAssignableApis.value) next.delete(api.id)
    }
    selectedApiIds.value = next
  }

  function collectAllMenuIds(items: MenuItem[]): number[] {
    const result: number[] = []
    for (const item of items) {
      result.push(item.id)
      if (item.children?.length) result.push(...collectAllMenuIds(item.children))
    }
    return result
  }

  function toggleSelectAllMenus(selectAll: boolean) {
    menuTreeRef.value?.setCheckedKeys(selectAll ? collectAllMenuIds(menus.value) : [])
  }

  function handleSearch() {
    replaceSearchParams({ keyword: searchForm.keyword.trim() || undefined })
    void getData()
  }

  function handleReset() {
    searchForm.keyword = ''
    resetSearchParams()
  }

  function openEditor(row?: RoleItem) {
    Object.assign(form, emptyForm(), row || {})
    editorVisible.value = true
    void nextTick(() => roleFormRef.value?.clearValidate())
  }

  async function saveRole() {
    const valid = await roleFormRef.value?.validate().catch(() => false)
    if (!valid) return
    savingRole.value = true
    try {
      if (form.id) await updateRole(form.id, form)
      else await createRole(form)
      editorVisible.value = false
      ElMessage.success('保存成功')
      await refreshData()
    } finally {
      savingRole.value = false
    }
  }

  async function remove(row: RoleItem) {
    try {
      await ElMessageBox.confirm(`确定删除角色“${row.name}”吗？`, '删除确认', { type: 'warning' })
    } catch {
      return
    }
    await deleteRole(row.id)
    ElMessage.success('删除成功')
    await refreshData()
  }

  async function openPermissions(row: RoleItem) {
    selectedRole.value = row
    apiKeyword.value = ''
    apiGroup.value = ''
    loadingPermissions.value = true
    try {
      const [snapshot, menuTree, apiPage] = await Promise.all([
        fetchRolePermissions(row.id),
        fetchGetMenuList(),
        fetchApiResources({ current: 1, size: 1000 })
      ])
      permissions.value = {
        menu: {
          ...snapshot.menu,
          menuIds: snapshot.menu?.menuIds || [],
          buttonIds: snapshot.menu?.buttonIds || []
        },
        api: {
          ...snapshot.api,
          apiResourceIds: snapshot.api?.apiResourceIds || []
        }
      }
      menus.value = menuTree
      apis.value = apiPage.records
      const activeIdSet = new Set(assignableApis.value.map((api) => api.id))
      selectedApiIds.value = new Set(
        permissions.value.api.apiResourceIds.filter((id) => activeIdSet.has(id))
      )
      permissionVisible.value = true
      await nextTick()
      menuTreeRef.value?.setCheckedKeys([
        ...(permissions.value.menu.menuIds || []),
        ...(permissions.value.menu.buttonIds || [])
      ])
      await syncApiTableSelection()
    } finally {
      loadingPermissions.value = false
    }
  }

  async function saveMenuPermissions() {
    if (!selectedRole.value || !permissions.value) return
    savingMenuPermissions.value = true
    try {
      const { menuIds, buttonIds } = normalizeMenuPermissionSelection(
        menus.value,
        menuTreeRef.value.getCheckedKeys().map(Number)
      )
      const result = await updateRoleMenuPermissions(
        selectedRole.value.id,
        menuIds,
        buttonIds,
        permissions.value.menu.etag
      )
      permissions.value.menu = {
        ...permissions.value.menu,
        ...result,
        menuIds,
        buttonIds
      }
      ElMessage.success('菜单权限已保存')
    } finally {
      savingMenuPermissions.value = false
    }
  }

  async function saveApiPermissions() {
    if (!selectedRole.value || !permissions.value) return
    savingApiPermissions.value = true
    try {
      const assignableIds = Array.from(selectedApiIds.value)
      const result = await updateRoleApiPermissions(
        selectedRole.value.id,
        assignableIds,
        permissions.value.api.etag
      )
      const historicalIds = historicalAssignedApis.value.map((item) => item.id)
      permissions.value.api = {
        ...permissions.value.api,
        ...result,
        apiResourceIds: [...assignableIds, ...historicalIds]
      }
      ElMessage.success('API 权限已保存')
    } finally {
      savingApiPermissions.value = false
    }
  }
</script>
