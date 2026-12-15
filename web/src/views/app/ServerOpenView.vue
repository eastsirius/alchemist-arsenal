<template>
  <AuthShell>
    <div class="server-identity">
      <div class="server-mark">{{ profile?.name.slice(0, 1).toUpperCase() || '·' }}</div>
      <div class="server-meta">
        <div class="server-name-row">
          <h1 class="server-name">{{ profile?.name || t('server.openTitle') }}</h1>
          <span class="kind-badge">{{ t('server.kindFnos') }}</span>
        </div>
        <p class="server-address mono">{{ profile?.baseUrl }}</p>
        <p v-if="profile?.remoteUrl" class="server-address remote mono">{{ profile.remoteUrl }}</p>
      </div>
    </div>

    <el-alert
      v-if="error"
      :title="error"
      type="error"
      :closable="false"
      show-icon
      style="margin-bottom: 14px"
    />

    <p class="open-hint">{{ t('server.openSubtitle') }}</p>

    <el-button type="primary" :loading="opening" class="primary-btn" @click="openLogin">
      <el-icon style="margin-right: 6px"><Link /></el-icon>
      {{ t('server.openApp') }}
    </el-button>

    <template #actions>
      <button class="auth-action" type="button" @click="manageServers">
        <el-icon><Switch /></el-icon>
        <span>{{ t('server.manage') }}</span>
      </button>
      <button class="auth-action" type="button" @click="updateOpen = true">
        <el-icon><Refresh /></el-icon>
        <span>{{ t('server.checkUpdate') }}</span>
      </button>
    </template>
  </AuthShell>

  <UpdateDialog v-model="updateOpen" />
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Link, Refresh, Switch } from '@element-plus/icons-vue'
import native from '@native'
import { errorMessage } from '@/api/client'
import AuthShell from '@/components/app/AuthShell.vue'
import UpdateDialog from '@/components/app/UpdateDialog.vue'
import { isFnOSGatewayUrl } from '@/connection/servers'
import { fnosBrowserOpen } from '@/platform/fnos-session'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'
import { useThemeStore } from '@/stores/theme'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const server = useServerStore()
const auth = useAuthStore()
const theme = useThemeStore()

const opening = ref(false)
const error = ref('')
const updateOpen = ref(false)

let pageUnsub: (() => void) | null = null
let closeUnsub: (() => void) | null = null
let finishing = false

const profile = computed(
  () => server.profiles.find((item) => item.id === String(route.params.id)) ?? null,
)

onBeforeUnmount(() => {
  cleanupListeners()
})

onMounted(async () => {
  if (!server.ready) await server.init()
  const id = String(route.params.id)
  const current = server.profiles.find((item) => item.id === id)
  if (!current) {
    await router.replace(
      server.profiles.length > 0
        ? { name: 'app-servers' }
        : { name: 'server-new' },
    )
    return
  }
  if (current.kind !== 'fnos') {
    await router.replace({ name: 'server-login', params: { id: current.id } })
    return
  }
  if (server.activeId !== current.id) {
    await server.setActive(current.id)
  } else if (!server.fnosEndpoint) {
    await server.configureActive()
  }
  const ok = await server.checkFnOSSession()
  if (ok) {
    try {
      await auth.fetchMe()
      await enterApp()
    } catch {
      /* 留在登录页 */
    }
  }
})

function cleanupListeners() {
  if (pageUnsub) {
    pageUnsub()
    pageUnsub = null
  }
  if (closeUnsub) {
    closeUnsub()
    closeUnsub = null
  }
}

async function waitForSession(attempts = 4): Promise<boolean> {
  for (let i = 0; i < attempts; i++) {
    if (await server.checkFnOSSession()) return true
    if (i < attempts - 1) {
      await new Promise((resolve) => window.setTimeout(resolve, 300))
    }
  }
  return false
}

async function closeOverlay() {
  try {
    await native.closeFnOSBrowser()
  } catch {
    /* ignore */
  }
  fnosBrowserOpen.value = false
}

async function enterApp() {
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  if (redirect.startsWith('/')) {
    await router.replace(redirect)
  } else {
    await router.replace({ name: 'workspaces' })
  }
}

async function finishLogin() {
  if (finishing) return
  finishing = true
  cleanupListeners()
  opening.value = true
  error.value = ''
  try {
    await closeOverlay()
    const ok = await waitForSession(5)
    if (!ok) {
      error.value = t('server.fnosLoginFailed')
      return
    }
    await auth.fetchMe()
    ElMessage.success(t('server.fnosLoginSuccess'))
    await enterApp()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    finishing = false
    opening.value = false
  }
}

async function openLogin() {
  const current = profile.value
  if (!current || opening.value) return
  opening.value = true
  error.value = ''
  finishing = false
  cleanupListeners()
  try {
    if (server.activeId !== current.id) {
      await server.setActive(current.id)
    } else if (!server.fnosEndpoint) {
      await server.configureActive()
    }
    const endpoint = server.fnosEndpoint
    if (!endpoint) throw new Error(t('server.unreachable'))

    pageUnsub = await native.onFnOSPageLoaded((url) => {
      if (finishing || !isFnOSGatewayUrl(url)) return
      void finishLogin()
    })
    closeUnsub = await native.onFnOSClosed(() => {
      if (finishing) return
      void (async () => {
        if (await waitForSession(2)) {
          await finishLogin()
        } else {
          cleanupListeners()
          opening.value = false
        }
      })()
    })

    await native.openFnOSBrowser({
      url: endpoint.loginUrl,
      title: current.name,
      allowSelfSigned: Boolean(current.allowSelfSigned && endpoint.lan),
      dark: theme.dark,
    })
    fnosBrowserOpen.value = true
  } catch (err) {
    cleanupListeners()
    error.value = err instanceof Error ? err.message : t('server.unreachable')
  } finally {
    opening.value = false
  }
}

function manageServers() {
  router.push({ name: 'app-servers' })
}
</script>

<style scoped>
.server-identity {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
}

.server-mark {
  display: grid;
  place-items: center;
  width: 46px;
  height: 46px;
  flex: none;
  border-radius: 13px;
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-family: var(--font-display);
  font-size: 21px;
  font-weight: 600;
}

.server-meta {
  flex: 1;
  min-width: 0;
}

.server-name-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.server-name {
  margin: 0;
  overflow: hidden;
  font-family: var(--font-display);
  font-size: 21px;
  font-weight: 600;
  line-height: 1.3;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kind-badge {
  flex: none;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-size: 10px;
  font-weight: 600;
}

.server-address {
  margin: 4px 0 0;
  overflow: hidden;
  color: var(--text-3);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.server-address.remote {
  color: var(--info);
}

.open-hint {
  margin: 0 0 16px;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.7;
}

.primary-btn {
  width: 100%;
}
</style>
