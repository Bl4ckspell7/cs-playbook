export type CopyStatus = "idle" | "copied" | "failed";

// Handoff 05: "Copied" shows for 2 s, then the label returns.
export const copyFeedbackMs = 2000;

// The Clipboard API needs a secure context (https or localhost) and may still refuse.
export async function copyText(
  text: string,
  clipboard: Pick<Clipboard, "writeText"> | undefined = globalThis.navigator?.clipboard,
): Promise<CopyStatus> {
  if (!clipboard) {
    return "failed";
  }
  try {
    await clipboard.writeText(text);
    return "copied";
  } catch {
    return "failed";
  }
}
