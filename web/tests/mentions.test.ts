import assert from "node:assert/strict";
import test from "node:test";

import {
  findMentionQuery,
  serializeMentions,
  updateMentionRanges,
} from "../src/lib/mentions.ts";

test("matches a mention trigger at a word boundary", () => {
  assert.deepEqual(findMentionQuery("好，＠小猫", 5), {
    start: 2,
    end: 5,
    query: "小猫",
  });
  assert.equal(findMentionQuery("foo@example", 11), null);
});

test("keeps identity through surrounding edits and invalidates replaced labels", () => {
  const text = "🐱 @甲 @甲";
  const first = { subject: "alice", start: 3, end: 5 };
  const second = { subject: "bob", start: 6, end: 8 };
  assert.deepEqual(serializeMentions(text, [first, second]), [
    { subject: "alice", start: 2, end: 4 },
    { subject: "bob", start: 5, end: 7 },
  ]);
  assert.deepEqual(
    updateMentionRanges(text, "🐱 @甲", [first, second], { start: 3, end: 6 }),
    [{ subject: "bob", start: 3, end: 5 }],
  );
  assert.deepEqual(
    updateMentionRanges(text, text, [first, second], { start: 3, end: 5 }),
    [second],
  );
  assert.deepEqual(updateMentionRanges(text, "🐱 @丙 @甲", [first, second]), [
    second,
  ]);
});

test("undo and redo preserve mentions outside the changed text", () => {
  const draft = "@甲 @乙";
  const mentions = [
    { subject: "alice", start: 0, end: 2 },
    { subject: "bob", start: 3, end: 5 },
  ];
  const withPrefix = `🐱 ${draft}`;
  const shifted = updateMentionRanges(draft, withPrefix, mentions, "history");

  assert.deepEqual(shifted, [
    { subject: "alice", start: 3, end: 5 },
    { subject: "bob", start: 6, end: 8 },
  ]);
  assert.deepEqual(
    updateMentionRanges(withPrefix, draft, shifted, "history"),
    mentions,
  );
  assert.deepEqual(
    updateMentionRanges(`${draft} 完成`, draft, mentions, "history"),
    mentions,
  );
  assert.deepEqual(
    updateMentionRanges(
      "@甲 @甲：@乙",
      "@甲：@乙",
      [
        mentions[0],
        { subject: "carol", start: 3, end: 5 },
        { subject: "bob", start: 6, end: 8 },
      ],
      "history",
    ),
    [mentions[1]],
  );
});
