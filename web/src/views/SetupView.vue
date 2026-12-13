<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">{{ t('app.title') }}</h1>
      <p class="auth-subtitle">{{ t('auth.setupHint') }}</p>

      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item :label="t('common.password')">
          <el-input v-model="password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item :label="t('auth.confirmPassword')">
          <el-input v-model="confirm" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item :label="t('common.displayName')">
          <el-input v-model="displayName" :placeholder="t('auth.displayNamePlaceholder')" />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">
          {{ t('auth.setup') }}
        </el-button>
        <el-button v-if="isAppBuild" text style="width: 100%; margin-top: 12px" @click="goServers">
          {{ t('server.manage') }}
        </el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'
import { useServerStore } from '@/stores/server'
import { errorMessage, isBearerMode } from '@/api/client'
import { isAppBuild } from '@/platform/target'
import type { Me } from '@/api/types'

const { t } = useI18n()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()
const server = useServerStore()

const password = ref('')
const confirm = ref('')
const displayName = ref('')
const loading = ref(false)

function goServers() {
  router.push({ name: 'app-servers' })
}

async function submit() {
  if (password.value.length < 8) {
    ElMessage.warning(t('auth.passwordTooShort'))
    return
  }
  if (password.value !== confirm.value) {
    ElMessage.warning(t('auth.passwordMismatch'))
    return
  }
  loading.value = true
  try {
    await auth.setup(password.value, displayName.value)
    if (isBearerMode()) {
      const me = (await server.login('admin', password.value)) as Me
      auth.setSession(me)
      await auth.fetchMe()
    } else {
      await auth.fetchMe()
    }
    await app.loadPublicInfo(true)
    workspaces.loaded = false
    ElMessage.success(t('auth.setupDone'))
    router.replace({ name: 'workspaces' })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}
</script>
