<template>
  <div class="system-management-page">
    <SystemPageHeader title="个人中心" description="查看当前账号信息并维护登录密码。" />

    <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(420px,1fr)]">
      <ElCard class="system-form-card">
        <template #header>
          <span class="font-medium">账号信息</span>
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
          </div>
        </div>

        <ElDescriptions :column="1" border>
          <ElDescriptionsItem label="用户名">{{ userInfo.userName || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="显示名称">{{ displayName }}</ElDescriptionsItem>
          <ElDescriptionsItem label="邮箱">{{ userInfo.email || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="手机号">{{ userInfo.phone || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="账号状态">
            <ElTag :type="userInfo.status === 'DISABLED' ? 'info' : 'success'">
              {{ userInfo.status === 'DISABLED' ? '停用' : '启用' }}
            </ElTag>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="角色">
            <ElSpace wrap>
              <ElTag v-for="role in userInfo.roles || []" :key="role" type="primary">
                {{ role }}
              </ElTag>
              <span v-if="!userInfo.roles?.length">-</span>
            </ElSpace>
          </ElDescriptionsItem>
        </ElDescriptions>

        <ElAlert
          class="mt-4"
          type="info"
          :closable="false"
          title="用户名与角色由管理员统一维护。"
        />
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
  </div>
</template>

<script setup lang="ts">
  import { fetchChangePassword } from '@/api/auth'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import type { FormInstance, FormRules } from 'element-plus'

  defineOptions({ name: 'UserCenter' })

  const userStore = useUserStore()
  const { getUserInfo: userInfo } = storeToRefs(userStore)
  const displayName = computed(
    () => userInfo.value.displayName || userInfo.value.nickname || userInfo.value.userName || '-'
  )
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

  async function changePassword() {
    await passwordFormRef.value?.validate()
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
</script>
