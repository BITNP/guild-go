<script setup lang="ts">
import { ImagePlus } from "@lucide/vue";
import { NAlert, NButton, NCard, NCheckbox, NInput, NText } from "naive-ui";
import { ref, useId } from "vue";

import CommentMentionMenu from "@/components/CommentMentionMenu.vue";
import ImageGallery from "@/components/ImageGallery.vue";
import ImageUploadPreview from "@/components/ImageUploadPreview.vue";
import { useCommentComposer } from "@/composables/useCommentComposer";
import {
  COMMENT_IMAGE_ACCEPT,
  COMMENT_IMAGE_LIMIT,
} from "@/composables/useCommentImageDrafts";
import type { Comment } from "@/lib/api";

const emit = defineEmits<{ created: [comment: Comment] }>();
const props = defineProps<{ nodeId: number }>();
const fileInput = ref<HTMLInputElement | null>(null);
const hintId = useId();
const {
  body,
  mention,
  canNotify,
  notificationRegistered,
  submitting,
  error,
  dragging,
  images,
  pending,
  retry,
  remove,
  selectFiles,
  pasteImages,
  dragEnter,
  dragOver,
  dragLeave,
  dropFiles,
  submit,
} = useCommentComposer(() => props.nodeId, {
  emptyMessage: "请输入进展或添加图片",
  onCreated: (comment) => emit("created", comment),
});
const { notifyQQ, query, choices, active, loading, failed, menuId } = mention;

function shortcut(event: KeyboardEvent) {
  if (mention.handleKey(event)) {
    return;
  }
  if (
    !event.isComposing &&
    event.keyCode !== 229 &&
    (event.ctrlKey || event.metaKey) &&
    event.key === "Enter"
  ) {
    event.preventDefault();
    void submit();
  }
}
</script>

<template>
  <div
    class="composer-shell"
    @dragenter="dragEnter"
    @dragleave="dragLeave"
    @dragover="dragOver"
    @drop="dropFiles"
  >
    <NCard size="small">
      <form @submit.prevent="submit">
        <div class="mention-field">
          <NInput
            :autosize="{ minRows: 2, maxRows: 10 }"
            :disabled="submitting"
            :input-props="{
              ...mention.inputHandlers,
              'aria-label': '发布进展',
              'aria-describedby': hintId,
              'aria-autocomplete': 'list',
              'aria-controls': query ? menuId : undefined,
              'aria-activedescendant':
                choices.length > 0 ? `${menuId}-${active}` : undefined,
              'onPaste': pasteImages,
            }"
            :maxlength="5000"
            placeholder="写下进展或问题，输入 @ 提及成员…"
            type="textarea"
            :value="body"
            @keydown="shortcut"
          />
          <CommentMentionMenu
            v-if="query"
            :id="menuId"
            :active
            :choices
            :failed
            :loading
            @pick="mention.pick"
          />
        </div>
        <ImageGallery>
          <div v-if="images.length > 0" class="image-previews">
            <ImageUploadPreview
              v-for="image in images"
              :key="image.src"
              :disabled="submitting"
              :error="
                image.status.state === 'failed' ? image.status.message : null
              "
              :name="image.file.name"
              :src="image.src"
              :uploading="image.status.state === 'uploading'"
              @remove="remove(image)"
              @retry="retry(image)"
            />
          </div>
        </ImageGallery>
        <div class="composer-actions">
          <NButton
            :disabled="submitting || images.length >= COMMENT_IMAGE_LIMIT"
            size="small"
            @click="fileInput?.click()"
          >
            <template #icon><ImagePlus :size="16" /></template>
            添加图片 {{ images.length }}/{{ COMMENT_IMAGE_LIMIT }}
          </NButton>
          <NText :id="hintId" class="composer-hint" depth="3">
            可粘贴或拖拽图片，最多 {{ COMMENT_IMAGE_LIMIT }} 张 · Ctrl / ⌘ +
            Enter 发布
          </NText>
          <NCheckbox
            v-if="canNotify"
            v-model:checked="notifyQQ"
            :disabled="submitting"
          >
            同时 QQ 通知所提及的成员
          </NCheckbox>
          <NText v-if="notificationRegistered" role="status" type="success">
            QQ 通知已登记
          </NText>
          <NButton
            attr-type="submit"
            :disabled="pending"
            :loading="submitting"
            size="small"
            type="primary"
          >
            发布进展
          </NButton>
        </div>
        <input
          ref="fileInput"
          :accept="COMMENT_IMAGE_ACCEPT"
          class="file-input"
          multiple
          type="file"
          @change="selectFiles"
        />
        <NAlert v-if="error" class="composer-error" role="alert" type="error">
          {{ error }}
        </NAlert>
      </form>
    </NCard>
    <div v-if="dragging" aria-hidden="true" class="drop-hint">
      <ImagePlus :size="22" />
      <span>松开以添加图片</span>
    </div>
  </div>
</template>

<style scoped>
.composer-shell {
  position: relative;
}
.mention-field {
  position: relative;
}
.drop-hint {
  position: absolute;
  z-index: 2;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 1px dashed var(--guild-primary);
  border-radius: 8px;
  background: var(--guild-surface);
  color: var(--guild-primary);
  font-size: 14px;
  font-weight: 600;
  pointer-events: none;
}
.image-previews {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  padding: 16px 6px 4px;
}
.composer-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  margin-top: 12px;
}
.file-input {
  display: none;
}
.composer-hint {
  margin-right: auto;
  font-size: 12px;
  line-height: 1.5;
}
.composer-error {
  margin-top: 12px;
}
</style>
