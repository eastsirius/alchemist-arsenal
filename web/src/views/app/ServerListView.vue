<template>
  <div class="page server-page">
    <header class="server-head">
      <div class="server-head-main">
        <button
          v-if="server.profiles.length > 0"
          class="icon-btn head-back"
          type="button"
          :aria-label="t('common.back')"
          @click="goBack"
        >
          <el-icon><ArrowLeft /></el-icon>
        </button>
        <div>
          <div class="eyebrow">SERVERS</div>
          <h1 class="page-title">{{ t('server.title') }}</h1>
          <p class="page-subtitle">{{ t('server.manageSubtitle') }}</p>
        </div>
      </div>
      <div class="server-head-actions">
        <button class="icon-btn" type="button" :aria-label="t('nav.theme')" @click="theme.toggle()">
          <el-icon><Moon v-if="theme.dark" /><Sunny v-else /></el-icon>
        </button>
        <el-button type="primary" @click="router.push({ name: 'server-new' })">
          <el-icon style="margin-right: 4px"><Plus /></el-icon>
          {{ t('server.add') }}
        </el-button>
      </div>
    </header>

    <div v-if="server.profiles.length === 0" class="empty-panel">
      <div class="empty-mark">◇</div>
      <h2>{{ t('server.empty') }}</h2>
      <p>{{ t('server.emptyHint') }}</p>
      <el-button type="primary" @click="router.push({ name: 'server-new' })">
        {{ t('server.add') }}
      </el-button>
    </div>

    <div v-else class="server-grid">
      <article
        v-for="profile in server.profiles"
        :key="profile.id"
        class="server-card"
        :class="{ active: profile.id === server.activeId }"
      >
        <div class="server-card-top">
          <div class="server-mark">{{ profile.name.slice(0, 1).toUpperCase() }}</div>
          <div class="server-info">
            <h3>
              {{ profile.name }}
              <span v-if="profile.id === server.activeId" class="active-badge">{{ t('server.active') }}</span>
            </h3>
            <p class="mono">{{ profile.baseUrl }}</p>
            <p v-if="profile.remoteUrl" class="mono remote">{{ profile.remoteUrl }}</p>
          </div>
          <el-tag size="small" effect="plain" :type="profile.kind === 'fnos' ? 'warning' : 'success'">
            {{ profile.kind === 'fnos' ? t('server.kindFnos') : t('server.kindStandalone') }}
          </el-tag>
        </div>

        <div class="server-card-actions">
          <el-button
            type="primary"
            size="small"
            :loading="busyId === profile.id"
            @click="connect(profile)"
          >
            {{ connectLabel(profile) }}
          </el-button>
          <el-button size="small" @click="edit(profile)">{{ t('common.edit') }}</el-button>
          <el-button text size="small" :loading="testingId === profile.id" @click="test(profile)">
            {{ t('server.test') }}
          </el-button>
          <el-button text type="danger" size="small" @click="remove(profile)">
            {{ t('common.delete') }}
          </el-button>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Moon, Plus, Sunny } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'
import { useThemeStore } from '@/stores/theme'
import {
  clearFnOSCookies,
  httpsHost,
  probeStandard,
  profileRemoteBase,
  testFnOSConnection,
  type ServerProfile,
} from '@/connection/servers'

const { t } = useI18n()
const router = useRouter()
const server = useServerStore()
const auth = useAuthStore()
const theme = useThemeStore()

const busyId = ref('')
const testingId = ref('')

onMounted(async () => {
  if (!server.ready) await server.init()
  if (server.profiles.length === 0) {
    await router.replace({ name: 'server-new' })
  }
})

function connectLabel(profile: ServerProfile) {
  if (profile.id !== server.activeId) return t('server.setActive')
  return profile.kind === 'fnos' ? t('server.open') : t('server.connect')
}

async function goBack() {
  if (server.profiles.length === 0) {
    await router.replace({ name: 'server-new' })
    return
  }
  const active = server.activeServer
  if (!active) {
    await router.replace({ name: 'app-servers' })
    return
  }
  if (active.kind === 'fnos') {
    await enterFnOS(active)
    return
  }
  if (server.token) {
    await router.replace({ name: 'workspaces' })
    return
  }
  await router.replace({ name: 'server-login', params: { id: active.id } })
}

