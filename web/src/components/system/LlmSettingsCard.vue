<template>
  <div class="section-card">
    <div class="llm-head">
      <div>
        <h3 class="section-title" style="margin: 0">{{ t('system.llmTitle') }}</h3>
        <p class="section-hint llm-hint">{{ t('system.llmHint') }}</p>
      </div>
      <el-tag :type="form.enabled ? 'success' : 'info'" effect="light">
        {{ form.enabled ? t('system.llmEnabled') : t('system.llmDisabled') }}
      </el-tag>
    </div>

    <el-skeleton v-if="loading" :rows="4" animated />

    <template v-else>
      <el-form label-position="top" class="llm-form" @submit.prevent="save">
        <el-form-item :label="t('system.llmEnabledLabel')">
          <el-switch v-model="form.enabled" />
          <span class="llm-switch-hint">{{ t('system.llmEnabledHint') }}</span>
        </el-form-item>

        <el-form-item :label="t('system.llmTemplate')">
          <div class="llm-template-row">
            <el-select v-model="form.config_template" style="width: 180px" @change="onTemplateChange">
              <el-option :label="t('system.llmTemplateDeepSeek')" value="deepseek" />
              <el-option :label="t('system.llmTemplateCustom')" value="custom" />
            </el-select>
            <span class="llm-field-hint">{{ t('system.llmTemplateHint') }}</span>
          </div>
        </el-form-item>

        <el-row :gutter="12">
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmBaseUrl')" required>
              <el-input
                v-model="form.base_url"
                :placeholder="t('system.llmBaseUrlPlaceholder')"
                clearable
                @input="markCustom"
              />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmModel')" required>
              <el-input
                v-model="form.model"
                :placeholder="t('system.llmModelPlaceholder')"
                clearable
                @input="markCustom"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item :label="t('system.llmApiKey')">
          <div class="llm-key-row">
            <el-input
              v-model="form.api_key"
              type="password"
              show-password
              autocomplete="new-password"
              :disabled="form.clear_api_key"
              :placeholder="apiKeyPlaceholder"
            />
            <el-button
              v-if="savedHasKey || form.clear_api_key"
              plain
              :type="form.clear_api_key ? 'warning' : 'danger'"
              @click="toggleClearKey"
            >
              {{ form.clear_api_key ? t('system.llmCancelClearKey') : t('system.llmClearKey') }}
            </el-button>
          </div>
          <p class="llm-field-hint">
            {{ savedHasKey ? t('system.llmApiKeyKeepHint', { hint: form.api_key_hint }) : t('system.llmApiKeyHint') }}
          </p>
        </el-form-item>

        <el-row :gutter="12">
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmVision')">
              <div class="llm-vision-row">
                <el-switch v-model="form.vision_enabled" @change="markCustom" />
                <span class="llm-field-hint">{{ t('system.llmVisionHint') }}</span>
              </div>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmTimeout')">
              <el-input-number
                v-model="form.timeout_seconds"
                :min="5"
                :max="300"
                :step="5"
                controls-position="right"
                style="width: 180px"
                @change="markCustom"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="12">
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmMaxContext')">
              <el-input-number
                v-model="form.max_context_tokens"
                :min="4096"
                :max="2000000"
                :step="1024"
                controls-position="right"
                style="width: 220px"
                @change="markCustom"
              />
              <p class="llm-field-hint">{{ t('system.llmMaxContextHint') }}</p>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('system.llmMaxOutput')">
              <el-input-number
                v-model="form.max_output_tokens"
                :min="0"
                :max="1000000"
                :step="256"
                controls-position="right"
                style="width: 220px"
                @change="markCustom"
              />
              <p class="llm-field-hint">{{ t('system.llmMaxOutputHint') }}</p>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>

      <el-alert
        v-if="testMessage"
        :title="testMessage"
        :type="testOk ? 'success' : 'error'"
        :closable="false"
        show-icon
        class="llm-alert"
      />

      <div class="llm-actions">
        <el-button type="primary" :loading="saving" @click="save">
          {{ t('common.save') }}
        </el-button>
        <el-button :loading="testing" @click="testConnection">
          {{ testing ? t('system.llmTesting') : t('system.llmTest') }}
        </el-button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import {
  errorCode,
  errorMessage,
} from '@/api/client'
import { llmSettingsApi } from '@/api/llm'
import type { LLMConfigTemplate, LLMSettings, LLMSettingsUpdatePayload } from '@/api/types'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const app = useAppStore()

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const savedHasKey = ref(false)
const testOk = ref(false)
const testMessage = ref('')

const DEEPSEEK_PRESET = {
  base_url: 'https://api.deepseek.com',
  model: 'deepseek-flash',
  vision_enabled: true,
  timeout_seconds: 60,
  max_context_tokens: 1000000,
  max_output_tokens: 384000,
} as const

const form = reactive({
  enabled: false,
  base_url: '',
  model: '',
  vision_enabled: false,
  timeout_seconds: 60,
  max_context_tokens: 131072,
  max_output_tokens: 0,
  config_template: 'custom' as LLMConfigTemplate,
  api_key: '',
  api_key_hint: '',
  clear_api_key: false,
})

const apiKeyPlaceholder = computed(() => {
  if (form.clear_api_key) return t('system.llmApiKeyWillClear')
  if (savedHasKey.value) {
    return t('system.llmApiKeyKeepPlaceholder', { hint: form.api_key_hint || '••••' })
  }
  return t('system.llmApiKeyPlaceholder')
})

