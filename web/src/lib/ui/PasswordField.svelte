<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements";
  import { m } from "#lib/paraglide/messages.js";
  import Field from "./Field.svelte";
  import { fieldControlClass } from "./field.js";
  import IconButton from "./IconButton.svelte";

  type Props = Omit<HTMLInputAttributes, "value" | "type"> & {
    label: string;
    hint?: string;
    error?: string;
    value?: string;
  };

  let { label, hint, error, value = $bindable(""), class: className, ...rest }: Props = $props();

  // Showing it helps on a phone keyboard and in the overlay, where typos are easy and nobody looks on.
  let shown = $state(false);
</script>

<Field {label} {hint} {error} class={className}>
  {#snippet children({ id, describedby, invalid })}
    <div class="relative">
      <input
        {...rest}
        {id}
        type={shown ? "text" : "password"}
        bind:value
        autocapitalize="none"
        spellcheck={false}
        aria-describedby={describedby}
        aria-invalid={invalid ? "true" : undefined}
        class={[fieldControlClass, "h-11 pr-12"]}
      />
      <!-- One name with a pressed state, so the control reads the same whether shown or not. -->
      <IconButton
        icon={shown ? "ui/eyeOff" : "ui/eye"}
        label={m.password_show()}
        tooltip={false}
        aria-pressed={shown}
        onclick={() => (shown = !shown)}
        class="roomy:top-0 roomy:right-0 absolute top-1 right-1"
      />
    </div>
  {/snippet}
</Field>
