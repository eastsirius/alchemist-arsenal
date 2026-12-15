import { createRouter, createWebHashHistory, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { appBase } from '@/api/client'
import { isAppBuild } from '@/platform/target'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useServerStore } from '@/stores/server'

const routes: RouteRecordRaw[] = [
  {
    path: '/setup',
    name: 'setup',
    component: () => import('@/views/SetupView.vue'),
    meta: { public: true },
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true },
  },
  {
    path: '/error',
    name: 'error',
    component: () => import('@/views/ErrorView.vue'),
    meta: { public: true },
  },
  {
    path: '/app/servers',
    name: 'app-servers',
    component: () => import('@/views/app/ServerListView.vue'),
    meta: { appOnly: true, bare: true },
  },
  {
    path: '/app/servers/new',
    name: 'server-new',
    component: () => import('@/views/app/ServerAddView.vue'),
    meta: { appOnly: true, bare: true },
  },
  {
    path: '/app/servers/:id/edit',
    name: 'server-edit',
    component: () => import('@/views/app/ServerEditView.vue'),
    meta: { appOnly: true, bare: true },
  },
  {
    path: '/app/servers/:id/login',
    name: 'server-login',
    component: () => import('@/views/app/ServerLoginView.vue'),
    meta: { appOnly: true, bare: true, public: true },
  },
  {
    path: '/app/servers/:id/open',
    name: 'server-open',
    component: () => import('@/views/app/ServerOpenView.vue'),
    meta: { appOnly: true, bare: true },
  },
  {
    path: '/',
    component: () => import('@/layouts/AppLayout.vue'),
    children: [
      { path: '', redirect: { name: 'workspaces' } },
      { path: 'workspaces', name: 'workspaces', component: () => import('@/views/WorkspaceEntryView.vue') },
      { path: 'workspaces/:id', name: 'workspace', component: () => import('@/views/WorkspaceHomeView.vue') },
      {
        path: 'workspaces/:id/settings',
        name: 'workspace-settings',
        component: () => import('@/views/WorkspaceSettingsView.vue'),
      },
      {
        path: 'workspaces/:id/members',
        name: 'workspace-members',
        component: () => import('@/views/MembersView.vue'),
      },
      {
        path: 'workspaces/:id/containers',
        name: 'workspace-containers',
        component: () => import('@/views/ContainersView.vue'),
      },
      {
        path: 'workspaces/:id/locations',
        redirect: (to) => ({
          name: 'workspace-containers',
          params: { id: String(to.params.id) },
        }),
      },
      {
        path: 'workspaces/:id/tags',
        name: 'workspace-tags',
        component: () => import('@/views/TagsView.vue'),
      },
      {
        path: 'workspaces/:id/items',
        name: 'workspace-items',
        component: () => import('@/views/ItemsView.vue'),
      },
      {
        path: 'workspaces/:id/label-templates',
        name: 'workspace-label-templates',
        component: () => import('@/views/LabelTemplatesView.vue'),
      },
      {
        path: 'workspaces/:id/label-templates/new',
        name: 'workspace-label-template-new',
        component: () => import('@/views/LabelTemplateEditorView.vue'),
      },
      {
        path: 'workspaces/:id/label-templates/:templateId/edit',
        name: 'workspace-label-template-edit',
        component: () => import('@/views/LabelTemplateEditorView.vue'),
      },
      { path: 'system', name: 'system', component: () => import('@/views/SystemSettingsView.vue') },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { public: true },
  },
]

const router = createRouter({
  history: isAppBuild ? createWebHashHistory() : createWebHistory(appBase()),
  routes,
})

async function webGuard(to: import('vue-router').RouteLocationNormalized) {
  const app = useAppStore()
  if (!app.loaded) {
    try {
      await app.loadPublicInfo()
    } catch {
      /* 允许进入公开页或登录页，由后续请求给出错误 */
    }
  }

  if (app.mode === 'standalone' && app.setupRequired && to.name !== 'setup') {
    return { name: 'setup' }
  }
  if (app.mode === 'standalone' && !app.setupRequired && to.name === 'setup') {
    return { name: 'login' }
  }
  if (app.mode === 'fnos' && (to.name === 'login' || to.name === 'setup')) {
    return { name: 'workspaces' }
  }
  if (to.meta.public) {
    return true
  }

  const auth = useAuthStore()
  if (!auth.loaded) {
    try {
      await auth.fetchMe()
    } catch {
      return app.mode === 'standalone' ? { name: 'login' } : { name: 'error' }
    }
  }
  return true
}

async function appGuard(to: import('vue-router').RouteLocationNormalized) {
  const server = useServerStore()
  if (!server.ready) {
    await server.init()
  }

  const isManagePage =
    to.name === 'app-servers' || to.name === 'server-new' || to.name === 'server-edit'

  if (server.profiles.length === 0) {
    if (to.name === 'server-new') return true
    return { name: 'server-new' }
  }

  if (!server.activeId) {
    if (isManagePage) return true
    return { name: 'app-servers' }
  }

  const active = server.activeServer
  if (!active) {
    if (isManagePage) return true
    return { name: 'app-servers' }
  }

  if (isManagePage) return true

  const app = useAppStore()
  const auth = useAuthStore()

  if (active.kind === 'fnos') {
    if (to.name === 'server-open') return true
    if (to.name === 'server-login' || to.name === 'login') {
      return { name: 'server-open', params: { id: active.id }, query: to.query }
    }
    if (to.name === 'setup') {
      return { name: 'workspaces' }
    }
    if (!app.loaded) {
      try {
        await app.loadPublicInfo(true)
      } catch {
        return {
          name: 'server-open',
          params: { id: active.id },
          query: { redirect: to.fullPath },
        }
      }
    }
    if (to.meta.public) return true
    if (!auth.loaded) {
      try {
        await auth.fetchMe()
      } catch {
        return {
          name: 'server-open',
          params: { id: active.id },
          query: { redirect: to.fullPath },
        }
      }
    }
    return true
  }

  if (!app.loaded) {
    try {
      await app.loadPublicInfo(true)
    } catch {
      if (to.name === 'server-login') return true
      return {
        name: 'server-login',
        params: { id: active.id },
        query: { redirect: to.fullPath },
      }
    }
  }
  if (app.mode === 'fnos') {
    return { name: 'server-open', params: { id: active.id } }
  }
  if (app.setupRequired) {
    return to.name === 'setup' ? true : { name: 'setup' }
  }
  if (to.name === 'server-login') {
    return true
  }
  if (to.name === 'setup') {
    return { name: 'workspaces' }
  }
  if (to.name === 'server-open') {
    return { name: 'server-login', params: { id: active.id } }
  }

  if (!server.token) {
    return {
      name: 'server-login',
      params: { id: active.id },
      query: { redirect: to.fullPath },
    }
  }
  if (to.name === 'login') {
    return { name: 'workspaces' }
  }
  if (to.meta.public) {
    return true
  }

  if (!auth.loaded) {
    try {
      await auth.fetchMe()
    } catch {
      return {
        name: 'server-login',
        params: { id: active.id },
        query: { redirect: to.fullPath },
      }
    }
  }
  return true
}

router.beforeEach(async (to) => {
  if (to.meta.appOnly && !isAppBuild) {
    return { name: 'workspaces' }
  }
  if (isAppBuild) {
    return appGuard(to)
  }
  return webGuard(to)
})

export default router
