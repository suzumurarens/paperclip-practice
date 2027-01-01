import { message } from "./message.ts";

interface View {
  form: { addEventListener(type: "submit", listener: (event: SubmitEvent) => void): void };
  input: Pick<HTMLTextAreaElement, "value">;
  button: Pick<HTMLButtonElement, "disabled">;
  result: Pick<HTMLElement, "textContent">;
  error: Pick<HTMLElement, "textContent">;
  table: Pick<HTMLTableElement, "hidden">;
  rows: Pick<HTMLTableSectionElement, "replaceChildren">;
  document: Pick<Document, "createElement">;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isCount(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}

function isWord(value: unknown): value is { word: string; count: number } {
  return isRecord(value) && typeof value.word === "string" && value.word.length > 0 &&
    isCount(value.count) && value.count > 0;
}

export function bindAnalysis(view: View, fetchAnalysis: typeof fetch): void {
  view.form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (view.button.disabled) return;

    view.button.disabled = true;
    view.result.textContent = "";
    view.error.textContent = "";
    view.rows.replaceChildren();
    view.table.hidden = true;
    const failure = "調べられませんでした";
    try {
      const response = await fetchAnalysis("/analyze", {
        method: "POST",
        headers: { "Content-Type": "text/plain; charset=utf-8" },
        body: view.input.value,
      });
      const data: unknown = await response.json();
      if (!response.ok) {
        view.error.textContent = isRecord(data) && typeof data.error === "string" && data.error
          ? `${failure}。 ${data.error}`
          : failure;
        return;
      }
      if (!isRecord(data) || !isCount(data.words) || !isCount(data.chars) ||
          !isCount(data.lines) || !Array.isArray(data.top) || data.top.length > 5 ||
          !data.top.every(isWord)) {
        throw new Error("Invalid analysis response");
      }
      const result = message(data.words, data.chars);
      const rows = data.top.map(({ word, count }) => {
        const row = view.document.createElement("tr");
        const wordCell = view.document.createElement("td");
        const countCell = view.document.createElement("td");
        wordCell.textContent = word;
        countCell.textContent = String(count);
        row.append(wordCell, countCell);
        return row;
      });
      view.rows.replaceChildren(...rows);
      view.table.hidden = rows.length === 0;
      view.result.textContent = result;
    } catch {
      view.error.textContent = failure;
    } finally {
      view.button.disabled = false;
    }
  });
}
