<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">{{ t('app.title') }}</h1>
      <p class="auth-subtitle">{{ t('auth.loginHint') }}</p>

      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item :label="t('common.username')">
          <el-input v-model="username" :placeholder="t('auth.usernamePlaceholder')" autocomplete="username" />
        </el-form-item>
        <el-form-item :label="t('common.password')">
          <el-input
            v-model="password"
            type="password"
            show-password
            :placeholder="t('auth.passwordPlaceholder')"
            autocomplete="current-password"
          />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">
          {{ t('auth.login') }}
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
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'
import { errorMessage } from '@/api/client'

const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function submit() {
  if (!username.value.trim() || !password.value) {
    ElMessage.warning(t('auth.credentialsRequired'))
    return
  }
  loading.value = true
  try {
    await auth.login(username.value.trim(), password.value)
    workspaces.loaded = false
    router.replace({ name: 'workspaces' })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}
</script>
