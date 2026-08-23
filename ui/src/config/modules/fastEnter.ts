/**
 * 快速入口配置
 * 包含：应用列表、快速链接等配置
 */
import { WEB_LINKS } from '@/utils/constants'
import type { FastEnterConfig } from '@/types/config'

const fastEnterConfig: FastEnterConfig = {
  // 显示条件（屏幕宽度）
  minWidth: 1200,
  // 应用列表
  applications: [
    {
      name: '工作台',
      description: '系统概览与数据统计',
      icon: 'ri:pie-chart-line',
      iconColor: '#377dff',
      enabled: true,
      order: 1,
      routeName: 'Console'
    },
    {
      name: '分析页',
      description: '数据分析与可视化',
      icon: 'ri:game-line',
      iconColor: '#ff3b30',
      enabled: true,
      order: 2,
      routeName: 'Analysis'
    },
    {
      name: '礼花效果',
      description: '动画特效展示',
      icon: 'ri:loader-line',
      iconColor: '#7A7FFF',
      enabled: true,
      order: 3,
      routeName: 'Fireworks'
    },
    {
      name: '聊天',
      description: '即时通讯功能',
      icon: 'ri:user-line',
      iconColor: '#13DEB9',
      enabled: true,
      order: 4,
      routeName: 'Chat'
    },
    {
      name: '官方文档',
      description: '使用指南与开发文档',
      icon: 'ri:bill-line',
      iconColor: '#ffb100',
      enabled: true,
      order: 5,
      link: WEB_LINKS.DOCS
    },
    {
      name: '项目仓库',
      description: 'XiRang 源码与问题反馈',
      icon: 'ri:code-s-slash-line',
      iconColor: '#ff6b6b',
      enabled: true,
      order: 6,
      link: WEB_LINKS.GITHUB
    }
  ],
  // 快速链接
  quickLinks: [
    {
      name: '工作台',
      enabled: true,
      order: 1,
      routeName: 'Console'
    },
    {
      name: '用户管理',
      enabled: true,
      order: 2,
      routeName: 'SystemUser'
    },
    {
      name: '角色管理',
      enabled: true,
      order: 3,
      routeName: 'SystemRole'
    },
    {
      name: 'API 管理',
      enabled: true,
      order: 4,
      routeName: 'SystemAPI'
    },
    {
      name: '系统设置',
      enabled: true,
      order: 5,
      routeName: 'SystemSettings'
    },
    {
      name: '个人中心',
      enabled: true,
      order: 6,
      routeName: 'UserCenter'
    }
  ]
}

export default Object.freeze(fastEnterConfig)
