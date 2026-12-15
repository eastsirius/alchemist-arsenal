<template>
  <AuthShell>
    <div class="server-identity">
      <div class="server-mark">{{ profile?.name.slice(0, 1).toUpperCase() || '·' }}</div>
      <div class="server-meta">
        <h1 class="server-name">{{ profile?.name || t('server.loginTitle') }}</h1>
        <p class="server-address mono">{{ profile?.baseUrl }}</p>
      </div>
    </div>

    <el-alert
      v-if="error"
      :title="error"
      type="error"
      :closable="false"
      show-icon
      style="margin-bottom: 16px"
    />

    <el-form label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('server.username')">
        <el-input v-model="username" autocomplete="username" placeholder="admin" />
      </el-form-item>
      <el-form-item :label="t('server.password')">
        <el-input
          v-model="password"
          type="password"
          show-password
          autocomplete="current-password"
          @keyup.enter="submit"
        />
      </el-form-item>
      <el-button type="primary" native-type="submit" :loading="loading" class="primary-btn">
        {{ t('server.login') }}
      </el-button>
    </el-form>

    <template #actions>
      <button class="auth-action" type="button" @click="switchServer">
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
import { useI18n } from 'vue-i18n'
import { Refresh, Switch } from '@element-plus/icons-vue'
import type { Me } from '@/api/types'
import { errorMessage } from '@/api/client'
import AuthShell from '@/components/app/AuthShell.vue'
import UpdateDialog from '@/components/app/UpdateDialog.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const server = useServerStore()

const username = ref('admin')
const password = ref('')
const loading = ref(false)
const error = ref('')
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
      server.profiles.length > 0
        ? { name: 'app-servers' }
        : { name: 'server-new' },
    )
    return
  }
  if (current.kind === 'fnos') {
    await router.replace({ name: 'server-open', params: { id: current.id }, query: route.query })
    return
  }
  if (server.token) {
    await router.replace({ name: 'workspaces' })
    return
  }
  if (current.usernameHint) username.value = current.usernameHint
  try {
    await server.setActive(id)
    await app.loadPublicInfo(true)
    if (app.setupRequired) {
      await router.replace({ name: 'setup' })
    }
  } catch {
    /* 登录时再给出错误 */
  }
})

async function submit() {
  if (!username.value.trim() || !password.value) {
    error.value = t('auth.credentialsRequired')
    return
  }
  loading.value = true
  error.value = ''
  try {
    const id = String(route.params.id)
    await server.setActive(id)
    const me = (await server.login(username.value.trim(), password.value)) as Me
    auth.setSession(me)
    await auth.fetchMe()
    await app.loadPublicInfo(true)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    if (redirect && redirect.startsWith('/')) {
      await router.replace(redirect)
    } else {
      await router.replace({ name: 'workspaces' })
    }
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

function switchServer() {
  router.push({ name: 'app-servers' })
}
</script>

<style scoped>
.server-identity {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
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

.server-address {
  margin: 4px 0 0;
  overflow: hidden;
  color: var(--text-3);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.primary-btn {
  width: 100%;
  margin-top: 4px;
}
</style>
