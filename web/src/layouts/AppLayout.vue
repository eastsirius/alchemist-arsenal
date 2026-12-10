<template>
  <div class="app-layout">
    <header class="layout-header">
      <router-link class="brand" :to="{ name: 'workspaces' }">
        <span class="brand-mark">A</span>
        <span class="brand-title">{{ t('app.title') }}</span>
      </router-link>

      <div v-if="auth.loaded" class="desktop-only" style="min-width: 200px">
        <el-select
          :model-value="currentWorkspaceId"
          :placeholder="t('nav.switchWorkspace')"
          clearable
          filterable
          style="width: 200px"
          @change="onWorkspaceChange"
        >
          <el-option v-for="ws in workspaces.list" :key="ws.id" :label="ws.name" :value="ws.id" />
        </el-select>
      </div>

      <div class="header-spacer" />

      <div class="header-actions">
        <el-button class="desktop-only" text @click="router.push({ name: 'system' })">
          {{ t('nav.system') }}
        </el-button>

        <el-dropdown v-if="auth.loaded" trigger="click" @command="onCommand">
          <span class="user-chip">
            <el-avatar :size="28">{{ initial }}</el-avatar>
            <span class="desktop-only">{{ auth.user?.display_name || auth.user?.username }}</span>
            <el-icon><arrow-down /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="workspaces">{{ t('nav.workspaces') }}</el-dropdown-item>
              <el-dropdown-item command="system">{{ t('nav.system') }}</el-dropdown-item>
              <el-dropdown-item v-if="app.mode === 'standalone'" command="logout">
                {{ t('nav.logout') }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <main>
      <router-view :key="route.fullPath" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()

const currentWorkspaceId = computed(() => {
  const id = Number(route.params.id)
  return Number.isFinite(id) && id > 0 ? id : undefined
})

const initial = computed(() => {
  const name = auth.user?.display_name || auth.user?.username || '?'
  return name.slice(0, 1).toUpperCase()
})

onMounted(async () => {
  if (!auth.loaded) {
    try {
      await auth.fetchMe()
    } catch {
      return
    }
  }
  try {
    const list = await workspaces.load()
    if (list.length > 0 && !currentWorkspaceId.value) {
      const remembered = workspaces.lastWorkspaceId
      const target = list.find((item) => item.id === remembered) ?? list[0]
      workspaces.remember(target.id)
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('error.loadFailed'))
  }
})

function onWorkspaceChange(value: number | undefined) {
  if (!value) {
    router.push({ name: 'workspaces' })
    return
  }
  workspaces.remember(value)
  router.push({ name: 'workspace', params: { id: String(value) } })
}

async function onCommand(command: string) {
  if (command === 'workspaces') {
    router.push({ name: 'workspaces' })
    return
  }
  if (command === 'system') {
    router.push({ name: 'system' })
    return
  }
  if (command === 'logout') {
    await auth.logout()
    ElMessage.success(t('auth.loggedOut'))
    router.replace({ name: 'login' })
  }
}
</script>

<style scoped>
.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px;
  border-radius: 10px;
  cursor: pointer;
  color: var(--arsenal-text);
  outline: none;
}

.user-chip:hover {
  background: rgba(138, 109, 59, 0.08);
}
</style>
