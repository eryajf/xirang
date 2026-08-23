export interface DemoUser {
  id: number
  userName: string
  nickName: string
  userGender: '男' | '女'
  userPhone: string
  userEmail: string
  department: string
  status: '1' | '2' | '3' | '4'
  createTime: string
  avatar: string
  score: number
}

export interface DemoUserQuery {
  current?: number
  size?: number
  username?: string
  userName?: string
  name?: string
  phone?: string
  userPhone?: string
  email?: string
  userEmail?: string
  status?: string
  department?: string
  startTime?: string | null
  endTime?: string | null
}

export const DEMO_DEPARTMENTS = ['技术部', '产品部', '运营部', '市场部', '设计部'] as const

export interface DemoDepartmentNode {
  id: number
  label: (typeof DEMO_DEPARTMENTS)[number] | string
  children?: DemoDepartmentNode[]
}

export const DEMO_DEPARTMENT_TREE: DemoDepartmentNode[] = [
  {
    id: 1,
    label: '技术部',
    children: [
      { id: 11, label: '前端开发组' },
      { id: 12, label: '后端开发组' },
      { id: 13, label: '质量保障组' }
    ]
  },
  {
    id: 2,
    label: '产品部',
    children: [
      { id: 21, label: '产品设计组' },
      { id: 22, label: '用户研究组' }
    ]
  },
  {
    id: 3,
    label: '运营部',
    children: [
      { id: 31, label: '内容运营组' },
      { id: 32, label: '用户运营组' }
    ]
  },
  {
    id: 4,
    label: '市场部',
    children: [
      { id: 41, label: '品牌推广组' },
      { id: 42, label: '渠道拓展组' }
    ]
  },
  {
    id: 5,
    label: '设计部',
    children: [
      { id: 51, label: '视觉设计组' },
      { id: 52, label: '交互设计组' }
    ]
  }
]

const demoNames = [
  ['chenxi', '陈曦', '男', '技术部'],
  ['linwan', '林婉', '女', '产品部'],
  ['zhouyu', '周宇', '男', '运营部'],
  ['suxin', '苏欣', '女', '市场部'],
  ['guyan', '顾言', '男', '设计部'],
  ['luyao', '陆瑶', '女', '技术部'],
  ['jiangnan', '江南', '男', '产品部'],
  ['tangning', '唐宁', '女', '运营部'],
  ['hechuan', '何川', '男', '市场部'],
  ['shenqing', '沈清', '女', '设计部'],
  ['xuyuan', '许愿', '男', '技术部'],
  ['songyi', '宋怡', '女', '产品部'],
  ['hanlu', '韩路', '男', '运营部'],
  ['baizhi', '白芷', '女', '市场部'],
  ['qiaomu', '乔木', '男', '设计部'],
  ['wenjing', '文静', '女', '技术部'],
  ['yuefeng', '岳峰', '男', '产品部'],
  ['ningxia', '宁夏', '女', '运营部']
] as const

const avatarDataUrl = (name: string, index: number) => {
  const colors = ['#5b8ff9', '#61d9a3', '#f6bd16', '#e8684a', '#9270ca']
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80"><rect width="80" height="80" rx="40" fill="${colors[index % colors.length]}"/><text x="40" y="50" text-anchor="middle" font-size="28" fill="white" font-family="sans-serif">${name.slice(0, 1)}</text></svg>`
  return `data:image/svg+xml;charset=UTF-8,${encodeURIComponent(svg)}`
}

export const DEMO_USERS: DemoUser[] = demoNames.map(
  ([userName, nickName, userGender, department], index) => ({
    id: index + 1,
    userName,
    nickName,
    userGender,
    userPhone: `138${String(10000000 + index * 731).padStart(8, '0')}`,
    userEmail: `${userName}@demo.local`,
    department,
    status: String((index % 4) + 1) as DemoUser['status'],
    createTime: `2026-${String((index % 8) + 1).padStart(2, '0')}-${String((index % 24) + 1).padStart(2, '0')} 09:30:00`,
    avatar: avatarDataUrl(nickName, index),
    score: (index % 5) + 1
  })
)

const includesIgnoreCase = (value: string, keyword?: string) =>
  !keyword?.trim() || value.toLocaleLowerCase().includes(keyword.trim().toLocaleLowerCase())

/** A deterministic, in-memory API used only by the component example pages. */
export async function fetchDemoUserList(
  query: DemoUserQuery = {}
): Promise<Api.Common.PaginatedResponse<DemoUser>> {
  const name = query.username || query.userName || query.name
  const phone = query.phone || query.userPhone
  const email = query.email || query.userEmail
  const records = DEMO_USERS.filter((user) => {
    const nameMatches =
      !name?.trim() ||
      includesIgnoreCase(user.userName, name) ||
      includesIgnoreCase(user.nickName, name)
    return (
      nameMatches &&
      includesIgnoreCase(user.userPhone, phone) &&
      includesIgnoreCase(user.userEmail, email) &&
      (!query.status || user.status === query.status) &&
      (!query.department || user.department === query.department) &&
      (!query.startTime || user.createTime.slice(0, 10) >= query.startTime) &&
      (!query.endTime || user.createTime.slice(0, 10) <= query.endTime)
    )
  })

  const current = Math.max(1, Number(query.current) || 1)
  const size = Math.max(1, Number(query.size) || 20)
  const start = (current - 1) * size

  await Promise.resolve()
  return {
    records: records.slice(start, start + size).map((user) => ({ ...user })),
    current,
    size,
    total: records.length
  }
}
