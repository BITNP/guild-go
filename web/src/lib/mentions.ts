import type { CommentMention } from "./api.ts";

export const COMMENT_MENTION_LIMIT = 20;

export function findMentionQuery(text: string, caret: number) {
  const match =
    /(?:^|[\s([（【，、：。！？；])([@＠]([\p{L}\p{M}\p{N}_.-]*))$/u.exec(
      text.slice(0, caret),
    );

  return match
    ? { start: caret - match[1].length, end: caret, query: match[2] }
    : null;
}

// Draft positions follow textarea indices (UTF-16). Convert at the API boundary.
export const serializeMentions = (text: string, mentions: CommentMention[]) =>
  mentions.map(({ subject, start, end }) => ({
    subject,
    start: [...text.slice(0, start)].length,
    end: [...text.slice(0, end)].length,
  }));

export function replaceMentionRanges(
  mentions: CommentMention[],
  start: number,
  end: number,
  insertedLength: number,
): CommentMention[] {
  const shift = insertedLength - (end - start);

  return mentions.flatMap((mention) => {
    if (mention.end <= start) {
      return [mention];
    }
    if (mention.start >= end) {
      return [
        { ...mention, start: mention.start + shift, end: mention.end + shift },
      ];
    }

    return [];
  });
}

export function updateMentionRanges(
  before: string,
  after: string,
  mentions: CommentMention[],
  edit?: { start: number; end: number } | "history",
) {
  if (edit && edit !== "history") {
    const { start, end } = edit;
    const suffix = before.slice(end);
    const insertedLength = after.length - start - suffix.length;
    if (
      insertedLength >= 0 &&
      after.startsWith(before.slice(0, start)) &&
      after.endsWith(suffix)
    ) {
      return replaceMentionRanges(mentions, start, end, insertedLength);
    }
  }
  if (before === after) {
    return mentions;
  }

  const shorterLength = Math.min(before.length, after.length);
  let prefix = 0;
  while (prefix < shorterLength && before[prefix] === after[prefix]) {
    prefix++;
  }
  // Undo/redo's selection does not describe the edit. With repeated text,
  // invalidate the union of possible edit ranges rather than guessing which
  // occurrence kept its identity.
  const suffixLimit =
    edit === "history" ? shorterLength : shorterLength - prefix;
  let suffix = 0;
  while (
    suffix < suffixLimit &&
    before[before.length - 1 - suffix] === after[after.length - 1 - suffix]
  ) {
    suffix++;
  }

  const start = Math.min(prefix, shorterLength - suffix);
  const end = before.length - Math.min(suffix, shorterLength - prefix);

  return replaceMentionRanges(
    mentions,
    start,
    end,
    end - start + after.length - before.length,
  );
}
