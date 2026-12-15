<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('system.updateTitle')"
    width="540px"
    class="update-dialog"
    append-to-body
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="update-body">
      <p class="update-hint">{{ t('system.updateDialogHint') }}</p>

      <div class="version-grid">
        <div class="version-tile">
          <span class="version-label">{{ t('system.currentVersion') }}</span>
          <strong class="version-value mono">{{ currentVersion || '—' }}</strong>
        </div>
        <div class="version-tile accent">
          <span class="version-label">{{ t('system.latestVersion') }}</span>
          <strong class="version-value mono">{{ latestRelease?.version || '—' }}</strong>
        </div>
      </div>

      <div class="status-row">
        <el-tag v-if="updateAvailable" type="danger" effect="light" round>
          {{ t('system.newVersionAvailable') }}
        </el-tag>
        <el-tag v-else-if="latestRelease" type="success" effect="light" round>
          {{ t('system.upToDate') }}
        </el-tag>
        <span v-if="latestRelease?.publishedAt" class="published">
          {{ t('system.publishedAt') }} · {{ formatDate(latestRelease.publishedAt) }}
        </span>
      </div>

      <el-alert
        v-if="error"
        :title="error"
        type="error"
        :closable="false"
        show-icon
        class="update-alert"
      />

      <div v-if="checking && !latestRelease" class="checking-row">
        <el-icon class="is-loading"><Loading /></el-icon>
        <span>{{ t('system.checking') }}</span>
      </div>

      <template v-else-if="latestRelease">
        <h4 class="notes-title">{{ t('system.releaseNotes') }}</h4>
        <div class="notes-scroll">
          <MarkdownView :content="latestRelease.changelog || t('system.noReleaseNotes')" />
        </div>
      </template>

      <p v-else-if="!checking && !error" class="no-release">
        {{ t('system.noRelease') }}
      </p>

      <div v-if="downloading" class="progress-block">
        <div class="progress-label">
          <span>{{ t('system.downloadingApk') }}</span>
          <span class="mono">{{ downloadPercent }}%</span>
        </div>
        <el-progress
          :percentage="downloadPercent"
          :show-text="false"
          :stroke-width="8"
          :status="downloadPercent >= 100 ? 'success' : undefined"
        />
      </div>
    </div>

    <template #footer>
      <div class="update-foot">
        <el-button text :loading="checking" :disabled="downloading" @click="loadUpdateInfo">
          {{ t('system.recheck') }}
        </el-button>
        <div class="foot-spacer" />
        <el-button @click="close">{{ t('common.close') }}</el-button>
        <el-button
          v-if="updateAvailable && latestRelease?.apk"
          type="primary"
          :loading="downloading"
          @click="upgrade"
        >
          {{ downloading ? t('system.downloading') : t('system.upgradeNow') }}
        </el-button>
        <el-button
          v-else-if="latestRelease && !latestRelease.apk"
          type="primary"
          @click="openReleasePage"
        >
          {{ t('system.openReleasePage') }}
        </el-button>
        <el-button
          v-else-if="!latestRelease && !checking && !error"
          type="primary"
          @click="openReleasePage"
        >
          {{ t('system.openReleasePage') }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Loading } from '@element-plus/icons-vue'
import MarkdownView from '@/components/markdown/MarkdownView.vue'
import { useAppUpdate } from '@/platform/update/useAppUpdate'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (event: 'update:modelValue', value: boolean): void }>()

const { t } = useI18n()
const {
  currentVersion,
  checking,
  error,
  latestRelease,
  updateAvailable,
  downloading,
  downloadPercent,
  ensureCurrentVersion,
  loadUpdateInfo,
  upgrade,
  openReleasePage,
} = useAppUpdate()

watch(
  () => props.modelValue,
  (open) => {
    if (!open) return
    void ensureCurrentVersion()
    void loadUpdateInfo()
  },
  { immediate: true },
)

function close() {
  emit('update:modelValue', false)
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}
</script>

<style scoped>
.update-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.update-hint {
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.7;
}

.version-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.version-tile {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--canvas);
}

.version-tile.accent {
  border-color: color-mix(in srgb, var(--brass) 45%, var(--border));
  background: var(--brass-tint);
}

.version-label {
  color: var(--text-3);
  font-size: 11px;
}

.version-value {
  color: var(--text);
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
}

.status-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.published {
  color: var(--text-3);
  font-size: 11px;
}

.notes-title {
  margin: 4px 0 0;
  font-family: var(--font-display);
  font-size: 14px;
  font-weight: 600;
}

.notes-scroll {
  max-height: 220px;
  overflow-y: auto;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--canvas);
  font-size: 12.5px;
}

.notes-scroll :deep(.markdown-body) {
  color: var(--text-2);
}

.checking-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 28px 0;
  color: var(--text-2);
  font-size: 12.5px;
}

.no-release {
  margin: 0;
  padding: 24px 0;
  color: var(--text-3);
  font-size: 12.5px;
  text-align: center;
}

.progress-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 12px;
  background: var(--brass-soft);
}

.progress-label {
  display: flex;
  justify-content: space-between;
  color: var(--brass-deep);
  font-size: 11.5px;
}

.update-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.foot-spacer {
  flex: 1;
}

@media (max-width: 640px) {
  .version-grid {
    grid-template-columns: 1fr;
  }

  .update-foot {
    flex-wrap: nowrap;
  }

  .update-foot .el-button {
    flex: 0 0 auto;
  }

  .foot-spacer {
    display: none;
  }
}
</style>
