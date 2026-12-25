<template>
  <div class="system-management-page">
    <SystemPageHeader
      title="个人中心"
      description="维护个人资料、修改登录密码并管理活跃登录会话。"
    />

    <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(420px,1fr)]">
      <ElCard class="system-form-card">
        <template #header>
          <span class="font-medium">个人资料</span>
        </template>

        <div class="flex items-center gap-4 mb-6">
          <img
            :src="userInfo.avatar || defaultAvatar"
            class="size-16 object-cover rounded-full border border-g-300"
            alt="用户头像"
          />
          <div class="min-w-0">
            <h2 class="text-lg font-medium text-g-900 truncate">{{ displayName }}</h2>
            <p class="mt-1 text-sm text-g-500">@{{ userInfo.userName }}</p>
            <ElSpace wrap class="mt-1.5">
              <ElTag v-for="role in userInfo.roles || []" :key="role" size="small" type="primary">
                {{ role }}
              </ElTag>
            </ElSpace>
          </div>
        </div>

        <ElForm
          ref="profileFormRef"
          :model="profileForm"
          :rules="profileRules"
          label-position="top"
          @submit.prevent="saveProfile"
        >
          <ElFormItem label="用户名">
            <ElInput :model-value="userInfo.userName || '-'" disabled />
          </ElFormItem>
          <ElFormItem label="显示名称" prop="displayName">
            <ElInput v-model="profileForm.displayName" maxlength="64" />
          </ElFormItem>
          <ElFormItem label="邮箱" prop="email">
            <ElInput v-model="profileForm.email" placeholder="example@domain.com" />
          </ElFormItem>
          <ElFormItem label="手机号" prop="phone">
            <ElInput v-model="profileForm.phone" placeholder="选填" />
          </ElFormItem>
          <div class="flex justify-end">
            <ElButton type="primary" native-type="submit" :loading="savingProfile">
              保存资料
            </ElButton>
          </div>
        </ElForm>
      </ElCard>

      <ElCard class="system-form-card">
        <template #header>
          <span class="font-medium">修改密码</span>
        </template>

        <ElForm
          ref="passwordFormRef"
          :model="passwordForm"
          :rules="passwordRules"
          label-position="top"
          @submit.prevent="changePassword"
        >
          <ElFormItem label="当前密码" prop="currentPassword">
            <ElInput
              v-model="passwordForm.currentPassword"
              type="password"
              autocomplete="current-password"
              show-password
            />
          </ElFormItem>
          <ElFormItem label="新密码" prop="newPassword">
            <ElInput
              v-model="passwordForm.newPassword"
              type="password"
              autocomplete="new-password"
              show-password
              placeholder="12–128 个字符"
            />
          </ElFormItem>
          <ElFormItem label="确认新密码" prop="confirmPassword">
            <ElInput
              v-model="passwordForm.confirmPassword"
              type="password"
              autocomplete="new-password"
              show-password
            />
          </ElFormItem>

          <ElAlert
            class="mb-5"
            type="warning"
            :closable="false"
            title="修改成功后会吊销该账号的全部登录会话，需要重新登录。"
          />

          <div class="flex justify-end">
            <ElButton type="primary" native-type="submit" :loading="savingPassword">
              更新密码
            </ElButton>
          </div>
        </ElForm>
      </ElCard>
    </div>

    <ElCard class="system-table-card mt-4">
      <template #header>
        <div class="flex items-center justify-between">
          <span class="font-medium">活跃登录会话</span>
          <ElSpace>
            <ElButton :loading="sessionsLoading" @click="loadSessions">刷新</ElButton>
            <ElButton type="danger" plain :loading="loggingOutAll" @click="logoutAllSessions">
              退出全部设备
            </ElButton>
          </ElSpace>
        </div>
      </template>

      <ElTable v-loading="sessionsLoading" :data="sessions" row-key="id">
        <ElTableColumn label="会话" width="120">
          <template #default="{ row }">
            <ElTag v-if="row.isCurrent" type="success">当前设备</ElTag>
            <ElTag v-else type="info">其他设备</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="ipAddress" label="IP 地址" width="150" />
        <ElTableColumn prop="userAgent" label="客户端" min-width="240" show-overflow-tooltip />
        <ElTableColumn label="登录时间" width="175">
          <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn label="过期时间" width="175">
          <template #default="{ row }">{{ formatDateTime(row.expiresAt) }}</template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <ElButton link type="danger" @click="revokeOneSession(row)">
              {{ row.isCurrent ? '退出' : '下线' }}
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchActiveSessions,
    fetchChangePassword,
    fetchLogoutAll,
    fetchRevokeSession,
    fetchUpdateProfile,
    type ActiveSessionItem
  } from '@/api/auth'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import { formatDateTime } from '@/utils/format'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import { ElMessageBox, type FormInstance, type FormRules } from 'element-plus'

  defineOptions({ name: 'UserCenter' })

  const userStore = useUserStore()
  const { getUserInfo: userInfo } = storeToRefs(userStore)
  const displayName = computed(
    () => userInfo.value.displayName || userInfo.value.nickname || userInfo.value.userName || '-'
  )

  const profileFormRef = ref<FormInstance>()
  const savingProfile = ref(false)
  const profileForm = reactive({
    displayName: '',
    email: '',
    phone: ''
  })
  const profileRules: FormRules = {
    displayName: [
      { required: true, message: '请输入显示名称', trigger: 'blur' },
      { max: 64, message: '显示名称不能超过 64 个字符', trigger: 'blur' }
    ],
    email: [{ type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }]
  }

  const passwordFormRef = ref<FormInstance>()
  const savingPassword = ref(false)
  const passwordForm = reactive({
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
  })

  const passwordRules: FormRules = {
    currentPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
    newPassword: [
      { required: true, message: '请输入新密码', trigger: 'blur' },
      { min: 12, max: 128, message: '密码长度必须为 12–128 个字符', trigger: 'blur' }
    ],
    confirmPassword: [
      { required: true, message: '请再次输入新密码', trigger: 'blur' },
      {
        validator: (_rule, value, callback) => {
          if (value !== passwordForm.newPassword) callback(new Error('两次输入的新密码不一致'))
          else callback()
        },
        trigger: ['blur', 'change']
      }
    ]
  }

  const sessions = ref<ActiveSessionItem[]>([])
  const sessionsLoading = ref(false)
  const loggingOutAll = ref(false)

  function syncProfileForm() {
    profileForm.displayName =
      userInfo.value.displayName || userInfo.value.nickname || userInfo.value.userName || ''
    profileForm.email = userInfo.value.email || ''
    profileForm.phone = userInfo.value.phone || ''
  }

  watch(userInfo, syncProfileForm, { immediate: true })

  async function saveProfile() {
    const valid = await profileFormRef.value?.validate().catch(() => false)
    if (!valid) return
    savingProfile.value = true
    try {
      const updated = await fetchUpdateProfile({
        displayName: profileForm.displayName,
        email: profileForm.email,
        phone: profileForm.phone,
        avatar: userInfo.value.avatar
      })
      userStore.setUserInfo({
        ...(userInfo.value as Api.Auth.UserInfo),
        ...updated
      })
      ElMessage.success('个人资料已保存')
    } finally {
      savingProfile.value = false
    }
  }

  async function changePassword() {
    const valid = await passwordFormRef.value?.validate().catch(() => false)
    if (!valid) return
    savingPassword.value = true
    try {
      await fetchChangePassword({
        currentPassword: passwordForm.currentPassword,
        newPassword: passwordForm.newPassword
      })
      ElMessage.success('密码已更新，请重新登录')
      userStore.logOut()
    } finally {
      savingPassword.value = false
    }
  }

  async function loadSessions() {
    sessionsLoading.value = true
    try {
      sessions.value = await fetchActiveSessions()
    } finally {
      sessionsLoading.value = false
    }
  }

  async function revokeOneSession(session: ActiveSessionItem) {
    try {
      await ElMessageBox.confirm(
        session.isCurrent ? '确定退出当前设备登录吗？' : '确定强制下线该设备吗？',
        '会话确认',
        { type: 'warning' }
      )
    } catch {
      return
    }
    await fetchRevokeSession(session.id)
    if (session.isCurrent) {
      userStore.logOut()
      return
    }
    ElMessage.success('会话已下线')
    await loadSessions()
  }

  async function logoutAllSessions() {
    try {
      await ElMessageBox.confirm(
        '将强制退出所有已登录设备（含当前设备），确认继续吗？',
        '安全确认',
        {
          type: 'warning'
        }
      )
    } catch {
      return
    }
    loggingOutAll.value = true
    try {
      await fetchLogoutAll()
      ElMessage.success('已退出全部设备')
      userStore.logOut()
    } finally {
      loggingOutAll.value = false
    }
  }

  onMounted(loadSessions)
</script>
