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
      <el-tabs v-model="tab" class="module-tabs">
        <el-tab-pane :label="t('container.tabContainers')" name="containers">
          <div class="type-bar">
            <p class="section-hint" style="margin: 0">{{ t('container.treeHint') }}</p>
            <div class="toolbar-spacer" />
            <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreateContainer(null)">
              {{ t('container.newContainer') }}
            </el-button>
          </div>

          <section class="section-card containers-main">
            <el-skeleton v-if="loadingTree" :rows="4" animated />
            <EmptyState v-else-if="nodes.length === 0" :description="t('container.emptyTree')" />
            <ContainerTree
              v-else
              :key="treeKey"
              :nodes="nodes"
              :workspace-id="id"
              :can-manage="canManage"
              @add-child="openCreateContainer"
              @edit="openEditContainer"
              @move="openMoveContainer"
              @remove="removeContainer"
              @print="openContainerPrint"
            />
          </section>
        </el-tab-pane>

        <el-tab-pane :label="t('container.tabTypes')" name="types">
          <div class="type-bar">
            <div class="toolbar-spacer" />
            <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreateType">
              {{ t('container.newType') }}
            </el-button>
          </div>

          <el-skeleton v-if="loadingTypes" :rows="3" animated />
          <EmptyState v-else-if="types.length === 0" :description="t('container.noTypes')" />
          <div v-else class="type-grid">
            <article v-for="type in types" :key="type.id" class="type-card">
              <div class="type-card-head">
                <ContainerIcon :icon="type.icon" :workspace-id="id" :size="18" />
                <h3>{{ type.name }}</h3>
                <span class="type-count">{{ type.container_count }}</span>
              </div>
              <p>{{ type.description || t('common.none') }}</p>
              <div v-if="canManage" class="type-card-actions">
                <el-button size="small" @click="openEditType(type)">{{ t('common.edit') }}</el-button>
                <el-button size="small" text type="danger" @click="removeType(type)">
                  {{ t('common.delete') }}
                </el-button>
              </div>
            </article>
          </div>
        </el-tab-pane>
      </el-tabs>

      <ContainerTypeDialog
        v-model="typeDialogVisible"
        :workspace-id="id"
        :type="editingType"
        @saved="onTypeSaved"
      />
      <ContainerEditDialog
        v-model="containerDialogVisible"
        :workspace-id="id"
        :container="editingContainer"
        :parent-id="presetParentId"
        :types="types"
        :nodes="nodes"
        @saved="onContainerSaved"
      />
      <ContainerMoveDialog
        v-model="moveDialogVisible"
        :workspace-id="id"
        :container="movingContainer"
        :nodes="nodes"
        @moved="onContainerMoved"
      />
      <ContainerDetailDialog
        v-model="detailVisible"
        :target="detailTarget"
        :children-count="detailChildrenCount"
      />
      <LabelPrintDialog
        v-model="printVisible"
        :workspace-id="id"
        kind="container"
        :target="printTarget"
        :can-manage-template="canManage"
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
import type { Container, ContainerType, Workspace } from '@/api/types'
import { containersApi } from '@/api/containers'
import { errorMessage } from '@/api/client'
import { useWorkspaceStore } from '@/stores/workspace'
import ContainerIcon from '@/components/containers/ContainerIcon.vue'
import ContainerTree from '@/components/containers/ContainerTree.vue'
import ContainerTypeDialog from '@/components/containers/ContainerTypeDialog.vue'
import ContainerEditDialog from '@/components/containers/ContainerEditDialog.vue'
import ContainerMoveDialog from '@/components/containers/ContainerMoveDialog.vue'
import ContainerDetailDialog from '@/components/containers/ContainerDetailDialog.vue'
import LabelPrintDialog from '@/components/printer/LabelPrintDialog.vue'
import EmptyState from '@/components/base/EmptyState.vue'
import type { ContainerLabelTarget, LabelTarget } from '@/platform/printer/label-template'
import { findContainerEntry, toContainerLabelTarget } from '@/components/containers/containerTarget'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const id = ref(Number(route.params.id))
const workspace = ref<Workspace | null>(null)
const loadingWorkspace = ref(false)

const types = ref<ContainerType[]>([])
const loadingTypes = ref(false)
const tab = ref('containers')

