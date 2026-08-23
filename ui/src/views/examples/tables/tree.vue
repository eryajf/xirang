<!-- 左树右表示例页面 -->
<template>
  <div class="art-full-height">
    <ElAlert
      title="本页使用内置本地示例数据；点击左侧任意节点会按其所属部门过滤右侧表格"
      type="info"
      :closable="false"
      class="mb-4"
    />
    <div class="box-border flex gap-4 h-full max-md:block max-md:gap-0 max-md:h-auto">
      <div class="flex-shrink-0 w-58 h-full max-md:w-full max-md:h-auto max-md:mb-5">
        <ElCard class="tree-card art-card-xs flex flex-col h-full mt-0">
          <template #header>
            <b>分类树</b>
          </template>
          <ElScrollbar>
            <ElTree
              :data="treeData"
              :props="treeProps"
              node-key="id"
              default-expand-all
              highlight-current
              @node-click="handleNodeClick"
            />
          </ElScrollbar>
        </ElCard>
      </div>

      <div class="flex flex-col flex-grow min-w-0">
        <UserSearch v-model="defaultFilter" />

        <ElCard class="flex flex-col flex-1 min-h-0 art-table-card">
          <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
            <template #left>
              <ElSpace wrap>
                <ElTag type="primary">当前部门：{{ selectedDepartment || '全部' }}</ElTag>
                <ElButton @click="showButtons = !showButtons" v-ripple type="primary" plain
                  >{{ showButtons ? '收起' : '展开' }}按钮组</ElButton
                >
                <ElButton v-show="showButtons" v-ripple v-for="value in 12" :key="value"
                  >表格自适应</ElButton
                >
              </ElSpace>
            </template>
          </ArtTableHeader>

          <ArtTable
            rowKey="id"
            :loading="loading"
            :data="data"
            :columns="columns"
            :pagination="pagination"
            @pagination:size-change="handleSizeChange"
            @pagination:current-change="handleCurrentChange"
          >
          </ArtTable>
        </ElCard>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useTable } from '@/hooks/core/useTable'
  import UserSearch from '@/views/system/user/modules/user-search.vue'
  import { DEMO_DEPARTMENT_TREE, fetchDemoUserList } from '@/views/examples/shared/demo-users'

  defineOptions({ name: 'TreeTable' })

  const showButtons = ref(false)
  const selectedDepartment = ref('')

  // 与本地 fixture 共用同一份部门树，避免示例筛选出永远为空的节点。
  const treeData = DEMO_DEPARTMENT_TREE

  const treeProps = {
    children: 'children',
    label: 'label'
  }

  const handleNodeClick = (
    _data: unknown,
    node: { level: number; label: string; parent?: any }
  ) => {
    let departmentNode = node
    while (departmentNode.level > 1 && departmentNode.parent) {
      departmentNode = departmentNode.parent
    }
    selectedDepartment.value = departmentNode.label
    replaceSearchParams({
      ...defaultFilter.value,
      current: 1,
      department: selectedDepartment.value
    })
    getData()
  }

  // 表单搜索初始值
  const defaultFilter = ref<Api.SystemManage.UserSearchParams>({
    userName: undefined,
    userGender: undefined,
    userPhone: undefined,
    userEmail: undefined,
    status: undefined
  })

  const {
    data,
    columns,
    columnChecks,
    loading,
    pagination,
    refreshData,
    replaceSearchParams,
    getData,
    getDataDebounced,
    handleSizeChange,
    handleCurrentChange
  } = useTable({
    core: {
      apiFn: fetchDemoUserList,
      apiParams: {
        current: 1,
        size: 20,
        userName: '',
        userPhone: '',
        userEmail: ''
      },
      columnsFactory: () => [
        {
          prop: 'id',
          label: 'ID'
        },
        {
          prop: 'nickName',
          label: '昵称'
        },
        {
          prop: 'userGender',
          label: '性别',
          sortable: true,
          formatter: (row) => row.userGender || '未知'
        },
        {
          prop: 'userPhone',
          label: '手机号'
        },
        {
          prop: 'userEmail',
          label: '邮箱'
        }
      ]
    }
  })

  watch(
    defaultFilter,
    (filters) => {
      replaceSearchParams({
        ...filters,
        current: 1,
        department: selectedDepartment.value
      })
      getDataDebounced()
    },
    { deep: true }
  )
</script>

<style scoped>
  .tree-card :deep(.el-card__body) {
    flex: 1;
    min-height: 0;
    padding: 10px 2px 10px 10px;
  }
</style>
