<script setup>
import BaseButton from "../common/BaseButton.vue";
import BaseIcon from "../common/BaseIcon.vue";
import Avatar from "../common/Avatar.vue";

defineProps({
  currentWorkspace: {
    type: Object,
    default: null,
  },
  searchKeyword: {
    type: String,
    default: "",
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
  "update:searchKeyword",
  "scan",
  "generate",
  "selectWorkspace",
]);
</script>

<template>
  <header class="topbar">
    <label class="search-box">
      <BaseIcon name="search" :size="20" />

      <input
        :value="searchKeyword"
        type="search"
        placeholder="搜索任务、文件、提交、备注..."
        @input="$emit('update:searchKeyword', $event.target.value)"
      />

      <span class="search-shortcut">
        Ctrl + K
      </span>
    </label>

    <button
      type="button"
      class="workspace-select"
      @click="$emit('selectWorkspace')"
      :disabled="!currentWorkspace"
    >
      <BaseIcon name="building" :size="19" />

      <span>{{ currentWorkspace?.name || "请选择工作空间" }}</span>

      <BaseIcon name="chevronDown" :size="17" />
    </button>

    <div class="topbar-actions">
      <BaseButton
        variant="secondary"
        size="lg"
        icon="refresh"
        :loading="scanning"
        @click="$emit('scan')"
      >
        <span class="scan-button-text">
          {{ scanning ? "扫描中..." : "立即扫描" }}
        </span>
      </BaseButton>

      <BaseButton
        variant="primary"
        size="lg"
        icon="sparkles"
        :loading="generating"
        @click="$emit('generate')"
      >
        {{ generating ? "生成中..." : "生成日报" }}

        <template #suffix>
          <span class="button-divider" />
          <BaseIcon name="chevronDown" :size="16" />
        </template>
      </BaseButton>

      <button type="button" class="avatar-button" aria-label="打开用户菜单">
        <Avatar name="彭帅毅" initials="PS" size="lg" tone="slate" online />
      </button>
    </div>
  </header>
</template>

<style scoped>
.topbar {
  position: sticky;
  top: 0;
  z-index: 30;
  display: grid;
  min-height: var(--header-height);
  grid-template-columns: minmax(310px, 1fr) 220px auto;
  align-items: center;
  padding: 18px 0 12px;
  gap: 22px;
  background:
    linear-gradient(
      180deg,
      rgba(244, 247, 251, 0.985) 74%,
      rgba(244, 247, 251, 0)
    );
  backdrop-filter: blur(18px);
}

.search-box {
  display: flex;
  min-width: 0;
  height: 50px;
  align-items: center;
  padding: 0 15px;
  gap: 11px;
  color: var(--color-text-muted);
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid var(--color-border);
  border-radius: 13px;
  box-shadow:
    0 7px 20px rgba(17, 41, 78, 0.04),
    inset 0 1px 0 rgba(255, 255, 255, 0.7);
}

.search-box:focus-within {
  color: var(--color-primary);
  border-color: rgba(36, 107, 253, 0.4);
  box-shadow: 0 0 0 4px rgba(36, 107, 253, 0.09);
}

.search-box input {
  min-width: 0;
  flex: 1;
  color: var(--color-text-primary);
  background: transparent;
  border: 0;
  outline: none;
}

.search-box input::placeholder {
  color: var(--color-text-muted);
}

.search-shortcut {
  flex: 0 0 auto;
  padding: 4px 8px;
  color: var(--color-text-muted);
  font-size: 11px;
  background: #f6f8fb;
  border: 1px solid #eaedf2;
  border-radius: var(--radius-xs);
}

.workspace-select {
  display: flex;
  min-width: 0;
  height: 50px;
  align-items: center;
  justify-content: center;
  padding: 0 16px;
  gap: 10px;
  color: #344054;
  font-weight: 650;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid var(--color-border);
  border-radius: 13px;
  box-shadow: 0 7px 20px rgba(17, 41, 78, 0.035);
  cursor: pointer;
}

.workspace-select span {
  overflow: hidden;
  flex: 1;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.topbar-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.button-divider {
  width: 1px;
  height: 22px;
  margin-left: 3px;
  background: rgba(255, 255, 255, 0.28);
}

.avatar-button {
  display: grid;
  width: 50px;
  height: 50px;
  padding: 1px;
  place-items: center;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid var(--color-border);
  border-radius: 50%;
  cursor: pointer;
  box-shadow: 0 7px 18px rgba(17, 41, 78, 0.06);
}

@media (max-width: 1120px) {
  .topbar {
    grid-template-columns: minmax(280px, 1fr) 190px auto;
    gap: 10px;
  }

  .scan-button-text {
    display: none;
  }
}

@media (max-width: 900px) {
  .topbar {
    grid-template-columns: minmax(240px, 1fr) auto;
  }

  .workspace-select {
    display: none;
  }
}
</style>
