import { http } from "@/utils/http";
import { baseUrlApi } from "../utils";

export type SysUser = {
  id: number;
  createdAt: string;
  updatedAt: string;
  username: string;
  password: string;
  nickname: string;
  gender: number;
  givenName: string;
  email: string;
  mobile: string;
  postalAddress: string;
  jobNumber: string;
  position: string;
  introduction: string;
  status: number;
  creator: string;
  userID: number;
  roles: Array<{
    id: number;
    createdAt: string;
    updatedAt: string;
    name: string;
    keyword: string;
    remark: string;
    status: number;
    sort: number;
    creator: string;
  }>;
};

export type GetUserList = {
  code: number;
  data: {
    total: number;
    list: Array<any>;
  };
  msg: string;
};

/** 获取系统管理-用户管理列表 */
export const getUserList = (params?: object) => {
  return http.request<GetUserList>("get", baseUrlApi("/system/user/list"), {
    params
  });
};

/** 获取用户绑定的角色ID列表 */
export const getUserRoleIds = (params?: object) => {
  return http.request<ApiResult>(
    "get",
    baseUrlApi("/system/user/getUserRoleIds"),
    { params }
  );
};

/** 新增用户 */
export const addUser = (data: Partial<SysUser>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/user/add"), {
    data
  });

/** 修改用户状态 */
export const changeUserStatus = (data: Partial<SysUser>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/user/changeUserStatus"), {
    data
  });

/** 更新用户 */
export const updateUser = (data: Partial<SysUser>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/user/update"), {
    data
  });

/** 删除用户 */
export const deleteUser = (ids: number[]) =>
  http.request<ApiResult>("post", baseUrlApi("/system/user/delete"), {
    data: {
      ids
    }
  });
