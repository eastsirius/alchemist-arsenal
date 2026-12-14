<template>
  <div class="page">
    <div class="toolbar">
      <h2 class="page-title" style="margin: 0">{{ t('system.title') }}</h2>
    </div>

    <div class="section-card">
      <h3 class="section-title">{{ t('system.accountInfo') }}</h3>
      <el-descriptions :column="isMobile ? 1 : 2" border>
        <el-descriptions-item :label="t('common.username')">{{ auth.user?.username }}</el-descriptions-item>
        <el-descriptions-item :label="t('common.displayName')">{{ auth.user?.display_name }}</el-descriptions-item>
        <el-descriptions-item :label="t('system.authSource')">
          {{ app.authSource === 'fnos' ? t('system.authSourceFnos') : t('system.authSourceLocal') }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('system.mode')">
          {{ app.mode === 'fnos' ? t('system.modeFnos') : t('system.modeStandalone') }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('system.version')">{{ app.version || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('system.locale')">{{ app.locales.join(', ') }}</el-descriptions-item>
        <el-descriptions-item :label="t('system.database')">{{ app.info?.storage.database }}</el-descriptions-item>
        <el-descriptions-item :label="t('system.objectStore')">{{ app.info?.storage.object_store }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <div v-if="isAppBuild" class="section-card">
      <div class="toolbar" style="margin-bottom: 12px">
        <h3 class="section-title" style="margin: 0">{{ t('system.updateTitle') }}</h3>
        <div class="toolbar-spacer" />
        <el-button text :loading="updateChecking" @click="loadUpdateInfo">
          {{ t('system.checkUpdate') }}
        </el-button>
      </div>

      <el-descriptions :column="isMobile ? 1 : 2" border>
        <el-descriptions-item :label="t('system.currentVersion')">
          {{ currentAppVersion || '—' }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('system.latestVersion')">
          {{ latestRelease?.version || '—' }}
        </el-descriptions-item>
        <el-descriptions-item v-if="latestRelease?.publishedAt" :label="t('system.publishedAt')">
          {{ formatDate(latestRelease.publishedAt) }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('system.updateStatus')">
          <el-tag v-if="updateAvailable" type="danger" effect="light">
            {{ t('system.newVersionAvailable') }}
          </el-tag>
          <el-tag v-else-if="latestRelease" type="success" effect="light">
            {{ t('system.upToDate') }}
          </el-tag>
          <span v-else>—</span>
        </el-descriptions-item>
      </el-descriptions>

      <el-alert
        v-if="updateError"
        :title="updateError"
        type="error"
        :closable="false"
        show-icon
        style="margin-top: 16px"
      />

      <template v-if="latestRelease">
        <h4 style="margin: 20px 0 8px">{{ t('system.releaseNotes') }}</h4>
        <MarkdownView :content="latestRelease.changelog || t('system.noReleaseNotes')" />
        <div style="margin-top: 16px; display: flex; flex-wrap: wrap; gap: 12px; align-items: center">
          <el-button
            v-if="updateAvailable && latestRelease.apk"
            type="primary"
            :loading="downloading"
            @click="upgrade"
          >
            {{ t('system.upgradeNow') }}
          </el-button>
          <el-button v-else-if="!latestRelease.apk" @click="openReleasePage">
            {{ t('system.openReleasePage') }}
          </el-button>
          <span v-else style="color: var(--arsenal-muted)">{{ t('system.upToDate') }}</span>
        </div>
        <el-progress
          v-if="downloading"
          :percentage="downloadPercent"
          :status="downloadPercent >= 100 ? 'success' : undefined"
          style="margin-top: 12px"
        />
      </template>
      <el-empty
        v-else-if="!updateChecking && !updateError"
        :description="t('system.noRelease')"
        :image-size="80"
      />
      <div v-if="!latestRelease && !updateChecking" style="margin-top: 12px">
        <el-button @click="openReleasePage">{{ t('system.openReleasePage') }}</el-button>
      </div>
    </div>

    <div v-if="auth.canToggleSuperAdmin" class="section-card">
      <h3 class="section-title">{{ t('system.superAdminMode') }}</h3>
      <p class="section-hint">{{ t('system.superAdminHint') }}</p>
      <div style="display: flex; align-items: center; gap: 12px">
        <el-switch v-model="superEnabled" :loading="togglingSuper" @change="onSuperChange" />
        <span>{{ superEnabled ? t('system.superAdminEnabled') : t('system.superAdminDisabled') }}</span>
      </div>
    </div>

    <div v-if="app.mode === 'standalone'" class="section-card">
      <h3 class="section-title">{{ t('auth.changePassword') }}</h3>
      <el-form label-position="top" style="max-width: 420px">
        <el-form-item :label="t('auth.oldPassword')">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('auth.newPassword')">
          <el-input v-model="passwordForm.newPassword" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('auth.confirmPassword')">
          <el-input v-model="passwordForm.confirm" type="password" show-password />
        </el-form-item>
        <el-button type="primary" :loading="changingPassword" @click="changePassword">
          {{ t('common.save') }}
        </el-button>
      </el-form>
    </div>

    <div v-if="canManageUsers" class="section-card">
      <div class="toolbar" style="margin-bottom: 12px">
        <h3 class="section-title" style="margin: 0">{{ t('system.users') }}</h3>
        <div class="toolbar-spacer" />
        <el-button type="primary" @click="createDialog = true">{{ t('system.createUser') }}</el-button>
      </div>
      <el-table :data="users" style="width: 100%">
        <el-table-column :label="t('common.username')" prop="username" min-width="140" />
        <el-table-column :label="t('common.displayName')" prop="display_name" min-width="140" />
        <el-table-column :label="t('common.status')" width="120">
          <template #default="{ row }">
            <el-switch
              :model-value="!row.is_disabled"
              :disabled="row.username === 'admin'"
              @change="(value: boolean) => setDisabled(row, !value)"
            />
          </template>
        </el-table-column>
        <el-table-column :label="t('system.lastLogin')" min-width="180">
          <template #default="{ row }">
            {{ row.last_login_at ? formatTime(row.last_login_at) : t('system.never') }}
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="140" align="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="resetPassword(row)">{{ t('system.resetPassword') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="createDialog" :title="t('system.createUser')" width="440px">
      <el-form label-position="top">
        <el-form-item :label="t('common.username')">
          <el-input v-model="createForm.username" />
        </el-form-item>
        <el-form-item :label="t('common.displayName')">
          <el-input v-model="createForm.displayName" :placeholder="t('common.optional')" />
        </el-form-item>
        <el-form-item :label="t('common.password')">
          <el-input v-model="createForm.password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="creatingUser" @click="createUser">{{ t('common.create') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import native from '@native'
import api, { errorMessage } from '@/api/client'
import type { User } from '@/api/types'
import MarkdownView from '@/components/markdown/MarkdownView.vue'
import { useAppStore } from '@/stores/app'
import { useLayout } from '@/platform/layout'
import { isAppBuild } from '@/platform/target'
import { checkForUpdate, type UpdateCheckResult } from '@/platform/update'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const app = useAppStore()
const { isMobile } = useLayout()
const auth = useAuthStore()

const superEnabled = ref(auth.superAdminMode)
const togglingSuper = ref(false)
const changingPassword = ref(false)
const passwordForm = reactive({ oldPassword: '', newPassword: '', confirm: '' })

const users = ref<User[]>([])
const createDialog = ref(false)
const creatingUser = ref(false)
const createForm = reactive({ username: '', displayName: '', password: '' })

const canManageUsers = computed(() => app.mode === 'standalone' && auth.isPlatformAdmin)

const currentAppVersion = ref('')
const updateChecking = ref(false)
const updateError = ref('')
const updateResult = ref<UpdateCheckResult | null>(null)
const downloading = ref(false)
const downloadPercent = ref(0)
let disposeProgress: (() => void) | null = null

const latestRelease = computed(() => updateResult.value?.latest ?? null)
const updateAvailable = computed(() => updateResult.value?.updateAvailable ?? false)

onMounted(async () => {
  if (!app.loaded) {
    try {
      await app.loadPublicInfo()
    } catch (err) {
      ElMessage.error(errorMessage(err))
    }
  }
  superEnabled.value = auth.superAdminMode
  if (canManageUsers.value) {
    await loadUsers()
  }
  if (isAppBuild) {
    try {
      const info = await native.appVersion()
      currentAppVersion.value = info.version
    } catch {
      currentAppVersion.value = app.version
    }
    disposeProgress = await native.onApkDownloadProgress((percent) => {
      downloadPercent.value = percent
    })
    await loadUpdateInfo()
  }
})

onUnmounted(() => {
  disposeProgress?.()
  disposeProgress = null
})

async function loadUpdateInfo() {
  if (!isAppBuild) return
  updateChecking.value = true
  updateError.value = ''
  try {
    if (!currentAppVersion.value) {
      const info = await native.appVersion()
      currentAppVersion.value = info.version
    }
    updateResult.value = await checkForUpdate(currentAppVersion.value || '0.0.0')
  } catch (err) {
    updateResult.value = null
    updateError.value = `${t('system.updateCheckFailed')}：${errorMessage(err)}`
  } finally {
    updateChecking.value = false
  }
}

async function upgrade() {
  const release = latestRelease.value
  if (!release?.apk) {
    ElMessage.warning(t('system.noApk'))
    return
  }
  try {
    const allowed = await native.canInstallPackages()
    if (!allowed) {
      await ElMessageBox.confirm(t('system.installPermissionHint'), t('system.installPermissionTitle'), {
        confirmButtonText: t('system.goSettings'),
        cancelButtonText: t('common.cancel'),
        type: 'warning',
      })
      await native.openInstallSettings()
      return
    }
  } catch {
    return
  }

  downloading.value = true
  downloadPercent.value = 0
  try {
    await native.downloadAndInstallApk({
      url: release.apk.url,
      fileName: release.apk.name || `alchemist-arsenal-${release.version}.apk`,
    })
    ElMessage.success(t('system.installStarted'))
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    downloading.value = false
  }
}

function openReleasePage() {
  const url =
    latestRelease.value?.pageUrl ||
    'https://github.com/eastsirius/alchemist-arsenal/releases/latest'
  window.open(url, '_blank', 'noopener,noreferrer')
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}

async function loadUsers() {
  try {
    const { data } = await api.get<User[]>('/admin/users')
    users.value = data
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

async function onSuperChange(value: boolean) {
  togglingSuper.value = true
  try {
    const enabled = await auth.toggleSuperAdmin(value)
    superEnabled.value = enabled
    ElMessage.success(enabled ? t('system.superAdminEnabled') : t('system.superAdminDisabled'))
  } catch (err) {
    superEnabled.value = !value
    ElMessage.error(errorMessage(err))
  } finally {
    togglingSuper.value = false
  }
}

async function changePassword() {
  if (passwordForm.newPassword.length < 8) {
    ElMessage.warning(t('auth.passwordTooShort'))
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirm) {
    ElMessage.warning(t('auth.passwordMismatch'))
    return
  }
  changingPassword.value = true
  try {
    await auth.changePassword(passwordForm.oldPassword, passwordForm.newPassword)
    ElMessage.success(t('auth.passwordChanged'))
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirm = ''
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    changingPassword.value = false
  }
}

async function createUser() {
  if (!createForm.username.trim() || createForm.password.length < 8) {
    ElMessage.warning(t('errors.invalid_request'))
    return
  }
  creatingUser.value = true
  try {
    await api.post('/admin/users', {
      username: createForm.username.trim(),
      display_name: createForm.displayName,
      password: createForm.password,
    })
    createDialog.value = false
    createForm.username = ''
    createForm.displayName = ''
    createForm.password = ''
    ElMessage.success(t('system.userCreated'))
    await loadUsers()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    creatingUser.value = false
  }
}

async function setDisabled(user: User, disabled: boolean) {
  try {
    await api.patch(`/admin/users/${user.id}`, { is_disabled: disabled })
    ElMessage.success(t('system.userUpdated'))
    await loadUsers()
  } catch (err) {
    ElMessage.error(errorMessage(err))
    await loadUsers()
  }
}

async function resetPassword(user: User) {
  try {
    const result = await ElMessageBox.prompt(t('system.resetPassword'), user.username, {
      inputType: 'password',
      inputPlaceholder: t('common.password'),
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    })
    const value = (result as { value: string }).value
    if (!value || value.length < 8) {
      ElMessage.warning(t('auth.passwordTooShort'))
      return
    }
    await api.patch(`/admin/users/${user.id}`, { password: value })
    ElMessage.success(t('system.userUpdated'))
  } catch {
    /* 取消 */
  }
}

function formatTime(value: string) {
  return new Date(value).toLocaleString('zh-CN')
}
</script>
