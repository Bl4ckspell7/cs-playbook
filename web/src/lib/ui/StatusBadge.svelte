<script lang="ts">
  import Icon from "#lib/icons/Icon.svelte";
  import { isMutedStatus, type Status, statusLabel } from "./status.js";

  let { status }: { status: Status } = $props();
</script>

<!-- Handoff 05: 20 px, glyph and label, never colour alone. -->
<span
  class={[
    "border-line-strong tracking-status text-2xs inline-flex h-5 shrink-0 items-center gap-1 border px-1.5 font-mono whitespace-nowrap uppercase",
    isMutedStatus(status) ? "text-ink-muted" : "text-ink",
  ]}
>
  <Icon name="status/{status}" size={12} />
  {statusLabel(status)}
</span>
