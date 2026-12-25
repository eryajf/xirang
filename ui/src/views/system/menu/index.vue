<template>
  <div class="system-management-page">
    <SystemPageHeader title="菜单管理" description="维护动态路由、页面组件与按钮权限标识。">
      <template #actions>
        <ElButton v-auth="'menu:create'" type="primary" @click="openEditor()">新增菜单</ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent>
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="标题、路径、组件或权限标识" />
        </ElFormItem>
        <ElFormItem label="类型">
          <ElSelect v-model="query.type" clearable placeholder="全部类型" style="width: 140px">
            <ElOption
              v-for="item in menuTypes"
              :key="item"
              :label="typeLabels[item]"
              :value="item"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="query.status" clearable placeholder="全部状态" style="width: 120px">
            <ElOption label="启用" value="ENABLED" />
            <ElOption label="停用" value="DISABLED" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton @click="resetFilter">重置</ElButton>
          <ElButton @click="toggleExpansion">{{ expanded ? '全部折叠' : '全部展开' }}</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ElTable ref="tableRef" v-loading="loading" :data="displayMenus" row-key="id">
        <ElTableColumn prop="title" label="标题" min-width="180">
          <template #default="{ row }">
            <span class="inline-flex items-center gap-1.5">
              <ArtSvgIcon v-if="row.icon" :icon="row.icon" class="text-base" />
              <span>{{ row.title }}</span>
            </span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="type" label="类型" width="110">
          <template #default="{ row }"
            ><ElTag>{{ menuTypeLabel(row.type) }}</ElTag></template
          >
        </ElTableColumn>
        <ElTableColumn prop="path" label="路由/标识" min-width="180">
          <template #default="{ row }">
            {{ row.type === 'BUTTON' ? row.authMark : row.path }}
          </template>
        </ElTableColumn>
        <ElTableColumn prop="component" label="组件" min-width="180" />
        <ElTableColumn prop="sort" label="排序" width="70" />
        <ElTableColumn label="状态" width="80">
          <template #default="{ row }">
            <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
              {{ row.status === 'ENABLED' ? '启用' : '停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <ElButton
              v-if="row.type !== 'BUTTON'"
              v-auth="'menu:create'"
              link
              type="primary"
              @click="openEditor(undefined, row)"
            >
              新增子项
            </ElButton>
            <ElButton v-auth="'menu:update'" link @click="openEditor(row)">编辑</ElButton>
            <ElButton v-auth="'menu:delete'" link type="danger" @click="remove(row)">删除</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDialog v-model="visible" class="system-dialog" :title="form.id ? '编辑菜单' : '新增菜单'">
      <ElForm ref="menuFormRef" :model="form" :rules="menuRules" label-width="100px">
        <ElFormItem label="类型" prop="type">
          <ElRadioGroup v-model="form.type" :disabled="Boolean(form.id)">
            <ElRadioButton v-for="item in menuTypes" :key="item" :value="item">
              {{ typeLabels[item] }}
            </ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem label="父级" prop="parentId">
          <ElTreeSelect v-model="form.parentId" :data="parentOptions" check-strictly clearable />
        </ElFormItem>
        <ElFormItem label="标题" prop="title"><ElInput v-model="form.title" /></ElFormItem>
        <ElFormItem v-if="form.type !== 'BUTTON'" label="路由名称" prop="name">
          <ElInput v-model="form.name" placeholder="全局唯一英文标识，如 SystemAsset" />
        </ElFormItem>
        <ElFormItem v-if="form.type !== 'BUTTON'" label="路由路径" prop="path">
          <ElInput v-model="form.path" placeholder="使用绝对路径，例如 /system/user" />
        </ElFormItem>
        <ElFormItem v-if="form.type === 'PAGE'" label="页面组件" prop="component">
          <ElSelect v-model="form.component" filterable placeholder="从组件清单中选择">
            <ElOption
              v-for="item in components"
              :key="item.key"
              :label="item.key"
              :value="item.key"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem v-if="['IFRAME', 'EXTERNAL'].includes(form.type)" label="链接" prop="link">
          <ElInput v-model="form.link" placeholder="必须以 https:// 开头" />
        </ElFormItem>
        <ElFormItem v-if="form.type === 'BUTTON'" label="权限标识" prop="authMark">
          <ElInput v-model="form.authMark" placeholder="例如 user:create" />
        </ElFormItem>
        <ElFormItem label="图标" prop="icon">
          <ElInput v-model="form.icon" placeholder="Iconify 图标名，如 ri:user-3-line">
            <template #prefix>
              <ArtSvgIcon v-if="form.icon" :icon="form.icon" class="text-base" />
            </template>
          </ElInput>
        </ElFormItem>
        <ElFormItem label="排序"><ElInputNumber v-model="form.sort" :min="0" /></ElFormItem>
        <ElFormItem v-if="form.type !== 'BUTTON'" label="文字徽章">
          <ElInput v-model="form.textBadge" placeholder="例如 Hot" />
        </ElFormItem>
        <ElFormItem v-if="form.type !== 'BUTTON'" label="重定向">
          <ElInput v-model="form.redirect" placeholder="可选，例如 /dashboard/console" />
        </ElFormItem>
        <ElFormItem v-if="form.type !== 'BUTTON'" label="菜单隐藏">
          <ElSwitch v-model="form.hidden" />
        </ElFormItem>
        <ElFormItem v-if="form.type === 'PAGE'" label="页面缓存">
          <ElSwitch v-model="form.keepAlive" />
        </ElFormItem>
        <ElFormItem v-if="form.type === 'PAGE'" label="固定标签">
          <ElSwitch v-model="form.fixedTab" />
        </ElFormItem>
        <ElFormItem v-if="form.type === 'PAGE'" label="全屏页面">
          <ElSwitch v-model="form.isFullPage" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElRadioGroup v-model="form.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="visible = false">取消</ElButton>
        <ElButton
          v-auth="form.id ? 'menu:update' : 'menu:create'"
          type="primary"
          :loading="saving"
          @click="save"
        >
          保存
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    createMenu,
    deleteMenu,
    fetchGetMenuList,
    fetchMenuComponents,
    updateMenu,
    type MenuItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { ElMessageBox, type FormInstance, type FormRules } from 'element-plus'

  defineOptions({ name: 'SystemMenu' })

  const menuTypes = ['DIRECTORY', 'PAGE', 'IFRAME', 'EXTERNAL', 'BUTTON'] as const
  const typeLabels: Record<(typeof menuTypes)[number], string> = {
    DIRECTORY: '目录',
    PAGE: '页面',
    IFRAME: '内嵌',
    EXTERNAL: '外链',
    BUTTON: '按钮'
  }
  const menuTypeLabel = (type: MenuItem['type']) => typeLabels[type]
  const menus = ref<MenuItem[]>([])
  const components = ref<Array<{ key: string; source: string }>>([])
  const tableRef = ref()
  const menuFormRef = ref<FormInstance>()
  const loading = ref(false)
  const saving = ref(false)
  const visible = ref(false)
  const expanded = ref(false)
  const query = reactive({ keyword: '', type: '', status: '' })
  const emptyForm = () => ({
    id: 0,
    parentId: undefined as number | undefined,
    type: 'PAGE' as MenuItem['type'],
    title: '',
    name: '',
    path: '',
    component: '',
    icon: '',
    authMark: '',
    link: '',
    redirect: '',
    sort: 0,
    status: 'ENABLED',
    hidden: false,
    keepAlive: false,
    fixedTab: false,
    isFullPage: false,
    textBadge: ''
  })
  const form = reactive(emptyForm())
  const menuRules = computed<FormRules>(() => ({
    title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
    parentId:
      form.type === 'BUTTON'
        ? [{ required: true, message: '按钮必须选择父级页面', trigger: 'change' }]
        : [],
    name:
      form.type !== 'BUTTON'
        ? [{ required: true, message: '请输入路由名称', trigger: 'blur' }]
        : [],
    path:
      form.type !== 'BUTTON'
        ? [{ required: true, message: '请输入路由路径', trigger: 'blur' }]
        : [],
    component:
      form.type === 'PAGE'
        ? [{ required: true, message: '请选择页面组件', trigger: 'change' }]
        : [],
    link: ['IFRAME', 'EXTERNAL'].includes(form.type)
      ? [{ required: true, message: '请输入 HTTPS 链接', trigger: 'blur' }]
      : [],
    authMark:
      form.type === 'BUTTON' ? [{ required: true, message: '请输入权限标识', trigger: 'blur' }] : []
  }))

  const parentOptions = computed(() => {
    const map = (items: MenuItem[]): any[] =>
      items
        .filter((item) => item.type !== 'BUTTON' && item.id !== form.id)
        .map((item) => ({
          value: item.id,
          label: item.title,
          children: item.children ? map(item.children) : undefined
        }))
    return map(menus.value)
  })
  const displayMenus = computed(() => {
    const keyword = query.keyword.trim().toLowerCase()
    const filter = (items: MenuItem[]): MenuItem[] => {
      const result: MenuItem[] = []
      for (const item of items) {
        const children = item.children ? filter(item.children) : []
        const keywordMatch =
          !keyword ||
          [item.title, item.path, item.component, item.authMark]
            .filter(Boolean)
            .some((value) => String(value).toLowerCase().includes(keyword))
        const selfMatch =
          keywordMatch &&
          (!query.type || item.type === query.type) &&
          (!query.status || item.status === query.status)
        if (selfMatch || children.length) result.push({ ...item, children })
      }
      return result
    }
    return filter(menus.value)
  })

  function resetFilter() {
    query.keyword = ''
    query.type = ''
    query.status = ''
  }

  async function toggleExpansion() {
    expanded.value = !expanded.value
    await nextTick()
    const visit = (items: MenuItem[]) => {
      for (const item of items) {
        tableRef.value?.toggleRowExpansion(item, expanded.value)
        if (item.children?.length) visit(item.children)
      }
    }
    visit(displayMenus.value)
  }

  async function load() {
    loading.value = true
    try {
      ;[menus.value, components.value] = await Promise.all([
        fetchGetMenuList(),
        fetchMenuComponents()
      ])
    } finally {
      loading.value = false
    }
  }

  function openEditor(row?: MenuItem, parent?: MenuItem) {
    const defaultType: MenuItem['type'] = parent?.type === 'PAGE' ? 'BUTTON' : 'PAGE'
    Object.assign(form, emptyForm(), { type: defaultType }, row || {}, {
      parentId: parent?.id ?? row?.parentId
    })
    visible.value = true
    void nextTick(() => menuFormRef.value?.clearValidate())
  }

  async function save() {
    const valid = await menuFormRef.value?.validate().catch(() => false)
    if (!valid) return
    saving.value = true
    try {
      if (form.id) await updateMenu(form.id, form)
      else await createMenu(form)
      visible.value = false
      ElMessage.success('保存成功')
      await load()
    } finally {
      saving.value = false
    }
  }

  async function remove(row: MenuItem) {
    try {
      await ElMessageBox.confirm(`确定删除“${row.title}”及其关联吗？`, '删除确认', {
        type: 'warning'
      })
    } catch {
      return
    }
    await deleteMenu(row.id)
    ElMessage.success('删除成功')
    await load()
  }

  onMounted(load)
</script>
