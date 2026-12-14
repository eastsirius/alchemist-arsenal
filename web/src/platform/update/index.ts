import native from '@native'
import {
  compareVersions,
  parseGitHubRelease,
  type UpdateCheckResult,
  type UpdateRelease,
} from './version'

export * from './version'

const UPDATE_API_URL =
  import.meta.env.VITE_UPDATE_API_URL ||
  'https://api.github.com/repos/eastsirius/alchemist-arsenal/releases/latest'

export async function fetchLatestRelease(): Promise<UpdateRelease | null> {
  const result = await native.probe(UPDATE_API_URL, 15000)
  if (result.status === 404) {
    return null
  }
  if (result.status < 200 || result.status >= 300) {
    throw new Error(`更新检查失败（HTTP ${result.status}）`)
  }
  let data: unknown
  try {
    data = JSON.parse(result.body)
  } catch {
    throw new Error('更新信息解析失败')
  }
  const release = parseGitHubRelease(data)
  if (!release) {
    throw new Error('未找到有效的版本信息')
  }
  return release
}

export async function checkForUpdate(current: string): Promise<UpdateCheckResult> {
  const latest = await fetchLatestRelease()
  if (!latest) {
    return { current, latest: null, updateAvailable: false, reason: 'no-release' }
  }
  return {
    current,
    latest,
    updateAvailable: compareVersions(latest.version, current) > 0,
    reason: latest.apk ? undefined : 'no-apk',
  }
}
