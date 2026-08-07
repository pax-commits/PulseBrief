<script setup>
defineProps({
  name: {
    type: String,
    default: "用户",
  },
  initials: {
    type: String,
    default: "",
  },
  size: {
    type: String,
    default: "md",
    validator: (value) => ["sm", "md", "lg"].includes(value),
  },
  tone: {
    type: String,
    default: "blue",
  },
  online: {
    type: Boolean,
    default: false,
  },
});

function resolveInitials(name, initials) {
  if (initials) {
    return initials.slice(0, 2).toUpperCase();
  }

  return String(name)
    .trim()
    .split(/\s+/)
    .map((part) => part[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();
}
</script>

<template>
  <span class="avatar-wrap" :class="size" :title="name">
    <span class="avatar" :class="`tone-${tone}`">
      {{ resolveInitials(name, initials) }}
    </span>

    <span v-if="online" class="online-dot" />
  </span>
</template>

<style scoped>
.avatar-wrap {
  position: relative;
  display: inline-grid;
  flex: 0 0 auto;
  place-items: center;
}

.avatar-wrap.sm {
  width: 26px;
  height: 26px;
}

.avatar-wrap.md {
  width: 38px;
  height: 38px;
}

.avatar-wrap.lg {
  width: 46px;
  height: 46px;
}

.avatar {
  display: grid;
  width: 100%;
  height: 100%;
  place-items: center;
  color: #ffffff;
  font-weight: 750;
  border: 2px solid #ffffff;
  border-radius: 50%;
  box-shadow: 0 4px 12px rgba(17, 41, 78, 0.14);
  user-select: none;
}

.sm .avatar {
  font-size: 8px;
}

.md .avatar {
  font-size: 11px;
}

.lg .avatar {
  font-size: 12px;
}

.tone-blue {
  background: linear-gradient(145deg, #4d8aff, #246bfd);
}

.tone-slate {
  background: linear-gradient(145deg, #667085, #344054);
}

.tone-violet {
  background: linear-gradient(145deg, #9b8afb, #6941c6);
}

.tone-pink {
  background: linear-gradient(145deg, #ee46bc, #c11574);
}

.tone-green {
  background: linear-gradient(145deg, #32d583, #039855);
}

.tone-orange {
  background: linear-gradient(145deg, #fdb022, #f79009);
}

.online-dot {
  position: absolute;
  right: 0;
  bottom: 1px;
  width: 10px;
  height: 10px;
  background: var(--color-success);
  border: 2px solid #ffffff;
  border-radius: 50%;
}
</style>
