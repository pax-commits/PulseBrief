<script setup>
defineProps({
  as: {
    type: String,
    default: "section",
  },
  padding: {
    type: String,
    default: "",
  },
  interactive: {
    type: Boolean,
    default: false,
  },
});
</script>

<template>
  <component
    :is="as"
    class="base-card"
    :class="{ interactive }"
    :style="padding ? { padding } : undefined"
  >
    <slot />
  </component>
</template>

<style scoped>
.base-card {
  background:
    linear-gradient(
      145deg,
      rgba(255, 255, 255, 0.995),
      rgba(250, 252, 255, 0.97)
    );
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-card);
}

.base-card.interactive {
  transition:
    transform var(--transition-normal),
    border-color var(--transition-normal),
    box-shadow var(--transition-normal);
}

.base-card.interactive:hover {
  border-color: var(--color-border-strong);
  box-shadow: var(--shadow-card-hover);
  transform: translateY(-2px);
}
</style>
