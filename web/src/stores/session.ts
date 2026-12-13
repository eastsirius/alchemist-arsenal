import { useAppStore } from './app'
import { useAuthStore } from './auth'
import { useWorkspaceStore } from './workspace'
import { clearAssetCache } from '@/platform/asset-url'

// 切换服务器或令牌失效时清理所有业务状态。
export function resetSessionStores() {
  useWorkspaceStore().$reset()
  useAuthStore().$reset()
  useAppStore().$reset()
  clearAssetCache()
}
