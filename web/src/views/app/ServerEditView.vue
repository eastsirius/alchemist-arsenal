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

      <el-form-item v-if="form.kind !== 'standalone'">
        <el-checkbox v-model="form.allowSelfSigned">{{ t('server.allowSelfSigned') }}</el-checkbox>
      </el-form-item>

      <el-alert v-if="probeMessage" :type="probeOk ? 'success' : 'error'" :closable="false" show-icon>
        {{ probeMessage }}
      </el-alert>

      <p v-if="form.kind !== 'standalone'" class="form-hint">{{ t('server.fnosHint') }}</p>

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
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft } from '@element-plus/icons-vue'
import { useServerStore } from '@/stores/server'
import {
  detectServer,
  normalizeBaseUrl,
  probeFnOS,
  probeStandard,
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

const form = reactive({
  name: '',
  kind: 'auto' as 'auto' | ServerKind,
  baseUrl: '',
  remoteUrl: '',
  allowSelfSigned: false,
})

onMounted(async () => {
  if (!server.ready) await server.init()
  const id = String(route.params.id ?? '')
  if (!id) return
  const profile = server.profiles.find((item) => item.id === id)
  if (!profile) {
    await router.replace({ name: 'app-servers' })
    return
  }
  editing.value = true
  form.name = profile.name
  form.kind = profile.kind
  form.baseUrl = profile.baseUrl
  form.remoteUrl = profile.remoteUrl ?? ''
  form.allowSelfSigned = Boolean(profile.allowSelfSigned)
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
        ElMessage.error(t('server.unreachable'))
        return
      }
      kind = detected
    } else {
      kind = form.kind
    }

    if (editing.value) {
      const id = String(route.params.id)
      await server.updateServer(id, {
        name: form.name.trim(),
        kind,
        baseUrl,
        remoteUrl: form.remoteUrl.trim() || undefined,
        allowSelfSigned: form.allowSelfSigned,
      })
      ElMessage.success(t('server.saved'))
      await router.replace({ name: 'app-servers' })
      return
    }

    const profile = await server.addServer({
      name: form.name.trim(),
      kind,
      baseUrl,
      remoteUrl: form.remoteUrl.trim() || undefined,
      allowSelfSigned: form.allowSelfSigned,
    })
    await server.setActive(profile.id)
    ElMessage.success(t('server.saved'))
    if (kind === 'fnos') {
      await router.replace({ name: 'app-servers' })
    } else {
      await router.replace({ name: 'workspaces' })
    }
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
