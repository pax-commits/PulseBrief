<script setup>
import AppHeader from "../components/layout/AppHeader.vue";
import AppSidebar from "../components/layout/AppSidebar.vue";
import StatusBar from "../components/layout/StatusBar.vue";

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
  currentWorkspace: {
    type: Object,
    required: true,
  },
  searchKeyword: {
    type: String,
    default: "",
  },
  statusItems: {
    type: Array,
    default: () => [],
  },
  scanning: {
    type: Boolean,
    default: false,
  },
  generating: {
    type: Boolean,
    default: false,
  },
});

defineEmits([
  "update:activeNav",
  "update:currentWorkspaceId",
  "update:searchKeyword",
  "scan",
  "generate",
  "addWorkspace",
  "selectWorkspace",
]);
</script>

<template>
  <div class="desktop-layout">
    <AppSidebar
      :nav-groups="navGroups"
      :workspaces="workspaces"
      :active-nav="activeNav"
      :current-workspace-id="currentWorkspaceId"
      @update:active-nav="$emit('update:activeNav', $event)"
      @update:current-workspace-id="$emit('update:currentWorkspaceId', $event)"
      @add-workspace="$emit('addWorkspace')"
    />

    <main class="main-area scrollbar">
      <AppHeader
        :current-workspace="currentWorkspace"
        :search-keyword="searchKeyword"
        :scanning="scanning"
        :generating="generating"
        @update:search-keyword="$emit('update:searchKeyword', $event)"
        @scan="$emit('scan')"
        @generate="$emit('generate')"
        @select-workspace="$emit('selectWorkspace')"
      />

      <StatusBar :items="statusItems" />

      <div class="layout-content">
        <slot />
      </div>
    </main>
  </div>
</template>

<style scoped>
.desktop-layout {
  display: grid;
  width: 100%;
  height: 100vh;
  grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
  overflow: hidden;
}

.main-area {
  min-width: 0;
  height: 100vh;
  padding: 0 16px 16px;
  overflow: auto;
}

.layout-content {
  padding-top: var(--content-gap);
}

@media (max-width: 900px) {
  .desktop-layout {
    grid-template-columns: 82px minmax(0, 1fr);
  }
}
</style>
