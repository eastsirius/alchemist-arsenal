<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">{{ t('error.title') }}</h1>
      <p class="auth-subtitle">{{ t('error.unauthorized') }}</p>
      <el-button type="primary" style="width: 100%" @click="retry">{{ t('common.retry') }}</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()

async function retry() {
  auth.loaded = false
  try {
    await app.loadPublicInfo(true)
    await auth.fetchMe()
    router.replace({ name: 'workspaces' })
  } catch {
    /* 保持错误页 */
  }
}
</script>
