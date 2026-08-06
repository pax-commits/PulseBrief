<script setup>
import BaseCard from "../common/BaseCard.vue";
import BaseIcon from "../common/BaseIcon.vue";

defineProps({
  generatedAt: {
    type: String,
    default: "--:--",
  },
  items: {
    type: Array,
    default: () => [],
  },
  generated: {
    type: Boolean,
    default: true,
  },
});

defineEmits(["open"]);
</script>

<template>
  <BaseCard class="report-preview-card" padding="17px">
    <header class="side-card-header">
      <div>
        <h2>今日日报预览</h2>
        <span>{{ generatedAt }} 自动生成</span>
      </div>

      <span v-if="generated" class="generated-badge">
        <BaseIcon name="check" :size="13" />
        已生成
      </span>
    </header>

    <ul class="preview-list">
      <li v-for="item in items" :key="item">
        {{ item }}
      </li>
    </ul>

    <button type="button" class="link-button" @click="$emit('open')">
      <span>查看完整预览</span>
      <BaseIcon name="arrowRight" :size="16" />
    </button>
  </BaseCard>
</template>

<style scoped>
.report-preview-card {
  position: relative;
  overflow: hidden;
  border-color: rgba(36, 107, 253, 0.22);
}

.report-preview-card::after {
  position: absolute;
  top: -55px;
  right: -50px;
  width: 140px;
  height: 140px;
  content: "";
  background:
    radial-gradient(
      circle,
      rgba(36, 107, 253, 0.12),
      transparent 69%
    );
}

.side-card-header {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.side-card-header h2 {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13px;
  font-weight: 740;
}

.side-card-header > div > span {
  display: block;
  margin-top: 4px;
  color: var(--color-text-muted);
  font-size: 9.5px;
}

.generated-badge {
  display: inline-flex;
  align-items: center;
  padding: 5px 7px;
  gap: 4px;
  color: #039855;
  font-size: 9px;
  font-weight: 700;
  background: var(--color-success-soft);
  border-radius: var(--radius-round);
}

.preview-list {
  position: relative;
  z-index: 1;
  padding: 0;
  margin: 15px 0 12px;
  list-style: none;
}

.preview-list li {
  position: relative;
  padding-left: 12px;
  color: var(--color-text-secondary);
  font-size: 10px;
  line-height: 1.8;
}

.preview-list li::before {
  position: absolute;
  top: 8px;
  left: 0;
  width: 3px;
  height: 3px;
  content: "";
  background: var(--color-text-tertiary);
  border-radius: 50%;
}

.link-button {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  padding: 0;
  gap: 7px;
  color: #155eef;
  font-size: 10px;
  font-weight: 700;
  background: transparent;
  border: 0;
  cursor: pointer;
}
</style>
