import { AppRouteRecord } from '@/types/router'

// Local-route fallback. Backend dynamic routes remain the production source of truth,
// but this list mirrors every real system page so frontend-only development cannot drift.
export const systemRoutes: AppRouteRecord = {
  path: '/system',
  name: 'System',
  component: '/index/index',
  redirect: '/system/user',
  meta: {
    title: '系统管理',
    icon: 'ri:settings-3-line',
    roles: ['super_admin']
  },
  children: [
    {
      path: 'user',
      name: 'SystemUser',
      component: '/system/user',
      meta: {
        title: '用户管理',
        icon: 'ri:user-line',
        keepAlive: true,
        authList: [
          { title: '新增用户', authMark: 'user:create' },
          { title: '编辑用户', authMark: 'user:update' },
          { title: '分配角色', authMark: 'user:roles' },
          { title: '修改状态', authMark: 'user:status' },
          { title: '重置密码', authMark: 'user:reset-password' },
          { title: '删除用户', authMark: 'user:delete' }
        ]
      }
    },
    {
      path: 'role',
      name: 'SystemRole',
      component: '/system/role',
      meta: {
        title: '角色管理',
        icon: 'ri:user-settings-line',
        keepAlive: true,
        authList: [
          { title: '新增角色', authMark: 'role:create' },
          { title: '编辑角色', authMark: 'role:update' },
          { title: '删除角色', authMark: 'role:delete' },
          { title: '菜单授权', authMark: 'role:menu-permissions' },
          { title: 'API 授权', authMark: 'role:api-permissions' }
        ]
      }
    },
    {
      path: 'menu',
      name: 'SystemMenu',
      component: '/system/menu',
      meta: {
        title: '菜单管理',
        icon: 'ri:menu-line',
        keepAlive: true,
        authList: [
          { title: '新增菜单', authMark: 'menu:create' },
          { title: '编辑菜单', authMark: 'menu:update' },
          { title: '删除菜单', authMark: 'menu:delete' }
        ]
      }
    },
    {
      path: 'department',
      name: 'SystemDepartment',
      component: '/system/department',
      meta: {
        title: '部门管理',
        icon: 'ri:organization-chart',
        keepAlive: true,
        authList: [
          { title: '新增部门', authMark: 'department:create' },
          { title: '编辑部门', authMark: 'department:update' },
          { title: '删除部门', authMark: 'department:delete' }
        ]
      }
    },
    {
      path: 'api',
      name: 'SystemApiResource',
      component: '/system/api-resource',
      meta: {
        title: 'API 管理',
        icon: 'ri:code-box-line',
        keepAlive: true,
        authList: [
          { title: '维护 API', authMark: 'api:update' },
          { title: '发现并同步', authMark: 'api:reconcile' }
        ]
      }
    },
    {
      path: 'dictionary',
      name: 'SystemDictionary',
      component: '/system/dictionary',
      meta: {
        title: '字典管理',
        icon: 'ri:book-2-line',
        keepAlive: true,
        authList: [
          { title: '新增字典', authMark: 'dictionary:create' },
          { title: '编辑字典', authMark: 'dictionary:update' },
          { title: '删除字典', authMark: 'dictionary:delete' }
        ]
      }
    },
    {
      path: 'file',
      name: 'SystemFile',
      component: '/system/file',
      meta: {
        title: '文件管理',
        icon: 'ri:folder-3-line',
        keepAlive: true,
        authList: [
          { title: '上传文件', authMark: 'file:upload' },
          { title: '下载文件', authMark: 'file:download' },
          { title: '删除文件', authMark: 'file:delete' }
        ]
      }
    },
    {
      path: 'log',
      name: 'SystemOperationLog',
      component: '/system/operation-log',
      meta: {
        title: '操作日志',
        icon: 'ri:file-list-3-line',
        keepAlive: true,
        authList: [{ title: '清理日志', authMark: 'log:purge' }]
      }
    },
    {
      path: 'settings',
      name: 'SystemSettings',
      component: '/system/settings',
      meta: {
        title: '系统设置',
        icon: 'ri:settings-4-line',
        keepAlive: true,
        authList: [
          { title: '更新设置', authMark: 'settings:update' },
          { title: '上传品牌资源', authMark: 'settings:upload' }
        ]
      }
    },
    {
      path: 'user-center',
      name: 'UserCenter',
      component: '/system/user-center',
      meta: {
        title: '个人中心',
        icon: 'ri:user-line',
        isHide: true,
        keepAlive: true,
        isHideTab: true
      }
    }
  ]
}
