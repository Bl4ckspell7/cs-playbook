export const utilities = ["smoke", "flash", "molotov", "incendiary", "he", "decoy"] as const;
export type Utility = (typeof utilities)[number];

export type Side = "t" | "ct";

// Game terms stay as players say them, in German too (handoff 10).
export const utilityLabels: Record<Utility, string> = {
  smoke: "Smoke",
  flash: "Flash",
  molotov: "Molotov",
  incendiary: "Incendiary",
  he: "HE",
  decoy: "Decoy",
};

// Whole class names, so Tailwind finds them. Molotov and incendiary share a colour (handoff 06).
export const utilityFill: Record<Utility, string> = {
  smoke: "bg-util-smoke",
  flash: "bg-util-flash",
  molotov: "bg-util-molotov",
  incendiary: "bg-util-molotov",
  he: "bg-util-he",
  decoy: "bg-util-decoy",
};
