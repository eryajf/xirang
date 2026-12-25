<template>
  <div class="system-management-page">
    <SystemPageHeader title="文件管理" description="上传、检索、下载并管理受鉴权保护的业务文件。">
      <template #actions>
        <ElUpload
          v-auth="'file:upload'"
          :show-file-list="false"
          :before-upload="validateUpload"
          :http-request="handleUpload"
        >
          <ElButton type="primary" :loading="uploading">上传文件</ElButton>
        </ElUpload>
      </template>
    </SystemPageHeader>

    <ElCard v-show="showSearchBar" class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="handleSearch">
        <ElFormItem label="文件名">
          <ElInput v-model="searchForm.keyword" clearable placeholder="按原始文件名搜索" />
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
  </div>
</template>

<script setup lang="ts">
  import { h } from 'vue'
  import { ElButton, ElMessageBox, ElTag, type UploadRequestOptions } from 'element-plus'
  import {
    deleteBusinessFile,
    downloadBusinessFile,
    fetchBusinessFiles,
    uploadBusinessFile,
    type BusinessFileItem
  } from '@/api/system-manage'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { useAuth } from '@/hooks/core/useAuth'
  import { useTable } from '@/hooks/core/useTable'
  import { formatDateTime } from '@/utils/format'

  defineOptions({ name: 'SystemFile' })

  const MAX_FILE_SIZE = 10 * 1024 * 1024
  const { hasAuth } = useAuth()
  const showSearchBar = ref(true)
  const uploading = ref(false)
  const searchForm = reactive({ keyword: '' })

  function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`
    return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`
  }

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
      apiFn: fetchBusinessFiles,
      apiParams: { current: 1, size: 20 },
      columnsFactory: () => [
        { prop: 'originalName', label: '文件名', minWidth: 220, showOverflowTooltip: true },
        {
          prop: 'contentType',
          label: '类型',
          minWidth: 160,
          formatter: (row: BusinessFileItem) =>
            h(ElTag, { type: 'info', size: 'small' }, () => row.contentType || 'unknown')
        },
        {
          prop: 'size',
          label: '大小',
          width: 110,
          formatter: (row: BusinessFileItem) => formatSize(row.size)
        },
        {
          prop: 'createdAt',
          label: '上传时间',
          minWidth: 175,
          formatter: (row: BusinessFileItem) => formatDateTime(row.createdAt)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 140,
          fixed: 'right',
          formatter: (row: BusinessFileItem) =>
            h('div', { class: 'flex items-center gap-2' }, [
              hasAuth('file:download')
                ? h(
                    ElButton,
                    { link: true, type: 'primary', onClick: () => handleDownload(row) },
                    () => '下载'
                  )
                : null,
              hasAuth('file:delete')
                ? h(
                    ElButton,
                    { link: true, type: 'danger', onClick: () => handleDelete(row) },
                    () => '删除'
                  )
                : null
            ])
        }
      ]
    }
  })

  function handleSearch() {
    replaceSearchParams({ keyword: searchForm.keyword.trim() || undefined })
    void getData()
  }

  function handleReset() {
    searchForm.keyword = ''
    resetSearchParams()
  }

  function validateUpload(file: File): boolean {
    if (file.size <= 0 || file.size > MAX_FILE_SIZE) {
      ElMessage.error('文件大小必须在 1 字节到 10 MiB 之间')
      return false
    }
    return true
  }

  async function handleUpload(options: UploadRequestOptions) {
    uploading.value = true
    try {
      await uploadBusinessFile(options.file as File)
      ElMessage.success('上传成功')
      await refreshData()
    } finally {
      uploading.value = false
    }
  }

  async function handleDownload(row: BusinessFileItem) {
    try {
      await downloadBusinessFile(row.id, row.originalName)
    } catch (error) {
      ElMessage.error(error instanceof Error && error.message ? error.message : '文件下载失败')
    }
  }

  async function handleDelete(row: BusinessFileItem) {
    try {
      await ElMessageBox.confirm(`确定删除文件“${row.originalName}”吗？`, '删除确认', {
        type: 'warning'
      })
    } catch {
      return
    }
    await deleteBusinessFile(row.id)
    ElMessage.success('删除成功')
    await refreshData()
  }
</script>
