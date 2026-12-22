// Settings live in localStorage, which can be unavailable (privacy modes, disabled storage):
// then a choice simply doesn't persist.

export function readSetting(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function writeSetting(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // not persisted; the choice still applies until the page reloads
  }
}

export function removeSetting(key: string): void {
  try {
    localStorage.removeItem(key);
  } catch {
    // nothing is stored there then
  }
}
