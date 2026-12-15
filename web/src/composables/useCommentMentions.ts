import type { MaybeRefOrGetter, Ref } from "vue";
import {
  computed,
  nextTick,
  onBeforeUnmount,
  ref,
  toValue,
  useId,
  watch,
} from "vue";

import type { CommentMention, UserSummary } from "@/lib/api";
import { fetchNodeMembers, fetchUsers } from "@/lib/api";
import {
  COMMENT_MENTION_LIMIT,
  findMentionQuery,
  replaceMentionRanges,
  updateMentionRanges,
} from "@/lib/mentions";

export function useCommentMentions(
  nodeId: MaybeRefOrGetter<number>,
  body: Ref<string>,
) {
  const mentions = ref<CommentMention[]>([]);
  const notifyQQ = ref(false);
  const query = ref<ReturnType<typeof findMentionQuery>>(null);
  const users = ref<UserSummary[]>([]);
  const loading = ref(false);
  const failed = ref(false);
  const active = ref(0);
  const menuId = useId();
  let loaded = false;
  let directoryVersion = 0;
  let input: HTMLTextAreaElement | null = null;
  let selection: { start: number; end: number } | undefined;
  let composing = false;

  const choices = computed(() => {
    const needle = query.value?.query.toLocaleLowerCase();

    return needle === undefined
      ? []
      : users.value
          .filter((user) => user.userName.toLocaleLowerCase().includes(needle))
          .slice(0, 6);
  });

  async function loadUsers() {
    if (loaded || loading.value) {
      return;
    }
    const version = directoryVersion;
    const id = toValue(nodeId);
    loading.value = true;
    failed.value = false;
    try {
      const [directory, people] = await Promise.all([
        fetchUsers(),
        fetchNodeMembers(id).catch(() => null),
      ]);
      if (version !== directoryVersion) {
        return;
      }
      const preferred = new Set(
        [...(people?.leaders ?? []), ...(people?.members ?? [])].map(
          (member) => member.user.subject,
        ),
      );
      users.value = directory.sort(
        (a, b) =>
          Number(preferred.has(b.subject)) - Number(preferred.has(a.subject)) ||
          a.userName.localeCompare(b.userName, "zh-CN"),
      );
      loaded = true;
    } catch {
      if (version === directoryVersion) {
        failed.value = true;
      }
    } finally {
      if (version === directoryVersion) {
        loading.value = false;
      }
    }
  }

  function close() {
    query.value = null;
  }

  function beforeInput(event: InputEvent) {
    if (composing) {
      return;
    }
    const target = event.target as HTMLTextAreaElement;
    selection = { start: target.selectionStart, end: target.selectionEnd };
  }

  function updateText(event: Event) {
    const edit = event instanceof InputEvent ? event : null;
    if (composing || edit?.isComposing) {
      return;
    }
    input = event.target as HTMLTextAreaElement;
    const previous = body.value;
    body.value = input.value;
    const historyEdit = edit?.inputType.startsWith("history");
    const removed = previous.length - body.value.length;
    if (
      removed > 0 &&
      selection &&
      selection.start === selection.end &&
      edit?.inputType.startsWith("delete")
    ) {
      selection = {
        start: input.selectionStart,
        end: input.selectionStart + removed,
      };
    }
    mentions.value = updateMentionRanges(
      previous,
      body.value,
      mentions.value,
      historyEdit ? "history" : selection,
    );
    selection = undefined;
    if (mentions.value.length === 0) {
      notifyQQ.value = false;
    }
    if (
      input.selectionStart !== input.selectionEnd ||
      mentions.value.length >= COMMENT_MENTION_LIMIT ||
      edit?.inputType === "insertFromPaste" ||
      edit?.inputType === "insertFromDrop" ||
      historyEdit
    ) {
      close();

      return;
    }

    const range = findMentionQuery(body.value, input.selectionStart);
    query.value =
      range &&
      !mentions.value.some(
        (mention) => mention.start < range.end && mention.end > range.start,
      )
        ? range
        : null;
    active.value = 0;
    if (query.value) {
      void loadUsers();
    }
  }

  function pick(user: UserSummary) {
    const target = input;
    const range = query.value;
    if (!target || !range) {
      return;
    }
    const label = `@${user.userName}`;
    const text = `${
      body.value.slice(0, range.start) + label
    } ${body.value.slice(range.end)}`;
    if (text.length > target.maxLength && target.maxLength >= 0) {
      return;
    }
    const end = range.start + label.length;
    mentions.value = [
      ...replaceMentionRanges(
        mentions.value,
        range.start,
        range.end,
        label.length + 1,
      ),
      { subject: user.subject, start: range.start, end },
    ].sort((a, b) => a.start - b.start);
    body.value = text;
    close();
    void nextTick(() => {
      target.focus();
      target.setSelectionRange(end + 1, end + 1);
    });
  }

  function handleKey(event: KeyboardEvent) {
    if (
      !query.value ||
      composing ||
      event.isComposing ||
      event.keyCode === 229
    ) {
      return false;
    }
    const count = choices.value.length;
    if (event.key === "Escape") {
      close();
      event.stopPropagation();
    } else if (
      count &&
      (event.key === "ArrowUp" || event.key === "ArrowDown")
    ) {
      active.value =
        (active.value + count + (event.key === "ArrowUp" ? -1 : 1)) % count;
    } else if (
      count &&
      event.key === "Enter" &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.shiftKey
    ) {
      pick(choices.value[active.value]);
    } else {
      if (
        ["ArrowLeft", "ArrowRight", "End", "Home", "Tab"].includes(event.key)
      ) {
        close();
      }

      return false;
    }
    event.preventDefault();

    return true;
  }

  const inputHandlers = {
    onBeforeinput: beforeInput,
    onInput: updateText,
    onCompositionstart: (event: CompositionEvent) => {
      const target = event.target as HTMLTextAreaElement;
      selection = { start: target.selectionStart, end: target.selectionEnd };
      composing = true;
      close();
    },
    onCompositionend: (event: CompositionEvent) => {
      composing = false;
      updateText(event);
    },
    onBlur: close,
    onClick: close,
  };

  function clear() {
    mentions.value = [];
    notifyQQ.value = false;
    selection = undefined;
    close();
  }

  function resetDirectory() {
    directoryVersion++;
    loaded = false;
    loading.value = false;
    failed.value = false;
    users.value = [];
    clear();
  }

  watch(() => toValue(nodeId), resetDirectory);
  onBeforeUnmount(() => {
    directoryVersion++;
  });

  return {
    mentions,
    notifyQQ,
    query,
    choices,
    loading,
    failed,
    active,
    menuId,
    inputHandlers,
    handleKey,
    pick,
    clear,
  };
}
