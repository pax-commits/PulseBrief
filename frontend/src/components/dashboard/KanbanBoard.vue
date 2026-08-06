<script setup>
import BaseIcon from "../common/BaseIcon.vue";
import KanbanColumn from "./KanbanColumn.vue";

defineProps({
  columns: {
    type: Array,
    default: () => [],
  },
  resultCount: {
    type: Number,
    default: 0,
  },
  searching: {
    type: Boolean,
    default: false,
  },
});

defineEmits(["add"]);
</script>

<template>
  <section class="board-section">
    <div class="board-heading">
      <div>
        <h2 class="page-title">
          今日工作流
        </h2>

        <p class="page-description">
          自动归纳文件变更，并将确认后的工作内容纳入日报。
        </p>
      </div>

      <div class="board-summary">
        <span v-if="searching">
          找到 {{ resultCount }} 条结果
        </span>

        <button type="button" class="icon-button">
          <BaseIcon name="more" :size="18" />
        </button>
      </div>
    </div>

    <div class="kanban-scroll scrollbar">
      <div class="kanban-board">
        <KanbanColumn
          v-for="column in columns"
          :key="column.id"
          :column="column"
          @add="$emit('add', $event)"
        />
      </div>
    </div>
  </section>
</template>

<style scoped>
.board-section {
  min-width: 0;
  margin-top: 14px;
}

.board-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  padding: 3px 3px 12px;
  gap: 20px;
}

.board-summary {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--color-text-tertiary);
  font-size: 11px;
}

.kanban-scroll {
  min-width: 0;
  padding-bottom: 4px;
  overflow-x: auto;
}

.kanban-board {
  display: grid;
  min-width: 1038px;
  grid-template-columns: repeat(4, minmax(248px, 1fr));
  gap: 9px;
}
</style>
