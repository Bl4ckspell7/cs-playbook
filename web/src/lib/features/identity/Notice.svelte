<script lang="ts">
  import type { Snippet } from "svelte";
  import Icon from "#lib/icons/Icon.svelte";

  // A problem the person must know about (warning, read out at once) or a plain note.
  let { children, tone = "warning" }: { children: Snippet; tone?: "warning" | "info" } = $props();
</script>

<div
  role={tone === "warning" ? "alert" : "status"}
  class={[
    "bg-raised text-md text-ink flex items-start gap-2 border-l-2 px-3 py-2",
    tone === "warning" ? "border-warning" : "border-line-strong",
  ]}
>
  <Icon
    name={tone === "warning" ? "ui/warn" : "ui/lock"}
    size={16}
    class={`mt-0.5 shrink-0 ${tone === "warning" ? "text-warning" : "text-ink-muted"}`}
  />
  <p>{@render children()}</p>
</div>
