<script setup>
import { ref } from "vue";

import DesktopLayout from "../layouts/DesktopLayout.vue";

import KanbanBoard from "../components/dashboard/KanbanBoard.vue";
import ReportPreview from "../components/dashboard/ReportPreview.vue";
import StatCard from "../components/dashboard/StatCard.vue";
import TagCloud from "../components/dashboard/TagCloud.vue";
import WorkOverview from "../components/dashboard/WorkOverview.vue";
import WorkspaceCreateModal from "../components/workspace/WorkspaceCreateModal.vue";

import { useDashboard } from "../composables/useDashboard";

const {
  activeNav,
  currentWorkspaceId,
  searchKeyword,
  scanning,
  generating,
  generatedAt,
  navGroups,
  workspaces,
  stats,
  dailyPreview,
  overviewItems,
  tags,
  currentWorkspace,
  statusItems,
  filteredColumns,
  totalVisibleCards,
  runScan,
  generateDailyReport,
  addMockCard,
  appendWorkspace,
  selectTag,
} = useDashboard();

const workspaceModalOpen = ref(false);

function handleAddWorkspace() {
  workspaceModalOpen.value = true;
}

function handleWorkspaceCreated(workspace) {
  appendWorkspace(workspace);
}

function handleSelectWorkspace() {
  console.log("TODO: 打开工作空间下拉菜单");
}

function handleOpenReport() {
  console.log("TODO: 跳转到今日日报详情页");
}
</script>

<template>
  <DesktopLayout
    :nav-groups="navGroups"
    :workspaces="workspaces"
    :active-nav="activeNav"
    :current-workspace-id="currentWorkspaceId"
    :current-workspace="currentWorkspace"
    :search-keyword="searchKeyword"
    :status-items="statusItems"
    :scanning="scanning"
    :generating="generating"
    @update:active-nav="activeNav = $event"
    @update:current-workspace-id="currentWorkspaceId = $event"
    @update:search-keyword="searchKeyword = $event"
    @scan="runScan"
    @generate="generateDailyReport"
    @add-workspace="handleAddWorkspace"
    @select-workspace="handleSelectWorkspace"
  >
    <div class="dashboard-layout">
      <section class="dashboard-main">
        <div class="stats-grid">
          <StatCard
            v-for="stat in stats"
            :key="stat.key"
            :item="stat"
          />
        </div>

        <KanbanBoard
          :columns="filteredColumns"
          :result-count="totalVisibleCards"
          :searching="Boolean(searchKeyword.trim())"
          @add="addMockCard"
        />
      </section>

      <aside class="right-rail">
        <ReportPreview
          :generated-at="generatedAt"
          :items="dailyPreview"
          @open="handleOpenReport"
        />

        <WorkOverview :items="overviewItems" />

        <TagCloud
          :tags="tags"
          @select="selectTag"
        />
      </aside>
    </div>
  </DesktopLayout>

  <WorkspaceCreateModal
    :open="workspaceModalOpen"
    @close="workspaceModalOpen = false"
    @created="handleWorkspaceCreated"
  />
</template>

<style scoped>
.dashboard-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 284px;
  align-items: start;
  gap: 14px;
}

.dashboard-main {
  min-width: 0;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(150px, 1fr));
  gap: 12px;
}

.right-rail {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 12px;
}

@media (max-width: 1380px) {
  .dashboard-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .right-rail {
    display: grid;
    grid-template-columns: 1.25fr 1fr 0.85fr;
  }
}

@media (max-width: 1120px) {
  .stats-grid {
    grid-template-columns: repeat(2, minmax(180px, 1fr));
  }
}

@media (max-width: 900px) {
  .right-rail {
    grid-template-columns: 1fr;
  }
}
</style>
