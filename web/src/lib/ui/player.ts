// The colours the game gives teammates, each with the colour of the number on it: the dark one is too
// faint on the game's purple. Written out, or Tailwind would not find the classes.
export const playerColours = {
  blue: "bg-p1 text-on-roster",
  green: "bg-p2 text-on-roster",
  yellow: "bg-p3 text-on-roster",
  orange: "bg-p4 text-on-roster",
  purple: "bg-p5 text-on-p5",
} as const;

export type PlayerColour = keyof typeof playerColours;
