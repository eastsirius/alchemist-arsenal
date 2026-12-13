<template>
  <div class="page">
    <el-skeleton v-if="loading" :rows="4" animated />

    <el-result v-else-if="!workspace" icon="warning" :title="t('workspace.notFound')">
      <template #extra>
        <el-button type="primary" @click="router.push({ name: 'workspaces' })">
          {{ t('nav.backToWorkspace') }}
        </el-button>
      </template>
    </el-result>

    <template v-else>
      <div class="stat-grid">
        <div class="stat-tile">
          <span>{{ t('stats.itemsTotal') }}</span>
          <b>{{ stats?.item_total ?? 0 }}</b>
          <small>{{ t('stats.itemUnit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.inUse') }}</span>
          <b>{{ stats?.item_in_use ?? 0 }}</b>
          <small>{{ t('stats.itemUnit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.outStock') }}</span>
          <b>{{ stats?.item_out_stock ?? 0 }}</b>
          <small>{{ t('stats.itemUnit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.deprecated') }}</span>
          <b>{{ stats?.item_deprecated ?? 0 }}</b>
          <small>{{ t('stats.itemUnit') }}</small>
        </div>
      </div>

      <div class="stat-grid" style="margin-top: 12px">
        <div class="stat-tile">
          <span>{{ t('stats.itemClasses') }}</span>
          <b>{{ stats?.item_classes ?? 0 }}</b>
          <small>{{ t('stats.unit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.containers') }}</span>
          <b>{{ stats?.containers ?? 0 }}</b>
          <small>{{ t('stats.unit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.labels') }}</span>
          <b>{{ stats?.labels ?? 0 }}</b>
          <small>{{ t('stats.unit') }}</small>
        </div>
        <div class="stat-tile">
          <span>{{ t('stats.members') }}</span>
          <b>{{ stats?.members ?? 0 }}</b>
          <small>{{ t('stats.personUnit') }}</small>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import api, { errorMessage } from '@/api/client'
import type { Workspace, WorkspaceStats } from '@/api/types'
import { useWorkspaceStore } from '@/stores/workspace'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const loading = ref(false)
const workspace = ref<Workspace | null>(null)
const stats = ref<WorkspaceStats | null>(null)
const id = ref(Number(route.params.id))

async function load() {
  loading.value = true
  workspace.value = null
  stats.value = null
  try {
    workspace.value = await workspaces.get(id.value)
    workspaces.remember(id.value)
    const { data } = await api.get<WorkspaceStats>(`/workspaces/${id.value}/stats`)
    stats.value = data
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)

watch(
  () => route.params.id,
  (value) => {
    const next = Number(value)
    if (Number.isFinite(next) && next !== id.value) {
      id.value = next
      load()
    }
  },
)
</script>
