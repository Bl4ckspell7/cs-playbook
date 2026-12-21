<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import type { Snippet } from "svelte";
  import Icon from "#lib/icons/Icon.svelte";

  // What the control inside must carry, so the label, hint and error belong to it.
  interface Control {
    id: string;
    describedby: string | undefined;
    invalid: boolean;
  }

  interface Props {
    label: string;
    hint?: string;
    error?: string;
    children: Snippet<[Control]>;
    class?: ClassValue | null;
  }

  let { label, hint, error, children, class: className }: Props = $props();

  const id = $props.id();
  const describedby = $derived(
    [hint ? `${id}-hint` : "", error ? `${id}-error` : ""].filter(Boolean).join(" ") || undefined,
  );
</script>

<div class={["flex flex-col gap-1.5", className]}>
  <label for={id} class="text-ink text-base font-medium">{label}</label>
  {@render children({ id, describedby, invalid: Boolean(error) })}
  {#if hint}
    <p id="{id}-hint" class="text-ink-muted text-sm">{hint}</p>
  {/if}
  {#if error}
    <p id="{id}-error" class="text-warning flex items-start gap-1.5 text-sm">
      <Icon name="ui/warn" size={16} class="mt-px" />{error}
    </p>
  {/if}
</div>
