const graphemes = new Intl.Segmenter(undefined, { granularity: "grapheme" });

// The one character an avatar shows: the first letter or digit of the name, upper-cased whole
// (so "ä" stays one letter), else its first character, else "?".
export function initial(name: string): string {
  const parts = [...graphemes.segment(name.trim())].map((s) => s.segment);
  const letter = parts.find((p) => /^[\p{L}\p{N}]/u.test(p)) ?? parts[0];
  return letter ? letter.toLocaleUpperCase() : "?";
}
