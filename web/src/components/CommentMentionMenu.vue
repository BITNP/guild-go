<script setup lang="ts">
import { ref, watch } from "vue";

import UserAvatar from "@/components/UserAvatar.vue";
import type { UserSummary } from "@/lib/api";

defineEmits<{ pick: [user: UserSummary] }>();
const props = defineProps<{
  id: string;
  choices: UserSummary[];
  active: number;
  loading: boolean;
  failed: boolean;
}>();
const menu = ref<HTMLElement | null>(null);

watch(
  () => props.active,
  () => {
    const panel = menu.value;
    const option = panel?.querySelector<HTMLElement>('[aria-selected="true"]');
    if (!panel || !option) {
      return;
    }
    const bottom = option.offsetTop + option.offsetHeight;
    if (option.offsetTop < panel.scrollTop) {
      panel.scrollTop = option.offsetTop;
    } else if (bottom > panel.scrollTop + panel.clientHeight) {
      panel.scrollTop = bottom - panel.clientHeight;
    }
  },
  { flush: "post" },
);
</script>

<template>
  <div ref="menu" class="mention-menu" @pointerdown.prevent>
    <div :id aria-label="选择提及的成员" role="listbox">
      <button
        v-for="(user, index) in choices"
        :key="user.subject"
        :id="`${id}-${index}`"
        :aria-selected="index === active"
        class="mention-option"
        role="option"
        tabindex="-1"
        type="button"
        @click="$emit('pick', user)"
      >
        <UserAvatar :name="user.userName" :size="24" :src="user.avatar" />
        <span>{{ user.userName }}</span>
        <small v-if="user.positions[0]">{{ user.positions[0].label }}</small>
      </button>
    </div>
    <p v-if="choices.length === 0" class="mention-status" role="status">
      {{
        loading
          ? "正在加载成员…"
          : failed
            ? "暂时无法加载成员"
            : "没有匹配的成员"
      }}
    </p>
  </div>
</template>

<style scoped>
.mention-menu {
  position: absolute;
  z-index: 1;
  width: min(100%, 22rem);
  max-height: 13rem;
  overflow: auto;
  padding: 4px;
  border: 1px solid var(--guild-border);
  border-radius: 6px;
  background: var(--guild-surface);
  box-shadow: 0 4px 12px var(--guild-shadow);
  color: var(--guild-text);
  font-size: 14px;
}
.mention-option {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 8px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.mention-option:hover,
.mention-option[aria-selected="true"] {
  background: var(--guild-primary-soft);
}
.mention-status,
.mention-option small {
  color: var(--guild-muted);
}
.mention-status {
  margin: 4px 8px;
}
</style>
