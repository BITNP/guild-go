<script setup lang="ts">
import { computed } from "vue";

import type { CommentMention } from "@/lib/api";
import type { LinkSegment } from "@/lib/utils";
import { linkify } from "@/lib/utils";

const props = defineProps<{ body: string; mentions: CommentMention[] }>();
const segments = computed(() => {
  if (props.mentions.length === 0) {
    return linkify(props.body);
  }
  const body = [...props.body];
  const result: (
    LinkSegment | { type: "mention"; subject: string; value: string }
  )[] = [];
  let cursor = 0;
  for (const { subject, start, end } of props.mentions) {
    result.push(...linkify(body.slice(cursor, start).join("")));
    result.push({
      type: "mention",
      subject,
      value: body.slice(start, end).join(""),
    });
    cursor = end;
  }
  result.push(...linkify(body.slice(cursor).join("")));

  return result;
});
</script>

<template>
  <template v-for="(segment, index) in segments" :key="index">
    <RouterLink
      v-if="segment.type === 'mention'"
      class="mention-link"
      :to="{ name: 'user', params: { subject: segment.subject } }"
    >
      {{ segment.value }}
    </RouterLink>
    <a
      v-else-if="segment.type === 'link'"
      :href="segment.href"
      rel="noopener noreferrer"
      target="_blank"
    >
      {{ segment.value }}
    </a>
    <template v-else>{{ segment.value }}</template>
  </template>
</template>

<style scoped>
.mention-link {
  font-weight: 600;
}
</style>
