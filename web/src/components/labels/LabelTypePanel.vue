<template>
  <aside class="label-type-panel section-card">
    <div class="panel-head">
      <h3 class="section-title">{{ t('label.types') }}</h3>
      <el-button v-if="canManage" :icon="Plus" circle size="small" @click="$emit('create')" />
    </div>

    <el-skeleton v-if="loading" :rows="3" animated />

    <EmptyState v-else-if="types.length === 0" compact :description="t('label.noTypes')">
      <el-button v-if="canManage" type="primary" size="small" @click="$emit('create')">
        {{ t('label.newType') }}
      </el-button>
    </EmptyState>

    <ul v-else class="type-list">
      <li
        v-for="item in types"
        :key="item.id"
        :class="['type-item', { active: item.id === activeId }]"
        @click="$emit('select', item.id)"
      >
        <div class="type-main">
          <span class="type-name">{{ item.name }}</span>
          <span class="type-count">{{ item.label_count }}</span>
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
              <el-dropdown-item command="remove" divided>{{ t('common.delete') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </li>
    </ul>
  </aside>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { MoreFilled, Plus } from '@element-plus/icons-vue'
import type { LabelType } from '@/api/types'
import EmptyState from '@/components/base/EmptyState.vue'

const props = defineProps<{
  types: LabelType[]
  activeId: number | null
  canManage: boolean
  loading: boolean
}>()

const emit = defineEmits<{
  (e: 'select', id: number): void
  (e: 'create'): void
  (e: 'edit', type: LabelType): void
  (e: 'remove', type: LabelType): void
}>()

const { t } = useI18n()

function onCommand(command: string, item: LabelType) {
  if (command === 'edit') emit('edit', item)
  if (command === 'remove') emit('remove', item)
}
</script>

<style scoped>
.label-type-panel {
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
  gap: 6px;
  padding: 9px 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.15s ease;
}

.type-item:hover {
  background: rgba(138, 109, 59, 0.08);
}

.type-item.active {
  background: rgba(138, 109, 59, 0.14);
  font-weight: 600;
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
</style>
