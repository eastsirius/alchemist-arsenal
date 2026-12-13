<template>
  <aside class="container-type-panel section-card">
    <div class="panel-head">
      <h3 class="section-title">{{ t('container.types') }}</h3>
      <el-button v-if="canManage" :icon="Plus" circle size="small" @click="$emit('create')" />
    </div>

    <el-skeleton v-if="loading" :rows="3" animated />

    <EmptyState v-else-if="types.length === 0" compact :description="t('container.noTypes')">
      <el-button v-if="canManage" type="primary" size="small" @click="$emit('create')">
        {{ t('container.newType') }}
      </el-button>
    </EmptyState>

    <template v-else>
      <ul class="type-list">
        <li v-for="item in types" :key="item.id" class="type-item">
          <ContainerIcon :icon="item.icon" :workspace-id="workspaceId" />
          <div class="type-main">
            <span class="type-name">{{ item.name }}</span>
            <span class="type-count">{{ item.container_count }}</span>
          </div>
          <el-dropdown
            v-if="canManage"
            trigger="click"
            @command="(cmd: string | number | object) => onCommand(String(cmd), item)"
            @click.stop
          >
            <el-button link size="small" :icon="MoreFilled" @click.stop />
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="edit">{{ t('common.edit') }}</el-dropdown-item>
                <el-dropdown-item command="remove" divided :disabled="item.container_count > 0">
                  {{ t('common.delete') }}
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </li>
      </ul>
      <p v-if="canManage && hasInUseType" class="panel-hint">{{ t('container.typeInUseHint') }}</p>
    </template>
  </aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { MoreFilled, Plus } from '@element-plus/icons-vue'
import type { ContainerType } from '@/api/types'
import EmptyState from '@/components/base/EmptyState.vue'
import ContainerIcon from './ContainerIcon.vue'

const props = defineProps<{
  types: ContainerType[]
  workspaceId: number
  canManage: boolean
  loading: boolean
}>()

const emit = defineEmits<{
  (e: 'create'): void
  (e: 'edit', type: ContainerType): void
  (e: 'remove', type: ContainerType): void
}>()

const { t } = useI18n()

const hasInUseType = computed(() => props.types.some((item) => item.container_count > 0))

function onCommand(command: string, item: ContainerType) {
  if (command === 'edit') emit('edit', item)
  if (command === 'remove' && item.container_count === 0) emit('remove', item)
}
</script>

<style scoped>
.container-type-panel {
  min-width: 0;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}

.type-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.type-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 10px;
  border-radius: 8px;
}

.type-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.type-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.type-count {
  flex: none;
  font-size: 12px;
  color: var(--arsenal-muted);
  background: rgba(0, 0, 0, 0.05);
  border-radius: 10px;
  padding: 0 7px;
}

.panel-hint {
  margin: 12px 0 0;
  font-size: 12px;
  color: var(--arsenal-muted);
  line-height: 1.5;
}
</style>
