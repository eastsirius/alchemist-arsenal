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
          <el-radio-button value="standalone">{{ t('server.kindStandalone') }}</el-radio-button>
          <el-radio-button value="fnos">{{ t('server.kindFnos') }}</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="form.kind === 'fnos' ? t('server.directUrl') : t('server.baseUrl')">
        <el-input
          v-model="form.baseUrl"
          :placeholder="
            form.kind === 'fnos'
              ? t('server.directUrlPlaceholder')
              : t('server.baseUrlPlaceholder')
          "
          inputmode="url"
          autocomplete="off"
        />
        <p class="fn-id-hint">{{ t('server.baseUrlHint') }}</p>
      </el-form-item>

      <el-form-item v-if="form.kind === 'fnos'" :label="t('server.fnId')">
        <el-input
          v-model="form.fnId"
          :placeholder="t('server.fnIdPlaceholder')"
          autocomplete="off"
        />
        <p class="fn-id-hint">{{ t('server.fnIdHint') }}</p>
      </el-form-item>

      <el-form-item class="self-signed-item">
        <el-checkbox v-model="form.allowSelfSigned" :disabled="!httpsEnabled">
          {{ t('server.allowSelfSigned') }}
        </el-checkbox>
        <p class="fn-id-hint">{{ t('server.selfSignedHint') }}</p>
      </el-form-item>

      <div class="probe-row">
        <el-button text :loading="testing" @click="test">
          {{ testing ? t('server.testing') : t('server.test') }}
        </el-button>
        <span v-if="form.kind === 'fnos'" class="probe-hint">{{ t('server.fnosHint') }}</span>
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
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Refresh } from '@element-plus/icons-vue'
import AuthShell from '@/components/app/AuthShell.vue'
import UpdateDialog from '@/components/app/UpdateDialog.vue'
import { useServerStore } from '@/stores/server'
import {
  fnIdToRemoteUrl,
  httpsHost,
  normalizeBaseUrl,
  normalizeFnId,
  probeStandard,
  testFnOSConnection,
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
  kind: 'standalone' as ServerKind,
  baseUrl: '',
  fnId: '',
  allowSelfSigned: false,
})

const httpsEnabled = computed(() => Boolean(httpsHost(form.baseUrl)))

onMounted(async () => {
  if (!server.ready) await server.init()
})

onBeforeUnmount(() => {
  void server.clearTemporaryTrustedHost()
})

async function test(): Promise<boolean> {
  if (!form.baseUrl.trim()) {
    ElMessage.warning(t('server.typeRequired'))
    return false
  }
  testing.value = true
  probeMessage.value = ''
  try {
    let baseUrl: string
    try {
      baseUrl = normalizeBaseUrl(form.baseUrl)
    } catch (err) {
      probeOk.value = false
      probeMessage.value = err instanceof Error ? err.message : t('server.typeRequired')
      return false
    }

    const testHost = httpsHost(baseUrl) || null
    await server.setTemporaryTrustedHost(
      form.allowSelfSigned ? testHost : null,
      testHost,
    )

    if (form.kind === 'standalone') {
      const result = await probeStandard(baseUrl)
      if (result.ok && result.kind === 'fnos') {
        probeOk.value = false
        probeMessage.value = t('server.kindMismatchFnos')
        return false
      }
      probeOk.value = result.ok
      if (result.ok) {
        probeMessage.value = t('server.detected', { kind: t('server.kindStandalone') })
        if (!form.name.trim() && result.serverName) form.name = result.serverName
        return true
      }
      probeMessage.value = result.message || t('server.unreachable')
      return false
    }

    let remoteUrl: string | undefined
    if (form.fnId.trim()) {
      try {
        remoteUrl = fnIdToRemoteUrl(normalizeFnId(form.fnId))
      } catch (err) {
        probeOk.value = false
        probeMessage.value = err instanceof Error ? err.message : '请输入正确的 FN ID'
        return false
      }
    }
    const result = await testFnOSConnection({
      baseUrl,
      remoteUrl,
      allowSelfSigned: form.allowSelfSigned,
    })
    probeOk.value = result.ok
    if (result.ok) {
      probeMessage.value = result.directOk ? t('server.fnosDirectOk') : t('server.fnosRemoteOk')
      return true
    }
    probeMessage.value =
      result.remoteMessage ||
      result.directMessage ||
      t('server.unreachable')
    return false
  } catch (err) {
    probeOk.value = false
    probeMessage.value = err instanceof Error ? err.message : t('server.unreachable')
    return false
  } finally {
    await server.clearTemporaryTrustedHost()
    testing.value = false
  }
}

async function save() {
  if (!form.name.trim() || !form.baseUrl.trim()) {
    ElMessage.warning(t('server.typeRequired'))
    return
  }
  let baseUrl: string
  let fnId = ''
  let remoteUrl: string | undefined
  try {
    baseUrl = normalizeBaseUrl(form.baseUrl)
    if (form.kind === 'fnos' && form.fnId.trim()) {
      fnId = normalizeFnId(form.fnId)
      remoteUrl = fnIdToRemoteUrl(fnId)
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.typeRequired'))
    return
  }

  saving.value = true
  try {
    const kind = form.kind
    const fromOnboarding = server.profiles.length === 0
    const profile = await server.addServer({
      name: form.name.trim(),
      kind,
      baseUrl,
      remoteUrl,
      fnId: fnId || undefined,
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

.fn-id-hint {
  width: 100%;
  margin: 4px 0 0;
  color: var(--text-3);
  font-size: 11px;
  line-height: 1.6;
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
