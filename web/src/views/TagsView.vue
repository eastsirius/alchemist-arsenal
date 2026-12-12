<template>
  <div class="page">
    <el-skeleton v-if="loadingWorkspace" :rows="4" animated />

    <el-result v-else-if="!workspace" icon="warning" :title="t('workspace.notFound')">
      <template #extra>
        <el-button type="primary" @click="router.push({ name: 'workspaces' })">
          {{ t('nav.backToList') }}
        </el-button>
      </template>
    </el-result>

    <template v-else>
      <div class="toolbar">
        <div style="min-width: 0">
          <h2 class="page-title" style="margin: 0">{{ t('module.tags') }}</h2>
          <p class="page-subtitle" style="margin: 6px 0 0">{{ workspace.name }}</p>
        </div>
        <div class="toolbar-spacer" />
        <el-button @click="router.push({ name: 'workspace', params: { id } })">
          {{ t('common.back') }}
        </el-button>
      </div>

      <div class="tags-layout">
        <LabelTypePanel
          :types="types"
          :active-id="activeTypeId"
          :can-manage="canManage"
          :loading="loadingTypes"
          @select="selectType"
          @create="openCreateType"
          @edit="openEditType"
          @remove="removeType"
        />

        <section class="section-card tags-main">
          <template v-if="activeType">
            <div class="tags-main-head">
              <div style="min-width: 0">
                <h3 class="section-title" style="margin: 0">{{ activeType.name }}</h3>
                <p class="section-hint" style="margin: 6px 0 0">
                  {{ activeType.description || t('common.none') }}
                </p>
              </div>
              <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreateLabel(null)">
                {{ t('label.newLabel') }}
              </el-button>
            </div>

            <el-skeleton v-if="loadingTree" :rows="4" animated />
            <el-empty v-else-if="nodes.length === 0" :description="t('label.emptyTree')">
              <el-button v-if="canManage" type="primary" @click="openCreateLabel(null)">
                {{ t('label.newLabel') }}
              </el-button>
            </el-empty>
            <LabelTree
              v-else
              :key="treeKey"
              :nodes="nodes"
              :workspace-id="id"
              :can-manage="canManage"
              @add-child="openCreateLabel"
              @edit="openEditLabel"
              @remove="removeLabel"
            />
          </template>

          <el-empty v-else :description="t('label.selectType')" />
        </section>
      </div>

      <LabelTypeDialog
        v-model="typeDialogVisible"
        :workspace-id="id"
        :type="editingType"
        @saved="onTypeSaved"
      />
      <LabelEditDialog
        v-model="labelDialogVisible"
        :workspace-id="id"
        :type-id="activeTypeId || 0"
        :label="editingLabel"
        :parent-id="presetParentId"
        :nodes="nodes"
        @saved="onLabelSaved"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { Label, LabelType, Workspace } from '@/api/types'
import { labelsApi } from '@/api/labels'
import { errorMessage } from '@/api/client'
import { useWorkspaceStore } from '@/stores/workspace'
import LabelTypePanel from '@/components/labels/LabelTypePanel.vue'
import LabelTree from '@/components/labels/LabelTree.vue'
import LabelTypeDialog from '@/components/labels/LabelTypeDialog.vue'
import LabelEditDialog from '@/components/labels/LabelEditDialog.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const id = ref(Number(route.params.id))
const workspace = ref<Workspace | null>(null)
const loadingWorkspace = ref(false)

const types = ref<LabelType[]>([])
const loadingTypes = ref(false)
const activeTypeId = ref<number | null>(null)

const nodes = ref<Label[]>([])
const loadingTree = ref(false)
const treeKey = ref(0)

const typeDialogVisible = ref(false)
const editingType = ref<LabelType | null>(null)
const labelDialogVisible = ref(false)
const editingLabel = ref<Label | null>(null)
const presetParentId = ref(0)

const canManage = computed(() => workspace.value?.can_manage_data === true)
const activeType = computed(
  () => types.value.find((item) => item.id === activeTypeId.value) ?? null,
)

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

