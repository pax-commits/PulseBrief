<script setup>
import BaseIcon from "../common/BaseIcon.vue";

defineProps({
  items: {
    type: Array,
    default: () => [],
  },
});
</script>

<template>
  <section class="status-strip scrollbar">
    <template v-for="(item, index) in items" :key="item.key">
      <span v-if="index > 0" class="status-divider" />

      <div class="status-item">
        <BaseIcon :name="item.icon" :size="17" />

        <span>{{ item.label }}：</span>

        <span
          v-if="item.indicator"
          class="status-indicator"
          :class="item.indicator"
        />

        <strong :class="{ primary: item.primary }">
          {{ item.value }}
        </strong>
      </div>
    </template>
  </section>
</template>

<style scoped>
.status-strip {
  display: flex;
  min-height: 54px;
  align-items: center;
  padding: 0 18px;
  gap: 18px;
  overflow-x: auto;
  color: var(--color-text-tertiary);
  white-space: nowrap;
  background:
    linear-gradient(
      100deg,
      rgba(255, 255, 255, 0.99),
      rgba(249, 252, 255, 0.95)
    );
  border: 1px solid var(--color-border);
  border-radius: 14px;
  box-shadow: var(--shadow-card);
}

.status-item {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
}

.status-item strong {
  color: #344054;
  font-weight: 650;
}

.status-item strong.primary {
  color: #155eef;
}

.status-indicator {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

.status-indicator.running {
  background: var(--color-success);
  box-shadow: 0 0 0 4px rgba(18, 183, 106, 0.1);
}

.status-indicator.paused {
  background: var(--color-warning);
  box-shadow: 0 0 0 4px rgba(247, 144, 9, 0.1);
}

.status-divider {
  width: 1px;
  height: 22px;
  background: #e3e8ef;
}
</style>
