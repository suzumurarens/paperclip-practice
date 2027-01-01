import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { bindAnalysis } from "./app.ts";

class FakeElement {
  textContent = "";
  children: FakeElement[] = [];

  set innerHTML(_value: string) {
    assert.fail("HTML must never be assigned");
  }

  append(...children: FakeElement[]) {
    this.children.push(...children);
  }

  replaceChildren(...children: FakeElement[]) {
    this.children = children;
  }
}

function setup(fetchAnalysis: typeof fetch) {
  let submit: ((event: SubmitEvent) => void) | undefined;
  const view = {
    form: {
      addEventListener(_name: string, listener: (event: SubmitEvent) => void) {
        submit = listener;
      },
    },
    input: { value: "<b>x</b>" },
    button: { disabled: false },
    result: new FakeElement(),
    error: new FakeElement(),
    table: { hidden: false },
    rows: new FakeElement(),
    document: { createElement: () => new FakeElement() } as unknown as Pick<Document, "createElement">,
  };
  bindAnalysis({ ...view, rows: view.rows as unknown as Pick<HTMLTableSectionElement, "replaceChildren"> }, fetchAnalysis);
  return {
    ...view,
    async submit() {
      assert.ok(submit);
      const event = new Event("submit", { cancelable: true }) as SubmitEvent;
      await submit(event);
      assert.equal(event.defaultPrevented, true);
    },
  };
}

test("clears previous output while waiting and renders words as text", async () => {
  const pending = Promise.withResolvers<Response>();
  let requests = 0;
  const view = setup((url, options) => {
    requests++;
    assert.equal(url, "/analyze");
    assert.equal(options?.method, "POST");
    assert.equal(options?.body, "<b>x</b>");
    return pending.promise;
  });
  view.result.textContent = "前の結果";
  view.error.textContent = "前のエラー";
  view.rows.append(new FakeElement());

  const running = view.submit();
  assert.equal(view.button.disabled, true);
  assert.equal(view.result.textContent, "");
  assert.equal(view.error.textContent, "");
  assert.equal(view.table.hidden, true);
  assert.equal(view.rows.children.length, 0);
  await view.submit();
  assert.equal(requests, 1);

  pending.resolve(Response.json({ words: 1, chars: 8, lines: 1, top: [{ word: "<b>x</b>", count: 1 }] }));
  await running;
  assert.equal(view.button.disabled, false);
  assert.equal(view.result.textContent, "1語、8文字あります");
  assert.equal(view.table.hidden, false);
  assert.deepEqual(view.rows.children[0]?.children.map((cell) => cell.textContent), ["<b>x</b>", "1"]);
});

test("renders all five rows in response order", async () => {
  const top = [
    { word: "z", count: 3 },
    { word: "y", count: 2 },
    { word: "x", count: 2 },
    { word: "w", count: 1 },
    { word: "v", count: 1 },
  ];
  const view = setup(async () => Response.json({ words: 9, chars: 17, lines: 1, top }));
  await view.submit();
  assert.equal(view.table.hidden, false);
  assert.deepEqual(
    view.rows.children.map((row) => row.children.map((cell) => cell.textContent)),
    [["z", "3"], ["y", "2"], ["x", "2"], ["w", "1"], ["v", "1"]],
  );
});

test("hides the table for empty results", async () => {
  const view = setup(async () => Response.json({ words: 0, chars: 0, lines: 0, top: [] }));
  await view.submit();
  assert.equal(view.result.textContent, "文字がありません");
  assert.equal(view.table.hidden, true);
});

test("shows errors without partial output and re-enables submission", async () => {
  const cases: [typeof fetch, string][] = [
    [async () => Response.json({ error: "文章が長すぎます" }, { status: 413 }), "調べられませんでした。 文章が長すぎます"],
    [async () => new Response("unavailable", { status: 500 }), "調べられませんでした"],
    [async () => { throw new TypeError("network"); }, "調べられませんでした"],
    [async () => Response.json({ words: 1, chars: 1, lines: 1, top: [{ word: "x", count: 0 }] }), "調べられませんでした"],
  ];
  for (const [fetchAnalysis, expected] of cases) {
    const view = setup(fetchAnalysis);
    await view.submit();
    assert.equal(view.error.textContent, expected);
    assert.equal(view.button.disabled, false);
    assert.equal(view.result.textContent, "");
    assert.equal(view.table.hidden, true);
    assert.equal(view.rows.children.length, 0);
  }
});

test("the shipped HTML contains the view controls and uses local assets", () => {
  const html = readFileSync(new URL("../public/index.html", import.meta.url), "utf8");
  const main = readFileSync(new URL("./main.ts", import.meta.url), "utf8");
  for (const [, id] of main.matchAll(/querySelector<\w+>\("#([\w-]+)"\)/g)) {
    assert.ok(html.includes(`id="${id}"`));
  }
  assert.deepEqual([...html.matchAll(/(?:src|href)="([^"]+)"/g)].map((match) => match[1]), ["/style.css", "/main.js"]);
});
