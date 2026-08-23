<template>
  <header class="system-page-header">
    <div class="system-page-header__content">
      <h1 class="system-page-header__title">{{ title }}</h1>
      <p v-if="description" class="system-page-header__description">{{ description }}</p>
    </div>
    <div class="system-page-header__actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup lang="ts">
  defineOptions({ name: 'SystemPageHeader' })

  defineProps<{
    title: string
    description?: string
  }>()
</script>
