<script setup lang="ts">
import { onMounted, ref } from "vue";
import { formRules } from "../utils/rule";
import { FormProps } from "../utils/types";
import { usePublicHooks } from "../../hooks";
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { getRoleList } from "@/api/system/role";
import type { SysRole } from "@/api/system/role";

const props = withDefaults(defineProps<FormProps>(), {
  formInline: () => ({
    title: "新增",
    higherDeptOptions: [],
    deptId: 0,
    nickname: "",
    username: "",
    password: "",
    mobile: "",
    email: "",
    gender: 1,
    status: 1,
    remark: "",
    givenName: "",
    postalAddress: "",
    jobNumber: "",
    roleIds: []
  })
});

const roleOptions = ref<SysRole[]>([]);

onMounted(async () => {
  const { data } = await getRoleList();
  roleOptions.value = data.list;
});

const sexOptions = [
  {
    value: 1,
    label: "男"
  },
  {
    value: 2,
    label: "女"
  }
];
const ruleFormRef = ref();
const { switchStyle } = usePublicHooks();
const newFormInline = ref(props.formInline);

function getRef() {
  return ruleFormRef.value;
}

defineExpose({ getRef });
</script>

<template>
  <el-form
    ref="ruleFormRef"
    :model="newFormInline"
    :rules="formRules"
    label-width="100px"
    class="user-form"
  >
    <el-row :gutter="24">
      <re-col :span="12">
        <el-form-item label="用户名称" prop="username" required>
          <el-input
            v-model="newFormInline.username"
            clearable
            placeholder="请输入用户名称"
          />
        </el-form-item>
      </re-col>
      <re-col :span="12">
        <el-form-item label="用户昵称" prop="nickname" required>
          <el-input
            v-model="newFormInline.nickname"
            clearable
            placeholder="请输入用户昵称"
          />
        </el-form-item>
      </re-col>

      <re-col :span="12">
        <el-form-item
          label="用户密码"
          prop="password"
          required
          v-if="newFormInline.title === '新增'"
        >
          <el-input
            v-model="newFormInline.password"
            clearable
            type="password"
            show-password
            placeholder="请输入用户密码"
          />
        </el-form-item>
      </re-col>
      <re-col :span="12">
        <el-form-item label="邮箱" prop="email">
          <el-input
            v-model="newFormInline.email"
            clearable
            placeholder="请输入邮箱"
          />
        </el-form-item>
      </re-col>

      <re-col :span="12">
        <el-form-item label="用户性别">
          <el-select
            v-model="newFormInline.gender"
            placeholder="请选择用户性别"
            clearable
            style="width: 100%"
          >
            <el-option
              v-for="(item, index) in sexOptions"
              :key="index"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
      </re-col>
      <re-col :span="12">
        <el-form-item label="手机号" prop="mobile">
          <el-input
            v-model="newFormInline.mobile"
            clearable
            placeholder="请输入手机号"
            style="width: 100%"
          />
        </el-form-item>
      </re-col>

      <re-col :span="24">
        <el-form-item label="归属部门" prop="deptId" required>
          <el-cascader
            v-model="newFormInline.deptId"
            class="w-full"
            :options="newFormInline.higherDeptOptions"
            :props="{
              value: 'id',
              label: 'name',
              emitPath: false,
              checkStrictly: true,
              expandTrigger: 'hover'
            }"
            clearable
            filterable
            :style="{ width: '100%' }"
            placeholder="请选择归属部门"
          >
            <template #default="{ node, data }">
              <div class="dept-node">
                <span>{{ data.name }}</span>
                <span v-if="!node.isLeaf" class="dept-count">({{ data.children.length }})</span>
              </div>
            </template>
          </el-cascader>
        </el-form-item>
      </re-col>

      <re-col :span="24">
        <el-form-item label="用户角色" prop="roleIds" required>
          <el-select
            v-model="newFormInline.roleIds"
            placeholder="请选择用户角色"
            clearable
            multiple
            style="width: 100%"
          >
            <el-option
              v-for="item in roleOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
      </re-col>

      <re-col :span="24">
        <el-form-item label="通讯地址" prop="postalAddress">
          <el-input
            v-model="newFormInline.postalAddress"
            clearable
            placeholder="请输入通讯地址"
            style="width: 100%"
          />
        </el-form-item>
      </re-col>

      <re-col :span="24">
        <el-form-item label="备注">
          <el-input
            v-model="newFormInline.remark"
            type="textarea"
            :rows="3"
            placeholder="请输入备注信息"
            :style="{ width: '300px' }"
          />
        </el-form-item>
      </re-col>

      <re-col :span="24">
        <el-form-item label="用户状态" v-if="newFormInline.title === '新增'">
          <el-switch
            v-model="newFormInline.status"
            inline-prompt
            :active-value="1"
            :inactive-value="0"
            active-text="启用"
            inactive-text="停用"
            :style="switchStyle"
          />
        </el-form-item>
      </re-col>
    </el-row>
  </el-form>
