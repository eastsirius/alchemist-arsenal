import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { appBase } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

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
    path: '/',
    component: () => import('@/layouts/AppLayout.vue'),
    children: [
      { path: '', redirect: { name: 'workspaces' } },
      { path: 'workspaces', name: 'workspaces', component: () => import('@/views/WorkspaceListView.vue') },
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
        component: () => import('@/views/ModulePlaceholderView.vue'),
        meta: { module: 'items' },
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
  history: createWebHistory(appBase()),
  routes,
})

router.beforeEach(async (to) => {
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
})

export default router
