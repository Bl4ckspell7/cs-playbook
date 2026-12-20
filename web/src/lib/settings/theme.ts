export const themeChoices = ["system", "dark", "light"] as const;
export type ThemeChoice = (typeof themeChoices)[number];
export type Theme = "dark" | "light";

// The inline script in app.html reads the same key before the first paint.
export const themeKey = "cs-playbook:theme";

export function parseThemeChoice(value: string | null): ThemeChoice {
  return themeChoices.find((choice) => choice === value) ?? "system";
}

// Dark is the default: "system" is light only when the OS asks for it.
export function resolveTheme(choice: ThemeChoice, osPrefersLight: boolean): Theme {
  if (choice === "system") {
    return osPrefersLight ? "light" : "dark";
  }
  return choice;
}
