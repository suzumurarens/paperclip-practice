import assert from "node:assert/strict";
import { test } from "node:test";
import { message } from "./message.ts";

test("message", () => {
  assert.equal(message(0, 0), "文字がありません");
  assert.equal(message(3, 14), "3語、14文字あります");
  assert.equal(message(0, 2), "語がありません(空白だけの文です)");
  assert.throws(() => message(-1, 0), RangeError);
  assert.throws(() => message(0, -1), RangeError);
  assert.throws(() => message(3, 1.5), RangeError);
  assert.throws(() => message(1, 0), RangeError);
  assert.throws(() => message(3, 0), RangeError);
});
