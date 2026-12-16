<template>
  <div class="page template-editor-page">
    <el-skeleton v-if="loading" :rows="5" animated />

    <template v-else>
      <div class="editor-head">
        <el-button :icon="ArrowLeft" @click="goBack">{{ t('common.back') }}</el-button>
        <div class="editor-title">
          <h2>
            {{
              isEdit
                ? t('labelTemplate.editTitle', { name: form.name })
                : t('labelTemplate.createTitle')
            }}
          </h2>
          <el-tag size="small" effect="plain">
            {{ form.kind === 'container' ? t('labelTemplate.kindContainer') : t('labelTemplate.kindItem') }}
          </el-tag>
        </div>
        <div class="toolbar-spacer" />
        <el-button
          type="primary"
          :icon="Check"
          :loading="saving"
          :disabled="!canManage"
          @click="save"
        >
          {{ t('common.save') }}
        </el-button>
      </div>

      <el-alert
        v-if="workspace && !canManage"
        :title="t('labelTemplate.noPermission')"
        type="warning"
        :closable="false"
        show-icon
      />

      <div class="editor-layout">
        <aside class="editor-panel editor-left">
          <TemplateVariablePanel
            :kind="form.kind"
            :has-qr="hasQr"
            @add-variable="addVariableDefault"
            @add-qr="addQr"
          />
        </aside>

        <main class="editor-center">
          <div class="editor-basic">
            <el-form label-position="top" class="basic-form">
              <div v-if="!isEdit" class="kind-field">
                <span class="field-label">{{ t('labelTemplate.kind') }}</span>
                <el-radio-group v-model="form.kind" @change="onKindChanged">
                  <el-radio-button value="item">{{ t('labelTemplate.kindItem') }}</el-radio-button>
                  <el-radio-button value="container">{{ t('labelTemplate.kindContainer') }}</el-radio-button>
                </el-radio-group>
              </div>
              <el-form-item :label="t('labelTemplate.name')" class="name-field">
                <el-input
                  v-model="form.name"
                  maxlength="64"
                  :placeholder="t('labelTemplate.namePlaceholder')"
                />
              </el-form-item>
              <el-form-item :label="t('labelTemplate.paperSize')" class="paper-field">
                <el-select v-model="form.paper_size" disabled>
                  <el-option :value="'deli_q1a'" :label="t('labelTemplate.paperDeliQ1A')" />
                </el-select>
              </el-form-item>
              <el-form-item :label="t('labelTemplate.orientation')" class="orientation-field">
                <el-radio-group v-model="form.orientation" @change="onOrientationChanged">
                  <el-radio-button value="portrait">{{ t('labelTemplate.portrait') }}</el-radio-button>
                  <el-radio-button value="landscape">{{ t('labelTemplate.landscape') }}</el-radio-button>
                </el-radio-group>
              </el-form-item>
            </el-form>
          </div>

          <TemplateBackgroundPanel
            :kind="form.background_kind"
            :builtin-key="form.background_builtin"
            :orientation="form.orientation"
            :width="canvasSize.width"
            :height="canvasSize.height"
            :upload-preview-url="panelUploadPreviewUrl"
            :upload-name="panelUploadName"
            :disabled="!canManage || saving"
            @update:kind="onBackgroundKindChange"
            @update:builtin-key="onBackgroundBuiltinChange"
            @upload-file="onBackgroundFileSelected"
            @remove-background="removeBackground"
          />

          <LabelTemplateCanvas
            :elements="form.elements"
            :paper-size="form.paper_size"
            :orientation="form.orientation"
            :kind="form.kind"
            :selected-id="selectedId"
            :background="canvasBackground"
            :workspace-id="workspaceId"
            :template-id="templateId ?? undefined"
            :updated-at="loadedUpdatedAt"
            :background-url="canvasBackgroundUrl"
            @update:elements="onElementsChange"
            @update:selected-id="selectedId = $event"
            @drop-variable="addVariableAt"
          />

          <p class="canvas-hint">
            {{ t('labelTemplate.canvasSize', { width: canvasSize.width, height: canvasSize.height }) }}
          </p>
        </main>

        <aside class="editor-panel editor-right">
          <div class="panel-title">{{ t('labelTemplate.properties') }}</div>
          <TemplateElementPanel
            :element="selectedElement"
            :kind="form.kind"
            @update="onUpdateSelected"
            @remove="removeSelected"
          />
        </aside>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Check } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type {
  LabelTemplateBackgroundKind,
  LabelTemplateBackgroundPayload,
  LabelTemplateElement,
  LabelTemplateKind,
  LabelTemplateOrientation,
  LabelTemplatePaperSize,
  LabelTemplateTextElement,
  Workspace,
} from '@/api/types'
import { labelTemplateBackgroundUrl, labelTemplatesApi } from '@/api/label-templates'
import { errorMessage } from '@/api/client'
import { useAssetUrl } from '@/platform/asset-url'
import { useWorkspaceStore } from '@/stores/workspace'
import {
  canvasSizeFor,
  createElementId,
  hasQrElement,
} from '@/platform/printer/label-template'
import LabelTemplateCanvas from '@/components/label-templates/LabelTemplateCanvas.vue'
import TemplateBackgroundPanel from '@/components/label-templates/TemplateBackgroundPanel.vue'
import TemplateVariablePanel from '@/components/label-templates/TemplateVariablePanel.vue'
import TemplateElementPanel from '@/components/label-templates/TemplateElementPanel.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const workspaceId = ref(Number(route.params.id))
const templateId = computed(() => {
  const raw = route.params.templateId
  const value = Number(raw)
  return Number.isFinite(value) && value > 0 ? value : null
})
const isEdit = computed(() => templateId.value !== null)

