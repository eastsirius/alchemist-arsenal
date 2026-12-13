<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">404</h1>
      <p class="auth-subtitle">{{ t('error.notFound') }}</p>
      <el-button type="primary" style="width: 100%" @click="router.replace({ name: 'workspaces' })">
        {{ t('nav.backToWorkspace') }}
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const router = useRouter()
</script>
