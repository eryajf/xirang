<template>
  <div class="system-management-page">
    <SystemPageHeader title="操作日志" description="查询关键管理操作及其请求结果和变更摘要。">
      <template #actions>
        <ElButton
          v-if="isSuper"
          v-auth="'log:purge'"
          type="danger"
          plain
          :loading="purging"
          @click="purge"
        >
          清理历史日志
        </ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="search">
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="操作者、动作或资源" />
        </ElFormItem>
        <ElFormItem label="结果">
          <ElSelect v-model="query.success" clearable style="width: 120px">
            <ElOption label="成功" value="true" />
            <ElOption label="失败" value="false" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton type="primary" native-type="submit">查询</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElCard class="system-table-card">
      <ElTable v-loading="loading" :data="page.records">
        <ElTableColumn label="时间" min-width="180">
          <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn prop="actorName" label="操作者" width="120" />
        <ElTableColumn prop="action" label="动作" width="150" />
        <ElTableColumn prop="resource" label="资源" min-width="150" />
        <ElTableColumn label="请求" min-width="240">
          <template #default="{ row }">{{ row.method }} {{ row.path }}</template>
        </ElTableColumn>
        <ElTableColumn label="结果" width="80">
          <template #default="{ row }">
            <ElTag :type="row.success ? 'success' : 'danger'">
              {{ row.success ? '成功' : '失败' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="durationMs" label="耗时(ms)" width="100" />
        <ElTableColumn label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <ElButton link type="primary" @click="showDetail(row)">详情</ElButton>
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

    <ElDrawer v-model="detailVisible" class="system-drawer" title="操作日志详情">
      <ElDescriptions v-if="detail" class="system-log-detail" :column="1" border>
        <ElDescriptionsItem label="请求 ID">{{ detail.requestId }}</ElDescriptionsItem>
        <ElDescriptionsItem label="时间">{{ formatDate(detail.createdAt) }}</ElDescriptionsItem>
        <ElDescriptionsItem label="操作者">{{ detail.actorName || '匿名' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="动作">{{ detail.action }}</ElDescriptionsItem>
        <ElDescriptionsItem label="请求">{{ detail.method }} {{ detail.path }}</ElDescriptionsItem>
        <ElDescriptionsItem label="状态码">{{ detail.statusCode }}</ElDescriptionsItem>
        <ElDescriptionsItem label="结果">
          <ElTag :type="detail.success ? 'success' : 'danger'">
            {{ detail.success ? '成功' : '失败' }}
          </ElTag>
        </ElDescriptionsItem>
        <ElDescriptionsItem label="错误码">{{ detail.error || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="变更摘要">
          <pre>{{ detail.detail || '-' }}</pre>
        </ElDescriptionsItem>
        <ElDescriptionsItem label="耗时">{{ detail.durationMs }} ms</ElDescriptionsItem>
        <ElDescriptionsItem label="IP">{{ detail.ip || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="User-Agent">
          <pre>{{ detail.userAgent || '-' }}</pre>
        </ElDescriptionsItem>
      </ElDescriptions>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchOperationLog,
    fetchOperationLogs,
    purgeOperationLogs,
    type OperationLogItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import { ElMessageBox } from 'element-plus'

  defineOptions({ name: 'SystemOperationLog' })

  const query = reactive({ keyword: '', success: '', current: 1, size: 20 })
  const isSuper = computed(() => useUserStore().info.roles?.includes('super_admin') === true)
  const page = reactive({ records: [] as OperationLogItem[], total: 0 })
  const loading = ref(false)
  const purging = ref(false)
  const detailVisible = ref(false)
  const detail = ref<OperationLogItem>()
  const dateFormatter = new Intl.DateTimeFormat('zh-CN', {
    dateStyle: 'medium',
    timeStyle: 'medium'
  })

  function formatDate(value: string) {
    const date = new Date(value)
    return Number.isNaN(date.getTime()) ? '-' : dateFormatter.format(date)
  }

  async function load() {
    loading.value = true
    try {
      const result = await fetchOperationLogs(query)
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

  async function showDetail(row: OperationLogItem) {
    detail.value = await fetchOperationLog(row.id)
    detailVisible.value = true
  }

  async function purge() {
    const { value } = await ElMessageBox.prompt('清理此日期之前的日志（YYYY-MM-DD）', '清理日志', {
      inputPlaceholder: '2026-01-01',
      inputPattern: /^\d{4}-\d{2}-\d{2}$/,
      inputErrorMessage: '日期格式不正确'
    })
    await ElMessageBox.confirm(
      `将永久删除 ${value} 之前的操作日志，历史记录不可恢复；系统只会保留本次清理操作本身的审计记录。`,
      '永久删除确认',
      { type: 'error', confirmButtonText: '确认永久删除', cancelButtonText: '取消' }
    )
    purging.value = true
    try {
      const result = await purgeOperationLogs(new Date(`${value}T00:00:00Z`).toISOString())
      ElMessage.success(`清理完成，共删除 ${result.deleted} 条日志`)
      await load()
    } finally {
      purging.value = false
    }
  }

  onMounted(load)
</script>