const workspace = ref<Workspace | null>(null)
const loading = ref(false)
const saving = ref(false)
const selectedId = ref<string | null>(null)

const form = reactive({
  kind: (route.query.kind === 'container' ? 'container' : 'item') as LabelTemplateKind,
  name: '',
  paper_size: 'deli_q1a' as LabelTemplatePaperSize,
  orientation: 'portrait' as LabelTemplateOrientation,
  elements: [] as LabelTemplateElement[],
  background_kind: 'none' as LabelTemplateBackgroundKind,
  background_builtin: '',
})

const originalBackgroundKind = ref<LabelTemplateBackgroundKind>('none')
const loadedOrientation = ref<LabelTemplateOrientation>('portrait')
const loadedUpdatedAt = ref('')
const pendingBackgroundFile = ref<File | null>(null)
const pendingBackgroundName = ref('')
const pendingBackgroundPreviewUrl = ref('')

const canManage = computed(() => workspace.value?.can_manage_data === true)
const canvasSize = computed(() => canvasSizeFor(form.paper_size, form.orientation))
const hasQr = computed(() => hasQrElement(form.elements))
const selectedElement = computed(
  () => form.elements.find((el) => el.id === selectedId.value) ?? null,
)
const hasPreservedUpload = computed(
  () =>
    originalBackgroundKind.value === 'upload' &&
    loadedOrientation.value === form.orientation,
)
const savedUploadRawUrl = computed(() => {
  if (!hasPreservedUpload.value || !templateId.value) return ''
  return labelTemplateBackgroundUrl(workspaceId.value, templateId.value, loadedUpdatedAt.value)
})
const savedUploadPreview = useAssetUrl(savedUploadRawUrl)
const panelUploadPreviewUrl = computed(() => {
  if (form.background_kind !== 'upload') return ''
  if (pendingBackgroundPreviewUrl.value) return pendingBackgroundPreviewUrl.value
  if (hasPreservedUpload.value) return savedUploadPreview.value
  return ''
})
const panelUploadName = computed(() => {
  if (form.background_kind !== 'upload') return ''
  if (pendingBackgroundName.value) return pendingBackgroundName.value
  if (hasPreservedUpload.value) return t('labelTemplate.backgroundSavedUpload')
  return ''
})
const canvasBackground = computed(() => ({
  kind: form.background_kind,
  builtin: form.background_kind === 'builtin' ? form.background_builtin : undefined,
}))
const canvasBackgroundUrl = computed<string | null | undefined>(() => {
  if (form.background_kind === 'none') return null
  if (form.background_kind === 'builtin') return undefined
  if (pendingBackgroundPreviewUrl.value) return pendingBackgroundPreviewUrl.value
  if (hasPreservedUpload.value) return undefined
  return null
})

function clamp(value: number, min: number, max: number) {
  return Math.min(Math.max(value, min), Math.max(min, max))
}

