import { computed, onMounted, onUnmounted, ref } from 'vue'
import { isAppBuild } from './target'

const width = ref(typeof window === 'undefined' ? 1280 : window.innerWidth)
let listeners = 0

function update() {
  width.value = window.innerWidth
}

function ensureListener() {
  if (typeof window === 'undefined') return
  if (listeners === 0) {
    window.addEventListener('resize', update, { passive: true })
    window.addEventListener('orientationchange', update, { passive: true })
  }
  listeners += 1
}

function releaseListener() {
  listeners -= 1
  if (listeners <= 0 && typeof window !== 'undefined') {
    window.removeEventListener('resize', update)
    window.removeEventListener('orientationchange', update)
    listeners = 0
  }
}

function embedded(): boolean {
  try {
    return window.self !== window.top
  } catch {
    return true
  }
}

export function useLayout() {
  onMounted(ensureListener)
  onUnmounted(releaseListener)

  return {
    width: computed(() => width.value),
    isMobile: computed(() => width.value < 768),
    isEmbedded: embedded(),
    isApp: isAppBuild,
  }
}
