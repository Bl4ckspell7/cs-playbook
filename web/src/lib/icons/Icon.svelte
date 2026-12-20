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
    size?: number;
    class?: string;
  }

  let { name, size = 24, class: className }: Props = $props();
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
  style:width="{size}px"
  style:height="{size}px"
  aria-hidden="true"
>
  {@html svg}
</span>
