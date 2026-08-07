<script setup>
import BaseCard from "../common/BaseCard.vue";

defineProps({
  tags: {
    type: Array,
    default: () => [],
  },
});

defineEmits(["select"]);
</script>

<template>
  <BaseCard padding="17px">
    <header class="side-card-header">
      <h2>重点标签</h2>
    </header>

    <div class="tag-list">
      <button
        v-for="tag in tags"
        :key="tag.label"
        type="button"
        class="tag"
        :class="`tag-${tag.tone}`"
        @click="$emit('select', tag)"
      >
        <span>{{ tag.label }}</span>
        <strong>{{ tag.count }}</strong>
      </button>
    </div>
  </BaseCard>
</template>

<style scoped>
.side-card-header h2 {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13px;
  font-weight: 740;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  margin-top: 14px;
  gap: 8px;
}

.tag {
  display: inline-flex;
  min-height: 29px;
  align-items: center;
  padding: 0 9px;
  gap: 7px;
  font-size: 9.5px;
  font-weight: 650;
  border: 0;
  border-radius: var(--radius-sm);
  cursor: pointer;
}

.tag strong {
  font-size: 9px;
}

.tag-blue {
  color: #155eef;
  background: #edf4ff;
}

.tag-indigo {
  color: #3538cd;
  background: #eef0ff;
}

.tag-purple {
  color: #6941c6;
  background: #f4f0ff;
}

.tag-orange {
  color: #c4320a;
  background: #fff1eb;
}

.tag-gray {
  color: var(--color-text-secondary);
  background: var(--color-surface-muted);
}
</style>
