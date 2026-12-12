<template>
  <IconPickerCore
    :model-value="modelValue"
    :builtins="builtins"
    :icons="icons"
    default-value="CollectionTag"
    :resolver="containerIconComponent"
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
import type { BuiltinIcon, IconAsset, IconRef } from '@/api/types'
import { containerIconUrl, containersApi } from '@/api/containers'
import { errorMessage } from '@/api/client'
import IconPickerCore from '@/components/icons/IconPickerCore.vue'
import { containerIconComponent } from './iconMap'

const props = defineProps<{
  modelValue: IconRef
  workspaceId: number
}>()

defineEmits<{
  (e: 'update:modelValue', value: IconRef): void
}>()

const builtins = ref<BuiltinIcon[]>([])
const icons = ref<IconAsset[]>([])

onMounted(async () => {
  try {
    const [catalog, uploaded] = await Promise.all([
      containersApi.builtinIcons(),
      containersApi.listIcons(props.workspaceId),
    ])
    builtins.value = catalog
    icons.value = uploaded
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
})

function iconUrl(id: number) {
  return containerIconUrl(props.workspaceId, id)
}

function doUpload(file: File) {
  return containersApi.uploadIcon(props.workspaceId, file)
}

async function doRemove(icon: IconAsset) {
  await containersApi.deleteIcon(props.workspaceId, icon.id)
}
</script>
