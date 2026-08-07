<script setup>
import BaseIcon from "./BaseIcon.vue";

defineProps({
  icon: {
    type: String,
    default: "inbox",
  },
  title: {
    type: String,
    default: "暂无数据",
  },
  description: {
    type: String,
    default: "",
  },
});
</script>

<template>
  <div class="empty-state">
    <span class="empty-icon">
      <BaseIcon :name="icon" :size="22" />
    </span>

    <strong>{{ title }}</strong>

    <p v-if="description">
      {{ description }}
    </p>

    <slot />
  </div>
</template>

<style scoped>
.empty-state {
  display: grid;
  min-height: 132px;
  padding: 22px;
  place-items: center;
  align-content: center;
  color: var(--color-text-muted);
  text-align: center;
  border: 1px dashed var(--color-border-strong);
  border-radius: var(--radius-md);
}

.empty-icon {
  display: grid;
  width: 42px;
  height: 42px;
  margin-bottom: 10px;
  place-items: center;
  color: var(--color-primary);
  background: var(--color-primary-soft);
  border-radius: var(--radius-md);
}

.empty-state strong {
  color: var(--color-text-secondary);
  font-size: 12px;
}

.empty-state p {
  max-width: 260px;
  margin: 6px 0 0;
  font-size: 11px;
  line-height: 1.6;
}
</style>
