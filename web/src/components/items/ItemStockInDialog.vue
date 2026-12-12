<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('item.stockInTitle')"
    width="440px"
    class="arsenal-dialog"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <el-form label-position="top" @submit.prevent="submit">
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
const containerId = ref<number | undefined>(undefined)
const containerOptions = computed(() => toContainerOptions(props.containers))

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) containerId.value = props.item?.container?.id ?? undefined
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
    await itemsApi.stockIn(props.workspaceId, props.item.id, targetContainer)
    ElMessage.success(t('item.stockedIn'))
    emit('saved')
    emit('update:modelValue', false)
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    saving.value = false
  }
}
</script>
