<script setup>
import BaseIcon from "../common/BaseIcon.vue";

defineProps({
  navGroups: {
    type: Array,
    default: () => [],
  },
  workspaces: {
    type: Array,
    default: () => [],
  },
  activeNav: {
    type: String,
    default: "dashboard",
  },
  currentWorkspaceId: {
    type: String,
    default: "",
  },
});

defineEmits([
  "update:activeNav",
  "update:currentWorkspaceId",
  "addWorkspace",
]);
</script>

<template>
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-logo">
        <BaseIcon name="logo" :size="24" />
      </div>

      <div class="brand-copy">
        <strong>AI 日报周报助手</strong>
        <span>PulseBrief</span>
      </div>
    </div>

    <nav class="navigation scrollbar">
      <section
        v-for="group in navGroups"
        :key="group.title || 'main'"
        class="nav-group"
      >
        <p v-if="group.title" class="nav-group-title">
          {{ group.title }}
        </p>

        <button
          v-for="item in group.items"
          :key="item.id"
          type="button"
          class="nav-item"
          :class="{ active: activeNav === item.id }"
          @click="$emit('update:activeNav', item.id)"
        >
          <BaseIcon :name="item.icon" :size="18" />

          <span>{{ item.label }}</span>

          <span v-if="item.count" class="nav-count">
            {{ item.count }}
          </span>
        </button>
      </section>
    </nav>

    <section class="workspace-switcher">
      <div class="workspace-title">
        <span>我的工作空间</span>

        <button
          type="button"
          class="add-workspace-button"
          aria-label="添加工作空间"
          @click="$emit('addWorkspace')"
        >
          <BaseIcon name="plus" :size="14" />
          <span>新建</span>
        </button>
      </div>

      <button
        v-for="workspace in workspaces"
        :key="workspace.id"
        type="button"
        class="workspace-item"
        :class="{ selected: currentWorkspaceId === workspace.id }"
        @click="$emit('update:currentWorkspaceId', workspace.id)"
      >
        <span class="workspace-folder">
          <BaseIcon name="folder" :size="17" />
        </span>

        <span class="workspace-name">
          {{ workspace.name }}
        </span>

        <span
          class="workspace-state"
          :style="{ backgroundColor: workspace.color }"
        />
      </button>
    </section>

    <footer class="sidebar-footer">
      <span>v1.2.0</span>

      <button type="button" aria-label="收起侧边栏">
        <BaseIcon name="arrowRight" :size="16" />
      </button>
    </footer>
  </aside>
</template>

<style scoped>
.sidebar {
  display: flex;
  min-width: 0;
  height: 100vh;
  flex-direction: column;
  padding: 26px 14px 18px;
  overflow: hidden;
  background:
    linear-gradient(
      180deg,
      rgba(255, 255, 255, 0.99),
      rgba(248, 251, 255, 0.98)
    );
  border-right: 1px solid rgba(220, 228, 239, 0.92);
  box-shadow: 12px 0 28px rgba(15, 35, 70, 0.025);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 16px 27px;
}

.brand-logo {
  display: grid;
  width: 42px;
  height: 42px;
  flex: 0 0 42px;
  place-items: center;
  color: #ffffff;
  background:
    linear-gradient(
      145deg,
      #4d8aff 0%,
      #1760f4 62%,
      #1548c8 100%
    );
  border-radius: 13px;
  box-shadow:
    0 10px 22px rgba(36, 107, 253, 0.28),
    inset 0 1px 0 rgba(255, 255, 255, 0.38);
}

.brand-copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 2px;
}

