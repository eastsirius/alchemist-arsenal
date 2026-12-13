<template>
  <div class="page entry-page">
    <el-skeleton :rows="4" animated />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useWorkspaceStore } from '@/stores/workspace'
import { errorMessage } from '@/api/client'

const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()
const workspaces = useWorkspaceStore()

onMounted(async () => {
  try {
    let list = await workspaces.load()
    if (list.length === 0) {
      await auth.fetchMe()
      list = await workspaces.load()
    }
    const target = list.find((item) => item.id === workspaces.lastWorkspaceId) ?? list[0]
    if (!target) {
      ElMessage.error(t('workspace.empty'))
      return
    }
    workspaces.remember(target.id)
    await router.replace({ name: 'workspace', params: { id: String(target.id) } })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
})
</script>

<style scoped>
.entry-page {
  padding-top: 48px;
}
</style>
