import { http } from "@/utils/http";
import { baseUrlApi } from "../utils";
export type SysDept = {
  /** 部门ID */
  id: number;
  /** 创建时间 */
  createdAt: string;
  /** 更新时间 */
  updatedAt: string;
  /** 删除时间 */
  deletedAt: string;
  /** 部门名称 */
  name: string;
  /** 父部门ID */
  parentId: number;
  /** 排序 */
  sort: number;
  /** 状态 */
  status: number;
  /** 备注 */
  remark: string;
  /** 负责人 */
  principal: string;
  /** 邮箱 */
  email: string;
  /** 电话 */
  phone: string;
};

export type GetDeptList = {
  code: number;
  data: {
    list: Array<SysDept>;
  };
  msg: string;
};

/** 获取系统管理-部门管理列表 */
export const getDeptList = (data?: object) => {
  return http.request<GetDeptList>("get", baseUrlApi("/system/dept/list"), {
    data
  });
};

/** 新增部门 */
export const addDept = (data: Partial<SysDept>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/dept/add"), {
    data
  });

/** 更新部门 */
export const updateDept = (data: Partial<SysDept>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/dept/update"), {
    data
  });

/** 删除部门 */
export const deleteDept = (data: Partial<SysDept>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/dept/delete"), {
    data
  });
