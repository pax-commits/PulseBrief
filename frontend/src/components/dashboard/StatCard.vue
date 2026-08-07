<script setup>
import BaseCard from "../common/BaseCard.vue";
import BaseIcon from "../common/BaseIcon.vue";

defineProps({
  item: {
    type: Object,
    required: true,
  },
});
</script>

<template>
  <BaseCard
    as="article"
    class="stat-card"
    :class="`tone-${item.tone}`"
    padding="18px"
    interactive
  >
    <div class="stat-card-top">
      <span class="stat-icon">
        <BaseIcon :name="item.icon" :size="19" />
      </span>

      <span class="stat-label">
        {{ item.label }}
      </span>
    </div>

    <div class="stat-value-row">
      <strong class="stat-value">
        {{ item.value }}
      </strong>

      <span v-if="item.unit" class="stat-unit">
        {{ item.unit }}
      </span>
    </div>

    <div class="stat-footer">
      <span>{{ item.compare }}</span>

      <div v-if="item.bars?.length" class="mini-chart" aria-hidden="true">
        <span
          v-for="(bar, index) in item.bars"
          :key="index"
          :style="{ height: `${bar}%` }"
        />
      </div>
    </div>
  </BaseCard>
</template>

<style scoped>
.stat-card {
  position: relative;
  min-height: 142px;
  overflow: hidden;
  color: var(--color-primary);
}

.stat-card::after {
  position: absolute;
  top: -45px;
  right: -30px;
  width: 100px;
  height: 100px;
  content: "";
  background: currentColor;
  border-radius: 50%;
  opacity: 0.035;
}

.stat-card-top {
  display: flex;
  align-items: center;
  gap: 11px;
}

.stat-icon {
  display: grid;
  width: 34px;
  height: 34px;
  place-items: center;
  border-radius: var(--radius-md);
}

.stat-label {
  color: var(--color-text-secondary);
  font-size: 12px;
  font-weight: 650;
}

.stat-value-row {
  display: flex;
  align-items: baseline;
  margin-top: 15px;
  gap: 7px;
}

.stat-value {
  color: var(--color-text-primary);
  font-size: 27px;
  font-weight: 780;
  line-height: 1;
  letter-spacing: -0.035em;
}

.stat-unit {
  color: var(--color-text-tertiary);
  font-size: 12px;
}

.stat-footer {
  display: flex;
  min-height: 31px;
  align-items: flex-end;
  justify-content: space-between;
  margin-top: 13px;
  color: var(--color-text-muted);
  font-size: 11px;
}

.mini-chart {
  display: flex;
  width: 61px;
  height: 27px;
  align-items: flex-end;
  padding: 0 2px;
  gap: 4px;
}

.mini-chart span {
  min-height: 4px;
  flex: 1;
  background: currentColor;
  border-radius: 4px 4px 1px 1px;
  opacity: 0.85;
}

.tone-blue {
  color: var(--color-primary);
}

.tone-blue .stat-icon {
  background: #eaf2ff;
}

.tone-green {
  color: var(--color-success);
}

.tone-green .stat-icon {
  background: #e7f8ef;
}

.tone-orange {
  color: var(--color-warning);
}

.tone-orange .stat-icon {
  background: #fff1df;
}

.tone-purple {
  color: var(--color-purple);
}

.tone-purple .stat-icon {
  background: var(--color-purple-soft);
}
</style>
