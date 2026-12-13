<template>
  <div class="item-log">
    <div class="log-head">
      <h4>{{ t('item.logs') }}</h4>
      <span class="log-total">{{ t('item.logTotal', { total }) }}</span>
    </div>

    <el-skeleton v-if="loading && logs.length === 0" :rows="3" animated />
    <EmptyState v-else-if="logs.length === 0" compact :description="t('item.noLogs')" />

    <el-timeline v-else>
      <el-timeline-item
        v-for="entry in logs"
        :key="entry.id"
        :timestamp="formatTime(entry.created_at)"
        placement="top"
      >
        <div class="log-card">
          <div class="log-title">
            <strong>{{ t(`item.logAction.${entry.action}`) }}</strong>
            <span class="log-actor">{{ entry.actor.display_name || entry.actor.username }}</span>
          </div>
          <ul v-if="entry.changes.length" class="log-changes">
            <li v-for="(change, index) in entry.changes" :key="index">
              <span class="change-field">{{ fieldLabel(change.field) }}</span>
              <span v-if="change.changed && change.old === undefined && change.new === undefined">
                {{ t('item.logChanged') }}
              </span>
              <span v-else>
                <span class="change-old">{{ formatValue(change.old) }}</span>
                <span class="change-arrow">→</span>
                <span class="change-new">{{ formatValue(change.new) }}</span>
                <span v-if="change.truncated" class="change-clip">…</span>
              </span>
            </li>
          </ul>
          <p v-if="entry.remark" class="log-remark">{{ t('item.logRemark') }}：{{ entry.remark }}</p>
        </div>
      </el-timeline-item>
    </el-timeline>

    <div v-if="total > pageSize" class="log-pager">
      <el-pagination
        small
        layout="prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :current-page="page"
        @current-change="changePage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { ItemLog } from '@/api/types'
import { itemsApi } from '@/api/items'
import { errorMessage } from '@/api/client'
import EmptyState from '@/components/base/EmptyState.vue'

const props = defineProps<{
  workspaceId: number
  entityType: 'item' | 'item_class'
  entityId: number
  reloadToken?: number
}>()

const { t } = useI18n()
const logs = ref<ItemLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)

async function load(reset = false) {
  if (reset) {
    page.value = 1
    logs.value = []
  }
  loading.value = true
  try {
    const result =
      props.entityType === 'item'
        ? await itemsApi.itemLogs(props.workspaceId, props.entityId, page.value, pageSize)
        : await itemsApi.classLogs(props.workspaceId, props.entityId, page.value, pageSize)
    logs.value = result.items
    total.value = result.total
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    loading.value = false
  }
}

function changePage(value: number) {
  page.value = value
  load()
}

function formatTime(value: string) {
  return new Date(value).toLocaleString()
}

function fieldLabel(field: string) {
  const key = `item.logField.${field}`
  const translated = t(key)
  return translated === key ? field : translated
}

function formatValue(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (Array.isArray(value)) return value.length ? value.join('、') : '—'
  return String(value)
}

watch(
  () => [props.entityType, props.entityId, props.reloadToken],
  () => load(true),
)

onMounted(() => load(true))
</script>

<style scoped>
.item-log {
  min-width: 0;
}

.log-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}

.log-head h4 {
  margin: 0;
}

.log-total {
  color: var(--arsenal-muted);
  font-size: 12px;
}

.log-card {
  background: rgba(0, 0, 0, 0.03);
  border-radius: 8px;
  padding: 10px 12px;
}

.log-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.log-actor {
  color: var(--arsenal-muted);
  font-size: 12px;
}

.log-changes {
  margin: 8px 0 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.7;
}

.change-field {
  font-weight: 600;
  margin-right: 6px;
}

.change-old {
  color: var(--arsenal-muted);
  text-decoration: line-through;
}

.change-arrow {
  margin: 0 6px;
  color: var(--arsenal-muted);
}

.change-new {
  font-weight: 600;
}

.change-clip {
  color: var(--arsenal-muted);
}

.log-remark {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--arsenal-text);
}

.log-pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 8px;
}
</style>
