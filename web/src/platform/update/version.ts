export interface UpdateAsset {
  name: string
  url: string
  size: number
}

export interface UpdateRelease {
  version: string
  tag: string
  name: string
  changelog: string
  publishedAt: string
  pageUrl: string
  apk: UpdateAsset | null
}

export interface UpdateCheckResult {
  current: string
  latest: UpdateRelease | null
  updateAvailable: boolean
  reason?: 'no-release' | 'no-apk'
}

/**
 * 统一版本格式：去掉前缀 v，保留 x.y.z[-r] 结构。
 */
export function normalizeVersion(value: string): string {
  return String(value || '')
    .trim()
    .replace(/^v/i, '')
}

/**
 * 解析 x.y.z[-r]，缺少末位编号时按 0 处理。
 */
export function parseVersion(value: string): [number, number, number, number] | null {
  const match = normalizeVersion(value).match(/^(\d+)\.(\d+)\.(\d+)(?:-(\d+))?$/)
  if (!match) return null
  return [Number(match[1]), Number(match[2]), Number(match[3]), match[4] ? Number(match[4]) : 0]
}

/**
 * 比较两个版本，返回 -1 / 0 / 1。无法解析时返回 0。
 */
export function compareVersions(a: string, b: string): number {
  const left = parseVersion(a)
  const right = parseVersion(b)
  if (!left || !right) return 0
  for (let i = 0; i < left.length; i += 1) {
    if (left[i] > right[i]) return 1
    if (left[i] < right[i]) return -1
  }
  return 0
}

/**
 * 从 GitHub Releases API 响应中解析版本、更新记录与 APK 资产。
 */
export function parseGitHubRelease(raw: unknown): UpdateRelease | null {
  if (!raw || typeof raw !== 'object') return null
  const data = raw as Record<string, unknown>
  const tag = typeof data.tag_name === 'string' ? data.tag_name.trim() : ''
  if (!tag) return null
  const version = normalizeVersion(tag)
  if (!parseVersion(version)) return null

  const assets = Array.isArray(data.assets) ? data.assets : []
  const apkAssets = assets
    .filter((item): item is Record<string, unknown> => Boolean(item) && typeof item === 'object')
    .filter((item) => {
      const name = typeof item.name === 'string' ? item.name : ''
      return name.toLowerCase().endsWith('.apk') && typeof item.browser_download_url === 'string'
    })
  const preferred =
    apkAssets.find((item) => !/debug/i.test(String(item.name))) || apkAssets[0] || null

  return {
    version,
    tag,
    name: typeof data.name === 'string' && data.name.trim() ? data.name.trim() : tag,
    changelog: typeof data.body === 'string' ? data.body : '',
    publishedAt: typeof data.published_at === 'string' ? data.published_at : '',
    pageUrl:
      typeof data.html_url === 'string' && data.html_url
        ? data.html_url
        : 'https://github.com/eastsirius/alchemist-arsenal/releases/latest',
    apk: preferred
      ? {
          name: String(preferred.name),
          url: String(preferred.browser_download_url),
          size: typeof preferred.size === 'number' ? preferred.size : 0,
        }
      : null,
  }
}
