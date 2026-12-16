<template>
  <div class="page">
    <el-skeleton v-if="loadingWorkspace" :rows="4" animated />

    <el-result v-else-if="!workspace" icon="warning" :title="t('workspace.notFound')">
      <template #extra>
        <el-button type="primary" @click="router.push({ name: 'workspaces' })">
          {{ t('nav.backToWorkspace') }}
        </el-button>
      </template>
    </el-result>

    <template v-else>
      <el-tabs v-model="kind" class="module-tabs" @tab-change="onKindChange">
        <el-tab-pane :label="t('labelTemplate.kindItem')" name="item" />
        <el-tab-pane :label="t('labelTemplate.kindContainer')" name="container" />
      </el-tabs>

      <div class="type-bar">
        <p class="section-hint" style="margin: 0">{{ t('labelTemplate.listHint') }}</p>
        <div class="toolbar-spacer" />
        <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreate">
          {{ t('labelTemplate.create') }}
        </el-button>
      </div>

      <el-skeleton v-if="loading" :rows="3" animated />
      <EmptyState
        v-else-if="templates.length === 0"
        :description="t('labelTemplate.empty')"
      >
        <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreate">
          {{ t('labelTemplate.create') }}
        </el-button>
      </EmptyState>
      <div v-else class="template-grid">
        <article v-for="template in templates" :key="template.id" class="template-card section-card">
          <div class="template-preview-wrap">
            <LabelTemplatePreview
              :paper-size="template.paper_size"
              :orientation="template.orientation"
              :elements="template.elements"
              :kind="template.kind"
              :background="template.background"
              :workspace-id="template.workspace_id"
              :template-id="template.id"
              :updated-at="template.updated_at"
              :alt="template.name"
            />
          </div>
          <div class="template-info">
            <h3>{{ template.name }}</h3>
            <div class="template-meta">
              <el-tag size="small" effect="plain">{{ t('labelTemplate.paperDeliQ1A') }}</el-tag>
              <el-tag size="small" effect="plain">
                {{ template.orientation === 'landscape' ? t('labelTemplate.landscape') : t('labelTemplate.portrait') }}
              </el-tag>
            </div>
            <div class="template-time">{{ formatTime(template.updated_at) }}</div>
          </div>
          <div class="template-actions">
            <el-button size="small" :icon="Edit" :disabled="!canManage" @click="openEdit(template)">
              {{ t('common.edit') }}
            </el-button>
            <el-button
              size="small"
              text
              type="danger"
              :disabled="!canManage"
              @click="removeTemplate(template)"
            >
              {{ t('common.delete') }}
            </el-button>
          </div>
        </article>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Edit, Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { LabelTemplate, LabelTemplateKind, Workspace } from '@/api/types'
import { labelTemplatesApi } from '@/api/label-templates'
import { errorMessage } from '@/api/client'
import { useWorkspaceStore } from '@/stores/workspace'
import LabelTemplatePreview from '@/components/label-templates/LabelTemplatePreview.vue'
import EmptyState from '@/components/base/EmptyState.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const id = ref(Number(route.params.id))
const workspace = ref<Workspace | null>(null)
const loadingWorkspace = ref(false)
const kind = ref<LabelTemplateKind>(route.query.kind === 'container' ? 'container' : 'item')
const templates = ref<LabelTemplate[]>([])
const loading = ref(false)

const canManage = computed(() => workspace.value?.can_manage_data === true)

async function loadWorkspace() {
  loadingWorkspace.value = true
  workspace.value = null
  try {
    workspace.value = await workspaces.get(id.value)
    workspaces.remember(id.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingWorkspace.value = false
  }
}

async function loadTemplates() {
  loading.value = true
  try {
    templates.value = await labelTemplatesApi.list(id.value, kind.value)
  } catch (err) {
    templates.value = []
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

function formatTime(value: string) {
  return new Date(value).toLocaleString()
}

function onKindChange() {
  void router.replace({ query: { ...route.query, kind: kind.value } })
  void loadTemplates()
}

function openCreate() {
  void router.push({
    name: 'workspace-label-template-new',
    params: { id: String(id.value) },
    query: { kind: kind.value },
  })
}

function openEdit(template: LabelTemplate) {
  void router.push({
    name: 'workspace-label-template-edit',
    params: { id: String(id.value), templateId: String(template.id) },
  })
}

async function removeTemplate(template: LabelTemplate) {
  try {
    await ElMessageBox.confirm(
      t('labelTemplate.deleteConfirm', { name: template.name }),
      t('common.delete'),
      { type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await labelTemplatesApi.remove(id.value, template.id)
    ElMessage.success(t('labelTemplate.deleted'))
    await loadTemplates()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function reloadAll() {
  await loadWorkspace()
  await loadTemplates()
}

onMounted(reloadAll)

watch(
  () => route.params.id,
  async (value) => {
    const next = Number(value)
    if (!Number.isFinite(next) || next === id.value) return
    id.value = next
    await reloadAll()
  },
)

watch(
  () => route.query.kind,
  (value) => {
    const next: LabelTemplateKind = value === 'container' ? 'container' : 'item'
    if (next !== kind.value) {
      kind.value = next
      void loadTemplates()
    }
  },
)
</script>

<style scoped>
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
  gap: 16px;
}

.template-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
}

.template-preview-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 200px;
  padding: 12px;
  overflow: hidden;
  border-radius: 10px;
  background: var(--surface-2, rgba(0, 0, 0, 0.04));
}

.template-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.template-info h3 {
  margin: 0;
  overflow: hidden;
  font-size: 15px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.template-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.template-time {
  color: var(--text-3);
  font-size: 12px;
}

.template-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: auto;
}
</style>
