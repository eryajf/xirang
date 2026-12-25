<template>
  <div class="system-management-page">
    <SystemPageHeader title="部门管理" description="维护组织层级、部门负责人及启停状态。">
      <template #actions>
        <ElButton v-auth="'department:create'" type="primary" @click="openEditor()">
          新增部门
        </ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent>
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="部门名称、编码或负责人" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="query.status" clearable placeholder="全部状态" style="width: 130px">
            <ElOption label="启用" value="ENABLED" />
            <ElOption label="停用" value="DISABLED" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton @click="resetFilter">重置</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ElTable v-loading="loading" :data="displayDepartments" row-key="id" default-expand-all>
        <ElTableColumn prop="name" label="部门名称" min-width="180" />
        <ElTableColumn prop="code" label="编码" min-width="140" />
        <ElTableColumn prop="leader" label="负责人" min-width="120" />
        <ElTableColumn prop="sort" label="排序" width="80" />
        <ElTableColumn label="状态" width="90">
          <template #default="{ row }">
            <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
              {{ row.status === 'ENABLED' ? '启用' : '停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <ElButton
              v-auth="'department:create'"
              link
              type="primary"
              @click="openEditor(undefined, row.id)"
            >
              新增下级
            </ElButton>
            <ElButton v-auth="'department:update'" link @click="openEditor(row)">编辑</ElButton>
            <ElButton v-auth="'department:delete'" link type="danger" @click="remove(row)">
              删除
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDialog v-model="visible" class="system-dialog" :title="form.id ? '编辑部门' : '新增部门'">
      <ElForm ref="deptFormRef" :model="form" :rules="deptRules" label-width="90px">
        <ElFormItem label="上级部门" prop="parentId">
          <ElTreeSelect v-model="form.parentId" :data="parentOptions" clearable check-strictly />
        </ElFormItem>
        <ElFormItem label="部门名称" prop="name">
          <ElInput v-model="form.name" />
        </ElFormItem>
        <ElFormItem label="部门编码" prop="code">
          <ElInput v-model="form.code" :disabled="Boolean(form.id)" />
        </ElFormItem>
        <ElFormItem label="负责人" prop="leader">
          <ElInput v-model="form.leader" />
        </ElFormItem>
        <ElFormItem label="排序" prop="sort">
          <ElInputNumber v-model="form.sort" :min="0" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElRadioGroup v-model="form.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="visible = false">取消</ElButton>
        <ElButton
          v-auth="form.id ? 'department:update' : 'department:create'"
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
    createDepartment,
    deleteDepartment,
    fetchDepartments,
    updateDepartment,
    type DepartmentItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { ElMessageBox, type FormInstance, type FormRules } from 'element-plus'

  defineOptions({ name: 'SystemDepartment' })

  const departments = ref<DepartmentItem[]>([])
  const loading = ref(false)
  const saving = ref(false)
  const visible = ref(false)
  const deptFormRef = ref<FormInstance>()
  const query = reactive({ keyword: '', status: '' })
  const deptRules: FormRules = {
    name: [{ required: true, message: '请输入部门名称', trigger: 'blur' }],
    code: [{ required: true, message: '请输入部门编码', trigger: 'blur' }]
  }
  const emptyForm = () => ({
    id: 0,
    parentId: undefined as number | undefined,
    name: '',
    code: '',
    leader: '',
    sort: 0,
    status: 'ENABLED'
  })
  const form = reactive(emptyForm())
  const parentOptions = computed(() => {
    const map = (items: DepartmentItem[]): any[] =>
      items
        .filter((item) => item.id !== form.id)
        .map((item) => ({
          value: item.id,
          label: item.name,
          children: item.children ? map(item.children) : undefined
        }))
    return map(departments.value)
  })
  const displayDepartments = computed(() => {
    const keyword = query.keyword.trim().toLowerCase()
    const filter = (items: DepartmentItem[]): DepartmentItem[] => {
      const result: DepartmentItem[] = []
      for (const item of items) {
        const children = item.children ? filter(item.children) : []
        const keywordMatch =
          !keyword ||
          [item.name, item.code, item.leader]
            .filter(Boolean)
            .some((value) => String(value).toLowerCase().includes(keyword))
        const selfMatch = keywordMatch && (!query.status || item.status === query.status)
        if (selfMatch || children.length) result.push({ ...item, children })
      }
      return result
    }
    return filter(departments.value)
  })

  function resetFilter() {
    query.keyword = ''
    query.status = ''
  }

  async function load() {
    loading.value = true
    try {
      departments.value = await fetchDepartments(true)
    } finally {
      loading.value = false
    }
  }

  function openEditor(row?: DepartmentItem, parentId?: number) {
    Object.assign(form, emptyForm(), row || {}, { parentId: parentId ?? row?.parentId })
    visible.value = true
    void nextTick(() => deptFormRef.value?.clearValidate())
  }

  async function save() {
    const valid = await deptFormRef.value?.validate().catch(() => false)
    if (!valid) return
    saving.value = true
    try {
      if (form.id) await updateDepartment(form.id, form)
      else await createDepartment(form)
      visible.value = false
      ElMessage.success('保存成功')
      await load()
    } finally {
      saving.value = false
    }
  }

  async function remove(row: DepartmentItem) {
    try {
      await ElMessageBox.confirm(`确定删除部门“${row.name}”吗？`, '删除确认', { type: 'warning' })
    } catch {
      return
    }
    await deleteDepartment(row.id)
    ElMessage.success('删除成功')
    await load()
  }

  onMounted(load)
</script>