function clampElementsToCanvas() {
  const { width: cw, height: ch } = canvasSize.value
  form.elements = form.elements.map((el) => {
    if (el.type === 'qrcode') {
      const size = clamp(el.size, 25, Math.min(cw, ch))
      return {
        ...el,
        size,
        x: clamp(el.x, 0, cw - size),
        y: clamp(el.y, 0, ch - size),
      }
    }
    const width = clamp(el.width, 8, cw)
    const height = clamp(el.height, 8, ch)
    return {
      ...el,
      width,
      height,
      x: clamp(el.x, 0, cw - width),
      y: clamp(el.y, 0, ch - height),
    }
  })
}

async function loadWorkspace() {
  try {
    workspace.value = await workspaces.get(workspaceId.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function loadTemplate() {
  if (!templateId.value) return
  loading.value = true
  try {
    const template = await labelTemplatesApi.get(workspaceId.value, templateId.value)
    form.kind = template.kind
    form.name = template.name
    form.paper_size = template.paper_size
    form.orientation = template.orientation
    form.elements = template.elements.map((el) => ({ ...el }))
    form.background_kind = template.background?.kind ?? 'none'
    form.background_builtin = template.background?.builtin ?? ''
    originalBackgroundKind.value = template.background?.kind ?? 'none'
    loadedOrientation.value = template.orientation
    loadedUpdatedAt.value = template.updated_at
    clearPendingBackground()
    selectedId.value = null
  } catch (err) {
    ElMessage.error(errorMessage(err))
    await router.replace({
      name: 'workspace-label-templates',
      params: { id: String(workspaceId.value) },
    })
  } finally {
    loading.value = false
  }
}

async function reload() {
  loading.value = true
  try {
    await loadWorkspace()
    if (templateId.value) await loadTemplate()
  } finally {
    loading.value = false
  }
}

function onKindChanged() {
  form.elements = []
  selectedId.value = null
}

function onOrientationChanged() {
  clampElementsToCanvas()
  selectedId.value = null
  if (form.background_kind === 'upload') {
    clearPendingBackground()
    form.background_kind = 'none'
    ElMessage.info(t('labelTemplate.backgroundClearedOnOrientation'))
  }
}

function clearPendingBackground() {
  if (pendingBackgroundPreviewUrl.value) {
    URL.revokeObjectURL(pendingBackgroundPreviewUrl.value)
  }
  pendingBackgroundFile.value = null
  pendingBackgroundName.value = ''
  pendingBackgroundPreviewUrl.value = ''
}

function onBackgroundKindChange(kind: LabelTemplateBackgroundKind) {
  if (kind !== 'upload') {
    clearPendingBackground()
  }
  form.background_kind = kind
}

function onBackgroundBuiltinChange(key: string) {
  form.background_builtin = key
}

function onBackgroundFileSelected(file: File) {
  clearPendingBackground()
  pendingBackgroundFile.value = file
  pendingBackgroundName.value = file.name
  pendingBackgroundPreviewUrl.value = URL.createObjectURL(file)
  form.background_kind = 'upload'
}

function removeBackground() {
  clearPendingBackground()
  form.background_kind = 'none'
  form.background_builtin = ''
}

function onElementsChange(elements: LabelTemplateElement[]) {
  form.elements = elements
}

function makeTextElement(variable: string, x: number, y: number): LabelTemplateTextElement {
  const { width: cw, height: ch } = canvasSize.value
  const width = Math.min(cw - 8, form.orientation === 'landscape' ? 140 : 88)
  const height = 28
  return {
    id: createElementId('text'),
    type: 'text',
    variable,
    x: clamp(x, 0, cw - width),
    y: clamp(y, 0, ch - height),
    width,
    height,
    align: 'center',
    font_size: 14,
    bold: false,
  }
}

function addVariableDefault(variable: string) {
  const { height: ch } = canvasSize.value
  const y = Math.min(8 + (form.elements.length % 8) * 26, Math.max(0, ch - 22))
  const element = makeTextElement(variable, 4, y)
  form.elements = [...form.elements, element]
  selectedId.value = element.id
}

function addVariableAt(payload: { variable: string; x: number; y: number }) {
  const element = makeTextElement(payload.variable, payload.x, payload.y)
  form.elements = [...form.elements, element]
  selectedId.value = element.id
}

function addQr() {
  if (hasQr.value) return
  const { width: cw, height: ch } = canvasSize.value
  const size = Math.min(60, cw - 16, ch - 16)
  const element: LabelTemplateElement = {
    id: createElementId('qr'),
    type: 'qrcode',
    x: Math.round((cw - size) / 2),
    y: 8,
    size,
  }
  form.elements = [...form.elements, element]
  selectedId.value = element.id
}

function onUpdateSelected(patch: Partial<LabelTemplateTextElement>) {
  if (!selectedId.value) return
  form.elements = form.elements.map((el) =>
    el.id === selectedId.value && el.type === 'text' ? { ...el, ...patch } : el,
  )
}

function removeSelected() {
  if (!selectedId.value) return
  form.elements = form.elements.filter((el) => el.id !== selectedId.value)
  selectedId.value = null
}

function goBack() {
  void router.push({
    name: 'workspace-label-templates',
    params: { id: String(workspaceId.value) },
    query: { kind: form.kind },
  })
}

function currentBackgroundPayload(): LabelTemplateBackgroundPayload {
  if (form.background_kind === 'builtin') {
    return { kind: 'builtin', builtin: form.background_builtin }
  }
  return { kind: 'none' }
}

async function save() {
  if (!canManage.value || saving.value) return
  const name = form.name.trim()
  if (!name) {
    ElMessage.warning(t('labelTemplate.nameRequired'))
    return
  }
  if (form.elements.length === 0) {
    ElMessage.warning(t('labelTemplate.elementsRequired'))
    return
  }
  if (form.background_kind === 'builtin' && !form.background_builtin) {
    ElMessage.warning(t('labelTemplate.backgroundBuiltinRequired'))
    return
  }
  const pendingFile = form.background_kind === 'upload' ? pendingBackgroundFile.value : null
  if (form.background_kind === 'upload' && !pendingFile && !hasPreservedUpload.value) {
    ElMessage.warning(t('labelTemplate.backgroundFileRequired'))
    return
  }
  saving.value = true
  try {
    const basePayload = {
      name,
      paper_size: form.paper_size,
      orientation: form.orientation,
      elements: form.elements,
    }
    const keepBackground = form.background_kind === 'upload'
    const mustClearUpload =
      originalBackgroundKind.value === 'upload' &&
      loadedOrientation.value !== form.orientation
    const backgroundPayload = currentBackgroundPayload()
    if (templateId.value) {
      const payload: Record<string, unknown> = { ...basePayload }
      if (!keepBackground || mustClearUpload) {
        payload.background = backgroundPayload
      }
      await labelTemplatesApi.update(workspaceId.value, templateId.value, payload)
    } else {
      const created = await labelTemplatesApi.create(workspaceId.value, {
        kind: form.kind,
        ...basePayload,
        background: pendingFile ? { kind: 'none' } : backgroundPayload,
      })
      if (pendingFile) {
        try {
          await labelTemplatesApi.uploadBackground(
            workspaceId.value,
            created.id,
            pendingFile,
            pendingFile.name,
          )
        } catch (uploadError) {
          try {
            await labelTemplatesApi.remove(workspaceId.value, created.id)
          } catch {
            /* ignore rollback failure */
          }
          throw uploadError
        }
      }
    }
    if (templateId.value && pendingFile) {
      await labelTemplatesApi.uploadBackground(
        workspaceId.value,
        templateId.value,
        pendingFile,
        pendingFile.name,
      )
    }
    ElMessage.success(
      templateId.value ? t('labelTemplate.updated') : t('labelTemplate.created'),
    )
    await router.push({
      name: 'workspace-label-templates',
      params: { id: String(workspaceId.value) },
      query: { kind: form.kind },
    })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}

onBeforeUnmount(() => {
  clearPendingBackground()
})

onMounted(reload)

watch(
  () => route.params.id,
  async () => {
    workspaceId.value = Number(route.params.id)
    await reload()
  },
)
</script>

<style scoped>
.template-editor-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.editor-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.editor-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.editor-title h2 {
  margin: 0;
  overflow: hidden;
  font-size: 17px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.editor-layout {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
}

.editor-panel {
  padding: 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
}

.editor-center {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.editor-basic {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
}

.basic-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 16px;
  align-items: flex-end;
}

.basic-form :deep(.el-form-item) {
  margin-bottom: 0;
}

.name-field {
  flex: 1 1 180px;
  min-width: 160px;
}

.paper-field {
  width: 140px;
}

.kind-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  color: var(--text-2);
  font-size: 12px;
}

.panel-title {
  margin-bottom: 10px;
  font-size: 13px;
  font-weight: 600;
}

.canvas-hint {
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  text-align: center;
}

@media (max-width: 980px) {
  .editor-layout {
    grid-template-columns: 1fr;
  }

  .editor-center {
    order: -1;
  }
}
</style>
