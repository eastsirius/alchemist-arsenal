<template>
  <div class="page server-page">
    <header class="server-head">
      <div>
        <div class="eyebrow">SERVERS</div>
        <h1 class="page-title">{{ t('server.title') }}</h1>
        <p class="page-subtitle">{{ t('server.subtitle') }}</p>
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
            {{ profile.kind === 'fnos' ? t('server.open') : t('server.connect') }}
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
import { Moon, Plus, Sunny } from '@element-plus/icons-vue'
import native from '@native'
import { useServerStore } from '@/stores/server'
import { useThemeStore } from '@/stores/theme'
import { detectServer, fnosLoginUrl, launchUrl, type ServerProfile } from '@/connection/servers'
import { fnosBrowserOpen } from '@/platform/fnos-session'

const { t } = useI18n()
const router = useRouter()
const server = useServerStore()
const theme = useThemeStore()

const busyId = ref('')
const testingId = ref('')

onMounted(async () => {
  if (!server.ready) await server.init()
})

async function preferredFnOSUrl(profile: ServerProfile): Promise<{ url: string; lan: boolean }> {
  // 飞牛网关要求先建立 NAS 登录会话；直接打开应用路径会返回 invalid token。
  const lanLoginUrl = fnosLoginUrl(profile.baseUrl)
  if (!profile.remoteUrl) return { url: lanLoginUrl, lan: true }
  try {
    const result = await native.probe(launchUrl(profile), 3000)
    if (result.status >= 200 && result.status < 400) {
      return { url: lanLoginUrl, lan: true }
    }
    if (result.status === 401 || result.status === 403) {
      return { url: lanLoginUrl, lan: true }
    }
  } catch (error) {
    if (profile.allowSelfSigned && /certificate|ssl/i.test(String(error))) {
      return { url: lanLoginUrl, lan: true }
    }
    /* 局域网不可达，使用远程地址 */
  }
  return { url: fnosLoginUrl(profile.remoteUrl), lan: false }
}

async function connect(profile: ServerProfile) {
  busyId.value = profile.id
  try {
    await server.setActive(profile.id)
    if (profile.kind === 'fnos') {
      const target = await preferredFnOSUrl(profile)
      await native.openFnOSBrowser({
        url: target.url,
        title: profile.name,
        allowSelfSigned: Boolean(profile.allowSelfSigned && target.lan),
        dark: theme.dark,
      })
      fnosBrowserOpen.value = true
      ElMessage.success(t('server.opened'))
      return
    }
    if (server.token) {
      await router.push({ name: 'workspaces' })
    } else {
      await router.push({ name: 'server-login', params: { id: profile.id } })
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
    const result = await detectServer(profile.baseUrl, profile.remoteUrl)
    if (result.ok) {
      const kind = result.kind === 'fnos' ? t('server.kindFnos') : t('server.kindStandalone')
      ElMessage.success(t('server.detected', { kind }))
      if (result.kind && result.kind !== profile.kind) {
        await server.updateServer(profile.id, { kind: result.kind })
      }
    } else {
      ElMessage.error(result.message || t('server.unreachable'))
    }
  } finally {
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
    try {
      await native.clearCookies(launchUrl(profile))
      if (profile.remoteUrl) await native.clearCookies(launchUrl(profile, true))
    } catch {
      /* ignore */
    }
  }
  await server.removeServer(profile.id)
  ElMessage.success(t('server.deleted'))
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

  .server-grid {
    grid-template-columns: 1fr;
  }
}
</style>
