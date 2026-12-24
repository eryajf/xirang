<template>
  <div class="system-management-page">
    <SystemPageHeader title="角色管理" description="配置角色基础信息以及菜单、按钮和 API 权限。">
      <template #actions>
        <ElButton v-auth="'role:create'" type="primary" @click="openEditor()">新增角色</ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="search">
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="角色名称或编码" />
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton type="primary" native-type="submit">查询</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ElTable v-loading="loading" :data="page.records">
        <ElTableColumn prop="name" label="角色名称" min-width="140" />
        <ElTableColumn prop="code" label="角色编码" min-width="150" />
        <ElTableColumn prop="description" label="描述" min-width="180" />
        <ElTableColumn label="数据范围" min-width="140">
          <template #default="{ row }">
            {{ dataScopeLabel(row.dataScope) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="90">
          <template #default="{ row }">
            <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
              {{ row.status === 'ENABLED' ? '启用' : '停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="类型" width="90">
          <template #default="{ row }">{{ row.isSystem ? '系统' : '普通' }}</template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <ElButton
              v-if="
                !row.isSystem &&
                (hasAuth('role:menu-permissions') || hasAuth('role:api-permissions'))
              "
              link
              type="primary"
              @click="openPermissions(row)"
            >
              授权
            </ElButton>
            <ElButton v-if="!row.isSystem" v-auth="'role:update'" link @click="openEditor(row)">
              编辑
            </ElButton>
            <ElButton
              v-if="!row.isSystem"
              v-auth="'role:delete'"
              link
              type="danger"
              @click="remove(row)"
            >
              删除
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
      <ElPagination
        v-model:current-page="query.current"
        v-model:page-size="query.size"
        class="system-pagination"
        :total="page.total"
        layout="total, sizes, prev, pager, next"
        @change="load"
      />
    </ElCard>

    <ElDialog
      v-model="editorVisible"
      class="system-dialog"
      :title="form.id ? '编辑角色' : '新增角色'"
    >
      <ElForm label-width="90px">
        <ElFormItem label="角色名称" required><ElInput v-model="form.name" /></ElFormItem>
        <ElFormItem label="角色编码" required>
          <ElInput v-model="form.code" :disabled="Boolean(form.id)" />
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput v-model="form.description" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElRadioGroup v-model="form.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem label="数据范围">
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
      <ElTabs v-model="activeTab">
        <ElTabPane label="菜单与按钮" name="menu">
          <ElAlert
            title="页面与其按钮权限一起保存；并发修改会提示重新加载。"
            type="info"
            :closable="false"
            class="mb-3"
          />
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
          <div class="system-permission-scroll">
            <ElTable
              ref="apiTableRef"
              :data="assignableApis"
              max-height="480"
              @selection-change="apiSelection = $event"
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
  import { ElMessageBox } from 'element-plus'
  import { findHistoricalAssignedApis, normalizeMenuPermissionSelection } from './permission-utils'

  defineOptions({ name: 'SystemRole' })

  const { hasAuth } = useAuth()
  const query = reactive({ keyword: '', current: 1, size: 20 })
  const page = reactive({ records: [] as RoleItem[], total: 0 })
  const loading = ref(false)
  const savingRole = ref(false)
  const savingMenuPermissions = ref(false)
  const savingApiPermissions = ref(false)
  const editorVisible = ref(false)
  const permissionVisible = ref(false)
  const selectedRole = ref<RoleItem>()
  const permissions = ref<PermissionSnapshot>()
  const menus = ref<MenuItem[]>([])
  const apis = ref<ApiResourceItem[]>([])
  const apiSelection = ref<ApiResourceItem[]>([])
  const menuTreeRef = ref()
  const apiTableRef = ref()
  const activeTab = ref('menu')
  const dataScopeText: Record<RoleItem['dataScope'], string> = {
    ALL: '全部数据',
    DEPARTMENT_AND_CHILDREN: '本部门及子部门',
    DEPARTMENT: '仅本部门',
    SELF: '仅本人'
  }
  function dataScopeLabel(value: unknown) {
    return dataScopeText[value as RoleItem['dataScope']] || String(value || '')
  }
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
  const historicalAssignedApis = computed(() => {
    return findHistoricalAssignedApis(apis.value, permissions.value?.api.apiResourceIds || [])
  })

  async function load() {
    loading.value = true
    try {
      const result = await fetchGetRoleList(query)
      page.records = result.records
      page.total = result.total
    } finally {
      loading.value = false
    }
  }

  function search() {
    query.current = 1
    void load()
  }

  function openEditor(row?: RoleItem) {
    Object.assign(form, emptyForm(), row || {})
    editorVisible.value = true
  }

  async function saveRole() {
    if (!form.name || !form.code) return ElMessage.warning('请填写名称和编码')
    savingRole.value = true
    try {
      if (form.id) await updateRole(form.id, form)
      else await createRole(form)
      editorVisible.value = false
      ElMessage.success('保存成功')
      await load()
    } finally {
      savingRole.value = false
    }
  }

  async function remove(row: RoleItem) {
    await ElMessageBox.confirm(`确定删除角色“${row.name}”吗？`, '删除确认')
    await deleteRole(row.id)
    await load()
  }

  async function openPermissions(row: RoleItem) {
    selectedRole.value = row
    const [snapshot, menuTree, apiPage] = await Promise.all([
      fetchRolePermissions(row.id),
      fetchGetMenuList(),
      fetchApiResources({ current: 1, size: 1000 })
    ])
    permissions.value = snapshot
    menus.value = menuTree
    apis.value = apiPage.records
    permissionVisible.value = true
    await nextTick()
    menuTreeRef.value?.setCheckedKeys([
      ...(snapshot.menu.menuIds || []),
      ...(snapshot.menu.buttonIds || [])
    ])
    apiTableRef.value?.clearSelection()
    for (const api of assignableApis.value) {
      if (snapshot.api.apiResourceIds.includes(api.id)) {
        apiTableRef.value?.toggleRowSelection(api, true)
      }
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
      permissions.value.menu = result
      ElMessage.success('菜单权限已保存')
    } finally {
      savingMenuPermissions.value = false
    }
  }

  async function saveApiPermissions() {
    if (!selectedRole.value || !permissions.value) return
    savingApiPermissions.value = true
    try {
      const result = await updateRoleApiPermissions(
        selectedRole.value.id,
        apiSelection.value.map((item) => item.id),
        permissions.value.api.etag
      )
      permissions.value.api = result
      ElMessage.success('API 权限已保存')
    } finally {
      savingApiPermissions.value = false
    }
  }

  onMounted(load)
</script>
