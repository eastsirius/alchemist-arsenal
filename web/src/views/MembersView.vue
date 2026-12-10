<template>
  <div class="page">
    <el-skeleton v-if="loading" :rows="4" animated />

    <el-result v-else-if="!workspace" icon="warning" :title="t('workspace.notFound')">
      <template #extra>
        <el-button type="primary" @click="router.push({ name: 'workspaces' })">{{ t('nav.backToList') }}</el-button>
      </template>
    </el-result>

    <template v-else>
      <div class="toolbar">
        <div>
          <h2 class="page-title" style="margin: 0">{{ t('workspace.members') }}</h2>
          <p class="page-subtitle" style="margin: 6px 0 0">{{ workspace.name }}</p>
        </div>
        <div class="toolbar-spacer" />
        <el-button @click="router.push({ name: 'workspace', params: { id } })">{{ t('common.back') }}</el-button>
      </div>

      <div class="section-card">
        <h3 class="section-title">{{ t('workspace.owner') }}</h3>
        <div class="owner-row">
          <el-avatar :size="34">{{ ownerInitial }}</el-avatar>
          <div>
            <div style="font-weight: 600">{{ members?.owner.display_name || members?.owner.username }}</div>
            <div style="color: var(--arsenal-muted); font-size: 12px">{{ members?.owner.username }}</div>
          </div>
          <RoleTag role="owner" />
        </div>
      </div>

      <div v-if="canManage" class="section-card">
        <h3 class="section-title">{{ t('workspace.invite') }}</h3>
        <p class="section-hint">{{ t('workspace.inviteHint') }}</p>
        <div class="invite-row">
          <el-input v-model="invite.username" :placeholder="t('workspace.inviteUsername')" style="max-width: 260px" />
          <el-select v-model="invite.role" style="width: 150px">
            <el-option v-for="role in assignableRoles" :key="role" :label="t(`role.${role}`)" :value="role" />
          </el-select>
          <el-button type="primary" :loading="inviting" @click="addMember">{{ t('workspace.invite') }}</el-button>
        </div>
      </div>

      <div class="section-card">
        <h3 class="section-title">{{ t('workspace.member') }}</h3>
        <el-table :data="displayMembers" style="width: 100%">
          <el-table-column :label="t('common.username')" prop="username" min-width="140" />
          <el-table-column :label="t('common.displayName')" prop="display_name" min-width="140" />
          <el-table-column :label="t('common.role')" min-width="180">
            <template #default="{ row }">
              <el-select
                v-if="canManage"
                :model-value="row.role"
                size="small"
                style="width: 130px"
                @change="(value: string) => changeRole(row.user_id, value)"
              >
                <el-option v-for="role in assignableRoles" :key="role" :label="t(`role.${role}`)" :value="role" />
              </el-select>
              <RoleTag v-else :role="row.role" />
            </template>
          </el-table-column>
          <el-table-column v-if="canManage" :label="t('common.actions')" width="110" align="right">
            <template #default="{ row }">
              <el-button type="danger" link @click="removeMember(row)">
                {{ t('workspace.remove') }}
              </el-button>
            </template>
          </el-table-column>
          <template #empty>
            <span style="color: var(--arsenal-muted)">{{ t('common.none') }}</span>
          </template>
        </el-table>
      </div>

      <div v-if="canManage && (members?.invites?.length ?? 0) > 0" class="section-card">
        <h3 class="section-title">{{ t('workspace.pendingInvites') }}</h3>
        <el-table :data="members?.invites ?? []" style="width: 100%">
          <el-table-column :label="t('common.username')" prop="username" min-width="160" />
          <el-table-column :label="t('common.role')" min-width="140">
            <template #default="{ row }">
              <RoleTag :role="row.role" />
            </template>
          </el-table-column>
        </el-table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import RoleTag from '@/components/RoleTag.vue'
import api, { errorMessage } from '@/api/client'
import type { MembersResponse, Workspace, WorkspaceMember } from '@/api/types'
import { useWorkspaceStore } from '@/stores/workspace'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()

const id = Number(route.params.id)
const loading = ref(false)
const inviting = ref(false)
const workspace = ref<Workspace | null>(null)
const members = ref<MembersResponse | null>(null)
const invite = reactive({ username: '', role: 'member' })
const assignableRoles = ['admin', 'member', 'invisible']

const canManage = computed(() => workspace.value?.can_manage ?? false)
const ownerInitial = computed(() => {
  const name = members.value?.owner.display_name || members.value?.owner.username || '?'
  return name.slice(0, 1).toUpperCase()
})
const displayMembers = computed(() => {
  const ownerId = members.value?.owner.id
  return (members.value?.members ?? []).filter((m) => m.user_id !== ownerId)
})

async function load() {
  loading.value = true
  try {
    workspace.value = await workspaces.get(id)
    const { data } = await api.get<MembersResponse>(`/workspaces/${id}/members`)
    members.value = data
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function addMember() {
  if (!invite.username.trim()) {
    ElMessage.warning(t('errors.username_required'))
    return
  }
  inviting.value = true
  try {
    await api.post(`/workspaces/${id}/members`, {
      username: invite.username.trim(),
      role: invite.role,
    })
    invite.username = ''
    ElMessage.success(t('workspace.memberAdded'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    inviting.value = false
  }
}

async function changeRole(userId: number, role: string) {
  try {
    await api.patch(`/workspaces/${id}/members/${userId}`, { role })
    ElMessage.success(t('workspace.roleUpdated'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
    await load()
  }
}

async function removeMember(member: WorkspaceMember) {
  try {
    await ElMessageBox.confirm(t('workspace.removeConfirm'), t('common.confirm'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.delete(`/workspaces/${id}/members/${member.user_id}`)
    ElMessage.success(t('workspace.memberRemoved'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}
</script>

<style scoped>
.owner-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.invite-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
</style>
