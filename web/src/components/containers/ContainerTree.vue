<template>
  <el-tree
    :data="nodes"
    node-key="id"
    :props="treeProps"
    default-expand-all
    :expand-on-click-node="false"
    :empty-text="t('container.emptyTree')"
  >
    <template #default="{ data }">
      <div class="container-node">
        <ContainerIcon :icon="data.type.icon" :workspace-id="workspaceId" />
        <span class="node-name">{{ data.name }}</span>
        <el-tag size="small" effect="plain" class="node-type">{{ data.type.name }}</el-tag>
        <span v-if="data.description" class="node-desc">{{ data.description }}</span>
        <span v-if="data.children?.length" class="node-count">{{ data.children.length }}</span>
        <div class="node-actions">
          <el-tooltip :content="t('item.printLabel')" placement="top">
            <el-button link size="small" :icon="Printer" @click.stop="$emit('print', data)" />
          </el-tooltip>
          <template v-if="canManage">
            <el-tooltip :content="t('container.addChild')" placement="top">
              <el-button link size="small" :icon="Plus" @click.stop="$emit('add-child', data)" />
            </el-tooltip>
            <el-tooltip :content="t('common.edit')" placement="top">
              <el-button link size="small" :icon="Edit" @click.stop="$emit('edit', data)" />
            </el-tooltip>
            <el-tooltip :content="t('container.move')" placement="top">
              <el-button link size="small" :icon="Rank" @click.stop="$emit('move', data)" />
            </el-tooltip>
            <el-tooltip :content="t('common.delete')" placement="top">
              <el-button link size="small" type="danger" :icon="Delete" @click.stop="$emit('remove', data)" />
            </el-tooltip>
          </template>
        </div>
      </div>
    </template>
  </el-tree>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Delete, Edit, Plus, Printer, Rank } from '@element-plus/icons-vue'
import type { Container } from '@/api/types'
import ContainerIcon from './ContainerIcon.vue'

defineProps<{
  nodes: Container[]
  workspaceId: number
  canManage: boolean
}>()

defineEmits<{
  (e: 'add-child', container: Container): void
  (e: 'edit', container: Container): void
  (e: 'move', container: Container): void
  (e: 'remove', container: Container): void
  (e: 'print', container: Container): void
}>()

const { t } = useI18n()
const treeProps = { children: 'children', label: 'name' }
</script>

<style scoped>
.container-node {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
  padding-right: 8px;
}

.node-name {
  flex: none;
  max-width: 34%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-type {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  min-width: 56px;
  text-align: center;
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

.container-node:hover .node-actions {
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
    max-width: 45%;
  }
}
</style>
