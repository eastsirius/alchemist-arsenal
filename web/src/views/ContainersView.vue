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
          <h2 class="page-title" style="margin: 0">{{ t('module.containers') }}</h2>
          <p class="page-subtitle" style="margin: 6px 0 0">{{ workspace.name }}</p>
        </div>
        <div class="toolbar-spacer" />
        <el-button @click="router.push({ name: 'workspace', params: { id } })">
          {{ t('common.back') }}
        </el-button>
      </div>

      <div class="containers-layout">
        <ContainerTypePanel
          :types="types"
          :workspace-id="id"
          :can-manage="canManage"
          :loading="loadingTypes"
          @create="openCreateType"
          @edit="openEditType"
          @remove="removeType"
        />

        <section class="section-card containers-main">
          <div class="containers-main-head">
            <div style="min-width: 0">
              <h3 class="section-title" style="margin: 0">{{ t('container.treeTitle') }}</h3>
              <p class="section-hint" style="margin: 6px 0 0">{{ t('container.treeHint') }}</p>
            </div>
            <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreateContainer(null)">
              {{ t('container.newContainer') }}
            </el-button>
          </div>

          <el-skeleton v-if="loadingTree" :rows="4" animated />
          <el-empty v-else-if="nodes.length === 0" :description="t('container.emptyTree')">
            <el-button v-if="canManage" type="primary" @click="openCreateContainer(null)">
              {{ t('container.newContainer') }}
            </el-button>
          </el-empty>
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
          />
        </section>
      </div>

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
import ContainerTypePanel from '@/components/containers/ContainerTypePanel.vue'
import ContainerTree from '@/components/containers/ContainerTree.vue'
import ContainerTypeDialog from '@/components/containers/ContainerTypeDialog.vue'
import ContainerEditDialog from '@/components/containers/ContainerEditDialog.vue'
import ContainerMoveDialog from '@/components/containers/ContainerMoveDialog.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const id = ref(Number(route.params.id))
const workspace = ref<Workspace | null>(null)
const loadingWorkspace = ref(false)

const types = ref<ContainerType[]>([])
const loadingTypes = ref(false)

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

onMounted(reloadAll)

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
.containers-layout {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.containers-main {
  min-width: 0;
  min-height: 360px;
}

.containers-main-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

@media (max-width: 720px) {
  .containers-layout {
    grid-template-columns: 1fr;
  }

  .containers-main-head {
    flex-direction: column;
    align-items: stretch;
  }

  .containers-main {
    min-height: 240px;
  }
}
</style>
