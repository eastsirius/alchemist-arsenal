<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('item.detachTitle')"
    width="480px"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <p class="dialog-hint">{{ t('item.detachHint') }}</p>
    <el-form label-position="top" @submit.prevent="submit">
      <el-form-item :label="t('item.statusLabel')">
        <el-select v-model="status" style="width: 100%">
          <el-option :value="'normal'" :label="t('item.status.item.normal')" />
          <el-option :value="'deprecated'" :label="t('item.status.item.deprecated')" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('item.container')" required>
        <el-tree-select
          v-model="containerId"
          :data="containerOptions"
          check-strictly
          default-expand-all
          :render-after-expand="false"
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item :label="t('item.outbound')">
        <el-select v-model="outboundStatus" style="width: 100%">
          <el-option :value="'in_stock'" :label="t('item.status.outbound.in_stock')" />
          <el-option :value="'out_stock'" :label="t('item.status.outbound.out_stock')" />
        </el-select>
      </el-form-item>
    </el-form>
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
import type { Container, Item } from '@/api/types'
import { itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import { toContainerOptions } from './containerOptions'

const props = defineProps<{
  modelValue: boolean
  workspaceId: number
  item: Item | null
  containers: Container[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const saving = ref(false)
const status = ref('normal')
const containerId = ref<number | undefined>(undefined)
const outboundStatus = ref('in_stock')
const containerOptions = computed(() => toContainerOptions(props.containers))

watch(
  () => props.modelValue,
  (visible) => {
    if (!visible) return
    status.value = 'normal'
    containerId.value = props.item?.container?.id ?? undefined
    outboundStatus.value = props.item?.outbound_status ?? 'in_stock'
  },
)

async function submit() {
  if (!props.item) return
  const targetContainer = containerId.value
  if (!targetContainer) {
    ElMessage.warning(t('errors.item_container_required'))
    return
  }
  saving.value = true
  try {
    await itemsApi.detach(props.workspaceId, props.item.id, {
      status: status.value,
      container_id: targetContainer,
      outbound_status: outboundStatus.value,
    })
    ElMessage.success(t('item.detached'))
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
</style>
