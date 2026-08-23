<template>
  <div class="system-management-page">
    <SystemPageHeader title="用户管理" description="维护平台用户、所属部门、角色与登录状态。">
      <template #actions>
        <ElButton v-auth="'user:create'" type="primary" @click="openEditor()">新增用户</ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="search">
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="用户名/姓名/邮箱" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="query.status" clearable style="width: 140px">
            <ElOption label="启用" value="ENABLED" />
            <ElOption label="停用" value="DISABLED" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton type="primary" native-type="submit">查询</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ElTable v-loading="loading" :data="page.records" row-key="id">
        <ElTableColumn prop="username" label="用户名" min-width="130" />
        <ElTableColumn prop="displayName" label="姓名" min-width="120" />
        <ElTableColumn prop="departmentName" label="部门" min-width="120" />
        <ElTableColumn label="角色" min-width="160">
          <template #default="{ row }">
            <ElTag v-for="name in row.roleNames" :key="name" class="mr-1">{{ name }}</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="email" label="邮箱" min-width="180" />
        <ElTableColumn label="状态" width="90">
          <template #default="{ row }">
            <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
              {{ row.status === 'ENABLED' ? '启用' : '停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" min-width="180">
          <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <ElButton v-auth="'user:update'" link type="primary" @click="openEditor(row)">
              编辑
            </ElButton>
            <ElButton
              v-auth="'user:status'"
              link
              :disabled="isProtectedLastSuper(row)"
              :title="isProtectedLastSuper(row) ? '至少需要保留一个启用的超级管理员' : ''"
              @click="toggleStatus(row)"
            >
              {{ row.status === 'ENABLED' ? '停用' : '启用' }}
            </ElButton>
            <ElButton v-auth="'user:reset-password'" link @click="resetPassword(row)">
              重置密码
            </ElButton>
            <ElButton
              v-auth="'user:delete'"
              link
              type="danger"
              :disabled="row.id === userStore.info.userId || isProtectedLastSuper(row)"
              :title="row.id === userStore.info.userId ? '不能删除当前登录用户' : ''"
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
      :title="form.id ? '编辑用户' : '新增用户'"
    >
      <ElForm label-width="90px">
        <ElFormItem label="用户名" required>
          <ElInput v-model="form.username" autocomplete="off" :disabled="Boolean(form.id)" />
        </ElFormItem>
        <ElFormItem label="姓名" required>
          <ElInput v-model="form.displayName" autocomplete="off" />
        </ElFormItem>
        <ElFormItem v-if="!form.id" label="初始密码" required>
          <ElInput
            v-model="form.password"
            type="password"
            autocomplete="new-password"
            show-password
            placeholder="至少 12 个字符"
          />
        </ElFormItem>
        <ElFormItem label="邮箱"><ElInput v-model="form.email" /></ElFormItem>
        <ElFormItem label="手机号"><ElInput v-model="form.phone" /></ElFormItem>
        <ElFormItem label="部门">
          <ElTreeSelect
            v-model="form.departmentId"
            :data="departmentOptions"
            check-strictly
            clearable
          />
        </ElFormItem>
        <ElFormItem v-auth="'user:roles'" label="角色">
          <ElSelect v-model="form.roleIds" multiple>
            <ElOption
              v-for="role in selectableRoles"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态">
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
  import { useAuth } from '@/hooks/core/useAuth'
  import { useUserStore } from '@/store/modules/user'
  import { ElMessageBox } from 'element-plus'

  defineOptions({ name: 'SystemUser' })

  const loading = ref(false)
  const saving = ref(false)
  const editorVisible = ref(false)
  const { hasAuth } = useAuth()
  const userStore = useUserStore()
  const roles = ref<RoleItem[]>([])
  const selectableRoles = computed(() =>
    roles.value.filter(
      (role) => !role.isSystem || userStore.info.roles?.includes('super_admin') === true
    )
  )
  const departments = ref<DepartmentItem[]>([])
  const query = reactive({ keyword: '', status: '', current: 1, size: 20 })
  const page = reactive({ records: [] as UserItem[], total: 0 })
  const dateFormatter = new Intl.DateTimeFormat('zh-CN', {
    dateStyle: 'medium',
    timeStyle: 'medium'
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
  const superRoleId = computed(() => roles.value.find((role) => role.code === 'super_admin')?.id)
  const enabledSuperCount = computed(
    () =>
      page.records.filter(
        (user) =>
          user.status === 'ENABLED' &&
          Boolean(superRoleId.value) &&
          user.roleIds.includes(superRoleId.value as number)
      ).length
  )

  function isProtectedLastSuper(row: UserItem) {
    return (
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

  function formatDate(value: string) {
    const date = new Date(value)
    return Number.isNaN(date.getTime()) ? '-' : dateFormatter.format(date)
  }

  async function load() {
    loading.value = true
    try {
      const result = await fetchGetUserList(query)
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

  async function loadOptions() {
    const [rolePage, deptTree] = await Promise.all([
      fetchGetRoleList({ current: 1, size: 200 }),
      fetchDepartments(true)
    ])
    roles.value = rolePage.records.filter((item) => item.status === 'ENABLED')
    departments.value = deptTree
  }

  function openEditor(row?: UserItem) {
    Object.assign(form, emptyForm(), row || {})
    form.roleIds = [...(row?.roleIds || [])]
    editorVisible.value = true
  }

  async function save() {
    if (!form.username || !form.displayName || (!form.id && form.password.length < 12)) {
      return ElMessage.warning('请填写完整信息，密码至少 12 个字符')
    }
    saving.value = true
    try {
      const payload = {
        username: form.username,
        displayName: form.displayName,
        password: form.password,
        email: form.email,
        phone: form.phone,
        departmentId: form.departmentId,
        roleIds: hasAuth('user:roles') ? form.roleIds : undefined,
        status: form.status
      }
      if (form.id) await updateUser(form.id, payload)
      else await createUser(payload)
      ElMessage.success('保存成功')
      editorVisible.value = false
      await load()
    } finally {
      saving.value = false
    }
  }

  async function toggleStatus(row: UserItem) {
    await updateUserStatus(row.id, row.status === 'ENABLED' ? 'DISABLED' : 'ENABLED')
    await load()
  }

  async function resetPassword(row: UserItem) {
    const { value } = await ElMessageBox.prompt(
      '请输入不少于 12 个字符的新密码',
      `重置 ${row.username} 的密码`,
      {
        inputType: 'password',
        inputValidator: (input: string) => input.length >= 12 || '密码至少 12 个字符'
      }
    )
    await resetUserPassword(row.id, value)
    ElMessage.success('密码已重置，原会话已失效')
  }

  async function remove(row: UserItem) {
    await ElMessageBox.confirm(`确定删除用户“${row.username}”吗？`, '删除确认', {
      type: 'warning'
    })
    await deleteUser(row.id)
    await load()
  }

  onMounted(async () => {
    await Promise.all([load(), loadOptions()])
  })
</script>
