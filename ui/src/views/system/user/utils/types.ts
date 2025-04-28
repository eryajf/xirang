interface FormItemProps {
  id?: number;
  /** 用于判断是`新增`还是`修改` */
  title: string;
  higherDeptOptions: Record<string, unknown>[];
  deptID: number;
  nickname: string;
  username: string;
  password: string;
  mobile: string | number;
  email: string;
  gender: number;
  status: number;
  dept?: {
    id?: number;
    name?: string;
  };
  remark: string;
  /** 用户头像 */
  avatar: string;
  /** 用户姓名 */
  givenName: string;
  /** 通讯地址 */
  postalAddress: string;
  /** 工号 */
  jobNumber: string;
}
interface FormProps {
  formInline: FormItemProps;
}

interface RoleFormItemProps {
  username: string;
  nickname: string;
  /** 角色列表 */
  roleOptions: any[];
  /** 选中的角色列表 */
  ids: Record<number, unknown>[];
}
interface RoleFormProps {
  formInline: RoleFormItemProps;
}

export type { FormItemProps, FormProps, RoleFormItemProps, RoleFormProps };
