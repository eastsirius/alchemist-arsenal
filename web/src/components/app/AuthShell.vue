<template>
  <div class="auth-shell">
    <div class="auth-shell-card" :class="{ wide }">
      <header class="auth-shell-head">
        <div class="auth-shell-brand">
          <span class="auth-shell-emblem" aria-hidden="true">
            <svg viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path
                d="M5.5 13.5L7.8 8.5H24.2L26.5 13.5"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
              <rect
                x="5.5"
                y="13.5"
                width="21"
                height="12.5"
                rx="2.2"
                stroke="currentColor"
                stroke-width="1.8"
              />
              <path
                d="M16 15.4C16 15.4 13.6 18 13.6 19.9C13.6 21.3 14.7 22.4 16 22.4C17.3 22.4 18.4 21.3 18.4 19.9C18.4 18 16 15.4 16 15.4Z"
                fill="currentColor"
              />
              <path
                d="M10.8 13.5V8.5M21.2 13.5V8.5"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
              />
            </svg>
          </span>
          <span class="auth-shell-brand-copy">
            <span class="auth-shell-eyebrow">ALCHEMIST'S ARSENAL</span>
            <span class="auth-shell-name">{{ t('app.title') }}</span>
          </span>
        </div>
        <button
          class="auth-shell-theme"
          type="button"
          :aria-label="t('nav.theme')"
          @click="theme.toggle()"
        >
          <el-icon><Moon v-if="theme.dark" /><Sunny v-else /></el-icon>
        </button>
      </header>

      <div class="auth-shell-body">
        <slot />
      </div>

      <footer v-if="$slots.actions" class="auth-shell-actions">
        <slot name="actions" />
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Moon, Sunny } from '@element-plus/icons-vue'
import { useThemeStore } from '@/stores/theme'

withDefaults(defineProps<{ wide?: boolean }>(), { wide: false })

const { t } = useI18n()
const theme = useThemeStore()
</script>

<style scoped>
.auth-shell {
  position: relative;
  display: flex;
  min-height: 100dvh;
  padding: 24px;
  background:
    radial-gradient(circle at 12% 8%, color-mix(in srgb, var(--brass) 18%, transparent), transparent 42%),
    radial-gradient(circle at 88% 92%, color-mix(in srgb, var(--brass) 12%, transparent), transparent 46%),
    var(--canvas);
}

.auth-shell::after {
  content: '';
  position: fixed;
  inset: 0;
  pointer-events: none;
  background-image: radial-gradient(color-mix(in srgb, var(--brass) 12%, transparent) 1px, transparent 1px);
  background-size: 26px 26px;
  mask-image: radial-gradient(ellipse at center, transparent 30%, black 100%);
  opacity: 0.5;
}

.auth-shell-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 440px;
  margin: auto;
  padding: 26px 28px 24px;
  border: 1px solid var(--border);
  border-radius: 20px;
  background: color-mix(in srgb, var(--surface) 94%, transparent);
  box-shadow: var(--shadow-2);
  backdrop-filter: blur(12px);
  overflow: hidden;
}

.auth-shell-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(
    90deg,
    transparent,
    color-mix(in srgb, var(--brass) 70%, transparent) 30%,
    color-mix(in srgb, var(--brass) 70%, transparent) 70%,
    transparent
  );
}

.auth-shell-card.wide {
  max-width: 540px;
}

.auth-shell-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 22px;
}

.auth-shell-brand {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.auth-shell-emblem {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  flex: none;
  border: 1px solid color-mix(in srgb, var(--brass) 30%, var(--border));
  border-radius: 12px;
  background: linear-gradient(145deg, var(--brass-soft), var(--surface));
  color: var(--brass-deep);
}

.auth-shell-emblem svg {
  width: 24px;
  height: 24px;
}

.auth-shell-brand-copy {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.auth-shell-eyebrow {
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.16em;
  color: var(--brass);
  white-space: nowrap;
}

.auth-shell-name {
  overflow: hidden;
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.auth-shell-theme {
  display: inline-grid;
  place-items: center;
  width: 36px;
  height: 36px;
  flex: none;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 10px;
  background: transparent;
  color: var(--text-2);
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.auth-shell-theme:hover {
  border-color: var(--border);
  background: var(--canvas);
  color: var(--text);
}

.auth-shell-theme .el-icon {
  font-size: 18px;
}

.auth-shell-body {
  min-width: 0;
}

.auth-shell-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

:slotted(.auth-action) {
  display: inline-flex;
  flex: 1 1 140px;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 38px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--canvas);
  color: var(--text-2);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
}

:slotted(.auth-action:hover) {
  border-color: color-mix(in srgb, var(--brass) 45%, var(--border));
  background: var(--brass-tint);
  color: var(--brass-deep);
}

:slotted(.auth-action .el-icon) {
  font-size: 14px;
}

@media (max-width: 640px) {
  .auth-shell {
    align-items: flex-start;
    padding: 16px;
    padding-top: max(28px, env(safe-area-inset-top, 0px));
  }

  .auth-shell-card {
    padding: 22px 20px 20px;
    border-radius: 18px;
  }
}
</style>
