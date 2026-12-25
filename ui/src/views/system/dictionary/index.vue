<template>
  <div class="system-management-page">
    <SystemPageHeader title="字典管理" description="维护可复用的业务选项和值域。">
      <template #actions>
        <ElButton v-auth="'dictionary:create'" type="primary" @click="openType()">
          新增字典
        </ElButton>
        <ElButton :loading="loading" @click="load">刷新</ElButton>
      </template>
    </SystemPageHeader>

    <ElCard class="system-filter-card">
      <ElForm class="system-filter-form" inline @submit.prevent="search">
        <ElFormItem label="关键词">
          <ElInput v-model="query.keyword" clearable placeholder="字典名称或编码" />
        </ElFormItem>
        <ElFormItem class="system-filter-actions">
          <ElButton type="primary" native-type="submit">查询</ElButton>
          <ElButton @click="resetSearch">重置</ElButton>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElRow :gutter="16">
      <ElCol :span="10">
        <ElCard class="system-table-card">
          <ElTable
            ref="typeTableRef"
            v-loading="loading"
            :data="types"
            row-key="id"
            highlight-current-row
            @current-change="selectType"
          >
            <ElTableColumn prop="name" label="名称" min-width="110" />
            <ElTableColumn prop="code" label="编码" min-width="110" />
            <ElTableColumn label="状态" width="80">
              <template #default="{ row }">
                <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
                  {{ row.status === 'ENABLED' ? '启用' : '停用' }}
                </ElTag>
              </template>
            </ElTableColumn>
            <ElTableColumn label="操作" width="110" fixed="right">
              <template #default="{ row }">
                <ElButton
                  v-auth="'dictionary:update'"
                  link
                  type="primary"
                  @click.stop="openType(row)"
                >
                  编辑
                </ElButton>
                <ElButton
                  v-auth="'dictionary:delete'"
                  link
                  type="danger"
                  @click.stop="removeType(row)"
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
            :total="total"
            layout="total, prev, pager, next"
            @change="load"
          />
        </ElCard>
      </ElCol>

      <ElCol :span="14">
        <ElCard class="system-table-card">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">
                {{ selected ? `${selected.name}（${selected.code}）` : '请选择左侧字典' }}
              </span>
              <ElButton
                v-auth="'dictionary:create'"
                :disabled="!selected"
                type="primary"
                link
                @click="openItem()"
              >
                新增字典项
              </ElButton>
            </div>
          </template>
          <ElTable v-loading="itemsLoading" :data="items" row-key="id">
            <ElTableColumn prop="label" label="标签" min-width="110" />
            <ElTableColumn prop="value" label="值" min-width="110" />
            <ElTableColumn prop="description" label="描述" min-width="140" show-overflow-tooltip />
            <ElTableColumn prop="sort" label="排序" width="70" />
            <ElTableColumn label="状态" width="80">
              <template #default="{ row }">
                <ElTag :type="row.status === 'ENABLED' ? 'success' : 'info'">
                  {{ row.status === 'ENABLED' ? '启用' : '停用' }}
                </ElTag>
              </template>
            </ElTableColumn>
            <ElTableColumn label="操作" width="110" fixed="right">
              <template #default="{ row }">
                <ElButton v-auth="'dictionary:update'" link type="primary" @click="openItem(row)">
                  编辑
                </ElButton>
                <ElButton v-auth="'dictionary:delete'" link type="danger" @click="removeItem(row)">
                  删除
                </ElButton>
              </template>
            </ElTableColumn>
          </ElTable>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElDialog
      v-model="typeVisible"
      class="system-dialog"
      :title="typeForm.id ? '编辑字典' : '新增字典'"
    >
      <ElForm ref="typeFormRef" :model="typeForm" :rules="typeRules" label-width="80px">
        <ElFormItem label="名称" prop="name"><ElInput v-model="typeForm.name" /></ElFormItem>
        <ElFormItem label="编码" prop="code"><ElInput v-model="typeForm.code" /></ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model="typeForm.description" type="textarea" :rows="2" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElRadioGroup v-model="typeForm.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="typeVisible = false">取消</ElButton>
        <ElButton
          v-auth="typeForm.id ? 'dictionary:update' : 'dictionary:create'"
          type="primary"
          :loading="savingType"
          @click="saveType"
        >
          保存
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="itemVisible"
      class="system-dialog"
      :title="itemForm.id ? '编辑字典项' : '新增字典项'"
    >
      <ElForm ref="itemFormRef" :model="itemForm" :rules="itemRules" label-width="80px">
        <ElFormItem label="标签" prop="label"><ElInput v-model="itemForm.label" /></ElFormItem>
        <ElFormItem label="值" prop="value"><ElInput v-model="itemForm.value" /></ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model="itemForm.description" type="textarea" :rows="2" />
        </ElFormItem>
        <ElFormItem label="排序" prop="sort">
          <ElInputNumber v-model="itemForm.sort" :min="0" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElRadioGroup v-model="itemForm.status">
            <ElRadio value="ENABLED">启用</ElRadio>
            <ElRadio value="DISABLED">停用</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="itemVisible = false">取消</ElButton>
        <ElButton
          v-auth="itemForm.id ? 'dictionary:update' : 'dictionary:create'"
          type="primary"
          :loading="savingItem"
          @click="saveItem"
        >
          保存
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
  import { invalidateDictCache } from '@/hooks/business/useDict'
  import {
    createDictionaryItem,
    createDictionaryType,
    deleteDictionaryItem,
    deleteDictionaryType,
    fetchDictionaryItems,
    fetchDictionaryTypes,
    updateDictionaryItem,
    updateDictionaryType,
    type DictionaryItem,
    type DictionaryTypeItem
  } from '@/api/system-manage'

  defineOptions({ name: 'SystemDictionary' })

  const query = reactive({ keyword: '', current: 1, size: 20 })
  const total = ref(0)
  const types = ref<DictionaryTypeItem[]>([])
  const items = ref<DictionaryItem[]>([])
  const selected = ref<DictionaryTypeItem>()
  const typeTableRef = ref()
  const typeFormRef = ref<FormInstance>()
  const itemFormRef = ref<FormInstance>()
  const loading = ref(false)
  const itemsLoading = ref(false)
  const savingType = ref(false)
  const savingItem = ref(false)
  const typeVisible = ref(false)
  const itemVisible = ref(false)

  const typeRules: FormRules = {
    name: [{ required: true, message: '请输入字典名称', trigger: 'blur' }],
    code: [{ required: true, message: '请输入字典编码', trigger: 'blur' }]
  }
  const itemRules: FormRules = {
    label: [{ required: true, message: '请输入字典项标签', trigger: 'blur' }],
    value: [{ required: true, message: '请输入字典项值', trigger: 'blur' }]
  }

  const blankType = () => ({ id: 0, name: '', code: '', description: '', status: 'ENABLED' })
  const blankItem = () => ({
    id: 0,
    label: '',
    value: '',
    description: '',
    sort: 0,
    status: 'ENABLED'
  })
  const typeForm = reactive(blankType())
  const itemForm = reactive(blankItem())

  async function load() {
    loading.value = true
    try {
      const result = await fetchDictionaryTypes(query)
      types.value = result.records
      total.value = result.total
      const nextSelected =
        types.value.find((item) => item.id === selected.value?.id) || types.value[0]
      await nextTick()
      typeTableRef.value?.setCurrentRow(nextSelected)
      await selectType(nextSelected)
    } finally {
      loading.value = false
    }
  }

  function search() {
    query.current = 1
    void load()
  }

  function resetSearch() {
    query.keyword = ''
    query.current = 1
    void load()
  }

  async function selectType(value?: DictionaryTypeItem) {
    selected.value = value
    if (!value) {
      items.value = []
      return
    }
    itemsLoading.value = true
    try {
      items.value = await fetchDictionaryItems(value.id)
    } finally {
      itemsLoading.value = false
    }
  }

  function openType(value?: DictionaryTypeItem) {
    Object.assign(typeForm, blankType(), value || {})
    typeVisible.value = true
    void nextTick(() => typeFormRef.value?.clearValidate())
  }

  async function saveType() {
    const valid = await typeFormRef.value?.validate().catch(() => false)
    if (!valid) return
    savingType.value = true
    try {
      if (typeForm.id) {
        await updateDictionaryType(typeForm.id, typeForm)
      } else {
        await createDictionaryType(typeForm)
      }
      invalidateDictCache(typeForm.code)
      typeVisible.value = false
      ElMessage.success('保存成功')
      await load()
    } finally {
      savingType.value = false
    }
  }

  async function removeType(value: DictionaryTypeItem) {
    try {
      await ElMessageBox.confirm(`确定删除字典“${value.name}”吗？`, '删除确认', { type: 'warning' })
    } catch {
      return
    }
    await deleteDictionaryType(value.id)
    invalidateDictCache(value.code)
    ElMessage.success('删除成功')
    if (selected.value?.id === value.id) selected.value = undefined
    await load()
  }

  function openItem(value?: DictionaryItem) {
    Object.assign(itemForm, blankItem(), value || {})
    itemVisible.value = true
    void nextTick(() => itemFormRef.value?.clearValidate())
  }

  async function saveItem() {
    if (!selected.value) return
    const valid = await itemFormRef.value?.validate().catch(() => false)
    if (!valid) return
    savingItem.value = true
    try {
      if (itemForm.id) {
        await updateDictionaryItem(itemForm.id, itemForm)
      } else {
        await createDictionaryItem(selected.value.id, itemForm)
      }
      invalidateDictCache(selected.value.code)
      itemVisible.value = false
      ElMessage.success('保存成功')
      await selectType(selected.value)
    } finally {
      savingItem.value = false
    }
  }

  async function removeItem(value: DictionaryItem) {
    try {
      await ElMessageBox.confirm(`确定删除字典项“${value.label}”吗？`, '删除确认', {
        type: 'warning'
      })
    } catch {
      return
    }
    await deleteDictionaryItem(value.id)
    invalidateDictCache(selected.value?.code)
    ElMessage.success('删除成功')
    if (selected.value) await selectType(selected.value)
  }

  onMounted(load)
</script>
