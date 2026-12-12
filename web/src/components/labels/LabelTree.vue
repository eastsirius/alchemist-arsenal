<template>
  <el-tree
    :data="nodes"
    node-key="id"
    :props="treeProps"
    default-expand-all
    :expand-on-click-node="false"
    :empty-text="t('label.emptyTree')"
  >
    <template #default="{ data }">
      <div class="label-node">
        <LabelIcon :icon="data.icon" :workspace-id="workspaceId" />
        <span class="node-name">{{ data.name }}</span>
        <span v-if="data.description" class="node-desc">{{ data.description }}</span>
        <span v-if="data.children?.length" class="node-count">{{ data.children.length }}</span>
        <div v-if="canManage" class="node-actions">
          <el-button link size="small" @click.stop="$emit('add-child', data)">
            {{ t('label.addChild') }}
          </el-button>
          <el-button link size="small" @click.stop="$emit('edit', data)">
            {{ t('common.edit') }}
          </el-button>
          <el-button link size="small" type="danger" @click.stop="$emit('remove', data)">
            {{ t('common.delete') }}
          </el-button>
        </div>
      </div>
    </template>
  </el-tree>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Label } from '@/api/types'
import LabelIcon from './LabelIcon.vue'

defineProps<{
  nodes: Label[]
  workspaceId: number
  canManage: boolean
}>()

defineEmits<{
  (e: 'add-child', label: Label): void
  (e: 'edit', label: Label): void
  (e: 'remove', label: Label): void
}>()

const { t } = useI18n()
const treeProps = { children: 'children', label: 'name' }
</script>

<style scoped>
.label-node {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
  padding-right: 8px;
}

.node-name {
  flex: none;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-desc {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--arsenal-muted);
  font-size: 12px;
}

.node-count {
  flex: none;
  font-size: 12px;
  color: var(--arsenal-muted);
  background: rgba(0, 0, 0, 0.05);
  border-radius: 10px;
  padding: 0 7px;
}

.node-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: 2px;
  opacity: 0;
  transition: opacity 0.15s ease;
}

.label-node:hover .node-actions {
  opacity: 1;
}

@media (max-width: 720px) {
  .node-desc {
    display: none;
  }

  .node-actions {
    opacity: 1;
  }

  .node-name {
    max-width: 55%;
  }
}
</style>
