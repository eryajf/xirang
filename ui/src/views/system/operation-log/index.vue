<template>
  <div class="system-management-page">
    <SystemPageHeader
      title="操作日志"
      description="默认记录写操作审计日志，可按时间、关键词与结果检索。"
    >
      <template #actions>
        <ElButton
          v-if="isSuper"
          v-auth="'log:purge'"
          type="danger"
          plain
          :loading="purging"
          @click="openPurgeDialog"
        >
          清理历史日志
        </ElButton>
      </template>
    </SystemPageHeader>

    <ElCard v-show="showSearchBar" class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="handleSearch">
        <ElFormItem label="关键词">
          <ElInput v-model="searchForm.keyword" clearable placeholder="操作者、路径、动作或摘要" />
        </ElFormItem>
        <ElFormItem label="结果">
          <ElSelect
            v-model="searchForm.success"
            clearable
            placeholder="全部结果"
            style="width: 120px"
          >
            <ElOption label="成功" value="true" />
            <ElOption label="失败" value="false" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="时间范围">
          <ElDatePicker
            v-model="dateRange"
            type="daterange"
            value-format="YYYY-MM-DD"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            style="width: 240px"
          />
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

    <ElDrawer v-model="detailVisible" class="system-drawer" title="操作日志详情">
      <ElDescriptions v-if="detail" class="system-log-detail" :column="1" border>
        <ElDescriptionsItem label="请求 ID">{{ detail.requestId }}</ElDescriptionsItem>
        <ElDescriptionsItem label="时间">{{ formatDateTime(detail.createdAt) }}</ElDescriptionsItem>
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

    <ElDialog v-model="purgeVisible" class="system-dialog" title="清理历史日志">
      <ElAlert
        title="清理后历史记录不可恢复，仅会保留本次清理动作自身的审计记录。"
        type="warning"
        :closable="false"
        class="mb-4"
      />
      <ElForm label-width="110px">
        <ElFormItem label="清理此日期之前" required>
          <ElDatePicker
            v-model="purgeBefore"
            type="date"
            value-format="YYYY-MM-DD"
            placeholder="请选择截止日期"
            style="width: 100%"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="purgeVisible = false">取消</ElButton>
        <ElButton type="danger" :loading="purging" @click="confirmPurge">确认永久删除</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { h } from 'vue'
  import { ElButton, ElMessageBox, ElTag } from 'element-plus'
  import {
    fetchOperationLog,
    fetchOperationLogs,
    purgeOperationLogs,
    type OperationLogItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { useUserStore } from '@/store/modules/user'
  import { formatDateTime } from '@/utils/format'

  defineOptions({ name: 'SystemOperationLog' })

  const showSearchBar = ref(true)
  const searchForm = reactive({ keyword: '', success: '' })
  const dateRange = ref<[string, string] | null>(null)
  const isSuper = computed(() => useUserStore().info.roles?.includes('super_admin') === true)
  const purging = ref(false)
  const purgeVisible = ref(false)
  const purgeBefore = ref('')
  const detailVisible = ref(false)
  const detail = ref<OperationLogItem>()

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
      apiFn: fetchOperationLogs,
      apiParams: { current: 1, size: 20 },
      columnsFactory: () => [
        {
          prop: 'createdAt',
          label: '时间',
          minWidth: 175,
          formatter: (row: OperationLogItem) => formatDateTime(row.createdAt)
        },
        {
          prop: 'actorName',
          label: '操作者',
          width: 120,
          formatter: (row: OperationLogItem) => row.actorName || '匿名'
        },
        { prop: 'detail', label: '操作摘要', minWidth: 180, showOverflowTooltip: true },
        {
          prop: 'path',
          label: '请求',
          minWidth: 240,
          showOverflowTooltip: true,
          formatter: (row: OperationLogItem) =>
            h('span', { class: 'inline-flex items-center gap-1.5' }, [
              h(ElTag, { size: 'small' }, () => row.method),
              h('span', row.path)
            ])
        },
        {
          prop: 'success',
          label: '结果',
          width: 80,
          formatter: (row: OperationLogItem) =>
            h(ElTag, { type: row.success ? 'success' : 'danger' }, () =>
              row.success ? '成功' : '失败'
            )
        },
        { prop: 'durationMs', label: '耗时(ms)', width: 95 },
        {
          prop: 'operation',
          label: '操作',
          width: 80,
          fixed: 'right',
          formatter: (row: OperationLogItem) =>
            h(
              ElButton,
              { link: true, type: 'primary', onClick: () => showDetail(row) },
              () => '详情'
            )
        }
      ]
    }
  })

  function handleSearch() {
    replaceSearchParams({
      keyword: searchForm.keyword.trim() || undefined,
      success: searchForm.success || undefined,
      startTime: dateRange.value?.[0] || undefined,
      endTime: dateRange.value?.[1] || undefined
    })
    void getData()
  }

  function handleReset() {
    searchForm.keyword = ''
    searchForm.success = ''
    dateRange.value = null
    resetSearchParams()
  }

  async function showDetail(row: OperationLogItem) {
    detail.value = await fetchOperationLog(row.id)
    detailVisible.value = true
  }

  function openPurgeDialog() {
    purgeBefore.value = ''
    purgeVisible.value = true
  }

  async function confirmPurge() {
    if (!purgeBefore.value) {
      ElMessage.warning('请选择截止日期')
      return
    }
    try {
      await ElMessageBox.confirm(
        `确定永久删除 ${purgeBefore.value} 之前的所有操作日志吗？`,
        '二次确认',
        { type: 'error', confirmButtonText: '确认删除', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    purging.value = true
    try {
      const result = await purgeOperationLogs(
        new Date(`${purgeBefore.value}T00:00:00Z`).toISOString()
      )
      purgeVisible.value = false
      ElMessage.success(`清理完成，共删除 ${result.deleted} 条日志`)
      await refreshData()
    } finally {
      purging.value = false
    }
  }
</script>
