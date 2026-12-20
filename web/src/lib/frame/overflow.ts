// How many nav items fit in `available` px, in order. When not all fit, the rest go into a "More"
// menu, whose button needs room too. Labels are never cut short (handoff 03: German runs longer).
export function visibleCount(
  itemWidths: readonly number[],
  available: number,
  moreWidth: number,
): number {
  const total = itemWidths.reduce((sum, w) => sum + w, 0);
  if (total <= available) {
    return itemWidths.length;
  }
  let used = moreWidth;
  let count = 0;
  for (const width of itemWidths) {
    if (used + width > available) {
      break;
    }
    used += width;
    count++;
  }
  return count;
}
