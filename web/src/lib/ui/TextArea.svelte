<script lang="ts">
  import type { HTMLTextareaAttributes } from "svelte/elements";
  import Field from "./Field.svelte";
  import { fieldControlClass } from "./field.js";

  type Props = Omit<HTMLTextareaAttributes, "value"> & {
    label: string;
    hint?: string;
    error?: string;
    value?: string;
  };

  let { label, hint, error, value = $bindable(""), class: className, ...rest }: Props = $props();
</script>

<Field {label} {hint} {error} class={className}>
  {#snippet children({ id, describedby, invalid })}
    <textarea
      {...rest}
      {id}
      bind:value
      aria-describedby={describedby}
      aria-invalid={invalid ? "true" : undefined}
      class={[fieldControlClass, "min-h-24 py-2.5 leading-[1.4]"]}></textarea>
  {/snippet}
</Field>
