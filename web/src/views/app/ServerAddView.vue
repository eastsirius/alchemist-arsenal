<template>
  <AuthShell wide>
    <div class="add-intro">
      <button v-if="hasServers" class="back-link" type="button" @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
        <span>{{ t('common.back') }}</span>
      </button>
      <div class="intro-eyebrow">{{ t('server.onboardingEyebrow') }}</div>
      <h1 class="intro-title">{{ t('server.onboardingTitle') }}</h1>
      <p class="intro-subtitle">{{ t('server.onboardingSubtitle') }}</p>
    </div>

    <el-form label-position="top" @submit.prevent="save">
      <el-form-item :label="t('server.name')">
        <el-input v-model="form.name" :placeholder="t('server.namePlaceholder')" maxlength="64" />
      </el-form-item>

      <el-form-item :label="t('server.kind')">
        <el-radio-group v-model="form.kind" class="kind-group">
          <el-radio-button value="auto">{{ t('server.kindAuto') }}</el-radio-button>
          <el-radio-button value="standalone">{{ t('server.kindStandalone') }}</el-radio-button>
          <el-radio-button value="fnos">{{ t('server.kindFnos') }}</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="t('server.baseUrl')">
        <el-input
          v-model="form.baseUrl"
          :placeholder="t('server.baseUrlPlaceholder')"
          inputmode="url"
          autocomplete="off"
        />
      </el-form-item>

      <el-form-item v-if="form.kind !== 'standalone'" :label="t('server.remoteUrl')">
        <el-input
          v-model="form.remoteUrl"
          :placeholder="t('server.remoteUrlPlaceholder')"
          inputmode="url"
          autocomplete="off"
        />
      </el-form-item>

      <el-form-item v-if="form.kind !== 'standalone'" class="self-signed-item">
        <el-checkbox v-model="form.allowSelfSigned">{{ t('server.allowSelfSigned') }}</el-checkbox>
      </el-form-item>

      <div class="probe-row">
        <el-button text :loading="testing" @click="test">
          {{ testing ? t('server.testing') : t('server.test') }}
        </el-button>
        <span v-if="form.kind !== 'standalone'" class="probe-hint">{{ t('server.fnosHint') }}</span>
      </div>

      <el-alert
        v-if="probeMessage"
        :title="probeMessage"
        :type="probeOk ? 'success' : 'error'"
        :closable="false"
        show-icon
        style="margin-bottom: 14px"
      />

      <el-button type="primary" native-type="submit" :loading="saving" class="primary-btn">
        {{ t('server.addAndContinue') }}
      </el-button>
    </el-form>

    <template #actions>
      <button class="auth-action" type="button" @click="updateOpen = true">
        <el-icon><Refresh /></el-icon>
        <span>{{ t('server.checkUpdate') }}</span>
      </button>
    </template>
  </AuthShell>

  <UpdateDialog v-model="updateOpen" />
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Refresh } from '@element-plus/icons-vue'
import AuthShell from '@/components/app/AuthShell.vue'
import UpdateDialog from '@/components/app/UpdateDialog.vue'
import { useServerStore } from '@/stores/server'
import {
  detectServer,
  normalizeBaseUrl,
  probeFnOS,
  probeStandard,
  type ServerKind,
} from '@/connection/servers'

const { t } = useI18n()
const router = useRouter()
const server = useServerStore()

const saving = ref(false)
const testing = ref(false)
const probeOk = ref(false)
const probeMessage = ref('')
const updateOpen = ref(false)

const hasServers = computed(() => server.profiles.length > 0)

const form = reactive({
  name: '',
  kind: 'auto' as 'auto' | ServerKind,
  baseUrl: '',
  remoteUrl: '',
  allowSelfSigned: false,
})

onMounted(async () => {
  if (!server.ready) await server.init()
})

async function test(): Promise<ServerKind | null> {
  if (!form.baseUrl.trim()) {
    ElMessage.warning(t('server.typeRequired'))
    return null
  }
  testing.value = true
  probeMessage.value = ''
  try {
    let result
    if (form.kind === 'standalone') {
      result = await probeStandard(form.baseUrl)
    } else if (form.kind === 'fnos') {
      result = await probeFnOS(form.baseUrl, form.allowSelfSigned)
    } else {
      result = await detectServer(form.baseUrl, form.remoteUrl || undefined)
    }
    probeOk.value = result.ok
    if (result.ok) {
      const kind = result.kind === 'fnos' ? t('server.kindFnos') : t('server.kindStandalone')
      probeMessage.value = t('server.detected', { kind })
      if (result.kind && form.kind === 'auto') form.kind = result.kind
      if (!form.name.trim() && result.serverName) form.name = result.serverName
      return result.kind ?? null
    }
    probeMessage.value = result.message || t('server.unreachable')
    return null
  } catch (err) {
    probeOk.value = false
    probeMessage.value = err instanceof Error ? err.message : t('server.unreachable')
    return null
  } finally {
    testing.value = false
  }
}

async function save() {
  if (!form.name.trim() || !form.baseUrl.trim()) {
    ElMessage.warning(t('server.typeRequired'))
    return
  }
  let baseUrl: string
  try {
    baseUrl = normalizeBaseUrl(form.baseUrl)
    if (form.remoteUrl.trim()) normalizeBaseUrl(form.remoteUrl)
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.typeRequired'))
    return
  }

  saving.value = true
  try {
    let kind: ServerKind
    if (form.kind === 'auto') {
      const detected = await test()
      if (!detected) {
        ElMessage.error(probeMessage.value || t('server.unreachable'))
        return
      }
      kind = detected
    } else {
      kind = form.kind
    }

    const fromOnboarding = server.profiles.length === 0
    const profile = await server.addServer({
      name: form.name.trim(),
      kind,
      baseUrl,
      remoteUrl: form.remoteUrl.trim() || undefined,
      allowSelfSigned: form.allowSelfSigned,
    })
    await server.setActive(profile.id)
    ElMessage.success(t('server.saved'))

    if (!fromOnboarding) {
      await router.replace({ name: 'app-servers' })
      return
    }
    if (kind === 'fnos') {
      await router.replace({ name: 'server-open', params: { id: profile.id } })
    } else {
      await router.replace({ name: 'server-login', params: { id: profile.id } })
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.unreachable'))
  } finally {
    saving.value = false
  }
}

function goBack() {
  if (server.profiles.length > 0) {
    router.replace({ name: 'app-servers' })
  }
}
</script>

<style scoped>
.add-intro {
  margin-bottom: 18px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 12px;
  padding: 2px 6px 2px 2px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  cursor: pointer;
}

.back-link:hover {
  background: var(--canvas);
  color: var(--text);
}

.intro-eyebrow {
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
  color: var(--brass);
}

.intro-title {
  margin: 2px 0 0;
  font-family: var(--font-display);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.35;
}

.intro-subtitle {
  margin: 6px 0 0;
  color: var(--text-3);
  font-size: 12.5px;
  line-height: 1.7;
}

.kind-group {
  display: flex;
  width: 100%;
}

.kind-group :deep(.el-radio-button) {
  flex: 1;
}

.kind-group :deep(.el-radio-button__inner) {
  width: 100%;
  padding-left: 8px;
  padding-right: 8px;
}

.self-signed-item {
  margin-bottom: 8px;
}

.probe-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.probe-hint {
  flex: 1;
  min-width: 180px;
  color: var(--text-3);
  font-size: 11px;
  line-height: 1.6;
}

.primary-btn {
  width: 100%;
}
</style>
