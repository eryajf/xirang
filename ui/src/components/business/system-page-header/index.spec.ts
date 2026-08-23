import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SystemPageHeader from './index.vue'

describe('SystemPageHeader', () => {
  it('renders a consistent title, description and action area', () => {
    const wrapper = mount(SystemPageHeader, {
      props: { title: '用户管理', description: '维护用户' },
      slots: { actions: '<button data-test="refresh">刷新</button>' }
    })
    expect(wrapper.get('h1').text()).toBe('用户管理')
    expect(wrapper.get('p').text()).toBe('维护用户')
    expect(wrapper.get('[data-test="refresh"]').text()).toBe('刷新')
  })
})
