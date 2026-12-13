<template>
  <div class="empty-state" :class="{ compact }">
    <div class="empty-glyph" aria-hidden="true">◇</div>
    <p v-if="description">{{ description }}</p>
    <div v-if="$slots.default" class="empty-actions">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ description?: string; compact?: boolean }>(), {
  compact: false,
})
</script>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 28px 16px;
  text-align: center;
}

.empty-glyph {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  margin-bottom: 2px;
  border-radius: 12px;
  background: var(--brass-soft);
  color: var(--brass);
  font-size: 20px;
  line-height: 1;
}

.empty-state p {
  max-width: 28em;
  margin: 0;
  color: var(--text-3);
  font-size: 12px;
  line-height: 1.7;
}

.empty-actions {
  margin-top: 4px;
}

.empty-state.compact {
  padding: 16px 10px;
}

.empty-state.compact .empty-glyph {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  font-size: 16px;
}

.empty-state.compact p {
  font-size: 11px;
}
</style>