</template>

<style scoped>
.user-form {
  padding: 20px 35px;
}

.user-form :deep(.el-form-item) {
  margin-bottom: 22px;
}

.user-form :deep(.el-form-item__label) {
  font-weight: normal;
  color: var(--el-text-color-regular);
}

.user-form :deep(.el-input__wrapper),
.user-form :deep(.el-textarea__inner),
.user-form :deep(.el-select .el-input__wrapper) {
  --el-input-border-radius: 2px;
  box-shadow: 0 0 0 1px #dcdfe6 inset;
}

.user-form :deep(.el-input__wrapper:hover),
.user-form :deep(.el-textarea__inner:hover),
.user-form :deep(.el-select .el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px var(--el-border-color-hover) inset;
}

.user-form :deep(.el-input__wrapper.is-focus),
.user-form :deep(.el-textarea__inner:focus),
.user-form :deep(.el-select .el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px var(--el-color-primary) inset;
}

.user-form :deep(.el-select),
.user-form :deep(.el-cascader) {
  width: 100%;
}

.user-form :deep(.el-input),
.user-form :deep(.el-select),
.user-form :deep(.el-cascader) {
  min-width: 300px;
}

.avatar-uploader {
  width: 120px;
  height: 120px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: var(--el-transition-duration-fast);
  background-color: #fafafa;
}

.avatar-uploader:hover {
  border-color: var(--el-color-primary);
}

.avatar-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 120px;
  height: 120px;
  text-align: center;
  line-height: 120px;
}

.avatar {
  width: 120px;
  height: 120px;
  display: block;
  object-fit: cover;
}

.upload-tip {
  margin-top: 8px;
  font-size: 12px;
  color: #999;
}

.dept-node {
  display: flex;
  align-items: center;
  padding: 5px 0;
}

.dept-count {
  margin-left: 5px;
  font-size: 12px;
  color: #909399;
}

/* 优化级联选择器样式 */
.user-form :deep(.el-cascader) {
  width: 100%;
}

.user-form :deep(.el-cascader .el-input__wrapper) {
  background-color: var(--el-fill-color-blank);
}

.user-form :deep(.el-cascader-panel) {
  border: none;
  border-radius: 4px;
}

.user-form :deep(.el-cascader-menu) {
  border-right: 1px solid var(--el-border-color-lighter);
  min-width: 200px;
  height: 300px;
}

.user-form :deep(.el-cascader-menu:last-child) {
  border-right: none;
}

.user-form :deep(.el-cascader-node) {
  padding: 8px 20px;
}

.user-form :deep(.el-cascader-node.is-active) {
  color: var(--el-color-primary);
  font-weight: bold;
  background-color: var(--el-color-primary-light-9);
}

.user-form :deep(.el-cascader-node.in-active-path) {
  background-color: var(--el-fill-color-light);
}

.user-form :deep(.el-cascader-node__prefix) {
  position: absolute;
  left: 8px;
}

.user-form :deep(.el-cascader-node__postfix) {
  position: absolute;
  right: 8px;
  color: var(--el-text-color-secondary);
}

.user-form :deep(.el-cascader-node:not(.is-disabled):hover) {
  background-color: var(--el-fill-color-light);
}

.user-form :deep(.el-cascader-node.is-disabled) {
  color: var(--el-text-color-placeholder);
  background-color: var(--el-fill-color-blank);
  cursor: not-allowed;
}

.user-form :deep(.el-cascader__dropdown) {
  margin-top: 4px;
  padding: 5px 0;
  border-radius: 4px;
  box-shadow: var(--el-box-shadow-light);
}

.user-form :deep(.el-cascader__dropdown.el-popper) {
  border: 1px solid var(--el-border-color-lighter);
}

.user-form :deep(.el-cascader-panel .el-radio) {
  width: 100%;
  height: 100%;
  z-index: 10;
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
}

.user-form :deep(.el-radio__input) {
  visibility: hidden;
}

.user-form :deep(.el-cascader-node.in-checked-path .el-radio__input) {
  visibility: visible;
}

/* 用户状态开关样式 */
.status-switch {
  --el-switch-on-color: #13ce66;
  --el-switch-off-color: #ff4949;
}

.status-switch :deep(.el-switch__core) {
  border-radius: 20px;
  height: 24px;
  width: 50px;
}

.status-switch :deep(.el-switch__action) {
  height: 20px;
  width: 20px;
}

.status-switch :deep(.el-switch__text) {
  font-size: 12px;
  font-weight: 500;
}

.status-switch :deep(.el-switch__text.is-active) {
  color: #fff;
}

.status-switch :deep(.el-switch__text.is-inactive) {
  color: #fff;
}
</style>
