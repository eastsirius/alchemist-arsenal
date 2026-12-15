import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'
import router from './router'
import i18n from './i18n'
import native from '@native'
import { isAppBuild } from './platform/target'
import { fnosBrowserOpen } from './platform/fnos-session'
import { useThemeStore } from './stores/theme'
import { useServerStore } from './stores/server'
import './styles/tokens.css'
import './styles/main.css'

async function bootstrap() {
  const pinia = createPinia()
  const app = createApp(App)
  app.use(pinia)
  app.use(router)
  app.use(i18n)
  app.use(ElementPlus, { locale: zhCn })

  const theme = useThemeStore(pinia)
  theme.init()

  if (isAppBuild) {
    const server = useServerStore(pinia)
    await server.init()
    await native.setStatusBar(theme.dark)
    theme.$subscribe(() => {
      void native.setStatusBar(theme.dark)
    })

    window.addEventListener('arsenal:unauthorized', () => {
      const id = server.activeId
      if (!id) {
        void router.replace({ name: 'server-new' })
        return
      }
      if (server.activeKind === 'fnos') {
        if (router.currentRoute.value.name !== 'server-open') {
          void router.replace({
            name: 'server-open',
            params: { id },
            query: { redirect: router.currentRoute.value.fullPath },
          })
        }
        return
      }
      void router.replace({ name: 'server-login', params: { id } })
    })

    void native.onFnOSClosed(() => {
      fnosBrowserOpen.value = false
    })

    void native.onBackButton(async () => {
      const overlay = [...document.querySelectorAll<HTMLElement>('.el-overlay')]
        .reverse()
        .find((element) => {
          const style = getComputedStyle(element)
          return style.display !== 'none' && style.visibility !== 'hidden'
        })
      if (overlay) {
        const closeButton = overlay.querySelector('.drawer-close, .el-drawer__close-btn, .el-dialog__headerbtn')
        if (closeButton instanceof HTMLElement) {
          closeButton.click()
        } else {
          overlay.dispatchEvent(new MouseEvent('click', { bubbles: true }))
        }
        return
      }
      if (fnosBrowserOpen.value) {
        const canGoBack = await native.fnosGoBack()
        if (!canGoBack) {
          await native.closeFnOSBrowser()
          fnosBrowserOpen.value = false
        }
        return
      }
      const current = router.currentRoute.value
      const name = String(current.name ?? '')
      const isRootPage =
        server.profiles.length === 0
          ? name === 'server-new'
          : name === 'server-login' ||
            name === 'server-open' ||
            name === 'workspaces' ||
            name === 'setup'
      if (current.name && !isRootPage) {
        router.back()
        return
      }
      await native.exitApp()
    })

    void native.onResume(async () => {
      if (server.activeKind === 'fnos' && server.activeId) {
        await server.refreshFnOSEndpoint()
        const ok = await server.checkFnOSSession()
        if (!ok && router.currentRoute.value.name !== 'server-open') {
          await router.replace({
            name: 'server-open',
            params: { id: server.activeId },
            query: { redirect: router.currentRoute.value.fullPath },
          })
        }
        return
      }
      if (server.activeKind !== 'standalone' || !server.token) return
      try {
        if (server.tokenNeedsRefresh) await server.refreshToken()
      } catch {
        /* 401 会触发统一失效处理 */
      }
    })
  }

  app.mount('#app')
}

void bootstrap()
