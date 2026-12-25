import AppConfig from '@/config'
import i18n from '@/locales'

export interface PublicSystemSettings {
  siteName: string
  siteShortName?: string
  siteDescription?: string
  logoUrl?: string
  faviconUrl?: string
  copyright?: string
  defaultLocale: 'zh-CN' | 'en-US'
  timezone: string
  homePath?: string
  registrationEnabled: boolean
  version?: number
}

const localeMap = { 'zh-CN': 'zh', 'en-US': 'en' } as const

function hasPersistedLanguagePreference(): boolean {
  try {
    const raw = localStorage.getItem('user')
    if (!raw) return false
    const parsed = JSON.parse(raw) as { language?: string }
    return Boolean(parsed?.language)
  } catch {
    return false
  }
}

export function applySystemSettings(
  settings: PublicSystemSettings,
  options: { forceLocale?: boolean } = {}
): void {
  Object.assign(AppConfig.systemInfo, {
    name: settings.siteName || AppConfig.systemInfo.name,
    shortName: settings.siteShortName,
    description: settings.siteDescription,
    logo: settings.logoUrl,
    favicon: settings.faviconUrl,
    copyright: settings.copyright,
    defaultLocale: settings.defaultLocale,
    timezone: settings.timezone,
    homePath: settings.homePath,
    registrationEnabled: settings.registrationEnabled
  })

  if (settings.faviconUrl) {
    let favicon = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    if (!favicon) {
      favicon = document.createElement('link')
      favicon.rel = 'icon'
      document.head.appendChild(favicon)
    }
    favicon.href = settings.faviconUrl
  }

  const locale = localeMap[settings.defaultLocale]
  if (locale && (options.forceLocale || !hasPersistedLanguagePreference())) {
    ;(i18n.global.locale as { value: string }).value = locale
  }
  document.title = settings.siteName || 'XiRang'
}

export async function loadPublicSystemSettings(): Promise<void> {
  try {
    const response = await fetch('/api/v1/public/system-settings', {
      credentials: 'include',
      headers: { Accept: 'application/json' }
    })
    if (!response.ok) return
    const payload = await response.json()
    if (payload?.code === 200 && payload.data) applySystemSettings(payload.data)
  } catch (error) {
    console.warn('[Bootstrap] 系统设置读取失败，使用内置默认值', error)
  }
}
