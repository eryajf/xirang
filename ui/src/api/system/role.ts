import { http } from "@/utils/http";
import { baseUrlApi } from "../utils";
export type SysRole = {
  id: number;
  createdAt: string;
  updatedAt: string;
  creator: string;
  updater: string;
  name: string;
  code: string;
  remark: string;
  status: number;
  sort: number;
};

export type GetRoleList = {
  code: number;
  data: {
    total: number;
    list: Array<SysRole>;
  };
  msg: string;
};

/** 获取系统管理-角色管理列表 */
export const getRoleList = (data?: object) => {
  return http.request<GetRoleList>("get", baseUrlApi("/system/role/list"), {
    data
  });
};

/** 新增角色 */
export const addRole = (data: Partial<SysRole>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/role/add"), {
    data
  });

/** 更新角色 */
export const updateRole = (data: Partial<SysRole>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/role/update"), {
    data
  });

/** 删除角色 */
export const deleteRole = (data: Partial<SysRole>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/role/delete"), {
    data
  });

type Result = {
  success: boolean;
  data?: Array<any>;
};
/** 获取角色管理-权限-菜单权限 */
export const getRoleMenu = (data?: object) => {
  return http.request<Result>("post", "/role-menu", { data });
};

/** 获取角色管理-权限-菜单权限-根据角色 id 查对应菜单 */
export const getRoleMenuIds = (data?: object) => {
  return http.request<Result>("post", "/role-menu-ids", { data });
};
