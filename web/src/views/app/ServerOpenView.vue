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

    <p class="open-hint">{{ t('server.openSubtitle') }}</p>

    <el-button type="primary" :loading="opening" class="primary-btn" @click="openApp">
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
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Link, Refresh, Switch } from '@element-plus/icons-vue'
import native from '@native'
import AuthShell from '@/components/app/AuthShell.vue'
import UpdateDialog from '@/components/app/UpdateDialog.vue'
import { preferredFnOSLoginUrl } from '@/connection/servers'
import { fnosBrowserOpen } from '@/platform/fnos-session'
import { useServerStore } from '@/stores/server'
import { useThemeStore } from '@/stores/theme'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const server = useServerStore()
const theme = useThemeStore()

const opening = ref(false)
const updateOpen = ref(false)

const profile = computed(
  () => server.profiles.find((item) => item.id === String(route.params.id)) ?? null,
)

onMounted(async () => {
  if (!server.ready) await server.init()
  const id = String(route.params.id)
  const current = server.profiles.find((item) => item.id === id)
  if (!current) {
    await router.replace(
      server.profiles.length > 0 ? { name: 'app-servers' } : { name: 'server-new' },
    )
    return
  }
  if (current.kind !== 'fnos') {
    await router.replace({ name: 'server-login', params: { id: current.id } })
  }
})

async function openApp() {
  const current = profile.value
  if (!current) return
  opening.value = true
  try {
    await server.setActive(current.id)
    const target = await preferredFnOSLoginUrl(current)
    await native.openFnOSBrowser({
      url: target.url,
      title: current.name,
      allowSelfSigned: Boolean(current.allowSelfSigned && target.lan),
      dark: theme.dark,
    })
    fnosBrowserOpen.value = true
    ElMessage.success(t('server.opened'))
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.unreachable'))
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
