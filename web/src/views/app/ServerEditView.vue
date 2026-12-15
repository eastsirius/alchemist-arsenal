<template>
  <div class="page server-edit-page">
    <header class="edit-head">
      <button class="icon-btn" type="button" :aria-label="t('common.back')" @click="router.back()">
        <el-icon><ArrowLeft /></el-icon>
      </button>
      <div>
        <div class="eyebrow">SERVER</div>
        <h1 class="page-title">{{ editing ? t('server.edit') : t('server.add') }}</h1>
      </div>
    </header>

    <el-form label-position="top" class="edit-form" @submit.prevent="save">
      <el-form-item :label="t('server.name')">
        <el-input v-model="form.name" :placeholder="t('server.namePlaceholder')" maxlength="64" />
      </el-form-item>

      <el-form-item :label="t('server.kind')">
        <el-radio-group v-model="form.kind">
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
        <p v-if="legacyRemoteUrl" class="fn-id-hint">
          {{ t('server.legacyRemoteHint', { url: legacyRemoteUrl }) }}
        </p>
      </el-form-item>

      <el-form-item>
        <el-checkbox v-model="form.allowSelfSigned" :disabled="!httpsEnabled">
          {{ t('server.allowSelfSigned') }}
        </el-checkbox>
        <p class="fn-id-hint">{{ t('server.selfSignedHint') }}</p>
      </el-form-item>

      <el-alert v-if="probeMessage" :type="probeOk ? 'success' : 'error'" :closable="false" show-icon>
        {{ probeMessage }}
      </el-alert>

      <p v-if="form.kind === 'fnos'" class="form-hint">{{ t('server.fnosHint') }}</p>

      <footer class="edit-foot">
        <el-button :loading="testing" @click="test">{{ testing ? t('server.testing') : t('server.test') }}</el-button>
        <div class="foot-spacer"></div>
        <el-button @click="router.back()">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
      </footer>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft } from '@element-plus/icons-vue'
import { useServerStore } from '@/stores/server'
import {
  extractFnId,
  fnIdToRemoteUrl,
  httpsHost,
  normalizeBaseUrl,
  normalizeFnId,
  probeStandard,
  testFnOSConnection,
  type ServerKind,
} from '@/connection/servers'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const server = useServerStore()

const editing = ref(false)
const saving = ref(false)
const testing = ref(false)
const probeOk = ref(false)
const probeMessage = ref('')
const legacyRemoteUrl = ref('')

const form = reactive({
  name: '',
  kind: 'standalone' as ServerKind,
  baseUrl: '',
  fnId: '',
  allowSelfSigned: false,
})

const httpsEnabled = computed(() => Boolean(httpsHost(form.baseUrl)))

onBeforeUnmount(() => {
  void server.clearTemporaryTrustedHost()
})

onMounted(async () => {
  if (!server.ready) await server.init()
  const id = String(route.params.id ?? '')
  if (!id) {
    await router.replace({ name: 'app-servers' })
    return
  }
  const profile = server.profiles.find((item) => item.id === id)
  if (!profile) {
    await router.replace(
      server.profiles.length > 0 ? { name: 'app-servers' } : { name: 'server-new' },
    )
    return
  }
  editing.value = true
  form.name = profile.name
  form.kind = profile.kind
  form.baseUrl = profile.baseUrl
  form.fnId = profile.fnId || extractFnId(profile.remoteUrl)
  if (profile.remoteUrl && !form.fnId) {
    legacyRemoteUrl.value = profile.remoteUrl
  }
  form.allowSelfSigned = Boolean(profile.allowSelfSigned)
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
    } else if (legacyRemoteUrl.value) {
      remoteUrl = legacyRemoteUrl.value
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
    if (form.kind === 'fnos') {
      if (form.fnId.trim()) {
        fnId = normalizeFnId(form.fnId)
        remoteUrl = fnIdToRemoteUrl(fnId)
      } else if (legacyRemoteUrl.value) {
        remoteUrl = legacyRemoteUrl.value
      }
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.typeRequired'))
    return
  }

  saving.value = true
  try {
    const id = String(route.params.id)
    await server.updateServer(id, {
      name: form.name.trim(),
      kind: form.kind,
      baseUrl,
      fnId: form.kind === 'fnos' ? fnId || undefined : undefined,
      remoteUrl: form.kind === 'fnos' ? remoteUrl || '' : '',
      allowSelfSigned: form.kind === 'fnos' ? form.allowSelfSigned : false,
    })
    ElMessage.success(t('server.saved'))
    await router.replace({ name: 'app-servers' })
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('server.unreachable'))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.server-edit-page {
  max-width: 720px;
}

.edit-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 18px;
}

.edit-head .page-title {
  margin: 2px 0 0;
  font-size: 23px;
}

.eyebrow {
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
  color: var(--brass);
}

.edit-form {
  padding: 22px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  box-shadow: var(--shadow-1);
}

.fn-id-hint {
  width: 100%;
  margin: 4px 0 0;
  color: var(--text-3);
  font-size: 11px;
  line-height: 1.6;
}

.form-hint {
  margin: 4px 0 16px;
  color: var(--text-3);
  font-size: 11px;
  line-height: 1.7;
}

.edit-foot {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

.foot-spacer {
  flex: 1;
}

@media (max-width: 640px) {
  .edit-form {
    padding: 16px;
  }

  .edit-foot {
    flex-wrap: wrap;
  }

  .edit-foot .el-button {
    flex: 1;
  }

  .foot-spacer {
    display: none;
  }
}
</style>
