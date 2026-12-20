import { readSetting, writeSetting } from "./storage.js";
import { parseThemeChoice, resolveTheme, type ThemeChoice, themeKey } from "./theme.js";

// The browser chrome colour per theme: the surface colour of theme.css.
const chromeColour = { dark: "#16171A", light: "#F7F6F2" } as const;

class ThemeSetting {
  choice = $state<ThemeChoice>(parseThemeChoice(readSetting(themeKey)));

  set(choice: ThemeChoice): void {
    this.choice = choice;
    writeSetting(themeKey, choice);
  }
}

export const theme = new ThemeSetting();

// Sets data-theme on <html>, and in system mode follows the OS. Returns the cleanup for $effect.
export function applyTheme(choice: ThemeChoice): () => void {
  const osLight = matchMedia("(prefers-color-scheme: light)");
  const apply = () => {
    const resolved = resolveTheme(choice, osLight.matches);
    document.documentElement.dataset.theme = resolved;
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute("content", chromeColour[resolved]);
  };
  apply();
  if (choice !== "system") {
    return () => {};
  }
  osLight.addEventListener("change", apply);
  return () => osLight.removeEventListener("change", apply);
}
