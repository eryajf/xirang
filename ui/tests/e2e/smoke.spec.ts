import { expect, test } from '@playwright/test'

test('public settings and default admin login form are available', async ({ page, request }) => {
  const response = await request.get('/api/v1/public/system-settings')
  expect(response.ok()).toBeTruthy()
  const payload = await response.json()
  expect(payload.data.siteName).toBeTruthy()

  await page.goto('/#/auth/login')
  await expect(page.locator('input').nth(0)).toHaveValue('admin')
  await expect(page.locator('input').nth(1)).toHaveValue('Admin@123456')
})

test('all system management pages load after session restoration', async ({ page }) => {
  await page.goto('/#/auth/login')
  const login = await page.request.post('/api/v1/auth/login', {
    data: { username: 'admin', password: 'Admin@123456' }
  })
  expect(login.ok()).toBeTruthy()
  const cookies = await page.context().cookies()
  expect(cookies.some((cookie) => cookie.name === 'xirang_refresh')).toBeTruthy()
  expect(cookies.some((cookie) => cookie.name === 'xirang_csrf')).toBeTruthy()

  // The API login happens after the SPA has already booted. Start a new document on
  // the protected deep link so main.ts restores the cookie-backed session before the
  // router resolves that page, matching a real browser refresh/bookmark visit.
  const [refreshResponse] = await Promise.all([
    page.waitForResponse((response) => response.url().endsWith('/api/v1/auth/refresh')),
    page.goto('/?e2e=session-restore#/system/user')
  ])
  expect(refreshResponse.ok()).toBeTruthy()

  const pages = [
    ['/system/user', '用户管理'],
    ['/system/role', '角色管理'],
    ['/system/menu', '菜单管理'],
    ['/system/department', '部门管理'],
    ['/system/dictionary', '字典管理'],
    ['/system/file', '文件管理'],
    ['/system/api', 'API 管理'],
    ['/system/log', '操作日志'],
    ['/system/settings', '系统设置'],
    ['/system/user-center', '个人中心']
  ] as const
  for (const [path, title] of pages) {
    await page.goto(`/#${path}`)
    await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible()
  }

  await page.goto('/#/system/menu')
  await page.getByRole('button', { name: '新增菜单' }).click()
  await expect(page.getByText('重定向', { exact: true })).toBeVisible()
  await expect(page.getByText('菜单隐藏', { exact: true })).toBeVisible()
  await expect(page.getByText('页面缓存', { exact: true })).toBeVisible()

  await page.goto('/#/system/api')
  await page.getByRole('button', { name: '维护' }).first().click()
  await expect(page.getByText('关联角色', { exact: true })).toBeVisible()
})

test('directory menu remains expanded after it is clicked', async ({ page }) => {
  await page.goto('/#/auth/login')
  const login = await page.request.post('/api/v1/auth/login', {
    data: { username: 'admin', password: 'Admin@123456' }
  })
  expect(login.ok()).toBeTruthy()

  const [refreshResponse] = await Promise.all([
    page.waitForResponse((response) => response.url().endsWith('/api/v1/auth/refresh')),
    page.goto('/?e2e=directory-menu#/dashboard/console')
  ])
  expect(refreshResponse.ok()).toBeTruthy()

  const systemDirectory = page
    .locator('.layout-sidebar .el-sub-menu')
    .filter({ hasText: '系统管理' })
    .first()

  await systemDirectory.locator('.el-sub-menu__title').click()
  await expect(systemDirectory).toHaveClass(/is-opened/)
  await expect(systemDirectory.getByText('用户管理', { exact: true })).toBeVisible()

  // 路由不应在目录展开时发生变化，也不能在异步更新后自动折叠。
  await page.waitForTimeout(300)
  await expect(page).toHaveURL(/#\/dashboard\/console$/)
  await expect(systemDirectory).toHaveClass(/is-opened/)
})
