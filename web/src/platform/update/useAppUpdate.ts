import { computed, onUnmounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import native from '@native'
import { errorMessage } from '@/api/client'
import { checkForUpdate, type UpdateCheckResult } from './index'

export function useAppUpdate() {
  const { t } = useI18n()

  const currentVersion = ref('')
  const checking = ref(false)
  const error = ref('')
  const result = ref<UpdateCheckResult | null>(null)
  const downloading = ref(false)
  const downloadPercent = ref(0)

  let disposeProgress: (() => void) | null = null
  let progressListener: Promise<void> | null = null
  let disposed = false

  const latestRelease = computed(() => result.value?.latest ?? null)
  const updateAvailable = computed(() => result.value?.updateAvailable ?? false)

  async function ensureCurrentVersion() {
    if (currentVersion.value) return
    try {
      const info = await native.appVersion()
      currentVersion.value = info.version
    } catch {
      /* 保持为空，由界面兜底显示 */
    }
  }

  async function ensureProgressListener() {
    if (disposeProgress) return
    if (!progressListener) {
      progressListener = native
        .onApkDownloadProgress((percent) => {
          downloadPercent.value = percent
        })
        .then((dispose) => {
          progressListener = null
          if (disposed) {
            dispose()
            return
          }
          disposeProgress = dispose
        })
        .catch(() => {
          progressListener = null
        })
    }
    await progressListener
  }

  async function loadUpdateInfo() {
    checking.value = true
    error.value = ''
    try {
      await ensureCurrentVersion()
      result.value = await checkForUpdate(currentVersion.value || '0.0.0')
    } catch (err) {
      result.value = null
      error.value = `${t('system.updateCheckFailed')}：${errorMessage(err)}`
    } finally {
      checking.value = false
    }
  }

  async function upgrade() {
    const release = latestRelease.value
    if (!release?.apk) {
      ElMessage.warning(t('system.noApk'))
      return
    }
    try {
      const allowed = await native.canInstallPackages()
      if (!allowed) {
        await ElMessageBox.confirm(t('system.installPermissionHint'), t('system.installPermissionTitle'), {
          confirmButtonText: t('system.goSettings'),
          cancelButtonText: t('common.cancel'),
          type: 'warning',
        })
        await native.openInstallSettings()
        return
      }
    } catch {
      return
    }

    downloading.value = true
    downloadPercent.value = 0
    try {
      await ensureProgressListener()
      await native.downloadAndInstallApk({
        url: release.apk.url,
        fileName: release.apk.name || `alchemist-arsenal-${release.version}.apk`,
      })
      ElMessage.success(t('system.installStarted'))
    } catch (err) {
      ElMessage.error(errorMessage(err))
    } finally {
      downloading.value = false
    }
  }

  function openReleasePage() {
    const url =
      latestRelease.value?.pageUrl ||
      'https://github.com/eastsirius/alchemist-arsenal/releases/latest'
    window.open(url, '_blank', 'noopener,noreferrer')
  }

  onUnmounted(() => {
    disposed = true
    disposeProgress?.()
    disposeProgress = null
    progressListener = null
  })

  return {
    currentVersion,
    checking,
    error,
    result,
    latestRelease,
    updateAvailable,
    downloading,
    downloadPercent,
    ensureCurrentVersion,
    loadUpdateInfo,
    upgrade,
    openReleasePage,
  }
}
