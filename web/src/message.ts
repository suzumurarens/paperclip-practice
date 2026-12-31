/** Turns a word count into a short sentence. */
export function message(words: number): string {
  if (!Number.isInteger(words) || words < 0) throw new RangeError("words must be 0 or more");
  return words === 0 ? "文字がありません" : `${words}語あります`;
}
