<template>
  <div class="page">
    <div class="toolbar">
      <div>
        <h2 class="page-title">{{ t('nav.workspaces') }}</h2>
        <p class="page-subtitle" style="margin-bottom: 0">{{ t('app.subtitle') }}</p>
      </div>
      <div class="toolbar-spacer" />
      <el-button type="primary" :icon="Plus" @click="dialogVisible = true">
        {{ t('workspace.create') }}
      </el-button>
    </div>

    <el-skeleton v-if="loading" :rows="3" animated />

    <EmptyState v-else-if="workspaces.list.length === 0" :description="t('workspace.empty')" />

    <div v-else class="workspace-grid">
      <article
        v-for="ws in workspaces.list"
        :key="ws.id"
        class="workspace-card"
        @click="openWorkspace(ws.id)"
      >
        <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px">
          <h3>{{ ws.name }}</h3>
          <RoleTag :role="ws.my_role" />
        </div>
        <p>{{ ws.description || t('common.none') }}</p>
        <div class="workspace-card-meta">
          <span>{{ t('workspace.owner') }}：{{ ws.owner_name || '—' }}</span>
        </div>
      </article>
    </div>

    <el-dialog v-model="dialogVisible" :title="t('workspace.create')" width="440px">
      <el-form label-position="top" @submit.prevent="createWorkspace">
        <el-form-item :label="t('workspace.name')">
          <el-input v-model="form.name" :placeholder="t('workspace.namePlaceholder')" maxlength="128" />
        </el-form-item>
        <el-form-item :label="t('workspace.description')">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            :placeholder="t('workspace.descriptionPlaceholder')"
            maxlength="1024"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="creating" @click="createWorkspace">
          {{ t('common.create') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import RoleTag from '@/components/RoleTag.vue'
import { useWorkspaceStore } from '@/stores/workspace'
import { errorMessage } from '@/api/client'
import EmptyState from '@/components/base/EmptyState.vue'

const { t } = useI18n()
const router = useRouter()
const workspaces = useWorkspaceStore()

const loading = ref(false)
const creating = ref(false)
const dialogVisible = ref(false)
const form = reactive({ name: '', description: '' })

onMounted(async () => {
  loading.value = true
  try {
    await workspaces.load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
})

async function createWorkspace() {
  if (!form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  creating.value = true
  try {
    const ws = await workspaces.create(form.name.trim(), form.description)
    dialogVisible.value = false
    form.name = ''
    form.description = ''
    ElMessage.success(t('workspace.created'))
    openWorkspace(ws.id)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    creating.value = false
  }
}

function openWorkspace(id: number) {
  workspaces.remember(id)
  router.push({ name: 'workspace', params: { id: String(id) } })
}
</script>
