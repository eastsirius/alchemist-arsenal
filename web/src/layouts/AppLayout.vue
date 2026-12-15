<template>
  <!-- 桌面 -->
  <div v-if="!isMobile" class="shell">
    <aside class="shell-sidebar">
      <router-link class="shell-brand" :to="homeTarget">
        <span class="brand-mark">
          <svg viewBox="0 0 32 32" aria-hidden="true">
            <path d="M16 5l7 11-7 11-7-11z" fill="currentColor"></path>
            <circle cx="16" cy="16" r="2.4" fill="var(--brass)"></circle>
          </svg>
        </span>
        <span>
          <b>{{ t('app.title') }}</b>
          <span>v{{ app.version || '0.2.1-1' }}</span>
        </span>
      </router-link>

      <el-popover
        v-model:visible="wsMenuVisible"
        trigger="click"
        placement="bottom-start"
        :width="236"
        popper-class="workspace-popover"
      >
        <template #reference>
          <button class="workspace-trigger" type="button">
            <span>{{ currentWorkspace?.name || t('nav.switchWorkspace') }}</span>
            <el-icon><ArrowDown /></el-icon>
          </button>
        </template>
        <div class="ws-menu">
          <button
            v-for="ws in workspaces.list"
            :key="ws.id"
            class="ws-option"
            :class="{ active: ws.id === currentWorkspaceId }"
            type="button"
            @click="switchWorkspace(ws.id)"
          >
            <span>{{ ws.name }}</span>
            <el-icon v-if="ws.id === currentWorkspaceId"><Check /></el-icon>
          </button>
          <div v-if="workspaces.list.length === 0" class="ws-empty">{{ t('workspace.empty') }}</div>
          <button class="ws-option ws-create" type="button" @click="openCreate">
            <el-icon><Plus /></el-icon>
            <span>{{ t('workspace.create') }}</span>
          </button>
        </div>
      </el-popover>

      <nav class="shell-nav">
        <template v-if="inWorkspace">
          <router-link
            :to="{ name: 'workspace', params: { id } }"
            :class="{ active: route.name === 'workspace' }"
          >
            <el-icon><Grid /></el-icon>
            {{ t('nav.overview') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-items', params: { id } }"
            :class="{ active: String(route.name).startsWith('workspace-items') }"
          >
            <el-icon><Box /></el-icon>
            {{ t('nav.items') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-tags', params: { id } }"
            :class="{ active: route.name === 'workspace-tags' }"
          >
            <el-icon><PriceTag /></el-icon>
            {{ t('nav.tags') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-containers', params: { id } }"
            :class="{ active: route.name === 'workspace-containers' }"
          >
            <el-icon><FolderOpened /></el-icon>
            {{ t('nav.containers') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-label-templates', params: { id } }"
            :class="{ active: String(route.name).startsWith('workspace-label-template') }"
          >
            <el-icon><Postcard /></el-icon>
            {{ t('nav.labelTemplates') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-members', params: { id } }"
            :class="{ active: route.name === 'workspace-members' }"
          >
            <el-icon><User /></el-icon>
            {{ t('nav.members') }}
          </router-link>
          <router-link
            :to="{ name: 'workspace-settings', params: { id } }"
            :class="{ active: route.name === 'workspace-settings' }"
          >
            <el-icon><Setting /></el-icon>
            {{ t('nav.settings') }}
          </router-link>
        </template>
      </nav>

      <div class="shell-side-foot">
        <span class="avatar">{{ initial }}</span>
        <div style="min-width: 0">
          <b>{{ auth.user?.display_name || auth.user?.username }}</b>
          <span>{{ roleLabel }}</span>
        </div>
      </div>
    </aside>

    <div class="shell-main">
      <header class="shell-topbar">
        <div class="shell-crumbs">
          <span v-if="currentWorkspace">{{ currentWorkspace.name }}</span>
          <span v-if="currentWorkspace">/</span>
          <b>{{ pageTitle }}</b>
        </div>
        <div class="shell-top-actions">
          <el-tooltip v-if="isApp && inWorkspace" :content="t('scanner.action')" placement="bottom">
            <button
              class="icon-btn"
              type="button"
              :aria-label="t('scanner.action')"
              :disabled="scanningQr"
              @click="scanWorkspaceQr"
            >
              <el-icon><Camera /></el-icon>
            </button>
          </el-tooltip>
          <button v-if="isApp" class="server-chip" type="button" @click="openServers">
            <span class="server-dot"></span>
            {{ server.activeServer?.name || t('nav.servers') }}
          </button>
          <el-tooltip :content="themeTooltip" placement="bottom">
            <button class="icon-btn" type="button" :aria-label="themeTooltip" @click="theme.cycle()">
              <el-icon>
                <Monitor v-if="theme.mode === 'system'" />
                <Moon v-else-if="theme.mode === 'dark'" />
                <Sunny v-else />
              </el-icon>
            </button>
          </el-tooltip>
          <el-dropdown trigger="click" @command="onCommand">
            <button class="shell-user" type="button">
              <span class="avatar" style="width: 26px; height: 26px">{{ initial }}</span>
              <span class="desktop-only">{{ auth.user?.display_name || auth.user?.username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="system">{{ t('nav.system') }}</el-dropdown-item>
                <el-dropdown-item command="servers" v-if="isApp">{{ t('nav.servers') }}</el-dropdown-item>
                <el-dropdown-item v-if="!isApp && app.appDownloadUrl" command="download" divided>
                  {{ t('nav.downloadApp') }}
                </el-dropdown-item>
                <el-dropdown-item command="about">{{ t('nav.about') }}</el-dropdown-item>
                <el-dropdown-item v-if="canLogout" command="logout" divided>{{ t('nav.logout') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="shell-content">
        <router-view :key="route.fullPath" />
      </main>
    </div>
  </div>

  <!-- 手机 / 飞牛内嵌 -->
  <div v-else class="mobile-shell">
    <header class="mobile-topbar">
      <button v-if="canGoBack" class="icon-btn" type="button" :aria-label="t('common.back')" @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
      </button>
      <h1>{{ pageTitle }}</h1>
      <button
        v-if="isApp && inWorkspace"
        class="icon-btn"
        type="button"
        :aria-label="t('scanner.action')"
        :disabled="scanningQr"
        @click="scanWorkspaceQr"
      >
        <el-icon><Camera /></el-icon>
      </button>
      <button class="icon-btn" type="button" :aria-label="t('nav.more')" @click="drawerOpen = true">
        <el-icon><Menu /></el-icon>
      </button>
    </header>

    <main class="mobile-content">
      <router-view :key="route.fullPath" />
    </main>

    <nav v-if="inWorkspace" class="mobile-tabbar" aria-label="主导航">
      <router-link
        class="mobile-tab"
        :class="{ active: route.name === 'workspace' }"
        :to="{ name: 'workspace', params: { id } }"
      >
        <el-icon><Grid /></el-icon>
        <span>{{ t('nav.overview') }}</span>
      </router-link>
      <router-link
        class="mobile-tab"
        :class="{ active: route.name === 'workspace-items' }"
        :to="{ name: 'workspace-items', params: { id } }"
      >
        <el-icon><Box /></el-icon>
        <span>{{ t('nav.items') }}</span>
      </router-link>
      <router-link
        class="mobile-tab"
        :class="{ active: route.name === 'workspace-tags' }"
        :to="{ name: 'workspace-tags', params: { id } }"
      >
        <el-icon><PriceTag /></el-icon>
        <span>{{ t('nav.tags') }}</span>
      </router-link>
      <button class="mobile-tab" type="button" @click="drawerOpen = true">
        <el-icon><Menu /></el-icon>
        <span>{{ t('nav.more') }}</span>
      </button>
    </nav>

    <el-drawer
      v-model="drawerOpen"
      direction="rtl"
      size="86%"
      :with-header="false"
      class="shell-drawer"
    >
      <div class="drawer-inner">
        <div class="drawer-head">
          <div class="shell-brand" style="padding-left: 0">
          <span class="brand-mark">
            <svg viewBox="0 0 32 32" aria-hidden="true">
              <path d="M16 5l7 11-7 11-7-11z" fill="currentColor"></path>
              <circle cx="16" cy="16" r="2.4" fill="var(--brass)"></circle>
            </svg>
          </span>
          <span>
            <b>{{ t('app.title') }}</b>
            <span>v{{ app.version || '0.2.1-1' }}</span>
          </span>
          </div>
          <button class="icon-btn drawer-close" type="button" :aria-label="t('common.close')" @click="drawerOpen = false">
            <el-icon><Close /></el-icon>
          </button>
        </div>

        <button v-if="isApp" class="drawer-server" type="button" @click="openServers">
          <span class="server-dot"></span>
          <span>{{ server.activeServer?.name || t('nav.servers') }}</span>
          <el-icon><ArrowDown style="transform: rotate(-90deg)" /></el-icon>
        </button>

        <div class="drawer-workspaces">
          <div class="drawer-section-title">{{ t('nav.switchWorkspace') }}</div>
          <button
            v-for="ws in workspaces.list"
            :key="ws.id"
            class="ws-option"
            :class="{ active: ws.id === currentWorkspaceId }"
            type="button"
            @click="switchWorkspace(ws.id)"
          >
            <span>{{ ws.name }}</span>
            <el-icon v-if="ws.id === currentWorkspaceId"><Check /></el-icon>
          </button>
          <div v-if="workspaces.list.length === 0" class="ws-empty">{{ t('workspace.empty') }}</div>
          <button class="ws-option ws-create" type="button" @click="openCreate">
            <el-icon><Plus /></el-icon>
            <span>{{ t('workspace.create') }}</span>
          </button>
        </div>

        <nav class="drawer-nav">
          <template v-if="inWorkspace">
            <router-link :to="{ name: 'workspace', params: { id } }" :class="{ active: route.name === 'workspace' }">
              <el-icon><Grid /></el-icon>{{ t('nav.overview') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-items', params: { id } }"
              :class="{ active: route.name === 'workspace-items' }"
            >
              <el-icon><Box /></el-icon>{{ t('nav.items') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-tags', params: { id } }"
              :class="{ active: route.name === 'workspace-tags' }"
            >
              <el-icon><PriceTag /></el-icon>{{ t('nav.tags') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-containers', params: { id } }"
              :class="{ active: route.name === 'workspace-containers' }"
            >
              <el-icon><FolderOpened /></el-icon>{{ t('nav.containers') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-label-templates', params: { id } }"
              :class="{ active: String(route.name).startsWith('workspace-label-template') }"
            >
              <el-icon><Postcard /></el-icon>{{ t('nav.labelTemplates') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-members', params: { id } }"
              :class="{ active: route.name === 'workspace-members' }"
            >
              <el-icon><User /></el-icon>{{ t('nav.members') }}
            </router-link>
            <router-link
              :to="{ name: 'workspace-settings', params: { id } }"
              :class="{ active: route.name === 'workspace-settings' }"
            >
              <el-icon><Setting /></el-icon>{{ t('nav.settings') }}
            </router-link>
          </template>
          <router-link :to="{ name: 'system' }" :class="{ active: route.name === 'system' }">
            <el-icon><Setting /></el-icon>{{ t('nav.system') }}
          </router-link>
        </nav>

        <div class="drawer-theme">
          <span>{{ t('nav.theme') }}</span>
          <div class="theme-seg">
            <button
              v-for="mode in themeModes"
              :key="mode.value"
              type="button"
              :class="{ active: theme.mode === mode.value }"
              @click="theme.setMode(mode.value)"
            >
              {{ mode.label }}
            </button>
          </div>
        </div>

        <div class="drawer-user">
          <span class="avatar">{{ initial }}</span>
          <div>
            <b>{{ auth.user?.display_name || auth.user?.username }}</b>
            <span>{{ auth.user?.username }}</span>
          </div>
          <el-button v-if="canLogout" text type="danger" @click="logout">{{ t('nav.logout') }}</el-button>
        </div>
      </div>
    </el-drawer>
  </div>

  <WorkspaceCreateDialog v-model="createOpen" @created="onWorkspaceCreated" />

  <el-dialog v-model="aboutOpen" :title="t('about.title')" width="460px" class="arsenal-dialog">
    <div class="about-brand">
      <span class="brand-mark">
        <svg viewBox="0 0 32 32" aria-hidden="true">
          <path d="M16 5l7 11-7 11-7-11z" fill="currentColor"></path>
          <circle cx="16" cy="16" r="2.4" fill="var(--brass)"></circle>
        </svg>
      </span>
      <div>
        <b>{{ t('app.title') }}</b>
        <span>v{{ app.version || '0.2.1-1' }}</span>
      </div>
    </div>
    <p class="about-desc">{{ t('about.description') }}</p>
    <dl class="about-meta">
      <div>
        <dt>{{ t('about.server') }}</dt>
        <dd>{{ app.serverName }}</dd>
      </div>
      <div>
        <dt>{{ t('about.mode') }}</dt>
        <dd>{{ appModeLabel }}</dd>
      </div>
      <div>
        <dt>{{ t('about.version') }}</dt>
        <dd>{{ app.version || '—' }}</dd>
      </div>
      <div>
        <dt>{{ t('about.repo') }}</dt>
        <dd>
          <a href="https://gitee.com/eastsirius/alchemist-arsenal" target="_blank" rel="noopener noreferrer">
            gitee.com/eastsirius/alchemist-arsenal
          </a>
        </dd>
      </div>
    </dl>
    <template #footer>
      <el-button @click="aboutOpen = false">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowDown,
  ArrowLeft,
  Camera,
  Check,
  Close,
  Box,
  FolderOpened,
  Grid,
  Menu,
  Monitor,
  Moon,
  Plus,
  Postcard,
  PriceTag,
  Setting,
  Sunny,
  User,
} from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import { useWorkspaceStore } from '@/stores/workspace'
import WorkspaceCreateDialog from '@/components/workspace/WorkspaceCreateDialog.vue'
import { appBase } from '@/api/client'
import { useLayout } from '@/platform/layout'
import { isAppBuild } from '@/platform/target'
import { useWorkspaceScanner } from '@/composables/useWorkspaceScanner'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const server = useServerStore()
const theme = useThemeStore()
const workspaces = useWorkspaceStore()
const { isMobile } = useLayout()

const drawerOpen = ref(false)
const wsMenuVisible = ref(false)
const createOpen = ref(false)
const aboutOpen = ref(false)
const isApp = isAppBuild
const { scanning: scanningQr, scan: scanWorkspaceQr } = useWorkspaceScanner()

const id = computed(() => String(route.params.id ?? ''))
const currentWorkspaceId = computed(() => {
  const value = Number(route.params.id)
  return Number.isFinite(value) && value > 0 ? value : undefined
})
const inWorkspace = computed(() => Boolean(currentWorkspaceId.value))
const currentWorkspace = computed(
  () => workspaces.list.find((item) => item.id === currentWorkspaceId.value) ?? null,
)

const homeTarget = computed(() =>
  inWorkspace.value
    ? { name: 'workspace', params: { id: id.value } }
    : { name: 'workspaces' },
)

const initial = computed(() => {
  const name = auth.user?.display_name || auth.user?.username || '?'
  return name.slice(0, 1).toUpperCase()
})

const themeModeLabel = computed(() => {
  if (theme.mode === 'system') return t('nav.themeSystem')
  if (theme.mode === 'light') return t('nav.themeLight')
  return t('nav.themeDark')
})

const themeTooltip = computed(() => `${t('nav.theme')}：${themeModeLabel.value}`)

const appModeLabel = computed(() =>
  app.mode === 'fnos' ? t('system.modeFnos') : t('system.modeStandalone'),
)

const roleLabel = computed(() => {
  const role = currentWorkspace.value?.my_role
  if (role) return t(`role.${role}`)
  return t(`role.${auth.user?.is_platform_admin ? 'super_admin' : 'member'}`)
})

const canLogout = computed(() => isApp || app.mode === 'standalone')
const canGoBack = computed(
  () => inWorkspace.value && route.name !== 'workspace' && route.name !== 'workspace-items',
)

const themeModes: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: t('nav.themeSystem') },
  { value: 'light', label: t('nav.themeLight') },
  { value: 'dark', label: t('nav.themeDark') },
]

const pageTitle = computed(() => {
  switch (route.name) {
    case 'workspaces':
      return t('nav.workspaces')
    case 'workspace':
      return t('nav.overview')
    case 'workspace-items':
      return t('nav.items')
    case 'workspace-tags':
      return t('nav.tags')
    case 'workspace-containers':
      return t('nav.containers')
    case 'workspace-label-templates':
    case 'workspace-label-template-new':
    case 'workspace-label-template-edit':
      return t('nav.labelTemplates')
    case 'workspace-members':
      return t('nav.members')
    case 'workspace-settings':
      return t('nav.settings')
    case 'system':
      return t('nav.system')
    default:
      return currentWorkspace.value?.name || t('app.title')
  }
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
    await workspaces.load()
  } catch {
    /* 由页面或路由处理连接错误 */
  }
})

watch(
  () => route.fullPath,
  () => {
    drawerOpen.value = false
  },
)

function switchWorkspace(workspaceId: number) {
  wsMenuVisible.value = false
  drawerOpen.value = false
  workspaces.remember(workspaceId)
  router.push({ name: 'workspace', params: { id: String(workspaceId) } })
}

function openCreate() {
  wsMenuVisible.value = false
  drawerOpen.value = false
  createOpen.value = true
}

function onWorkspaceCreated(workspace: { id: number }) {
  workspaces.remember(workspace.id)
  router.push({ name: 'workspace', params: { id: String(workspace.id) } })
}

function goBack() {
  router.back()
}

function openServers() {
  drawerOpen.value = false
  router.push({ name: 'app-servers' })
}

async function logout() {
  if (isApp) {
    const activeId = server.activeId
    const activeKind = server.activeKind
    await server.logout()
    if (activeId) {
      router.replace(
        activeKind === 'fnos'
          ? { name: 'server-open', params: { id: activeId } }
          : { name: 'server-login', params: { id: activeId } },
      )
    } else {
      router.replace({ name: 'app-servers' })
    }
    return
  }
  await auth.logout()
  ElMessage.success(t('auth.loggedOut'))
  router.replace({ name: app.mode === 'standalone' ? 'login' : 'workspaces' })
}

async function onCommand(command: string) {
  if (command === 'system') {
    router.push({ name: 'system' })
    return
  }
  if (command === 'servers') {
    router.push({ name: 'app-servers' })
    return
  }
  if (command === 'download') {
    const url = app.appDownloadUrl
    if (url) {
      const target = /^https?:\/\//i.test(url) ? url : `${appBase()}${url.replace(/^\/+/, '')}`
      window.open(target, '_blank', 'noopener,noreferrer')
    }
    return
  }
  if (command === 'about') {
    aboutOpen.value = true
    return
  }
  if (command === 'logout') {
    await logout()
  }
}
</script>

<style scoped>
.about-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--border);
}

.about-brand b {
  display: block;
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 600;
}

.about-brand span {
  display: block;
  margin-top: 2px;
  color: var(--text-3);
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.about-desc {
  margin: 16px 0;
  color: var(--text-2);
  font-size: 12.5px;
  line-height: 1.8;
}

.about-meta {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin: 0;
}

.about-meta > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border);
}

.about-meta > div:last-child {
  border-bottom: 0;
}

.about-meta dt {
  color: var(--text-3);
  font-size: 11px;
}

.about-meta dd {
  margin: 0;
  font-size: 12px;
  text-align: right;
  overflow-wrap: anywhere;
}

.about-meta a {
  color: var(--brass);
}

.server-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  max-width: 180px;
  padding: 0 9px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: var(--surface);
  color: var(--text-2);
  font-size: 10.5px;
  cursor: pointer;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.server-chip:hover {
  border-color: var(--border-strong);
}

.server-dot {
  width: 6px;
  height: 6px;
  flex: none;
  border-radius: 50%;
  background: var(--success);
}

.workspace-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-height: 38px;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--canvas);
  color: var(--text);
  font-size: 12px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}

.workspace-trigger span {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.workspace-trigger .el-icon {
  flex: none;
  color: var(--text-3);
}

.drawer-workspaces {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.drawer-section-title {
  margin-bottom: 4px;
  color: var(--text-3);
  font-family: var(--font-mono);
  font-size: 9.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.drawer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.drawer-inner {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 100%;
  padding: 8px 4px calc(16px + env(safe-area-inset-bottom, 0px));
}

.drawer-server {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 9px 11px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text-2);
  font-size: 12px;
  text-align: left;
}

.drawer-server span:nth-child(2) {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.drawer-nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.drawer-nav a {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 42px;
  padding: 8px 10px;
  border-radius: 9px;
  color: var(--text-2);
  font-size: 13px;
}

.drawer-nav a.active {
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-weight: 600;
}

.drawer-theme {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
  color: var(--text-3);
  font-size: 11px;
}

.theme-seg {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--surface);
}

.theme-seg button {
  height: 26px;
  padding: 0 9px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text-2);
  font-size: 10.5px;
}

.theme-seg button.active {
  background: var(--brass-soft);
  color: var(--brass-deep);
  font-weight: 600;
}

.drawer-user {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-top: auto;
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

.drawer-user div {
  flex: 1;
  min-width: 0;
}

.drawer-user b {
  display: block;
  font-size: 12px;
}

.drawer-user span {
  display: block;
  color: var(--text-3);
  font-size: 10px;
}
</style>
