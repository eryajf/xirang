<template>
  <div class="system-management-page">
    <SystemPageHeader title="系统设置" description="统一配置平台品牌信息、默认行为与注册策略。">
      <template #actions>
        <ElTag type="info">版本 {{ form.version || 0 }}</ElTag>
        <ElButton v-auth="'settings:update'" type="primary" :loading="saving" @click="save">
          保存设置
        </ElButton>
      </template>
    </SystemPageHeader>

    <ElCard v-loading="loading" class="system-form-card">
      <ElForm class="system-responsive-form" label-width="120px" style="max-width: 760px">
        <ElDivider content-position="left">品牌信息</ElDivider>
        <ElFormItem label="网站名称" required><ElInput v-model="form.siteName" /></ElFormItem>
        <ElFormItem label="网站简称" required><ElInput v-model="form.siteShortName" /></ElFormItem>
        <ElFormItem label="网站描述">
          <ElInput v-model="form.siteDescription" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem label="Logo">
          <div class="w-full">
            <ElInput v-model="form.logoUrl" placeholder="HTTPS URL 或上传本地图片">
              <template #append>
                <ElUpload
                  :show-file-list="false"
                  accept="image/png,image/jpeg,image/webp"
                  :before-upload="(file) => validateUpload('logo', file)"
                  :http-request="(options) => upload('logo', options.file as File)"
                >
                  <ElButton v-auth="'settings:upload'">上传</ElButton>
                </ElUpload>
              </template>
            </ElInput>
            <img v-if="form.logoUrl" :src="form.logoUrl" class="mt-2 h-12" />
          </div>
        </ElFormItem>
        <ElFormItem label="Favicon">
          <div class="w-full">
            <ElInput v-model="form.faviconUrl" placeholder="HTTPS URL 或上传本地图片">
              <template #append>
                <ElUpload
                  :show-file-list="false"
                  accept="image/png,image/x-icon,image/vnd.microsoft.icon,image/webp"
                  :before-upload="(file) => validateUpload('favicon', file)"
                  :http-request="(options) => upload('favicon', options.file as File)"
                >
                  <ElButton v-auth="'settings:upload'">上传</ElButton>
                </ElUpload>
              </template>
            </ElInput>
            <img v-if="form.faviconUrl" :src="form.faviconUrl" class="mt-2 h-8" />
          </div>
        </ElFormItem>
        <ElFormItem label="版权信息"><ElInput v-model="form.copyright" /></ElFormItem>

        <ElDivider content-position="left">默认行为</ElDivider>
        <ElFormItem label="默认语言">
          <ElSelect v-model="form.defaultLocale">
            <ElOption label="简体中文" value="zh-CN" />
            <ElOption label="English" value="en-US" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="默认时区">
          <ElInput v-model="form.timezone" placeholder="Asia/Shanghai" />
        </ElFormItem>
        <ElFormItem label="默认首页">
          <ElTreeSelect
            v-model="form.defaultHomeMenuId"
            :data="pageMenuOptions"
            check-strictly
            clearable
          />
        </ElFormItem>
        <ElFormItem label="开放注册">
          <ElSwitch v-model="form.registrationEnabled" />
        </ElFormItem>
        <ElFormItem v-if="form.registrationEnabled" label="注册默认角色" required>
          <ElSelect v-model="form.registrationRoleId">
            <ElOption
              v-for="role in registrationRoles"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </ElSelect>
        </ElFormItem>
      </ElForm>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchGetMenuList,
    fetchGetRoleList,
    fetchSystemSettings,
    updateSystemSettings,
    uploadBrandAsset,
    type MenuItem,
    type RoleItem,
    type SystemSettings
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { applySystemSettings } from '@/config/runtime'

  defineOptions({ name: 'SystemSettings' })

  const loading = ref(false)
  const saving = ref(false)
  const roles = ref<RoleItem[]>([])
  const menus = ref<MenuItem[]>([])
  const form = reactive({
    siteName: '',
    siteShortName: '',
    siteDescription: '',
    logoUrl: '',
    faviconUrl: '',
    copyright: '',
    defaultLocale: 'zh-CN',
    timezone: 'Asia/Shanghai',
    defaultHomeMenuId: undefined as number | undefined,
    registrationEnabled: false,
    registrationRoleId: undefined as number | undefined,
    version: 0
  } as SystemSettings)
  const registrationRoles = computed(() =>
    roles.value.filter((role) => !role.isSystem && role.status === 'ENABLED')
  )
  const pageMenuOptions = computed(() => {
    const map = (items: MenuItem[]): any[] =>
      items.map((item) => ({
        value: item.id,
        label: item.title,
        disabled: item.type !== 'PAGE',
        children: item.children
          ? map(item.children.filter((child) => child.type !== 'BUTTON'))
          : undefined
      }))
    return map(menus.value)
  })

  async function load() {
    loading.value = true
    try {
      const [settings, rolePage, menuTree] = await Promise.all([
        fetchSystemSettings(),
        fetchGetRoleList({ current: 1, size: 500 }),
        fetchGetMenuList()
      ])
      Object.assign(form, settings)
      roles.value = rolePage.records
      menus.value = menuTree
    } finally {
      loading.value = false
    }
  }

  async function upload(kind: 'logo' | 'favicon', file: File) {
    const result = await uploadBrandAsset(kind, file)
    if (kind === 'logo') form.logoUrl = result.url
    else form.faviconUrl = result.url
    ElMessage.success('上传成功')
  }

  function validateUpload(kind: 'logo' | 'favicon', file: File) {
    if (file.size <= 0 || file.size > 2 * 1024 * 1024) {
      ElMessage.error('图片大小必须在 2 MiB 以内')
      return false
    }
    const common = ['image/png', 'image/webp']
    const allowed =
      kind === 'logo'
        ? [...common, 'image/jpeg']
        : [...common, 'image/x-icon', 'image/vnd.microsoft.icon']
    const isICO = kind === 'favicon' && file.name.toLowerCase().endsWith('.ico')
    if (!allowed.includes(file.type) && !(isICO && !file.type)) {
      ElMessage.error(
        kind === 'logo' ? 'Logo 仅支持 PNG、JPEG、WebP' : 'Favicon 仅支持 PNG、ICO、WebP'
      )
      return false
    }
    return true
  }

  async function save() {
    if (!form.siteName || !form.siteShortName || !form.timezone) {
      return ElMessage.warning('请填写网站名称、网站简称和默认时区')
    }
    if (form.registrationEnabled && !form.registrationRoleId) {
      return ElMessage.warning('开放注册必须选择默认角色')
    }
    saving.value = true
    try {
      const updated = await updateSystemSettings(form, `"${form.version}"`)
      Object.assign(form, updated)
      applySystemSettings({ ...updated, homePath: updated.homePath || '' })
      ElMessage.success('系统设置已生效')
    } finally {
      saving.value = false
    }
  }

  onMounted(load)
</script>
