<template>
  <IconPickerCore
    :model-value="modelValue"
    :builtins="builtins"
    :icons="icons"
    default-value="CollectionTag"
    :resolver="labelIconComponent"
    :url-for="iconUrl"
    :upload="doUpload"
    :remove="doRemove"
    @update:model-value="$emit('update:modelValue', $event)"
    @uploaded="icons = [$event, ...icons]"
    @removed="icons = icons.filter((item) => item.id !== $event.id)"
  />
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import type { BuiltinIcon, IconAsset, LabelIconRef } from '@/api/types'
import { labelIconUrl, labelsApi } from '@/api/labels'
import { errorMessage } from '@/api/client'
import IconPickerCore from '@/components/icons/IconPickerCore.vue'
import { labelIconComponent } from './iconMap'

const props = defineProps<{
  modelValue: LabelIconRef
  workspaceId: number
}>()

defineEmits<{
  (e: 'update:modelValue', value: LabelIconRef): void
}>()

const builtins = ref<BuiltinIcon[]>([])
const icons = ref<IconAsset[]>([])

onMounted(async () => {
  try {
    const [catalog, uploaded] = await Promise.all([
      labelsApi.builtinIcons(),
      labelsApi.listIcons(props.workspaceId),
    ])
    builtins.value = catalog
    icons.value = uploaded
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
})

function iconUrl(id: number) {
  return labelIconUrl(props.workspaceId, id)
}

function doUpload(file: File) {
  return labelsApi.uploadIcon(props.workspaceId, file)
}

async function doRemove(icon: IconAsset) {
  await labelsApi.deleteIcon(props.workspaceId, icon.id)
}
</script>
