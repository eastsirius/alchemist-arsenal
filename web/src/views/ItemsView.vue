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
      <el-tabs v-model="tab" class="items-tabs module-tabs" @tab-change="onTabChange">
        <el-tab-pane :label="t('item.tabItems')" name="items">
          <div class="filter-card section-card">
            <el-input
              v-model="itemFilters.q"
              clearable
              :placeholder="t('item.searchPlaceholder')"
              class="filter-search"
              @keyup.enter="applyItemFilters"
            />
            <el-select
              v-model="itemFilters.classId"
              clearable
              filterable
              :placeholder="t('item.classFilter')"
              class="filter-select"
            >
              <el-option
                v-for="item in classOptions"
                :key="item.id"
                :value="item.id"
                :label="item.name"
              />
            </el-select>
            <el-tree-select
              v-model="itemFilters.containerId"
              :data="containerOptions"
              clearable
              check-strictly
              default-expand-all
              :render-after-expand="false"
              :placeholder="t('item.containerFilter')"
              class="filter-select"
            />
            <el-select
              v-model="itemFilters.outboundStatus"
              clearable
              :placeholder="t('item.outboundFilter')"
              class="filter-select"
            >
              <el-option :value="'in_stock'" :label="t('item.status.outbound.in_stock')" />
              <el-option :value="'out_stock'" :label="t('item.status.outbound.out_stock')" />
            </el-select>
            <el-checkbox v-model="itemFilters.showDeprecated">
              {{ t('item.showDeprecated') }}
            </el-checkbox>
            <el-button type="primary" :icon="Search" @click="applyItemFilters">
              {{ t('common.search') }}
            </el-button>
            <el-button :icon="Refresh" @click="resetItemFilters">{{ t('common.reset') }}</el-button>
            <div class="toolbar-spacer" />
            <el-button v-if="canManage" type="primary" :icon="Plus" @click="createItemVisible = true">
              {{ t('item.create') }}
            </el-button>
          </div>

          <el-skeleton v-if="loadingItems" :rows="4" animated />
          <EmptyState v-else-if="items.items.length === 0" :description="t('item.empty')" />
          <div v-else class="item-grid">
            <article v-for="item in items.items" :key="item.id" class="item-card section-card">
              <div class="item-card-head">
                <span class="item-uid">{{ item.uid }}</span>
                <div class="item-tags">
                  <ItemStatusTag :status="item.display_status" kind="item" />
                  <ItemStatusTag :status="item.outbound_status" kind="outbound" />
                </div>
              </div>
              <div class="item-class-name">{{ item.item_class.name }}</div>
              <p class="item-remark">{{ item.remark || t('common.none') }}</p>
              <div class="item-meta">
                <span>{{ t('item.container') }}：{{ item.container?.path || '—' }}</span>
                <span v-if="item.attached_to">
                  {{ t('item.attachedTo') }}：{{ item.attached_to.uid.slice(0, 8) }}
                </span>
                <span v-if="item.children_count">
                  {{ t('item.childrenCount') }}：{{ item.children_count }}
                </span>
              </div>
              <div class="item-actions">
                <el-button link size="small" @click="openItemDetail(item)">{{ t('item.detail') }}</el-button>
                <el-button link size="small" @click="openPrint(item)">
                  {{ t('item.printLabel') }}
                </el-button>
                <template v-if="canManage">
                  <template v-if="item.display_status === 'deprecated'">
                    <el-button link size="small" type="success" @click="restoreItem(item)">
                      {{ t('item.actions.restore') }}
                    </el-button>
                  </template>
                  <template v-else-if="item.display_status === 'attached'">
                    <el-button link size="small" @click="openDetach(item)">
                      {{ t('item.actions.detach') }}
                    </el-button>
                    <el-button link size="small" @click="editRemark(item)">{{ t('item.editRemark') }}</el-button>
                  </template>
                  <template v-else>
                    <el-button
                      v-if="item.root_status !== 'deprecated'"
                      link
                      size="small"
                      @click="openStockIn(item)"
                    >
                      {{ t('item.actions.stockIn') }}
                    </el-button>
                    <el-button
                      v-if="item.outbound_status === 'in_stock' && item.root_status !== 'deprecated'"
                      link
                      size="small"
                      @click="stockOutItem(item)"
                    >
                      {{ t('item.actions.stockOut') }}
                    </el-button>
                    <el-button
                      v-if="item.root_status !== 'deprecated'"
                      link
                      size="small"
                      @click="openAttach(item)"
                    >
                      {{ t('item.actions.attach') }}
                    </el-button>
                    <el-button link size="small" @click="editRemark(item)">{{ t('item.editRemark') }}</el-button>
                    <el-button link size="small" type="warning" @click="deprecateItem(item)">
                      {{ t('item.actions.deprecate') }}
                    </el-button>
                  </template>
                </template>
              </div>
            </article>
          </div>

          <div v-if="items.total > 0" class="pager">
            <el-pagination
              layout="prev, pager, next, total"
              :total="items.total"
              :page-size="itemFilters.pageSize"
              :current-page="itemFilters.page"
              @current-change="changeItemPage"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane :label="t('item.tabClasses')" name="classes">
          <div class="filter-card section-card">
            <el-input
              v-model="classFilters.q"
              clearable
              :placeholder="t('itemClass.searchPlaceholder')"
              class="filter-search"
              @keyup.enter="applyClassFilters"
            />
            <el-checkbox v-model="classFilters.showDeprecated">
              {{ t('item.showDeprecated') }}
            </el-checkbox>
            <el-button type="primary" :icon="Search" @click="applyClassFilters">
              {{ t('common.search') }}
            </el-button>
            <el-button :icon="Refresh" @click="resetClassFilters">{{ t('common.reset') }}</el-button>
            <div class="toolbar-spacer" />
            <el-button
              v-if="canManage"
              :icon="MagicStick"
              @click="openSmartClassAdd"
            >
              {{ t('smartItemClass.button') }}
            </el-button>
            <el-button v-if="canManage" type="primary" :icon="Plus" @click="openCreateClass">
              {{ t('itemClass.create') }}
            </el-button>
          </div>

          <el-skeleton v-if="loadingClasses" :rows="4" animated />
          <EmptyState v-else-if="classes.items.length === 0" :description="t('itemClass.empty')" />
          <div v-else class="class-grid">
            <article
              v-for="item in classes.items"
              :key="item.id"
              class="class-card section-card"
              @click="openClassDetail(item)"
            >
              <div class="class-preview">
                <AuthedImage
                  v-if="item.has_preview"
                  :src="classPreviewUrl(item)"
                  :alt="item.name"
                  class="class-preview-img"
                />
                <el-icon v-else :size="30"><Picture /></el-icon>
              </div>
              <div class="class-main">
                <div class="class-head">
                  <h3>{{ item.name }}</h3>
                  <ItemStatusTag :status="item.status" kind="class" />
                </div>
                <p class="class-desc">{{ item.description || t('common.none') }}</p>
                <div class="class-meta">
                  <span>{{ t('itemClass.countValue', { count: item.item_count }) }}</span>
                  <PriceText :cents="item.unit_price_cents" />
                </div>
                <div v-if="item.tags.length" class="class-tags">
                  <el-tag v-for="tag in item.tags" :key="tag.id" size="small" effect="plain">
                    {{ tag.name }}
                  </el-tag>
                </div>
                <div class="class-actions" @click.stop>
                  <el-button link size="small" @click="openClassDetail(item)">
                    {{ t('itemClass.detail') }}
                  </el-button>
                  <template v-if="canManage">
                    <el-button
                      v-if="item.status !== 'deprecated'"
                      link
                      size="small"
                      @click="openEditClass(item)"
                    >
                      {{ t('common.edit') }}
                    </el-button>
                    <el-button
                      v-if="item.status !== 'deprecated'"
                      link
                      size="small"
                      type="warning"
                      @click="deprecateClass(item)"
                    >
                      {{ t('item.actions.deprecate') }}
                    </el-button>
                    <el-button v-else link size="small" type="success" @click="restoreClass(item)">
                      {{ t('item.actions.restore') }}
                    </el-button>
                  </template>
                </div>
              </div>
            </article>
          </div>

          <div v-if="classes.total > 0" class="pager">
            <el-pagination
              layout="prev, pager, next, total"
              :total="classes.total"
              :page-size="classFilters.pageSize"
              :current-page="classFilters.page"
              @current-change="changeClassPage"
            />
          </div>
        </el-tab-pane>
      </el-tabs>

      <ItemCreateDialog
        v-model="createItemVisible"
        :workspace-id="id"
        :classes="classOptions"
        :containers="containers"
        :label-groups="labelGroups"
        @saved="reloadLists"
      />
      <ItemClassDialog
        v-model="classDialogVisible"
        :workspace-id="id"
        :item-class="editingClass"
        :label-groups="labelGroups"
        :prefill="smartPrefill"
        @saved="onClassSaved"
      />
      <SmartItemClassDialog
        v-model="smartClassVisible"
        :workspace-id="id"
        @parsed="onSmartClassParsed"
      />
      <ItemClassDetailDrawer
        v-model="classDetailVisible"
        :workspace-id="id"
        :class-id="detailClassId"
        :can-manage="canManage"
        :reload-token="classDetailToken"
        @edit="openEditClass"
        @changed="reloadLists"
      />
      <ItemDetailDrawer
        v-model="itemDetailVisible"
        :workspace-id="id"
        :item-id="detailItemId"
        @print="openPrint"
      />
      <LabelPrintDialog
        v-model="printVisible"
        :workspace-id="id"
        kind="item"
        :target="printItem ? { kind: 'item', item: printItem } : null"
        :can-manage-template="canManage"
      />
      <ItemAttachDialog
        v-model="attachVisible"
        :workspace-id="id"
        :source="attachSource"
        @saved="reloadLists"
      />
      <ItemDetachDialog
        v-model="detachVisible"
        :workspace-id="id"
        :item="detachItem"
        :containers="containers"
        @saved="reloadLists"
      />
      <ItemStockInDialog
        v-model="stockInVisible"
        :workspace-id="id"
        :item="stockInItem"
        :containers="containers"
        @saved="reloadLists"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { MagicStick, Picture, Plus, Refresh, Search } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type {
  Container,
  Item,
  ItemClass,
  LabelGroup,
  PageResult,
  Workspace,
} from '@/api/types'
import { containersApi } from '@/api/containers'
import { labelsApi } from '@/api/labels'
import { itemClassPreviewUrl, itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'
import { toContainerOptions } from '@/components/items/containerOptions'
import AuthedImage from '@/components/base/AuthedImage.vue'
import EmptyState from '@/components/base/EmptyState.vue'
import ItemStatusTag from '@/components/items/ItemStatusTag.vue'
import PriceText from '@/components/items/PriceText.vue'
import ItemDetailDrawer from '@/components/items/ItemDetailDrawer.vue'
import ItemAttachDialog from '@/components/items/ItemAttachDialog.vue'
import ItemDetachDialog from '@/components/items/ItemDetachDialog.vue'
import ItemStockInDialog from '@/components/items/ItemStockInDialog.vue'
import LabelPrintDialog from '@/components/printer/LabelPrintDialog.vue'
import SmartItemClassDialog from '@/components/items/SmartItemClassDialog.vue'
import type { SmartItemClassPrefill } from '@/components/items/smartPrefill'

const ItemCreateDialog = defineAsyncComponent(() => import('@/components/items/ItemCreateDialog.vue'))
const ItemClassDialog = defineAsyncComponent(() => import('@/components/items/ItemClassDialog.vue'))
const ItemClassDetailDrawer = defineAsyncComponent(
  () => import('@/components/items/ItemClassDetailDrawer.vue'),
)

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()

const id = ref(Number(route.params.id))
const workspace = ref<Workspace | null>(null)
const loadingWorkspace = ref(false)
const tab = ref(String(route.query.tab) === 'classes' ? 'classes' : 'items')

const containers = ref<Container[]>([])
const classOptions = ref<ItemClass[]>([])
const labelGroups = ref<LabelGroup[]>([])
const containerOptions = computed(() => toContainerOptions(containers.value))
const canManage = computed(() => workspace.value?.can_manage_data === true)

const items = ref<PageResult<Item>>({ items: [], total: 0, page: 1, page_size: 20 })
const loadingItems = ref(false)
const itemFilters = reactive({
  q: '',
  classId: undefined as number | undefined,
  containerId: undefined as number | undefined,
  outboundStatus: '',
  showDeprecated: false,
  page: 1,
  pageSize: 20,
})

const classes = ref<PageResult<ItemClass>>({ items: [], total: 0, page: 1, page_size: 20 })
const loadingClasses = ref(false)
const classFilters = reactive({
  q: '',
  showDeprecated: false,
  page: 1,
  pageSize: 20,
})

const createItemVisible = ref(false)
const itemDetailVisible = ref(false)
const detailItemId = ref<number | null>(null)
const attachVisible = ref(false)
const attachSource = ref<Item | null>(null)
const detachVisible = ref(false)
const detachItem = ref<Item | null>(null)
const stockInVisible = ref(false)
const stockInItem = ref<Item | null>(null)
const printVisible = ref(false)
const printItem = ref<Item | null>(null)

const classDialogVisible = ref(false)
const editingClass = ref<ItemClass | null>(null)
const smartClassVisible = ref(false)
const smartPrefill = ref<SmartItemClassPrefill | null>(null)
const classDetailVisible = ref(false)
const detailClassId = ref<number | null>(null)
const classDetailToken = ref(0)

function classPreviewUrl(item: ItemClass) {
  return itemClassPreviewUrl(id.value, item.id, item.updated_at)
}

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

async function fetchAllClasses(): Promise<ItemClass[]> {
  const all: ItemClass[] = []
  let page = 1
  for (;;) {
    const result = await itemsApi.listClasses(id.value, {
      show_deprecated: true,
      page,
      page_size: 100,
    })
    all.push(...result.items)
    if (all.length >= result.total || result.items.length === 0) break
    page++
  }
  return all
}

async function loadClassOptions() {
  try {
    classOptions.value = await fetchAllClasses()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function loadContainers() {
  try {
    containers.value = await containersApi.tree(id.value)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function loadLabelGroups() {
  try {
    const types = await labelsApi.listTypes(id.value)
    const trees = await Promise.all(types.map((type) => labelsApi.tree(id.value, type.id)))
    labelGroups.value = types.map((type, index) => {
      const labels: { id: number; name: string }[] = []
      const walk = (nodes: typeof trees[number]) => {
        for (const node of nodes) {
          labels.push({ id: node.id, name: node.name })
          walk(node.children || [])
        }
      }
      walk(trees[index] || [])
      return { typeId: type.id, typeName: type.name, labels }
    })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function loadItems() {
  loadingItems.value = true
  try {
    items.value = await itemsApi.listItems(id.value, {
      q: itemFilters.q || undefined,
      show_deprecated: itemFilters.showDeprecated,
      class_id: itemFilters.classId || undefined,
      container_id: itemFilters.containerId || undefined,
      outbound_status: itemFilters.outboundStatus || undefined,
      page: itemFilters.page,
      page_size: itemFilters.pageSize,
    })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingItems.value = false
  }
}

async function loadClasses() {
  loadingClasses.value = true
  try {
    classes.value = await itemsApi.listClasses(id.value, {
      q: classFilters.q || undefined,
      show_deprecated: classFilters.showDeprecated,
      page: classFilters.page,
      page_size: classFilters.pageSize,
    })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loadingClasses.value = false
  }
}

async function reloadLists() {
  await Promise.all([loadItems(), loadClasses(), loadClassOptions()])
}

function applyItemFilters() {
  itemFilters.page = 1
  loadItems()
}

function resetItemFilters() {
  itemFilters.q = ''
  itemFilters.classId = undefined
  itemFilters.containerId = undefined
  itemFilters.outboundStatus = ''
  itemFilters.showDeprecated = false
  itemFilters.page = 1
  loadItems()
}

function changeItemPage(page: number) {
  itemFilters.page = page
  loadItems()
}

function applyClassFilters() {
  classFilters.page = 1
  loadClasses()
}

function resetClassFilters() {
  classFilters.q = ''
  classFilters.showDeprecated = false
  classFilters.page = 1
  loadClasses()
}

function changeClassPage(page: number) {
  classFilters.page = page
  loadClasses()
}

function onTabChange(name: string | number) {
  router.replace({ query: { ...route.query, tab: String(name) } })
}

function openItemDetail(item: Item) {
  detailItemId.value = item.id
  itemDetailVisible.value = true
}

function openAttach(item: Item) {
  attachSource.value = item
  attachVisible.value = true
}

function openDetach(item: Item) {
  detachItem.value = item
  detachVisible.value = true
}

function openStockIn(item: Item) {
  stockInItem.value = item
  stockInVisible.value = true
}

function openPrint(item: Item) {
  printItem.value = item
  printVisible.value = true
}

async function promptRemark(title: string, message: string, initial = ''): Promise<string | null> {
  try {
    const result = await ElMessageBox.prompt(message, title, {
      inputType: 'textarea',
      inputValue: initial,
      inputPlaceholder: t('common.optional'),
      inputValidator: () => true,
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    })
    return result.value || ''
  } catch {
    return null
  }
}

async function stockOutItem(item: Item) {
  const remark = await promptRemark(t('item.actions.stockOut'), t('item.stockOutRemark'))
  if (remark === null) return
  try {
    await itemsApi.stockOut(id.value, item.id, remark)
    ElMessage.success(t('item.stockedOut'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function deprecateItem(item: Item) {
  const remark = await promptRemark(t('item.actions.deprecate'), t('item.deprecateRemark'))
  if (remark === null) return
  try {
    await itemsApi.deprecate(id.value, item.id, remark)
    ElMessage.success(t('item.deprecated'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function restoreItem(item: Item) {
  try {
    await ElMessageBox.confirm(t('item.restoreConfirm'), t('item.actions.restore'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await itemsApi.restore(id.value, item.id)
    ElMessage.success(t('item.restored'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function editRemark(item: Item) {
  const remark = await promptRemark(t('item.editRemark'), t('item.remark'), item.remark)
  if (remark === null) return
  try {
    await itemsApi.updateRemark(id.value, item.id, remark)
    ElMessage.success(t('item.remarkUpdated'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

function openCreateClass() {
  editingClass.value = null
  smartPrefill.value = null
  classDialogVisible.value = true
}

function openSmartClassAdd() {
  if (app.smartAddEnabled) {
    smartClassVisible.value = true
    return
  }
  if (!auth.isPlatformAdmin) {
    ElMessage.warning(t('smartItemClass.configureAdminHint'))
    return
  }
  ElMessageBox.confirm(
    t('smartItemClass.configureConfirm'),
    t('smartItemClass.configureTitle'),
    {
      type: 'info',
      confirmButtonText: t('smartItemClass.goConfigure'),
      cancelButtonText: t('common.cancel'),
    },
  )
    .then(() => router.push({ name: 'system' }))
    .catch(() => {})
}

function onSmartClassParsed(payload: SmartItemClassPrefill) {
  smartPrefill.value = payload
  editingClass.value = null
  classDialogVisible.value = true
}

async function openEditClass(item: ItemClass) {
  smartPrefill.value = null
  try {
    editingClass.value = await itemsApi.getClass(id.value, item.id)
    classDialogVisible.value = true
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function onClassSaved() {
  editingClass.value = null
  smartPrefill.value = null
  classDetailToken.value++
  await reloadLists()
}

function openClassDetail(item: ItemClass) {
  detailClassId.value = item.id
  classDetailVisible.value = true
}

async function deprecateClass(item: ItemClass) {
  const remark = await promptRemark(t('item.actions.deprecate'), t('itemClass.deprecateRemark'))
  if (remark === null) return
  try {
    await itemsApi.deprecateClass(id.value, item.id, remark)
    ElMessage.success(t('itemClass.deprecated'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function restoreClass(item: ItemClass) {
  try {
    await ElMessageBox.confirm(t('itemClass.restoreConfirm'), t('item.actions.restore'), {
      type: 'warning',
    })
  } catch {
    return
  }
  try {
    await itemsApi.restoreClass(id.value, item.id)
    ElMessage.success(t('itemClass.restored'))
    await reloadLists()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function reloadAll() {
  await loadWorkspace()
  await Promise.all([loadContainers(), loadLabelGroups(), loadClassOptions(), loadItems(), loadClasses()])
}

function applyRouteItemQuery() {
  const raw = route.query.item
  const itemId = Number(Array.isArray(raw) ? raw[0] : raw)
  if (Number.isFinite(itemId) && itemId > 0) {
    detailItemId.value = itemId
    itemDetailVisible.value = true
  }
}

onMounted(async () => {
  await reloadAll()
  applyRouteItemQuery()
})

watch(classDialogVisible, (visible) => {
  if (!visible) {
    smartPrefill.value = null
  }
})

watch(
  () => route.params.id,
  async (value) => {
    const next = Number(value)
    if (!Number.isFinite(next) || next === id.value) return
    id.value = next
    await reloadAll()
  },
)
</script>

<style scoped>
.items-tabs {
  margin-top: 4px;
}

.filter-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 16px;
}

.filter-search {
  width: 240px;
}

.filter-select {
  width: 180px;
}

.item-grid,
.class-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 12px;
}

.item-card,
.class-card {
  padding: 16px;
  min-width: 0;
}

.item-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.item-uid {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  color: var(--arsenal-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-tags {
  display: flex;
  gap: 6px;
  flex: none;
}

.item-class-name {
  margin-top: 8px;
  font-size: 16px;
  font-weight: 600;
}

.item-remark {
  margin: 4px 0 8px;
  color: var(--arsenal-muted);
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  font-size: 12px;
  color: var(--arsenal-muted);
}

.item-actions,
.class-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
  margin-top: 10px;
  justify-content: flex-end;
}

.class-card {
  display: flex;
  gap: 12px;
  cursor: pointer;
}

.class-preview {
  flex: none;
  width: 72px;
  height: 72px;
  border-radius: 10px;
  background: rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  color: var(--arsenal-muted);
}

.class-preview-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.class-main {
  min-width: 0;
  flex: 1;
}

.class-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.class-head h3 {
  margin: 0;
  font-size: 16px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.class-desc {
  margin: 4px 0 6px;
  color: var(--arsenal-muted);
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.class-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 13px;
  color: var(--arsenal-muted);
}

.class-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 6px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

@media (max-width: 720px) {
  .filter-search,
  .filter-select {
    width: 100%;
  }

  .item-grid,
  .class-grid {
    grid-template-columns: 1fr;
  }

  .class-card {
    align-items: flex-start;
  }

  .class-preview {
    width: 56px;
    height: 56px;
  }

  .item-actions,
  .class-actions {
    justify-content: flex-start;
  }
}
</style>
