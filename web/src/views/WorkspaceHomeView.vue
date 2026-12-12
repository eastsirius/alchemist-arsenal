<template>
  <div class="page">
    <el-skeleton v-if="loading" :rows="4" animated />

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
          <div style="display: flex; align-items: center; flex-wrap: wrap; gap: 10px">
            <h2 class="page-title" style="margin: 0">{{ workspace.name }}</h2>
            <RoleTag :role="workspace.my_role" />
          </div>
          <p class="page-subtitle" style="margin: 8px 0 0">{{ workspace.description || t('common.none') }}</p>
        </div>
        <div class="toolbar-spacer" />
        <el-button @click="router.push({ name: 'workspaces' })">{{ t('nav.backToList') }}</el-button>
        <el-button @click="router.push({ name: 'workspace-members', params: { id: id } })">
          {{ t('workspace.members') }}
        </el-button>
        <el-button
          v-if="workspace.can_manage"
          type="primary"
          @click="router.push({ name: 'workspace-settings', params: { id: id } })"
        >
          {{ t('workspace.settings') }}
        </el-button>
      </div>

      <div class="section-card" style="margin-bottom: 16px">
        <div class="workspace-card-meta" style="font-size: 13px">
          <span>{{ t('workspace.owner') }}：{{ workspace.owner_name || '—' }}</span>
          <span>{{ t('workspace.globalRole') }}：{{ t(`role.${workspace.global_role}`) }}</span>
        </div>
      </div>

      <div class="module-grid">
        <router-link
          v-for="module in modules"
          :key="module.key"
          :to="{ name: `workspace-${module.key}`, params: { id } }"
          class="module-card"
        >
          <h3>{{ t(`module.${module.key}`) }}</h3>
          <p>{{ t(`module.${module.desc}`) }}</p>
          <el-tag v-if="module.ready" size="small" type="success" effect="plain">
            {{ t('module.ready') }}
          </el-tag>
          <el-tag v-else size="small" type="info" effect="plain">
            {{ t('module.placeholder') }}
          </el-tag>
        </router-link>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import RoleTag from '@/components/RoleTag.vue'
import { useWorkspaceStore } from '@/stores/workspace'
import type { Workspace } from '@/api/types'
import { errorMessage } from '@/api/client'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const loading = ref(false)
const workspace = ref<Workspace | null>(null)
const id = ref(Number(route.params.id))

const modules = [
  { key: 'containers', desc: 'containersDesc', ready: true },
  { key: 'tags', desc: 'tagsDesc', ready: true },
  { key: 'items', desc: 'itemsDesc', ready: false },
]

async function load() {
  loading.value = true
  workspace.value = null
  try {
    workspace.value = await workspaces.get(id.value)
    workspaces.remember(id.value)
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
