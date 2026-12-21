<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements";
  import Field from "./Field.svelte";
  import { fieldControlClass } from "./field.js";

  type Props = Omit<HTMLInputAttributes, "value"> & {
    label: string;
    hint?: string;
    error?: string;
    value?: string;
  };

  let { label, hint, error, value = $bindable(""), class: className, ...rest }: Props = $props();
</script>

<Field {label} {hint} {error} class={className}>
  {#snippet children({ id, describedby, invalid })}
    <input
      {...rest}
      {id}
      bind:value
      aria-describedby={describedby}
      aria-invalid={invalid ? "true" : undefined}
      class={[fieldControlClass, "h-11"]}
    />
  {/snippet}
</Field>
