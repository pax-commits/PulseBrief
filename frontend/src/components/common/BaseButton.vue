<script setup>
import BaseIcon from "./BaseIcon.vue";

defineProps({
  variant: {
    type: String,
    default: "primary",
    validator: (value) => ["primary", "secondary", "ghost"].includes(value),
  },
  size: {
    type: String,
    default: "md",
    validator: (value) => ["sm", "md", "lg"].includes(value),
  },
  type: {
    type: String,
    default: "button",
  },
  loading: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  block: {
    type: Boolean,
    default: false,
  },
  icon: {
    type: String,
    default: "",
  },
});

defineEmits(["click"]);
</script>

<template>
  <button
    :type="type"
    class="base-button"
    :class="[variant, size, { block }]"
    :disabled="disabled || loading"
    @click="$emit('click', $event)"
  >
    <BaseIcon
      v-if="loading"
      name="refresh"
      :size="17"
      class="loading-icon"
    />

    <BaseIcon
      v-else-if="icon"
      :name="icon"
      :size="17"
    />

    <slot />

    <slot name="suffix" />
  </button>
</template>

<style scoped>
.base-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  font-weight: 680;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition:
    transform var(--transition-fast),
    border-color var(--transition-fast),
    box-shadow var(--transition-fast),
    opacity var(--transition-fast);
}

.base-button:hover:not(:disabled) {
  transform: translateY(-1px);
}

.base-button:disabled {
  cursor: not-allowed;
  opacity: 0.62;
}

.base-button.sm {
  min-height: 34px;
  padding: 0 12px;
  font-size: 12px;
}

.base-button.md {
  min-height: 42px;
  padding: 0 16px;
  font-size: 13px;
}

.base-button.lg {
  min-height: 50px;
  padding: 0 18px;
  font-size: 14px;
}

.base-button.block {
  width: 100%;
}

.base-button.primary {
  color: #ffffff;
  background:
    linear-gradient(
      135deg,
      #2f78ff 0%,
      #1760ee 68%,
      #1352d4 100%
    );
  border: 1px solid var(--color-primary);
  box-shadow:
    var(--shadow-primary),
    inset 0 1px 0 rgba(255, 255, 255, 0.28);
}

.base-button.primary:hover:not(:disabled) {
  box-shadow:
    0 15px 30px rgba(36, 107, 253, 0.3),
    inset 0 1px 0 rgba(255, 255, 255, 0.28);
}

.base-button.secondary {
  color: var(--color-text-secondary);
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid var(--color-border);
  box-shadow: 0 7px 18px rgba(17, 41, 78, 0.035);
}

.base-button.secondary:hover:not(:disabled) {
  border-color: var(--color-border-strong);
  box-shadow: 0 10px 24px rgba(17, 41, 78, 0.07);
}

.base-button.ghost {
  color: var(--color-text-tertiary);
  background: transparent;
  border: 1px solid transparent;
}

.base-button.ghost:hover:not(:disabled) {
  color: var(--color-primary);
  background: var(--color-primary-soft);
}

.loading-icon {
  animation: spin 0.75s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