async function loadTypes() {
  loadingTypes.value = true
  try {
    types.value = await labelsApi.listTypes(id.value)
    if (activeTypeId.value && types.value.some((item) => item.id === activeTypeId.value)) {
      syncTypeQuery()
      return
    }
    const queryType = Number(route.query.type)
    if (Number.isFinite(queryType) && types.value.some((item) => item.id === queryType)) {
      activeTypeId.value = queryType
    } else {
      activeTypeId.value = types.value[0]?.id ?? null
    }
    syncTypeQuery()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingTypes.value = false
  }
}

async function loadTree() {
  if (!activeTypeId.value) {
    nodes.value = []
    return
  }
  loadingTree.value = true
  try {
    nodes.value = await labelsApi.tree(id.value, activeTypeId.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingTree.value = false
  }
}

function syncTypeQuery() {
  const current = Number(route.query.type)
  if (activeTypeId.value && current !== activeTypeId.value) {
    router.replace({ query: { ...route.query, type: String(activeTypeId.value) } })
  }
  if (!activeTypeId.value && route.query.type) {
    const query = { ...route.query }
    delete query.type
    router.replace({ query })
  }
}

async function reloadAll() {
  await loadWorkspace()
  await loadTypes()
  await loadTree()
}

function selectType(typeId: number) {
  if (activeTypeId.value === typeId) return
  activeTypeId.value = typeId
  syncTypeQuery()
  loadTree()
}

function openCreateType() {
  editingType.value = null
  typeDialogVisible.value = true
}

function openEditType(type: LabelType) {
  editingType.value = type
  typeDialogVisible.value = true
}

async function onTypeSaved(saved: LabelType) {
  const wasEditing = editingType.value !== null
  editingType.value = null
  await loadTypes()
  if (!wasEditing) {
    activeTypeId.value = saved.id
    syncTypeQuery()
    await loadTree()
  } else {
    await loadTree()
  }
}

async function removeType(type: LabelType) {
  try {
    await ElMessageBox.confirm(
      t('label.deleteTypeConfirm', { name: type.name }),
      t('common.delete'),
      { type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await labelsApi.deleteType(id.value, type.id)
    ElMessage.success(t('label.typeDeleted'))
    await loadTypes()
    await loadTree()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

function openCreateLabel(parent: Label | null) {
  editingLabel.value = null
  presetParentId.value = parent?.id ?? 0
  labelDialogVisible.value = true
}

function openEditLabel(label: Label) {
  editingLabel.value = label
  presetParentId.value = 0
  labelDialogVisible.value = true
}

function descendantCount(label: Label): number {
  let count = 0
  const walk = (list: Label[]) => {
    for (const item of list) {
      count++
      walk(item.children || [])
    }
  }
  walk(label.children || [])
  return count
}

async function removeLabel(label: Label) {
  const children = descendantCount(label)
  const message = children
    ? t('label.deleteLabelConfirm', { name: label.name, count: children })
    : t('label.deleteLabelSimple', { name: label.name })
  try {
    await ElMessageBox.confirm(message, t('common.delete'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await labelsApi.deleteLabel(id.value, label.label_type_id, label.id)
    ElMessage.success(t('label.labelDeleted'))
    await loadTypes()
    await loadTree()
    treeKey.value++
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function onLabelSaved() {
  await Promise.all([loadTypes(), loadTree()])
  treeKey.value++
}

onMounted(reloadAll)

watch(
  () => route.params.id,
  async (value) => {
    const next = Number(value)
    if (!Number.isFinite(next) || next === id.value) return
    id.value = next
    activeTypeId.value = null
    nodes.value = []
    await reloadAll()
  },
)
</script>

<style scoped>
.tags-layout {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.tags-main {
  min-width: 0;
  min-height: 360px;
}

.tags-main-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

@media (max-width: 720px) {
  .tags-layout {
    grid-template-columns: 1fr;
  }

  .tags-main-head {
    flex-direction: column;
    align-items: stretch;
  }

  .tags-main {
    min-height: 240px;
  }
}
</style>
