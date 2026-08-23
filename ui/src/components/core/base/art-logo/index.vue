<!-- 系统logo -->
<template>
  <div class="flex-cc">
    <img :style="logoStyle" :src="logoUrl" alt="logo" class="w-full h-full" />
  </div>
</template>

<script setup lang="ts">
  import AppConfig from '@/config'
  import defaultLogo from '@imgs/common/logo.webp'
  defineOptions({ name: 'ArtLogo' })

  interface Props {
    /** logo 大小 */
    size?: number | string
  }

  const props = withDefaults(defineProps<Props>(), {
    size: 36
  })

  const logoStyle = computed(() => ({ width: `${props.size}px` }))
  const logoUrl = computed(() => AppConfig.systemInfo.logo || defaultLogo)
</script>
