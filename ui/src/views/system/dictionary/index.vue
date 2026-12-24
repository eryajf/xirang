<template>
  <div class="system-management-page">
    <SystemPageHeader title="字典管理" description="维护可复用的业务选项和值域。">
      <template #actions
        ><ElButton v-auth="'dictionary:create'" type="primary" @click="openType()"
          >新增字典</ElButton
        ></template
      >
    </SystemPageHeader>
    <ElRow :gutter="16">
      <ElCol :span="10">
        <ElCard class="system-table-card">
          <ElTable
            :data="types"
            v-loading="loading"
            highlight-current-row
            @current-change="selectType"
          >
            <ElTableColumn prop="name" label="名称" min-width="120" />
            <ElTableColumn prop="code" label="编码" min-width="120" />
            <ElTableColumn label="操作" width="110"
              ><template #default="{ row }"
                ><ElButton v-auth="'dictionary:update'" link @click="openType(row)">编辑</ElButton
                ><ElButton v-auth="'dictionary:delete'" link type="danger" @click="removeType(row)"
                  >删除</ElButton
                ></template
              ></ElTableColumn
            >
          </ElTable>
        </ElCard>
      </ElCol>
      <ElCol :span="14">
        <ElCard class="system-table-card">
          <template #header
            ><div class="flex justify-between"
              ><span>{{ selected?.name || '请选择字典' }}</span
              ><ElButton
                v-auth="'dictionary:create'"
                :disabled="!selected"
                type="primary"
                link
                @click="openItem()"
                >新增字典项</ElButton
              ></div
            ></template
          >
          <ElTable :data="items"
            ><ElTableColumn prop="label" label="标签" /><ElTableColumn
              prop="value"
              label="值"
            /><ElTableColumn prop="sort" label="排序" width="70" /><ElTableColumn
              label="操作"
              width="110"
              ><template #default="{ row }"
                ><ElButton v-auth="'dictionary:update'" link @click="openItem(row)">编辑</ElButton
                ><ElButton v-auth="'dictionary:delete'" link type="danger" @click="removeItem(row)"
                  >删除</ElButton
                ></template
              ></ElTableColumn
            ></ElTable
          >
        </ElCard>
      </ElCol>
    </ElRow>
    <ElDialog v-model="typeVisible" :title="typeForm.id ? '编辑字典' : '新增字典'"
      ><ElForm label-width="80px"
        ><ElFormItem label="名称"><ElInput v-model="typeForm.name" /></ElFormItem
        ><ElFormItem label="编码"><ElInput v-model="typeForm.code" /></ElFormItem
        ><ElFormItem label="描述"><ElInput v-model="typeForm.description" /></ElFormItem
        ><ElFormItem label="状态"
          ><ElRadioGroup v-model="typeForm.status"
            ><ElRadio value="ENABLED">启用</ElRadio
            ><ElRadio value="DISABLED">停用</ElRadio></ElRadioGroup
          ></ElFormItem
        ></ElForm
      ><template #footer
        ><ElButton @click="typeVisible = false">取消</ElButton
        ><ElButton type="primary" @click="saveType">保存</ElButton></template
      ></ElDialog
    >
    <ElDialog v-model="itemVisible" :title="itemForm.id ? '编辑字典项' : '新增字典项'"
      ><ElForm label-width="80px"
        ><ElFormItem label="标签"><ElInput v-model="itemForm.label" /></ElFormItem
        ><ElFormItem label="值"><ElInput v-model="itemForm.value" /></ElFormItem
        ><ElFormItem label="排序"><ElInputNumber v-model="itemForm.sort" :min="0" /></ElFormItem
        ><ElFormItem label="状态"
          ><ElRadioGroup v-model="itemForm.status"
            ><ElRadio value="ENABLED">启用</ElRadio
            ><ElRadio value="DISABLED">停用</ElRadio></ElRadioGroup
          ></ElFormItem
        ></ElForm
      ><template #footer
        ><ElButton @click="itemVisible = false">取消</ElButton
        ><ElButton type="primary" @click="saveItem">保存</ElButton></template
      ></ElDialog
    >
  </div>
</template>

<script setup lang="ts">
  import { ElMessage, ElMessageBox } from 'element-plus'
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'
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
  const types = ref<DictionaryTypeItem[]>([])
  const items = ref<DictionaryItem[]>([])
  const selected = ref<DictionaryTypeItem>()
  const loading = ref(false)
  const typeVisible = ref(false)
  const itemVisible = ref(false)
  const blankType = () => ({ id: 0, name: '', code: '', description: '', status: 'ENABLED' })
  const blankItem = () => ({ id: 0, label: '', value: '', sort: 0, status: 'ENABLED' })
  const typeForm = reactive(blankType())
  const itemForm = reactive(blankItem())
  async function load() {
    loading.value = true
    try {
      types.value = (await fetchDictionaryTypes({ current: 1, size: 200 })).records
    } finally {
      loading.value = false
    }
  }
  async function selectType(value?: DictionaryTypeItem) {
    selected.value = value
    items.value = value ? await fetchDictionaryItems(value.id) : []
  }
  function openType(value?: DictionaryTypeItem) {
    Object.assign(typeForm, blankType(), value || {})
    typeVisible.value = true
  }
  async function saveType() {
    if (!typeForm.name || !typeForm.code) return ElMessage.warning('请填写名称和编码')
    if (typeForm.id) {
      await updateDictionaryType(typeForm.id, typeForm)
    } else {
      await createDictionaryType(typeForm)
    }
    typeVisible.value = false
    await load()
  }
  async function removeType(value: DictionaryTypeItem) {
    await ElMessageBox.confirm(`删除字典“${value.name}”吗？`, '删除确认')
    await deleteDictionaryType(value.id)
    if (selected.value?.id === value.id) await selectType()
    await load()
  }
  function openItem(value?: DictionaryItem) {
    Object.assign(itemForm, blankItem(), value || {})
    itemVisible.value = true
  }
  async function saveItem() {
    if (!selected.value || !itemForm.label || !itemForm.value)
      return ElMessage.warning('请填写标签和值')
    if (itemForm.id) {
      await updateDictionaryItem(itemForm.id, itemForm)
    } else {
      await createDictionaryItem(selected.value.id, itemForm)
    }
    itemVisible.value = false
    await selectType(selected.value)
  }
  async function removeItem(value: DictionaryItem) {
    await ElMessageBox.confirm(`删除字典项“${value.label}”吗？`, '删除确认')
    await deleteDictionaryItem(value.id)
    if (selected.value) await selectType(selected.value)
  }
  onMounted(load)
</script>
