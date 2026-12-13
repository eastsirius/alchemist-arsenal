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
      <div class="section-card">
        <div class="members-head">
          <div>
            <h3 class="section-title">{{ t('workspace.member') }}</h3>
            <p class="section-hint">{{ t('workspace.inviteHint') }}</p>
          </div>
          <el-button v-if="canManage" type="primary" :icon="Plus" @click="openAddMember">
            {{ t('workspace.addMember') }}
          </el-button>
        </div>

        <el-table v-if="!isMobile" :data="rows" row-key="key" style="width: 100%">
          <el-table-column :label="t('common.username')" prop="username" min-width="140" />
          <el-table-column :label="t('common.displayName')" prop="display_name" min-width="140" />
          <el-table-column :label="t('common.role')" min-width="160">
            <template #default="{ row }">
              <RoleTag v-if="row.status === 'owner'" role="owner" />
              <el-select
                v-else-if="row.status === 'joined' && canManage"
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
          <el-table-column :label="t('workspace.memberStatus')" width="110">
            <template #default="{ row }">
              <el-tag v-if="row.status === 'pending'" size="small" type="warning" effect="plain">
                {{ t('workspace.pending') }}
              </el-tag>
              <el-tag v-else size="small" type="success" effect="plain">
                {{ t('workspace.joined') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.actions')" min-width="160" align="right">
            <template #default="{ row }">
              <template v-if="row.status === 'joined' && !row.isOwner && canManage">
                <el-button
                  v-if="row.role !== 'invisible'"
                  link
                  type="primary"
                  @click="transferTo(row)"
                >
                  {{ t('workspace.transferAction') }}
                </el-button>
                <el-button link type="danger" @click="removeMember(row)">
                  {{ t('workspace.remove') }}
                </el-button>
              </template>
              <span v-else-if="row.status === 'pending'" class="muted">—</span>
            </template>
          </el-table-column>
          <template #empty>
            <span class="muted">{{ t('common.none') }}</span>
          </template>
        </el-table>

        <div v-else class="member-cards">
          <article v-for="row in rows" :key="row.key" class="member-card">
            <div class="member-card-head">
              <div>
                <b>{{ row.display_name || row.username }}</b>
                <small>{{ row.username }}</small>
              </div>
              <el-tag v-if="row.status === 'pending'" size="small" type="warning" effect="plain">
                {{ t('workspace.pending') }}
              </el-tag>
              <el-tag v-else size="small" type="success" effect="plain">
                {{ t('workspace.joined') }}
              </el-tag>
            </div>

            <div class="member-card-role">
              <span class="member-label">{{ t('common.role') }}</span>
              <RoleTag v-if="row.status === 'owner'" role="owner" />
              <el-select
                v-else-if="row.status === 'joined' && canManage"
                :model-value="row.role"
                size="small"
                style="width: 140px"
                @change="(value: string) => changeRole(row.user_id, value)"
              >
                <el-option v-for="role in assignableRoles" :key="role" :label="t(`role.${role}`)" :value="role" />
              </el-select>
              <RoleTag v-else :role="row.role" />
            </div>

            <div v-if="row.status === 'joined' && !row.isOwner && canManage" class="member-card-actions">
              <el-button
                v-if="row.role !== 'invisible'"
                size="small"
                type="primary"
                plain
                @click="transferTo(row)"
              >
                {{ t('workspace.transferAction') }}
              </el-button>
              <el-button size="small" type="danger" plain @click="removeMember(row)">
                {{ t('workspace.remove') }}
              </el-button>
            </div>
          </article>
        </div>
      </div>

      <el-dialog v-model="memberDialog" :title="t('workspace.addMember')" width="440px">
        <el-form label-position="top" @submit.prevent="addMember">
          <el-form-item :label="t('workspace.inviteUsername')">
            <el-input v-model="invite.username" :placeholder="t('workspace.userNamePlaceholder')" />
          </el-form-item>
          <el-form-item :label="t('workspace.inviteRole')">
            <el-select v-model="invite.role" style="width: 100%">
              <el-option v-for="role in assignableRoles" :key="role" :label="t(`role.${role}`)" :value="role" />
            </el-select>
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="memberDialog = false">{{ t('common.cancel') }}</el-button>
          <el-button type="primary" :loading="inviting" @click="addMember">
            {{ t('workspace.addMember') }}
          </el-button>
        </template>
      </el-dialog>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import RoleTag from '@/components/RoleTag.vue'
import api, { errorMessage } from '@/api/client'
import type { MembersResponse, Workspace } from '@/api/types'
import { useWorkspaceStore } from '@/stores/workspace'
import { useLayout } from '@/platform/layout'

interface MemberRow {
  key: string
  user_id?: number
  username: string
  display_name: string
  role: string
  status: 'owner' | 'joined' | 'pending'
  isOwner: boolean
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const workspaces = useWorkspaceStore()
const { isMobile } = useLayout()

const id = Number(route.params.id)
const loading = ref(false)
const inviting = ref(false)
const memberDialog = ref(false)
const workspace = ref<Workspace | null>(null)
const members = ref<MembersResponse | null>(null)
const invite = reactive({ username: '', role: 'member' })
const assignableRoles = ['admin', 'member', 'invisible']

const canManage = computed(() => workspace.value?.can_manage === true)

const rows = computed<MemberRow[]>(() => {
  const result: MemberRow[] = []
  const data = members.value
  if (!data) return result
  result.push({
    key: 'owner',
    user_id: data.owner.id,
    username: data.owner.username,
    display_name: data.owner.display_name,
    role: 'owner',
    status: 'owner',
    isOwner: true,
  })
  for (const member of data.members ?? []) {
    if (member.user_id === data.owner.id) continue
    result.push({
      key: `user-${member.user_id}`,
      user_id: member.user_id,
      username: member.username,
      display_name: member.display_name,
      role: member.role,
      status: 'joined',
      isOwner: false,
    })
  }
  for (const pending of data.invites ?? []) {
    result.push({
      key: `invite-${pending.username}`,
      username: pending.username,
      display_name: pending.username,
      role: pending.role,
      status: 'pending',
      isOwner: false,
    })
  }
  return result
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

function openAddMember() {
  invite.username = ''
  invite.role = 'member'
  memberDialog.value = true
}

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
    ElMessage.success(t('workspace.memberAdded'))
    memberDialog.value = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    inviting.value = false
  }
}

async function changeRole(userId: number | undefined, role: string) {
  if (!userId) return
  try {
    await api.patch(`/workspaces/${id}/members/${userId}`, { role })
    ElMessage.success(t('workspace.roleUpdated'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
    await load()
  }
}

async function transferTo(row: MemberRow) {
  const name = row.display_name || row.username
  try {
    await ElMessageBox.confirm(
      t('workspace.transferConfirmHint', { name }),
      t('workspace.transfer'),
      { type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await workspaces.transfer(id, row.username)
    ElMessage.success(t('workspace.transferred'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function removeMember(row: MemberRow) {
  if (!row.user_id) return
  try {
    await ElMessageBox.confirm(t('workspace.removeConfirm'), t('common.confirm'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.delete(`/workspaces/${id}/members/${row.user_id}`)
    ElMessage.success(t('workspace.memberRemoved'))
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}
</script>

<style scoped>
.members-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.members-head .section-hint {
  margin: 6px 0 0;
}

.member-cards {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.member-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--canvas);
}

.member-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.member-card-head b {
  display: block;
  font-size: 13px;
}

.member-card-head small {
  display: block;
  color: var(--text-3);
  font-size: 10.5px;
}

.member-card-role {
  display: flex;
  align-items: center;
  gap: 8px;
}

.member-label {
  color: var(--text-3);
  font-size: 11px;
}

.member-card-actions {
  display: flex;
  gap: 6px;
  padding-top: 8px;
  border-top: 1px solid var(--border);
}

@media (max-width: 640px) {
  .members-head {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
