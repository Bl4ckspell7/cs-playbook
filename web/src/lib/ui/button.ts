// Handoff 05. Class strings rather than components, so a link or a bits-ui trigger can look like
// a button too.

export const buttonVariants = ["primary", "outline", "ghost", "marker", "danger"] as const;
export type ButtonVariant = (typeof buttonVariants)[number];

export const iconButtonVariants = ["ghost", "outline"] as const;
export type IconButtonVariant = (typeof iconButtonVariants)[number];

// Disabled links carry aria-disabled, buttons the disabled attribute.
const disabled =
  "disabled:pointer-events-none disabled:opacity-40 aria-disabled:pointer-events-none aria-disabled:opacity-40";

export const buttonSizes = ["md", "sm"] as const;
export type ButtonSize = (typeof buttonSizes)[number];

// A minimum, not a height: German labels may wrap on a narrow phone rather than overflow.
const buttonBase = `inline-flex shrink-0 items-center justify-center gap-2 rounded-xs border px-3.5 text-center text-base transition-colors duration-120 ease-standard roomy:min-h-11 ${disabled}`;

// 40 px on desktop, 36 px in a top bar (sm); 44 px in the phone frame and overlay mode.
const buttonHeight: Record<ButtonSize, string> = { md: "min-h-10", sm: "min-h-9" };

const buttonLook: Record<ButtonVariant, string> = {
  // One per view.
  primary: "border-inverse bg-inverse font-semibold text-on-inverse hover:bg-inverse/85",
  outline: "border-line-control font-medium text-ink hover:bg-raised",
  ghost: "border-transparent font-medium text-ink hover:bg-raised",
  // Only for "exactly here" actions, such as setting the aim pixel.
  marker: "border-marker font-semibold text-marker-ink hover:bg-raised",
  danger: "border-warning font-semibold text-warning hover:bg-raised",
};

export function buttonClass(variant: ButtonVariant = "outline", size: ButtonSize = "md"): string {
  return `${buttonBase} ${buttonHeight[size]} ${buttonLook[variant]}`;
}

// 36 px square on desktop, 44 px in the phone frame and overlay mode.
const iconButtonBase = `inline-flex size-9 shrink-0 items-center justify-center rounded-xs border text-ink transition-colors duration-120 ease-standard hover:bg-raised roomy:size-11 ${disabled}`;

const iconButtonLook: Record<IconButtonVariant, string> = {
  ghost: "border-transparent",
  outline: "border-line-control",
};

export function iconButtonClass(variant: IconButtonVariant = "ghost"): string {
  return `${iconButtonBase} ${iconButtonLook[variant]}`;
}

// The leading icon of a button: 16 px, 18 px where controls are 44 px.
export const buttonIconClass = "size-4 roomy:size-[18px]";

// Handoff 05: a select looks like an outline button, with its value left and the chevron right.
export const selectTriggerClass = `inline-flex min-h-10 min-w-40 shrink-0 items-center justify-between gap-2 rounded-xs border border-line-control px-3 text-ink transition-colors duration-120 ease-standard hover:bg-raised roomy:min-h-11 ${disabled}`;
