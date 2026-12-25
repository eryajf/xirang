const defaultDateFormatter = new Intl.DateTimeFormat('zh-CN', {
  dateStyle: 'medium',
  timeStyle: 'medium'
})

export function formatDateTime(value?: string | null, fallback = '-'): string {
  if (!value) return fallback
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? fallback : defaultDateFormatter.format(date)
}
