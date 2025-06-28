import { reactive } from "vue";
import type { FormRules } from "element-plus";

// 手机号正则
const phoneRegex = /^1[3-9]\d{9}$/;
// 邮箱正则
const emailRegex = /^[a-zA-Z0-9_.-]+@[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)*\.[a-zA-Z0-9]{2,6}$/;

/** 自定义表单规则校验 */
export const formRules = reactive(<FormRules>{
  nickname: [{ required: true, message: "用户昵称为必填项", trigger: "blur" }],
  username: [{ required: true, message: "用户名称为必填项", trigger: "blur" }],
  password: [{ required: true, message: "用户密码为必填项", trigger: "blur" }],
  givenName: [{ required: true, message: "姓名为必填项", trigger: "blur" }],
  jobNumber: [{ required: true, message: "工号为必填项", trigger: "blur" }],
  deptId: [{ required: true, message: "所属部门为必填项", trigger: "blur" }],
  roleIds: [{ required: true, message: "用户角色为必填项", trigger: "blur" }],
  mobile: [
    {
      required: false,
      validator: (rule, value, callback) => {
        if (!value) {
          callback();
          return;
        }
        if (!phoneRegex.test(value)) {
          callback(new Error("请输入正确的手机号码"));
          return;
        }
        callback();
      },
      trigger: "blur"
    }
  ],
  email: [
    {
      required: false,
      validator: (rule, value, callback) => {
        if (!value) {
          callback();
          return;
        }
        if (!emailRegex.test(value)) {
          callback(new Error("请输入正确的邮箱格式"));
          return;
        }
        callback();
      },
      trigger: "blur"
    }
  ]
});
