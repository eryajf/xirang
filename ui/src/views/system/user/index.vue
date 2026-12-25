<template>
  <div class="system-management-page">
    <SystemPageHeader title="用户管理" description="维护平台用户、所属部门、角色与登录状态。">
      <template #actions>
        <ElButton v-auth="'user:create'" type="primary" @click="openEditor()">新增用户</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard v-show="showSearchBar" class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="handleSearch">
        <ElFormItem label="关键词">
          <ElInput v-model="searchForm.keyword" clearable placeholder="用户名/姓名/邮箱" />
        </ElFormItem>
        <ElFormItem v-if="departmentOptions.length" label="部门">
          <ElTreeSelect
            v-model="searchForm.departmentId"
            :data="departmentOptions"
            check-strictly
            clearable
            placeholder="全部部门"
            style="width: 180px"
          />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect
            v-model="searchForm.status"
            clearable
            placeholder="全部状态"
            style="width: 130px"
          >
            <ElOption
              v-for="item in statusOptions"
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

    <ElDialog
      v-model="editorVisible"
      class="system-dialog"
      :title="form.id ? '编辑用户' : '新增用户'"
    >
      <ElForm ref="userFormRef" :model="form" :rules="userRules" label-width="90px">
        <ElFormItem label="用户名" prop="username">
          <ElInput v-model="form.username" autocomplete="off" :disabled="Boolean(form.id)" />
        </ElFormItem>
        <ElFormItem label="姓名" prop="displayName">
          <ElInput v-model="form.displayName" autocomplete="off" />
        </ElFormItem>
        <ElFormItem v-if="!form.id" label="初始密码" prop="password">
          <ElInput
            v-model="form.password"
            type="password"
            autocomplete="new-password"
            show-password
            placeholder="至少 12 个字符"
          />
        </ElFormItem>
        <ElFormItem label="邮箱" prop="email">
          <ElInput v-model="form.email" />
        </ElFormItem>
        <ElFormItem label="手机号" prop="phone">
          <ElInput v-model="form.phone" />
        </ElFormItem>
        <ElFormItem label="部门" prop="departmentId">
          <ElTreeSelect
            v-model="form.departmentId"
            :data="departmentOptions"
            check-strictly
            clearable
          />
        </ElFormItem>
        <ElFormItem v-auth="'user:roles'" label="角色" prop="roleIds">
          <ElSelect v-model="form.roleIds" multiple>
            <ElOption
              v-for="role in selectableRoles"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElRadioGroup v-model="form.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="editorVisible = false">取消</ElButton>
        <ElButton
          v-auth="form.id ? 'user:update' : 'user:create'"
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
  import { h } from 'vue'
  import { ElButton, ElMessageBox, ElTag, type FormInstance, type FormRules } from 'element-plus'
  import {
    createUser,
    deleteUser,
    fetchDepartments,
    fetchGetRoleList,
    fetchGetUserList,
    resetUserPassword,
    updateUser,
    updateUserStatus,
    type DepartmentItem,
    type RoleItem,
    type UserItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useDict } from '@/hooks/business/useDict'
  import { useAuth } from '@/hooks/core/useAuth'
  import { useTable } from '@/hooks/core/useTable'
  import { useUserStore } from '@/store/modules/user'
  import { formatDateTime } from '@/utils/format'

  defineOptions({ name: 'SystemUser' })

  const showSearchBar = ref(true)
  const saving = ref(false)
  const editorVisible = ref(false)
  const userFormRef = ref<FormInstance>()
  const { hasAuth } = useAuth()
  const userStore = useUserStore()
  const { items: statusDictItems, labelOf: statusDictLabel } = useDict('user_status')
  const statusOptions = computed(() =>
    statusDictItems.value.length
      ? statusDictItems.value
      : [
          { label: '启用', value: 'ENABLED' },
          { label: '停用', value: 'DISABLED' }
        ]
  )
  const roles = ref<RoleItem[]>([])
  const selectableRoles = computed(() =>
    roles.value.filter(
      (role) => !role.isSystem || userStore.info.roles?.includes('super_admin') === true
    )
  )
  const departments = ref<DepartmentItem[]>([])
  const searchForm = reactive({
    keyword: '',
    status: '',
    departmentId: undefined as number | undefined
  })
  const emptyForm = () => ({
    id: 0,
    username: '',
    displayName: '',
    password: '',
    email: '',
    phone: '',
    departmentId: undefined as number | undefined,
    roleIds: [] as number[],
    status: 'ENABLED'
  })
  const form = reactive(emptyForm())
  const userRules = computed<FormRules>(() => ({
    username: [
      { required: true, message: '请输入用户名', trigger: 'blur' },
      { min: 3, max: 64, message: '用户名长度需为 3–64 个字符', trigger: 'blur' }
    ],
    displayName: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
    password: form.id
      ? []
      : [
          { required: true, message: '请输入初始密码', trigger: 'blur' },
          { min: 12, max: 128, message: '密码长度需为 12–128 个字符', trigger: 'blur' }
        ],
    email: [{ type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }]
  }))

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
      apiFn: fetchGetUserList,
      apiParams: { current: 1, size: 20 },
      columnsFactory: () => [
        { prop: 'username', label: '用户名', minWidth: 130 },
        { prop: 'displayName', label: '姓名', minWidth: 120 },
        { prop: 'departmentName', label: '部门', minWidth: 120 },
        {
          prop: 'roleNames',
          label: '角色',
          minWidth: 160,
          formatter: (row: UserItem) =>
            h(
              'div',
              { class: 'flex flex-wrap gap-1' },
              (row.roleNames || []).map((name) =>
                h(ElTag, { key: name, size: 'small' }, () => name)
              )
            )
        },
        { prop: 'email', label: '邮箱', minWidth: 180 },
        {
          prop: 'status',
          label: '状态',
          width: 90,
          formatter: (row: UserItem) =>
            h(ElTag, { type: row.status === 'ENABLED' ? 'success' : 'info' }, () =>
              statusDictLabel(row.status, row.status === 'ENABLED' ? '启用' : '停用')
            )
        },
        {
          prop: 'createdAt',
          label: '创建时间',
          minWidth: 175,
          formatter: (row: UserItem) => formatDateTime(row.createdAt)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 250,
          fixed: 'right',
          formatter: (row: UserItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('user:update')
                ? h(
                    ElButton,
                    { link: true, type: 'primary', onClick: () => openEditor(row) },
                    () => '编辑'
                  )
                : null,
              hasAuth('user:status')
                ? h(
                    ElButton,
                    {
                      link: true,
                      disabled: isProtectedLastSuper(row),
                      title: isProtectedLastSuper(row) ? '至少需要保留一个启用的超级管理员' : '',
                      onClick: () => toggleStatus(row)
                    },
                    () => (row.status === 'ENABLED' ? '停用' : '启用')
                  )
                : null,
              hasAuth('user:reset-password')
                ? h(ElButton, { link: true, onClick: () => resetPassword(row) }, () => '重置密码')
                : null,
              hasAuth('user:delete')
                ? h(
                    ElButton,
                    {
                      link: true,
                      type: 'danger',
                      disabled: row.id === userStore.info.userId || isProtectedLastSuper(row),
                      title: row.id === userStore.info.userId ? '不能删除当前登录用户' : '',
                      onClick: () => remove(row)
                    },
                    () => '删除'
                  )
                : null
            ])
        }
      ]
    }
  })

  const superRoleId = computed(() => roles.value.find((role) => role.code === 'super_admin')?.id)
  const isUnfilteredFullList = computed(
    () =>
      !searchForm.keyword &&
      !searchForm.status &&
      !searchForm.departmentId &&
      pagination.total <= data.value.length
  )
  const enabledSuperCount = computed(
    () =>
      data.value.filter(
        (user) =>
          user.status === 'ENABLED' &&
          Boolean(superRoleId.value) &&
          user.roleIds.includes(superRoleId.value as number)
      ).length
  )

  function isProtectedLastSuper(row: UserItem) {
    return (
      isUnfilteredFullList.value &&
      row.status === 'ENABLED' &&
      Boolean(superRoleId.value) &&
      row.roleIds.includes(superRoleId.value as number) &&
      enabledSuperCount.value <= 1
    )
  }

  const departmentOptions = computed(() => {
    const map = (items: DepartmentItem[]): any[] =>
      items.map((item) => ({
        value: item.id,
        label: item.name,
        children: item.children ? map(item.children) : undefined
      }))
    return map(departments.value)
  })

  function handleSearch() {
    replaceSearchParams({
      keyword: searchForm.keyword.trim() || undefined,
      status: searchForm.status || undefined,
      departmentId: searchForm.departmentId || undefined
    })
    void getData()
  }

  function handleReset() {
    searchForm.keyword = ''
    searchForm.status = ''
    searchForm.departmentId = undefined
    resetSearchParams()
  }

  async function loadOptions() {
    const [roleResult, deptResult] = await Promise.allSettled([
      fetchGetRoleList({ current: 1, size: 200 }, { showErrorMessage: false }),
      fetchDepartments(true, { showErrorMessage: false })
    ])
    if (roleResult.status === 'fulfilled') {
      roles.value = roleResult.value.records.filter((item) => item.status === 'ENABLED')
    }
    if (deptResult.status === 'fulfilled') {
      departments.value = deptResult.value
    }
  }

  function openEditor(row?: UserItem) {
    Object.assign(form, emptyForm(), row || {})
    form.roleIds = [...(row?.roleIds || [])]
    editorVisible.value = true
    void nextTick(() => userFormRef.value?.clearValidate())
  }

  async function save() {
    const valid = await userFormRef.value?.validate().catch(() => false)
    if (!valid) return
    saving.value = true
    try {
      const payload: Record<string, unknown> = {
        username: form.username,
        displayName: form.displayName,
        email: form.email,
        phone: form.phone,
        departmentId: form.departmentId || null,
        roleIds: hasAuth('user:roles') ? form.roleIds : undefined,
        status: form.status
      }
      if (!form.id) payload.password = form.password
      if (form.id) await updateUser(form.id, payload)
      else await createUser(payload)
      ElMessage.success('保存成功')
      editorVisible.value = false
      await refreshData()
    } finally {
      saving.value = false
    }
  }

  async function toggleStatus(row: UserItem) {
    await updateUserStatus(row.id, row.status === 'ENABLED' ? 'DISABLED' : 'ENABLED')
    ElMessage.success(row.status === 'ENABLED' ? '已停用' : '已启用')
    await refreshData()
  }

  async function resetPassword(row: UserItem) {
    let value = ''
    try {
      const result = await ElMessageBox.prompt(
        '请输入不少于 12 个字符的新密码',
        `重置 ${row.username} 的密码`,
        {
          inputType: 'password',
          inputValidator: (input: string) =>
            (input.length >= 12 && input.length <= 128) || '密码长度需为 12–128 个字符'
        }
      )
      value = result.value
    } catch {
      return
    }
    await resetUserPassword(row.id, value)
    ElMessage.success('密码已重置，原会话已失效')
  }

  async function remove(row: UserItem) {
    try {
      await ElMessageBox.confirm(`确定删除用户“${row.username}”吗？`, '删除确认', {
        type: 'warning'
      })
    } catch {
      return
    }
    await deleteUser(row.id)
    ElMessage.success('删除成功')
    await refreshData()
  }

  onMounted(loadOptions)
</script>
