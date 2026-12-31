import assert from "node:assert/strict";
import { test } from "node:test";
import { message } from "./message.ts";

test("message", () => {
  assert.equal(message(0), "文字がありません");
  assert.equal(message(3), "3語あります");
  assert.throws(() => message(-1), RangeError);
});
