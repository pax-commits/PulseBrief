<script setup>
import Avatar from "../common/Avatar.vue";
import BaseIcon from "../common/BaseIcon.vue";

defineProps({
  task: {
    type: Object,
    required: true,
  },
});
</script>

<template>
  <article class="task-card">
    <span v-if="task.completed" class="completed-badge">
      <BaseIcon name="check" :size="14" />
    </span>

    <h3>{{ task.title }}</h3>

    <p>{{ task.description }}</p>

    <div class="file-row">
      <BaseIcon name="file" :size="15" />

      <span class="file-name">
        {{ task.file }}
      </span>

      <span class="extension-tag">
        {{ task.extension }}
      </span>
    </div>

    <footer class="task-footer">
      <div class="branch-row">
        <BaseIcon name="git" :size="14" />

        <span>{{ task.branch }}</span>
      </div>

      <div class="task-owner">
        <time>{{ task.time }}</time>

        <Avatar
          :name="task.ownerName"
          :initials="task.avatar"
          size="sm"
          :tone="task.avatarTone"
        />
      </div>
    </footer>
  </article>
</template>

<style scoped>
.task-card {
  position: relative;
  padding: 13px 13px 11px;
  background: rgba(255, 255, 255, 0.99);
  border: 1px solid var(--color-border);
  border-radius: 12px;
  box-shadow:
    0 6px 14px rgba(17, 41, 78, 0.035),
    inset 0 1px 0 rgba(255, 255, 255, 0.75);
  transition:
    transform var(--transition-fast),
    border-color var(--transition-fast),
    box-shadow var(--transition-fast);
}

.task-card:hover {
  z-index: 2;
  border-color: #d7e2f1;
  box-shadow: 0 11px 25px rgba(17, 41, 78, 0.085);
  transform: translateY(-2px);
}

.task-card h3 {
  padding-right: 18px;
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13px;
  font-weight: 720;
  line-height: 1.4;
}

.task-card > p {
  display: -webkit-box;
  min-height: 35px;
  margin: 6px 0 10px;
  overflow: hidden;
  color: var(--color-text-tertiary);
  font-size: 10.5px;
  line-height: 1.65;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.completed-badge {
  position: absolute;
  top: 11px;
  right: 10px;
  display: grid;
  width: 20px;
  height: 20px;
  place-items: center;
  color: #ffffff;
  background: var(--color-success);
  border-radius: 50%;
  box-shadow: 0 5px 11px rgba(18, 183, 106, 0.2);
}

.file-row {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
  color: var(--color-text-tertiary);
}

.file-name {
  overflow: hidden;
  flex: 1;
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.extension-tag {
  flex: 0 0 auto;
  padding: 3px 6px;
  color: var(--color-primary);
  font-size: 9px;
  font-weight: 650;
  background: var(--color-primary-soft);
  border-radius: var(--radius-xs);
}

.task-footer {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  gap: 7px;
}

.branch-row {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 5px;
  color: var(--color-text-muted);
  font-size: 9.5px;
}

.branch-row span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-owner {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 7px;
}

.task-owner time {
  color: var(--color-text-muted);
  font-size: 9px;
}
</style>
