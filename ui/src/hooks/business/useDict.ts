import { ref } from 'vue'
import { fetchDictionary, type DictionaryItem } from '@/api/system-manage'

const dictCache = new Map<string, DictionaryItem[]>()
const inflightRequests = new Map<string, Promise<DictionaryItem[]>>()

async function loadDictionaryItems(code: string, force = false): Promise<DictionaryItem[]> {
  if (!force && dictCache.has(code)) {
    return dictCache.get(code) || []
  }
  if (!force && inflightRequests.has(code)) {
    return inflightRequests.get(code)!
  }
  const requestPromise = fetchDictionary(code, { showErrorMessage: false })
    .then((result) => {
      const items = result.items || []
      dictCache.set(code, items)
      return items
    })
    .catch(() => [])
    .finally(() => {
      inflightRequests.delete(code)
    })
  inflightRequests.set(code, requestPromise)
  return requestPromise
}

export function invalidateDictCache(code?: string): void {
  if (code) dictCache.delete(code)
  else dictCache.clear()
}

export function useDict(code: string) {
  const items = ref<DictionaryItem[]>(dictCache.get(code) || [])
  const loading = ref(false)

  const refresh = async (force = false) => {
    loading.value = true
    try {
      items.value = await loadDictionaryItems(code, force)
    } finally {
      loading.value = false
    }
  }

  const labelOf = (value: string | number | undefined | null, fallback = '-'): string => {
    if (value === undefined || value === null || value === '') return fallback
    const match = items.value.find((item) => item.value === String(value))
    return match ? match.label : String(value)
  }

  if (!dictCache.has(code)) {
    void refresh()
  }

  return { items, loading, labelOf, refresh }
}
