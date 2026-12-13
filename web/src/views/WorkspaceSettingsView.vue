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

    <el-result
      v-else-if="!workspace.can_manage"
      icon="warning"
      :title="t('errors.owner_required', { defaultValue: '仅军火库所有者可执行此操作' })"
    >
      <template #extra>
        <el-button @click="router.push({ name: 'workspace', params: { id } })">{{ t('common.back') }}</el-button>
      </template>
    </el-result>

    <template v-else>
      <div class="toolbar">
        <h2 class="page-title" style="margin: 0">{{ t('workspace.settings') }}</h2>
        <div class="toolbar-spacer" />
      </div>

      <div class="section-card">
        <h3 class="section-title">{{ t('workspace.title') }}</h3>
        <el-form label-position="top">
          <el-form-item :label="t('workspace.name')">
            <el-input v-model="form.name" maxlength="128" />
          </el-form-item>
          <el-form-item :label="t('workspace.description')">
            <el-input v-model="form.description" type="textarea" :rows="3" maxlength="1024" />
          </el-form-item>
          <el-form-item :label="t('workspace.globalRole')">
            <el-select v-model="form.globalRole" style="width: 240px">
              <el-option v-for="role in assignableRoles" :key="role" :label="t(`role.${role}`)" :value="role" />
            </el-select>
            <div class="section-hint" style="margin: 8px 0 0">{{ t('workspace.globalRoleHint') }}</div>
          </el-form-item>
          <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
        </el-form>
      </div>

      <div class="section-card">
        <h3 class="section-title">{{ t('workspace.transfer') }}</h3>
        <p class="section-hint">{{ t('workspace.transferHint') }}</p>
        <div style="display: flex; gap: 12px; flex-wrap: wrap">
          <el-input v-model="transferUsername" :placeholder="t('workspace.transferTo')" style="max-width: 320px" />
          <el-button type="danger" plain @click="transferDialog = true">{{ t('workspace.transfer') }}</el-button>
        </div>
      </div>

      <div class="section-card danger-zone">
        <h3 class="section-title">{{ t('workspace.dangerZone') }}</h3>
        <p class="section-hint">{{ t('workspace.deleteHint') }}</p>
        <el-button type="danger" @click="deleteDialog = true">{{ t('workspace.deleteTitle') }}</el-button>
      </div>
    </template>

    <el-dialog v-model="transferDialog" :title="t('workspace.transferConfirm')" width="420px">
      <p>{{ t('workspace.transferHint') }}</p>
      <p style="font-weight: 600">{{ transferUsername }}</p>
      <template #footer>
        <el-button @click="transferDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="danger" :loading="transferring" @click="doTransfer">
          {{ t('workspace.transferConfirm') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="deleteDialog" :title="t('workspace.deleteConfirmTitle')" width="460px">
      <p class="section-hint">{{ t('workspace.deleteConfirmHint', { name: workspace?.name || '' }) }}</p>
      <el-input v-model="deleteName" :placeholder="t('workspace.deleteConfirmPlaceholder')" />
      <template #footer>
        <el-button @click="deleteDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button
          type="danger"
          :disabled="deleteName !== (workspace?.name || '')"
          :loading="deleting"
          @click="deleteWorkspace"
        >
          {{ t('workspace.deleteConfirm') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'
import type { Workspace } from '@/api/types'
import { errorMessage } from '@/api/client'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()

const id = Number(route.params.id)
const loading = ref(false)
const saving = ref(false)
const transferring = ref(false)
const transferDialog = ref(false)
const transferUsername = ref('')
const deleting = ref(false)
const deleteDialog = ref(false)
const deleteName = ref('')
const workspace = ref<Workspace | null>(null)
const assignableRoles = ['admin', 'member', 'invisible']

const form = reactive({ name: '', description: '', globalRole: 'invisible' })

watch(deleteDialog, (visible) => {
  if (visible) deleteName.value = ''
})

onMounted(async () => {
  loading.value = true
  try {
    workspace.value = await workspaces.get(id)
    form.name = workspace.value.name
    form.description = workspace.value.description
    form.globalRole = workspace.value.global_role
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
})

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning(t('errors.name_required'))
    return
  }
  saving.value = true
  try {
    workspace.value = await workspaces.update(id, {
      name: form.name.trim(),
      description: form.description,
      global_role: form.globalRole,
    })
    ElMessage.success(t('workspace.updated'))
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}

async function deleteWorkspace() {
  if (!workspace.value || deleteName.value !== workspace.value.name) return
  deleting.value = true
  try {
    await workspaces.remove(id)
    ElMessage.success(t('workspace.deleted'))
    deleteDialog.value = false
    let list = await workspaces.load().catch(() => [])
    if (list.length === 0) {
      await auth.fetchMe()
      list = await workspaces.load().catch(() => [])
    }
    const target = list.find((item) => item.id === workspaces.lastWorkspaceId) ?? list[0]
    if (target) {
      workspaces.remember(target.id)
      await router.replace({ name: 'workspace', params: { id: String(target.id) } })
    } else {
      await router.replace({ name: 'workspaces' })
    }
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    deleting.value = false
  }
}

async function doTransfer() {
  if (!transferUsername.value.trim()) {
    ElMessage.warning(t('errors.username_required'))
    return
  }
  transferring.value = true
  try {
    workspace.value = await workspaces.transfer(id, transferUsername.value.trim())
    transferDialog.value = false
    ElMessage.success(t('workspace.transferred'))
    router.replace({ name: 'workspace', params: { id } })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    transferring.value = false
  }
}
</script>

<style scoped>
.danger-zone {
  border-color: color-mix(in srgb, var(--danger) 35%, var(--border));
}

.danger-zone .section-title {
  color: var(--danger);
}
</style>
