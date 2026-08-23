import assert from 'node:assert/strict'
import type { AppRouteRecord } from '../src/types/router'
import {
  findFirstNavigableLeafMenu,
  shouldOpenMenuLinkExternally
} from '../src/utils/navigation/route'

const iframe = {
  name: 'ComponentOverview',
  path: '/outside/iframe/elementui',
  component: '',
  meta: {
    title: '组件总览',
    isIframe: true,
    link: 'https://element-plus.org/zh-CN/component/overview.html'
  }
} as AppRouteRecord

const directory = {
  name: 'Widgets',
  path: '/widgets',
  component: '/index/index',
  meta: { title: '组件中心' },
  children: [iframe]
} as AppRouteRecord

const external = {
  name: 'Documentation',
  path: '/documentation',
  component: '',
  meta: { title: '文档', link: 'https://example.com/docs' }
} as AppRouteRecord

assert.equal(findFirstNavigableLeafMenu(directory.children || []), iframe)
assert.equal(shouldOpenMenuLinkExternally(iframe), false)
assert.equal(shouldOpenMenuLinkExternally(external), true)
