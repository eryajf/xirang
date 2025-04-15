import { http } from "@/utils/http";
import { baseUrlApi } from "../utils";
export type SysMenu = {
  id: number;
  createdAt: string;
  updatedAt: string;
  creator: string;
  updater: string;
  parentId: number;
  menuType: number;
  title: string;
  name: string;
  path: string;
  component: string;
  rank: number;
  redirect: string;
  icon: string;
  extraIcon: string;
  enterTransition: string;
  leaveTransition: string;
  activePath: string;
  auths: string;
  frameSrc: string;
  frameLoading: boolean;
  keepAlive: boolean;
  hiddenTag: boolean;
  showLink: boolean;
  showParent: boolean;
  fixedTag: boolean;
};

export type GetMenuList = {
  code: number;
  data: {
    list: Array<SysMenu>;
  };
  msg: string;
};

/** 获取系统管理-部门管理列表 */
export const getMenuList = (data?: object) => {
  return http.request<GetMenuList>("get", baseUrlApi("/system/menu/list"), {
    data
  });
};

/** 新增部门 */
export const addMenu = (data: Partial<SysMenu>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/menu/add"), {
    data
  });

/** 更新部门 */
export const updateMenu = (data: Partial<SysMenu>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/menu/update"), {
    data
  });

/** 删除部门 */
export const deleteMenu = (data: Partial<SysMenu>) =>
  http.request<ApiResult>("post", baseUrlApi("/system/menu/delete"), {
    data
  });
