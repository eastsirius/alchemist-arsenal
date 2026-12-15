import { ref, toValue, watch, type MaybeRefOrGetter, type Ref } from 'vue'
import api, { needsAuthenticatedAssetFetch } from '@/api/client'

interface CacheEntry {
  url?: string
  pending?: Promise<string>
}

const cache = new Map<string, CacheEntry>()

async function fetchObjectUrl(raw: string): Promise<string> {
  const response = await api.get<Blob>(raw, { responseType: 'blob' })
  return URL.createObjectURL(response.data)
}

export async function resolveAssetUrl(raw: string): Promise<string> {
  if (!raw) return ''
  if (!needsAuthenticatedAssetFetch()) return raw

  const cached = cache.get(raw)
  if (cached?.url) return cached.url
  if (cached?.pending) return cached.pending

  const pending = fetchObjectUrl(raw)
    .then((url) => {
      cache.set(raw, { url })
      return url
    })
    .catch((error) => {
      cache.delete(raw)
      throw error
    })
  cache.set(raw, { pending })
  return pending
}

export function useAssetUrl(source: MaybeRefOrGetter<string | undefined | null>): Ref<string> {
  const result = ref('')
  let generation = 0

  watch(
    () => toValue(source),
    async (raw) => {
      const current = ++generation
      if (!raw) {
        result.value = ''
        return
      }
      if (!needsAuthenticatedAssetFetch()) {
        result.value = raw
        return
      }
      const cached = cache.get(raw)
      if (cached?.url) {
        result.value = cached.url
        return
      }
      result.value = ''
      try {
        const url = await resolveAssetUrl(raw)
        if (current === generation) result.value = url
      } catch {
        if (current === generation) result.value = ''
      }
    },
    { immediate: true },
  )

  return result
}

export function clearAssetCache() {
  for (const entry of cache.values()) {
    if (entry.url) URL.revokeObjectURL(entry.url)
  }
  cache.clear()
}
