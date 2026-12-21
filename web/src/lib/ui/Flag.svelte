<script lang="ts">
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";

  interface Props {
    kind: "outdated" | "copy" | "featured";
    // For a copy: the person or team it was copied from.
    from?: string;
  }

  let props: Props = $props();

  const label = $derived(
    props.kind === "outdated"
      ? m.flag_outdated()
      : props.kind === "featured"
        ? m.flag_featured()
        : m.flag_copy_of({ name: props.from ?? "" }),
  );
  const icon = $derived(
    props.kind === "outdated" ? "ui/warn" : props.kind === "featured" ? "ui/star" : "ui/copy",
  );
</script>

<!-- Handoff 02 and 05: OUTDATED in `warning` with a border, COPY OF and FEATURED as plain marks. -->
<span
  class={[
    "tracking-status text-2xs inline-flex h-5 shrink-0 items-center gap-1 font-mono whitespace-nowrap uppercase",
    props.kind === "outdated" ? "border-warning text-warning border px-1.5" : "text-ink-muted",
    props.kind === "featured" && "text-ink",
  ]}
>
  <Icon name={icon} size={12} />
  {label}
</span>
