<script setup>
import BaseIcon from "../common/BaseIcon.vue";
import EmptyState from "../common/EmptyState.vue";
import TaskCard from "./TaskCard.vue";

defineProps({
  column: {
    type: Object,
    required: true,
  },
});

defineEmits(["add"]);
</script>

<template>
  <section class="kanban-column">
    <header class="column-header">
      <div>
        <span
          class="column-dot"
          :style="{ backgroundColor: column.color }"
        />

        <strong>{{ column.title }}</strong>

        <span class="column-count">
          {{ column.cards.length }}
        </span>
      </div>

      <button type="button" class="icon-button">
        <BaseIcon name="more" :size="17" />
      </button>
    </header>

    <div class="column-cards">
      <TaskCard
        v-for="task in column.cards"
        :key="task.id"
        :task="task"
      />

      <EmptyState
        v-if="column.cards.length === 0"
        title="没有匹配的工作项"
        description="调整搜索条件后再试。"
      />
    </div>

    <button
      type="button"
      class="add-card-button"
      @click="$emit('add', column.id)"
    >
      <BaseIcon name="plus" :size="17" />

      <span>添加项</span>
    </button>
  </section>
</template>

<style scoped>
.kanban-column {
  display: flex;
  min-height: 486px;
  flex-direction: column;
  padding: 0 8px 8px;
  background:
    linear-gradient(
      180deg,
      #f5f7fa 0%,
      #f8fafc 100%
    );
  border: 1px solid var(--color-border);
  border-radius: 14px;
}

.column-header {
  display: flex;
  min-height: 48px;
  align-items: center;
  justify-content: space-between;
  padding: 0 3px;
}

.column-header > div {
  display: flex;
  align-items: center;
  gap: 8px;
}

.column-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.column-header strong {
  color: #344054;
  font-size: 12px;
  font-weight: 720;
}

.column-count {
  color: var(--color-text-muted);
  font-size: 11px;
  font-weight: 650;
}

.column-cards {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 8px;
}

.add-card-button {
  display: flex;
  height: 36px;
  align-items: center;
  justify-content: flex-start;
  padding: 0 9px;
  margin-top: 7px;
  gap: 7px;
  color: var(--color-text-tertiary);
  font-size: 10px;
  background: transparent;
  border: 0;
  border-radius: 9px;
  cursor: pointer;
}

.add-card-button:hover {
  color: #155eef;
  background: var(--color-primary-soft);
}
</style>
