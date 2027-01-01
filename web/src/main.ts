import { bindAnalysis } from "./app.ts";

const form = document.querySelector<HTMLFormElement>("#analysis-form");
const input = document.querySelector<HTMLTextAreaElement>("#text");
const button = document.querySelector<HTMLButtonElement>("#analyze");
const result = document.querySelector<HTMLElement>("#result");
const error = document.querySelector<HTMLElement>("#error");
const table = document.querySelector<HTMLTableElement>("#top-words");
const rows = document.querySelector<HTMLTableSectionElement>("#word-rows");

if (form && input && button && result && error && table && rows) {
  bindAnalysis({ form, input, button, result, error, table, rows, document }, window.fetch.bind(window));
}
