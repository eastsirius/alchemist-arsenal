<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('item.attachTitle')"
    width="520px"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <p class="dialog-hint">
      {{ t('item.attachHint', { name: source?.uid || '' }) }}
    </p>

    <el-select
      v-model="targetId"
      filterable
      remote
      :remote-method="loadCandidates"
      :loading="loading"
      :placeholder="t('item.attachTargetPlaceholder')"
      style="width: 100%"
    >
      <el-option
        v-for="item in candidates"
        :key="item.id"
        :value="item.id"
        :label="optionLabel(item)"
      />
    </el-select>

    <div v-if="target" class="target-card">
      <div><strong>{{ t('item.uid') }}</strong>：{{ target.uid }}</div>
      <div><strong>{{ t('item.class') }}</strong>：{{ target.item_class.name }}</div>
      <div><strong>{{ t('item.container') }}</strong>：{{ target.container?.path || '—' }}</div>
      <div><strong>{{ t('item.outbound') }}</strong>：<ItemStatusTag :status="target.outbound_status" kind="outbound" /></div>
    </div>

    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ t('common.confirm') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { Item } from '@/api/types'
import { itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import ItemStatusTag from './ItemStatusTag.vue'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  source: Item | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const candidates = ref<Item[]>([])
const loading = ref(false)
const saving = ref(false)
const targetId = ref<number | undefined>(undefined)

const target = computed(() => candidates.value.find((item) => item.id === targetId.value) || null)

function optionLabel(item: Item) {
  const remark = item.remark ? ` · ${item.remark}` : ''
  return `${item.uid.slice(0, 8)} · ${item.item_class.name}${remark}`
}

async function loadCandidates(query: string) {
  loading.value = true
  try {
    const result = await itemsApi.listItems(props.workspaceId, {
      q: query,
      show_deprecated: false,
      page: 1,
      page_size: 50,
    })
    candidates.value = result.items.filter((item) => item.id !== props.source?.id)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    targetId.value = undefined
    loadCandidates('')
  },
)

async function submit() {
  const targetItem = targetId.value
  if (!props.source || !targetItem) {
    ElMessage.warning(t('item.attachTargetRequired'))
    return
  }
  saving.value = true
  try {
    await itemsApi.attach(props.workspaceId, props.source.id, targetItem)
    ElMessage.success(t('item.attached'))
    emit('saved')
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.dialog-hint {
  margin: 0 0 12px;
  color: var(--arsenal-muted);
  font-size: 13px;
  line-height: 1.6;
}

.target-card {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.03);
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
}
</style>
