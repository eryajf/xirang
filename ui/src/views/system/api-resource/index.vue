<template>
  <div class="system-management-page">
    <SystemPageHeader title="API 管理" description="发现运行时接口并维护接口元数据与权限生命周期。">
      <template #actions>
        <ElButton v-auth="'api:reconcile'" type="primary" :loading="syncing" @click="sync">
          发现并同步
        </ElButton>
      </template>
    </SystemPageHeader>

    <ElCard v-show="showSearchBar" class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="handleSearch">
        <ElFormItem label="关键词">
          <ElInput v-model="searchForm.keyword" clearable placeholder="名称或路径" />
        </ElFormItem>
        <ElFormItem label="访问类型">
          <ElSelect v-model="searchForm.accessType" clearable style="width: 160px">
            <ElOption
              v-for="item in accessTypeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="生命周期">
          <ElSelect v-model="searchForm.lifecycle" clearable style="width: 160px">
            <ElOption
              v-for="item in lifecycleOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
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

    <ElDialog v-model="visible" class="system-dialog" title="维护 API 元数据">
      <ElDescriptions :column="1" border class="mb-4">
        <ElDescriptionsItem label="接口">{{ form.method }} {{ form.path }}</ElDescriptionsItem>
        <ElDescriptionsItem label="访问类型">
          {{ accessTypeLabels[form.accessType] }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="关联角色">
          <template v-if="referencedRoleNames.length">
            <ElTag v-for="name in referencedRoleNames" :key="name" class="mr-1">{{ name }}</ElTag>
          </template>
          <span v-else>暂无角色授权</span>
        </ElDescriptionsItem>
      </ElDescriptions>
      <ElForm label-width="90px">
        <ElFormItem label="名称"><ElInput v-model="form.name" /></ElFormItem>
        <ElFormItem label="分组"><ElInput v-model="form.group" /></ElFormItem>
        <ElFormItem label="描述">
          <ElInput v-model="form.description" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem v-if="form.accessType === 'PERMISSIONED'" label="状态">
          <ElSelect v-model="form.lifecycle">
            <ElOption
              v-if="form.lifecycle === 'PENDING_REVIEW'"
              label="待审核"
              value="PENDING_REVIEW"
              disabled
            />
            <ElOption label="启用" value="ACTIVE" />
            <ElOption label="停用" value="DISABLED" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="visible = false">取消</ElButton>
        <ElButton v-auth="'api:update'" type="primary" :loading="saving" @click="save">
          保存
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="previewVisible"
      class="system-dialog system-dialog--wide"
      title="API 同步差异预览"
      :close-on-click-modal="false"
    >
      <ElAlert
        title="请逐项确认运行时路由与平台记录的差异；未分类接口同步后仍会保持拒绝访问。"
        type="warning"
        :closable="false"
        class="mb-3"
      />
      <ElTabs v-model="previewTab">
        <ElTabPane
          v-for="section in previewSections"
          :key="section.key"
          :name="section.key"
          :label="`${section.label} (${section.records.length})`"
        >
          <ElTable :data="section.records" max-height="430" empty-text="本类无差异">
            <ElTableColumn prop="group" label="分组" width="130" />
            <ElTableColumn prop="name" label="名称" min-width="160" />
            <ElTableColumn prop="method" label="方法" width="90" />
            <ElTableColumn prop="path" label="路径" min-width="260" />
            <ElTableColumn label="访问类型" width="120">
              <template #default="{ row }">{{ accessTypeLabel(row.accessType) }}</template>
            </ElTableColumn>
          </ElTable>
        </ElTabPane>
      </ElTabs>
      <template #footer>
        <ElButton @click="previewVisible = false">取消</ElButton>
        <ElButton v-auth="'api:reconcile'" type="primary" :loading="syncing" @click="applySync">
          确认同步 {{ previewChangeCount }} 项
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { h } from 'vue'
  import { ElButton, ElTag } from 'element-plus'
  import {
    fetchApiResource,
    fetchApiResources,
    fetchGetRoleList,
    previewApiReconcile,
    reconcileApis,
    updateApiResource,
    type ApiResourceItem,
    type ReconcilePreview,
    type RoleItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useAuth } from '@/hooks/core/useAuth'
  import { useTable } from '@/hooks/core/useTable'
  import {
    buildPreviewSections,
    previewChangeCount as countPreviewChanges
  } from './reconcile-utils'

  defineOptions({ name: 'SystemApiResource' })

  type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger'

  const { hasAuth } = useAuth()
  const showSearchBar = ref(true)
  const accessTypeLabels: Record<ApiResourceItem['accessType'], string> = {
    PUBLIC: '公开访问',
    AUTHENTICATED: '登录可用',
    PERMISSIONED: '权限控制',
    INTERNAL: '内部控制',
    UNCLASSIFIED: '未分类'
  }
  const lifecycleLabels: Record<ApiResourceItem['lifecycle'], string> = {
    PENDING_REVIEW: '待审核',
    ACTIVE: '已启用',
    DISABLED: '已停用',
    OFFLINE: '已下线'
  }
  const accessTypeOptions = Object.entries(accessTypeLabels).map(([value, label]) => ({
    value,
    label
  }))
  const lifecycleOptions = Object.entries(lifecycleLabels).map(([value, label]) => ({
    value,
    label
  }))
  const searchForm = reactive({ keyword: '', accessType: '', lifecycle: '' })
  const syncing = ref(false)
  const saving = ref(false)
  const visible = ref(false)
  const previewVisible = ref(false)
  const previewTab = ref('added')
  const preview = ref<ReconcilePreview>()
  const roles = ref<RoleItem[]>([])
  const referencedRoleIds = ref<number[]>([])
  const form = reactive({} as ApiResourceItem)
  const referencedRoleNames = computed(() => {
    const selected = new Set(referencedRoleIds.value)
    return roles.value.filter((role) => selected.has(role.id)).map((role) => role.name)
  })
  const previewSections = computed(() => buildPreviewSections(preview.value))
  const previewChangeCount = computed(() => countPreviewChanges(preview.value))

  function methodTagType(method: string): TagType {
    const types: Record<string, TagType> = {
      GET: 'success',
      POST: 'primary',
      PUT: 'warning',
      PATCH: 'warning',
      DELETE: 'danger'
    }
    return types[method] || 'info'
  }

  function accessTypeTagType(accessType: ApiResourceItem['accessType']): TagType {
    const types: Record<ApiResourceItem['accessType'], TagType> = {
      PUBLIC: 'success',
      AUTHENTICATED: 'primary',
      PERMISSIONED: 'warning',
      INTERNAL: 'info',
      UNCLASSIFIED: 'danger'
    }
    return types[accessType]
  }

  function accessTypeLabel(accessType: ApiResourceItem['accessType']) {
    return accessTypeLabels[accessType]
  }

  function lifecycleTagType(lifecycle: ApiResourceItem['lifecycle']): TagType {
    const types: Record<ApiResourceItem['lifecycle'], TagType> = {
      PENDING_REVIEW: 'warning',
      ACTIVE: 'success',
      DISABLED: 'info',
      OFFLINE: 'danger'
    }
    return types[lifecycle]
  }

  function lifecycleLabel(lifecycle: ApiResourceItem['lifecycle']) {
    return lifecycleLabels[lifecycle]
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
      apiFn: fetchApiResources,
      apiParams: { current: 1, size: 20 },
      columnsFactory: () => [
        { prop: 'group', label: '分组', width: 120 },
        { prop: 'name', label: '名称', minWidth: 160 },
        {
          prop: 'method',
          label: '方法',
          width: 90,
          formatter: (row: ApiResourceItem) =>
            h(ElTag, { type: methodTagType(row.method) }, () => row.method)
        },
        { prop: 'path', label: '路径', minWidth: 240, showOverflowTooltip: true },
        {
          prop: 'accessType',
          label: '访问类型',
          width: 130,
          formatter: (row: ApiResourceItem) =>
            h(ElTag, { type: accessTypeTagType(row.accessType) }, () =>
              accessTypeLabel(row.accessType)
            )
        },
        {
          prop: 'lifecycle',
          label: '生命周期',
          width: 120,
          formatter: (row: ApiResourceItem) =>
            h(ElTag, { type: lifecycleTagType(row.lifecycle) }, () => lifecycleLabel(row.lifecycle))
        },
        {
          prop: 'operation',
          label: '操作',
          width: 90,
          fixed: 'right',
          formatter: (row: ApiResourceItem) =>
            hasAuth('api:update')
              ? h(
                  ElButton,
                  { link: true, type: 'primary', onClick: () => openEditor(row) },
                  () => '维护'
                )
              : null
        }
      ]
    }
  })

  function handleSearch() {
    replaceSearchParams({
      keyword: searchForm.keyword.trim() || undefined,
      accessType: searchForm.accessType || undefined,
      lifecycle: searchForm.lifecycle || undefined
    })
    void getData()
  }

  function handleReset() {
    searchForm.keyword = ''
    searchForm.accessType = ''
    searchForm.lifecycle = ''
    resetSearchParams()
  }

  async function openEditor(row: ApiResourceItem) {
    const [detail, rolePage] = await Promise.all([
      fetchApiResource(row.id),
      roles.value.length
        ? Promise.resolve({ records: roles.value })
        : fetchGetRoleList({ current: 1, size: 1000 }, { showErrorMessage: false }).catch(() => ({
            records: [] as RoleItem[]
          }))
    ])
    Object.assign(form, detail.resource)
    referencedRoleIds.value = detail.roleIds || []
    roles.value = rolePage.records
    visible.value = true
  }

  async function save() {
    if (!form.name.trim() || !form.group.trim()) {
      return ElMessage.warning('API 名称和业务分组不能为空')
    }
    saving.value = true
    try {
      await updateApiResource(form.id, {
        name: form.name,
        group: form.group,
        description: form.description,
        lifecycle: form.lifecycle
      })
      visible.value = false
      ElMessage.success('保存成功')
      await refreshData()
    } finally {
      saving.value = false
    }
  }

  async function sync() {
    syncing.value = true
    try {
      preview.value = await previewApiReconcile()
      if (!previewChangeCount.value) return ElMessage.success('运行时接口与平台已一致')
      previewTab.value =
        previewSections.value.find((section) => section.records.length)?.key || 'added'
      previewVisible.value = true
    } finally {
      syncing.value = false
    }
  }

  async function applySync() {
    if (!preview.value) return
    syncing.value = true
    try {
      await reconcileApis(preview.value.fingerprint)
      previewVisible.value = false
      ElMessage.success('API 同步完成')
      await refreshData()
    } finally {
      syncing.value = false
    }
  }
</script>
