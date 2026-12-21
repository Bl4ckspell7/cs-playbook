<script lang="ts" module>
  // Every icon of the handoff, inlined at build time so it takes currentColor.
  const sources = import.meta.glob<string>("./*/*.svg", {
    query: "?raw",
    import: "default",
    eager: true,
  });
  const icons = new Map(Object.entries(sources).map(([path, svg]) => [path.slice(2, -4), svg]));
</script>

<script lang="ts">
  interface Props {
    name: string; // set/name, e.g. "ui/grid"
    // Pixels; null leaves the size to `class` (e.g. "size-4 roomy:size-[18px]").
    size?: number | null;
    class?: string;
  }

  let { name, size = 24, class: className }: Props = $props();
  const px = $derived(size === null ? undefined : `${size}px`);
  const svg = $derived(icons.get(name));

  $effect(() => {
    if (!svg) {
      console.error(`Icon: no icon named ${name}`);
    }
  });
</script>

<!-- Decorative: the control that holds it carries the name. -->
<span
  class={["inline-flex shrink-0 [&>svg]:size-full", className]}
  style:width={px}
  style:height={px}
  aria-hidden="true"
>
  {@html svg}
</span>
