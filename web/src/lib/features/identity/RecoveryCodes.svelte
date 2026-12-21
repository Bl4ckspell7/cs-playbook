<script lang="ts">
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import Checkbox from "#lib/ui/Checkbox.svelte";
  import CopyButton from "#lib/ui/CopyButton.svelte";
  import { recoveryCodesFileName, recoveryCodesText } from "./recovery.js";

  // The codes are shown this once: Continue waits until the person says they kept them.
  let {
    codes,
    username,
    oncontinue,
  }: { codes: string[]; username: string; oncontinue: () => void } = $props();

  let saved = $state(false);
  let heading = $state<HTMLHeadingElement>();

  const text = $derived(
    recoveryCodesText(
      codes,
      m.recovery_file_title({ username, site: location.host }),
      m.recovery_file_note(),
    ),
  );

  // The form that led here is gone; the codes are what to read now.
  $effect(() => {
    heading?.focus();
  });

  function download(): void {
    const url = URL.createObjectURL(new Blob([text], { type: "text/plain;charset=utf-8" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = recoveryCodesFileName(username);
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
</script>

<section aria-labelledby="recovery-codes-title" class="flex flex-col gap-4">
  <div>
    <h1
      id="recovery-codes-title"
      bind:this={heading}
      tabindex="-1"
      class="text-ink text-xl font-semibold outline-none"
    >
      {m.recovery_codes_title()}
    </h1>
    <p class="text-md text-ink-muted mt-1">{m.recovery_codes_body()}</p>
  </div>
  <ul
    aria-label={m.recovery_codes_list()}
    class="bg-raised text-md text-ink flex flex-col gap-1 px-4 py-3 font-mono whitespace-nowrap"
  >
    {#each codes as code (code)}
      <li>{code}</li>
    {/each}
  </ul>
  <div class="flex flex-wrap gap-3">
    <CopyButton {text} label={m.recovery_codes_copy()} />
    <Button onclick={download}>{m.recovery_codes_download()}</Button>
  </div>
  <Checkbox label={m.recovery_codes_saved()} bind:checked={saved} />
  <Button variant="primary" class="self-start" disabled={!saved} onclick={oncontinue}>
    {m.sign_in_continue()}
  </Button>
</section>
