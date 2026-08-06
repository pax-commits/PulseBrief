<script setup>
import BaseCard from "../common/BaseCard.vue";

defineProps({
  items: {
    type: Array,
    default: () => [],
  },
});
</script>

<template>
  <BaseCard padding="17px">
    <header class="side-card-header">
      <h2>今日工作概览</h2>
    </header>

    <div class="overview-list">
      <div
        v-for="item in items"
        :key="item.label"
        class="overview-item"
      >
        <div class="overview-row">
          <span>{{ item.label }}</span>

          <strong :class="{ positive: item.positive }">
            {{ item.value }}
          </strong>
        </div>

        <div v-if="item.progress" class="progress-track">
          <span :style="{ width: `${item.progress}%` }" />
        </div>
      </div>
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

.overview-list {
  margin-top: 16px;
}

.overview-item + .overview-item {
  padding-top: 15px;
  margin-top: 15px;
  border-top: 1px solid #edf0f4;
}

.overview-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  color: var(--color-text-secondary);
  font-size: 10.5px;
}

.overview-row strong {
  color: #344054;
  font-size: 10.5px;
  font-weight: 720;
  white-space: nowrap;
}

.overview-row strong.positive {
  color: var(--color-success);
}

.progress-track {
  height: 5px;
  margin-top: 10px;
  overflow: hidden;
  background: #edf1f6;
  border-radius: var(--radius-round);
}

.progress-track span {
  display: block;
  height: 100%;
  background:
    linear-gradient(
      90deg,
      var(--color-primary),
      #6a9cff
    );
  border-radius: inherit;
}
</style>