const nodes = ref<Container[]>([])
const loadingTree = ref(false)
const treeKey = ref(0)

const typeDialogVisible = ref(false)
const editingType = ref<ContainerType | null>(null)
const containerDialogVisible = ref(false)
const editingContainer = ref<Container | null>(null)
const presetParentId = ref(0)
const moveDialogVisible = ref(false)
const movingContainer = ref<Container | null>(null)
const printVisible = ref(false)
const printTarget = ref<LabelTarget | null>(null)
const detailVisible = ref(false)
const detailTarget = ref<ContainerLabelTarget | null>(null)
const detailChildrenCount = ref(0)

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

async function loadTypes() {
  loadingTypes.value = true
  try {
    types.value = await containersApi.listTypes(id.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingTypes.value = false
  }
}

async function loadTree() {
  loadingTree.value = true
  try {
    nodes.value = await containersApi.tree(id.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingTree.value = false
  }
}

async function reloadAll() {
  await loadWorkspace()
  await Promise.all([loadTypes(), loadTree()])
}

function openCreateType() {
  editingType.value = null
  typeDialogVisible.value = true
}

function openEditType(type: ContainerType) {
  editingType.value = type
  typeDialogVisible.value = true
}

async function onTypeSaved() {
  editingType.value = null
  await loadTypes()
  await loadTree()
}

async function removeType(type: ContainerType) {
  if (type.container_count > 0) {
    ElMessage.warning(t('container.typeInUseHint'))
    return
  }
  try {
    await ElMessageBox.confirm(
      t('container.deleteTypeConfirm', { name: type.name }),
      t('common.delete'),
      { type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await containersApi.deleteType(id.value, type.id)
    ElMessage.success(t('container.typeDeleted'))
    await loadTypes()
    await loadTree()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

function openCreateContainer(parent: Container | null) {
  editingContainer.value = null
  presetParentId.value = parent?.id ?? 0
  containerDialogVisible.value = true
}

function openEditContainer(container: Container) {
  editingContainer.value = container
  presetParentId.value = 0
  containerDialogVisible.value = true
}

function openMoveContainer(container: Container) {
  movingContainer.value = container
  moveDialogVisible.value = true
}

function openContainerPrint(container: Container) {
  printTarget.value = {
    kind: 'container',
    container: toContainerLabelTarget(container, nodes.value),
  }
  printVisible.value = true
}

function applyRouteContainerQuery() {
  const raw = route.query.container
  const containerId = Number(Array.isArray(raw) ? raw[0] : raw)
  if (!Number.isFinite(containerId) || containerId <= 0) return
  const entry = findContainerEntry(nodes.value, containerId)
  if (!entry) {
    ElMessage.warning(t('scanner.containerNotFound'))
    return
  }
  detailTarget.value = toContainerLabelTarget(entry.container, nodes.value)
  detailChildrenCount.value = entry.container.children?.length ?? 0
  detailVisible.value = true
}

function descendantCount(container: Container): number {
  let count = 0
  const walk = (list: Container[]) => {
    for (const item of list) {
      count++
      walk(item.children || [])
    }
  }
  walk(container.children || [])
  return count
}

async function removeContainer(container: Container) {
  const children = descendantCount(container)
  const message = children
    ? t('container.deleteConfirm', { name: container.name, count: children })
    : t('container.deleteSimple', { name: container.name })
  try {
    await ElMessageBox.confirm(message, t('common.delete'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await containersApi.deleteContainer(id.value, container.id)
    ElMessage.success(t('container.containerDeleted'))
    await Promise.all([loadTypes(), loadTree()])
    treeKey.value++
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function onContainerSaved() {
  await Promise.all([loadTypes(), loadTree()])
  treeKey.value++
}

async function onContainerMoved() {
  await Promise.all([loadTypes(), loadTree()])
  treeKey.value++
}

onMounted(async () => {
  await reloadAll()
  applyRouteContainerQuery()
})

watch(
  () => route.params.id,
  async (value) => {
    const next = Number(value)
    if (!Number.isFinite(next) || next === id.value) return
    id.value = next
    nodes.value = []
    await reloadAll()
  },
)
</script>

<style scoped>
.containers-main {
  min-width: 0;
  min-height: 360px;
}

@media (max-width: 720px) {
  .containers-main {
    min-height: 240px;
  }
}
</style>
