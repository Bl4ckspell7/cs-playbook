// The text file a person keeps their recovery codes in: a title line, the codes, a note.
export function recoveryCodesText(codes: string[], title: string, note: string): string {
  return [title, "", ...codes, "", note, ""].join("\n");
}

export function recoveryCodesFileName(username: string): string {
  return `cs-playbook-recovery-codes-${username}.txt`;
}