function applySettings(settings: LLMSettings) {
  form.enabled = Boolean(settings.enabled)
  form.base_url = settings.base_url || ''
  form.model = settings.model || ''
  form.vision_enabled = Boolean(settings.vision_enabled)
  form.timeout_seconds = settings.timeout_seconds || 60
  form.max_context_tokens = settings.max_context_tokens || 131072
  form.max_output_tokens = settings.max_output_tokens ?? 0
  form.config_template = settings.config_template === 'deepseek' ? 'deepseek' : 'custom'
  form.api_key = ''
  form.api_key_hint = settings.api_key_hint || ''
  form.clear_api_key = false
  savedHasKey.value = Boolean(settings.has_api_key)
}

function applyDeepSeekPreset() {
  form.base_url = DEEPSEEK_PRESET.base_url
  form.model = DEEPSEEK_PRESET.model
  form.vision_enabled = DEEPSEEK_PRESET.vision_enabled
  form.timeout_seconds = DEEPSEEK_PRESET.timeout_seconds
  form.max_context_tokens = DEEPSEEK_PRESET.max_context_tokens
  form.max_output_tokens = DEEPSEEK_PRESET.max_output_tokens
}

function onTemplateChange(value: LLMConfigTemplate | string) {
  if (value === 'deepseek') {
    form.config_template = 'deepseek'
    applyDeepSeekPreset()
    ElMessage.success(t('system.llmTemplateApplied'))
    return
  }
  form.config_template = 'custom'
}

function markCustom() {
  if (form.config_template !== 'custom') {
    form.config_template = 'custom'
  }
}

async function load() {
  loading.value = true
  try {
    const settings = await llmSettingsApi.get()
    applySettings(settings)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

function toggleClearKey() {
  if (form.clear_api_key) {
    form.clear_api_key = false
    return
  }
  form.api_key = ''
  form.clear_api_key = true
}

function buildPayload(): LLMSettingsUpdatePayload {
  const payload: LLMSettingsUpdatePayload = {
    enabled: form.enabled,
    base_url: form.base_url.trim(),
    model: form.model.trim(),
    vision_enabled: form.vision_enabled,
    timeout_seconds: form.timeout_seconds,
    max_context_tokens: form.max_context_tokens,
    max_output_tokens: form.max_output_tokens,
    config_template: form.config_template,
  }
  if (form.clear_api_key) {
    payload.clear_api_key = true
  } else if (form.api_key.trim()) {
    payload.api_key = form.api_key.trim()
  }
  return payload
}

function validateForm(): boolean {
  if (!form.base_url.trim() || !form.model.trim()) {
    ElMessage.warning(t('system.llmRequired'))
    return false
  }
  if (!/^https?:\/\//i.test(form.base_url.trim())) {
    ElMessage.warning(t('system.llmInvalidUrl'))
    return false
  }
  if (form.max_context_tokens < 4096 || form.max_context_tokens > 2000000) {
    ElMessage.warning(t('system.llmMaxContextInvalid'))
    return false
  }
  if (
    form.max_output_tokens !== 0 &&
    (form.max_output_tokens < 256 || form.max_output_tokens > 1000000)
  ) {
    ElMessage.warning(t('system.llmMaxOutputInvalid'))
    return false
  }
  if (
    form.max_output_tokens > 0 &&
    form.max_output_tokens >= form.max_context_tokens - 1024
  ) {
    ElMessage.warning(t('system.llmOutputTooLarge'))
    return false
  }
  const hasKey = savedHasKey.value && !form.clear_api_key
  if (form.enabled && !hasKey && !form.api_key.trim()) {
    ElMessage.warning(t('system.llmApiKeyRequired'))
    return false
  }
  return true
}

async function save() {
  if (saving.value || !validateForm()) return
  saving.value = true
  testMessage.value = ''
  try {
    const result = await llmSettingsApi.update(buildPayload())
    applySettings(result)
    ElMessage.success(t('system.llmSaved'))
    await app.loadPublicInfo(true)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}

function translateError(err: unknown): string {
  const code = errorCode(err)
  if (code) {
    const key = `system.llmErrors.${code}`
    const text = t(key)
    if (text !== key) return text
  }
  return errorMessage(err)
}

async function testConnection() {
  if (testing.value || !validateForm()) return
  testing.value = true
  testMessage.value = ''
  try {
    const payload = buildPayload()
    const result = await llmSettingsApi.test(payload)
    testOk.value = result.ok
    testMessage.value = t('system.llmTestSuccess', {
      model: result.model,
      latency: result.latency_ms,
    })
  } catch (err) {
    testOk.value = false
    testMessage.value = translateError(err)
  } finally {
    testing.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.llm-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 14px;
}

.llm-hint {
  margin: 4px 0 0;
}

.llm-form {
  max-width: 760px;
}

.llm-form :deep(.el-form-item) {
  margin-bottom: 14px;
}

.llm-switch-hint {
  margin-left: 10px;
  color: var(--text-3);
  font-size: 12px;
}

.llm-key-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  width: 100%;
}

.llm-key-row .el-input {
  flex: 1 1 240px;
}

.llm-field-hint {
  margin: 4px 0 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.5;
}

.llm-vision-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.llm-vision-row .llm-field-hint {
  margin: 0;
}

.llm-template-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.llm-template-row .llm-field-hint {
  margin: 0;
}

.llm-alert {
  margin-bottom: 12px;
}

.llm-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

@media (max-width: 720px) {
  .llm-form {
    max-width: 100%;
  }
}
</style>