.brand-copy strong {
  overflow: hidden;
  color: var(--color-text-primary);
  font-size: 17px;
  font-weight: 760;
  letter-spacing: -0.02em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.brand-copy span {
  color: var(--color-text-muted);
  font-size: 11px;
  letter-spacing: 0.04em;
}

.navigation {
  min-height: 0;
  overflow: auto;
}

.nav-group + .nav-group {
  margin-top: 18px;
}

.nav-group-title {
  margin: 0 14px 8px;
  color: var(--color-text-muted);
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.04em;
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
  height: 42px;
  padding: 0 14px;
  gap: 11px;
  color: var(--color-text-secondary);
  background: transparent;
  border: 0;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition:
    color var(--transition-fast),
    background-color var(--transition-fast);
}

.nav-item::before {
  position: absolute;
  top: 9px;
  bottom: 9px;
  left: -14px;
  width: 3px;
  content: "";
  background: transparent;
  border-radius: 0 4px 4px 0;
}

.nav-item:hover {
  color: var(--color-primary-hover);
  background: #f1f6ff;
}

.nav-item.active {
  color: #155eef;
  font-weight: 650;
  background:
    linear-gradient(
      90deg,
      rgba(36, 107, 253, 0.12),
      rgba(36, 107, 253, 0.05)
    );
}

.nav-item.active::before {
  background: var(--color-primary);
}

.nav-item > span:nth-child(2) {
  flex: 1;
  text-align: left;
}

.nav-count {
  display: grid;
  min-width: 23px;
  height: 21px;
  padding: 0 6px;
  place-items: center;
  color: var(--color-text-tertiary);
  font-size: 11px;
  font-weight: 700;
  background: #eef2f7;
  border-radius: var(--radius-round);
}

.workspace-switcher {
  padding: 14px 8px 10px;
  margin-top: auto;
  background: rgba(255, 255, 255, 0.74);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: 0 10px 26px rgba(16, 36, 70, 0.04);
}

.workspace-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px 9px;
  color: var(--color-text-tertiary);
  font-size: 12px;
  font-weight: 650;
}

.workspace-title button,
.sidebar-footer button {
  padding: 0;
  color: var(--color-text-tertiary);
  background: transparent;
  border: 0;
  cursor: pointer;
}

.add-workspace-button {
  display: inline-flex;
  height: 27px;
  align-items: center;
  padding: 0 8px !important;
  gap: 4px;
  color: var(--color-primary) !important;
  font-size: 10px;
  font-weight: 700;
  background: var(--color-primary-soft) !important;
  border-radius: 7px;
}

.add-workspace-button:hover {
  background: #dfeaff !important;
}

.sidebar-footer button {
  display: grid;
  place-items: center;
}

.workspace-item {
  display: grid;
  width: 100%;
  height: 41px;
  grid-template-columns: 26px minmax(0, 1fr) 8px;
  align-items: center;
  padding: 0 10px;
  gap: 7px;
  background: transparent;
  border: 0;
  border-radius: 10px;
  cursor: pointer;
  transition:
    background-color var(--transition-fast),
    box-shadow var(--transition-fast);
}

.workspace-item:hover {
  background: #f5f8fc;
}

.workspace-item.selected {
  color: #155eef;
  background: #edf4ff;
  box-shadow: inset 0 0 0 1px rgba(36, 107, 253, 0.08);
}

.workspace-folder {
  display: grid;
  place-items: center;
}

.workspace-name {
  overflow: hidden;
  color: #344054;
  font-size: 12px;
  font-weight: 600;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.workspace-item.selected .workspace-name {
  color: #155eef;
}

.workspace-state {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  box-shadow: 0 0 0 3px rgba(36, 107, 253, 0.07);
}

.sidebar-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 12px 0;
  color: var(--color-text-muted);
  font-size: 11px;
}

.sidebar-footer button {
  width: 28px;
  height: 28px;
  background: #f2f5f9;
  border-radius: 9px;
}

@media (max-width: 900px) {
  .sidebar {
    padding-inline: 10px;
  }

  .brand {
    justify-content: center;
    padding-inline: 0;
  }

  .brand-copy,
  .nav-item span,
  .nav-group-title,
  .workspace-title > span:first-child,
  .add-workspace-button span,
  .workspace-name,
  .workspace-state,
  .sidebar-footer span {
    display: none;
  }

  .nav-item {
    justify-content: center;
    padding: 0;
  }

  .workspace-switcher {
    display: flex;
    align-items: center;
    flex-direction: column;
    gap: 5px;
  }

  .workspace-item {
    display: grid;
    width: 42px;
    padding: 0;
    place-items: center;
    grid-template-columns: 1fr;
  }

  .sidebar-footer {
    justify-content: center;
  }
}
</style>
