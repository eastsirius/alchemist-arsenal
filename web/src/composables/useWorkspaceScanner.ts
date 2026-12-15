import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import native from '@native'
import { itemsApi } from '@/api/items'
import { containersApi } from '@/api/containers'
import { parseLabelQr } from '@/platform/printer/label-template'
import { findContainerEntry } from '@/components/containers/containerTarget'

function errorCode(error: unknown): string {
  if (error && typeof error === 'object') {
    const code = (error as { code?: unknown }).code
    if (typeof code === 'string' && code) return code
    const message = (error as { message?: unknown }).message
    if (typeof message === 'string' && message) return message
  }
  if (typeof error === 'string' && error) return error
  return 'SCAN_FAILED'
}

export function useWorkspaceScanner() {
  const { t } = useI18n()
  const route = useRoute()
  const router = useRouter()
  const scanning = ref(false)

  async function scan() {
    if (scanning.value) return
    scanning.value = true
    try {
      const result = await native.scanQr()
      const parsed = parseLabelQr(result.text || '')
      if (!parsed) {
        ElMessage.warning(t('scanner.invalid'))
        return
      }
      const workspaceId = Number(route.params.id)
      if (!Number.isFinite(workspaceId) || workspaceId <= 0) {
        ElMessage.warning(t('scanner.workspaceRequired'))
        return
      }
      if (parsed.kind === 'item') {
        try {
          await itemsApi.getItem(workspaceId, parsed.id)
        } catch {
          ElMessage.warning(t('scanner.itemNotFound'))
          return
        }
        await router.push({
          name: 'workspace-items',
          params: { id: String(workspaceId) },
          query: { item: String(parsed.id) },
        })
        return
      }
      let found = false
      try {
        const nodes = await containersApi.tree(workspaceId)
        found = Boolean(findContainerEntry(nodes, parsed.id))
      } catch {
        found = false
      }
      if (!found) {
        ElMessage.warning(t('scanner.containerNotFound'))
        return
      }
      await router.push({
        name: 'workspace-containers',
        params: { id: String(workspaceId) },
        query: { container: String(parsed.id) },
      })
    } catch (error) {
      const code = errorCode(error)
      if (code === 'SCAN_CANCELLED') return
      if (code === 'CAMERA_PERMISSION_DENIED') {
        ElMessage.warning(t('scanner.cameraDenied'))
        return
      }
      if (code === 'UNSUPPORTED') {
        ElMessage.warning(t('scanner.unsupported'))
        return
      }
      ElMessage.error(t('scanner.failed'))
    } finally {
      scanning.value = false
    }
  }

  return { scanning, scan }
}
