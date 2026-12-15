<template>
  <el-drawer
    :model-value="modelValue"
    :title="t('item.detail')"
    size="min(620px, 96vw)"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-skeleton v-if="loading" :rows="5" animated />

    <template v-else-if="item">
      <div class="detail-head">
        <div class="uid-row">
          <span class="uid">{{ item.uid }}</span>
          <el-button link size="small" @click="copyUID">{{ t('item.copyUid') }}</el-button>
        </div>
        <div class="status-row">
          <ItemStatusTag :status="item.display_status" kind="item" />
          <ItemStatusTag :status="item.outbound_status" kind="outbound" />
          <span v-if="item.display_status === 'attached'" class="attach-note">
            {{ t('item.attachedNote') }}
          </span>
          <el-button
            v-if="canPrint && item.display_status !== 'deprecated'"
            size="small"
            type="primary"
            plain
            @click="$emit('print', item)"
          >
            {{ t('item.printLabel') }}
          </el-button>
        </div>
      </div>

      <el-descriptions :column="1" border>
        <el-descriptions-item :label="t('item.class')">{{ item.item_class.name }}</el-descriptions-item>
        <el-descriptions-item :label="t('item.remark')">{{ item.remark || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('item.container')">
          {{ item.container?.path || '—' }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('item.attachedTo')">
          <template v-if="item.attached_to">
            {{ item.attached_to.uid }}{{ item.attached_to.remark ? ` · ${item.attached_to.remark}` : '' }}
          </template>
          <template v-else>—</template>
        </el-descriptions-item>
        <el-descriptions-item :label="t('item.childrenCount')">{{ item.children_count }}</el-descriptions-item>
        <el-descriptions-item :label="t('item.createdAt')">{{ formatTime(item.created_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('item.updatedAt')">{{ formatTime(item.updated_at) }}</el-descriptions-item>
      </el-descriptions>

      <section class="detail-section">
        <ItemLogTimeline :workspace-id="workspaceId" entity-type="item" :entity-id="item.id" />
      </section>
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Item } from '@/api/types'
import { itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import ItemStatusTag from './ItemStatusTag.vue'
import ItemLogTimeline from './ItemLogTimeline.vue'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    workspaceId: number
    itemId: number | null
    canPrint?: boolean
  }>(),
  { canPrint: false },
)

defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'print', item: Item): void
}>()

const { t } = useI18n()
const item = ref<Item | null>(null)
const loading = ref(false)

async function load() {
  if (!props.itemId) return
  loading.value = true
  try {
    item.value = await itemsApi.getItem(props.workspaceId, props.itemId)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

function formatTime(value: string) {
  return new Date(value).toLocaleString()
}

async function copyUID() {
  if (!item.value) return
  try {
    await navigator.clipboard.writeText(item.value.uid)
    ElMessage.success(t('item.uidCopied'))
  } catch {
    ElMessage.info(item.value.uid)
  }
}

watch(
  () => [props.modelValue, props.itemId],
  () => {
    if (props.modelValue && props.itemId) load()
  },
)
</script>

<style scoped>
.detail-head {
  margin-bottom: 16px;
}

.uid-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.uid {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  word-break: break-all;
}

.status-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.attach-note {
  color: var(--arsenal-muted);
  font-size: 12px;
}

.detail-section {
  margin-top: 20px;
}
</style>
