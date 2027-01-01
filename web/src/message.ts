/** Turns a word count and a character count into a short sentence. */
export function message(words: number, chars: number): string {
  if (!Number.isInteger(words) || words < 0) throw new RangeError("words must be 0 or more");
  if (!Number.isInteger(chars) || chars < 0) throw new RangeError("chars must be 0 or more");
  if (words > 0 && chars === 0) throw new RangeError("chars must be 1 or more when words is 1 or more");
  if (words > 0) return `${words}語、${chars}文字あります`;
  return chars === 0 ? "文字がありません" : "語がありません(空白だけの文です)";
}