async function enterFnOS(profile: ServerProfile) {
  const ok = await server.checkFnOSSession()
  if (ok) {
    try {
      await auth.fetchMe()
      await router.replace({ name: 'workspaces' })
      return
    } catch {
      /* 会话校验失败，进入登录页 */
    }
  }
  await router.replace({ name: 'server-open', params: { id: profile.id } })
}

async function connect(profile: ServerProfile) {
  busyId.value = profile.id
  try {
    await server.setActive(profile.id)
    if (profile.kind === 'fnos') {
      await enterFnOS(profile)
      return
    }
    if (server.token) {
      await router.replace({ name: 'workspaces' })
    } else {
      await router.replace({ name: 'server-login', params: { id: profile.id } })
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.unreachable'))
  } finally {
    busyId.value = ''
  }
}

async function test(profile: ServerProfile) {
  testingId.value = profile.id
  try {
    const testHost = httpsHost(profile.baseUrl) || null
    await server.setTemporaryTrustedHost(
      profile.allowSelfSigned ? testHost : null,
      testHost,
    )
    if (profile.kind === 'fnos') {
      const result = await testFnOSConnection({
        baseUrl: profile.baseUrl,
        remoteUrl: profileRemoteBase(profile),
        allowSelfSigned: profile.allowSelfSigned,
      })
      if (result.ok) {
        ElMessage.success(
          result.directOk ? t('server.fnosDirectOk') : t('server.fnosRemoteOk'),
        )
      } else {
        ElMessage.error(result.remoteMessage || result.directMessage || t('server.unreachable'))
      }
      return
    }
    const result = await probeStandard(profile.baseUrl)
    if (result.ok && result.kind === 'fnos') {
      ElMessage.error(t('server.kindMismatchFnos'))
      return
    }
    if (result.ok) {
      ElMessage.success(
        t('server.detected', { kind: t('server.kindStandalone') }),
      )
    } else {
      ElMessage.error(result.message || t('server.unreachable'))
    }
  } finally {
    await server.clearTemporaryTrustedHost()
    testingId.value = ''
  }
}

function edit(profile: ServerProfile) {
  router.push({ name: 'server-edit', params: { id: profile.id } })
}

async function remove(profile: ServerProfile) {
  try {
    await ElMessageBox.confirm(t('server.deleteConfirm'), profile.name, {
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
      type: 'warning',
    })
  } catch {
    return
  }
  if (profile.kind === 'fnos') {
    await clearFnOSCookies(profile)
  }
  await server.removeServer(profile.id)
  ElMessage.success(t('server.deleted'))
  if (server.profiles.length === 0) {
    await router.replace({ name: 'server-new' })
  }
}
</script>

<style scoped>
.server-page {
  max-width: 980px;
}

.server-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
}

.server-head-main {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.head-back {
  margin-top: 4px;
}

.server-head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.eyebrow {
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
  color: var(--brass);
}

.empty-panel {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 48px 20px;
  border: 1px dashed var(--border-strong);
  border-radius: 16px;
  background: var(--surface);
  text-align: center;
}

.empty-mark {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  margin-bottom: 4px;
  border-radius: 13px;
  background: var(--brass-soft);
  color: var(--brass);
  font-size: 22px;
}

.empty-panel h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 600;
}

.empty-panel p {
  max-width: 32em;
  margin: 0 0 8px;
  color: var(--text-3);
  font-size: 12px;
}

.server-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
  gap: 14px;
}

.server-card {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  box-shadow: var(--shadow-1);
}

.server-card.active {
  border-color: color-mix(in srgb, var(--brass) 55%, var(--border));
  box-shadow: 0 0 0 1px var(--brass-tint), var(--shadow-1);
}

.server-card-top {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.server-mark {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  flex: none;
  border-radius: 11px;
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 600;
}

.server-info {
  flex: 1;
  min-width: 0;
}

.server-info h3 {
  display: flex;
  align-items: center;
  gap: 7px;
  margin: 0;
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
}

.server-info p {
  margin: 3px 0 0;
  overflow: hidden;
  color: var(--text-3);
  font-size: 10.5px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.server-info p.remote {
  color: var(--info);
}

.active-badge {
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-family: var(--font-body);
  font-size: 9.5px;
  font-weight: 600;
}

.server-card-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

@media (max-width: 640px) {
  .server-head {
    align-items: flex-start;
    flex-direction: column;
  }

  .server-head-actions {
    width: 100%;
    justify-content: flex-end;
  }

  .server-grid {
    grid-template-columns: 1fr;
  }
}
</style>
