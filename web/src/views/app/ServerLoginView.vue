<template>
  <div class="auth-page">
    <div class="auth-card server-login-card">
      <div class="login-head">
        <button class="icon-btn" type="button" :aria-label="t('common.back')" @click="switchServer">
          <el-icon><ArrowLeft /></el-icon>
        </button>
        <button class="icon-btn" type="button" :aria-label="t('nav.theme')" @click="theme.toggle()">
          <el-icon><Moon v-if="theme.dark" /><Sunny v-else /></el-icon>
        </button>
      </div>

      <div class="server-identity">
        <div class="server-mark">{{ profile?.name.slice(0, 1).toUpperCase() || '·' }}</div>
        <div>
          <h1 class="auth-title">{{ profile?.name || t('server.loginTitle') }}</h1>
          <p class="auth-subtitle mono">{{ profile?.baseUrl }}</p>
        </div>
      </div>

      <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon style="margin-bottom: 16px" />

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
        <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">
          {{ t('server.login') }}
        </el-button>
      </el-form>

      <button class="switch-server" type="button" @click="switchServer">
        {{ t('server.switchServer') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Moon, Sunny } from '@element-plus/icons-vue'
import type { Me } from '@/api/types'
import { errorMessage } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'
import { useThemeStore } from '@/stores/theme'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const server = useServerStore()
const theme = useThemeStore()

const username = ref('admin')
const password = ref('')
const loading = ref(false)
const error = ref('')

const profile = computed(
  () => server.profiles.find((item) => item.id === String(route.params.id)) ?? null,
)

onMounted(async () => {
  if (!server.ready) await server.init()
  const id = String(route.params.id)
  const current = server.profiles.find((item) => item.id === id)
  if (!current) {
    await router.replace({ name: 'app-servers' })
    return
  }
  if (current.kind === 'fnos') {
    await router.replace({ name: 'app-servers' })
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
  router.replace({ name: 'app-servers' })
}
</script>

<style scoped>
.server-login-card {
  max-width: 440px;
}

.login-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: -6px -6px 12px;
}

.server-identity {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 22px;
}

.server-mark {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  flex: none;
  border-radius: 13px;
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 600;
}

.server-identity .auth-title {
  font-size: 22px;
}

.server-identity .auth-subtitle {
  margin: 4px 0 0;
  font-size: 10.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.switch-server {
  display: block;
  width: 100%;
  margin-top: 18px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-3);
  font-size: 11px;
  cursor: pointer;
}

.switch-server:hover {
  color: var(--brass);
}
</style>
