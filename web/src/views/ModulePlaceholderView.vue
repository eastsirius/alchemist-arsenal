<template>
  <div class="page">
    <div class="toolbar">
      <div>
        <h2 class="page-title" style="margin: 0">{{ t(`module.${moduleKey}`) }}</h2>
        <p class="page-subtitle" style="margin: 6px 0 0">{{ t(`module.${moduleKey}Desc`) }}</p>
      </div>
      <div class="toolbar-spacer" />
      <el-button @click="router.push({ name: 'workspace', params: { id } })">{{ t('common.back') }}</el-button>
    </div>

    <div class="section-card" style="text-align: center; padding: 64px 24px">
      <el-icon :size="44" color="#8a6d3b"><box /></el-icon>
      <h3 style="margin: 18px 0 8px">{{ t(`module.${moduleKey}`) }}</h3>
      <p style="margin: 0; color: var(--arsenal-muted)">{{ t('module.placeholder') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Box } from '@element-plus/icons-vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const id = Number(route.params.id)
const moduleKey = computed(() => String(route.meta.module || 'items'))
</script>
