<script lang="ts">
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { inviteCode } from "./rules.js";

  // For a link that can't be opened directly, such as one copied from a chat into the Steam overlay.
  let link = $state("");
  let error = $state<string>();
  let form = $state<HTMLFormElement>();

  async function open(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const code = inviteCode(link);
    error = code ? undefined : m.team_invite_link_invalid();
    if (code) {
      await goto(`/teams/join#${code}`);
      return;
    }
    await tick();
    form?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
  }
</script>

<section aria-labelledby="open-invite" class="border-line mt-10 max-w-xl border-t pt-6">
  <h2 id="open-invite" class="text-ink text-lg font-semibold">{m.team_have_invite()}</h2>
  <form bind:this={form} onsubmit={open} novalidate class="mt-3 flex flex-col gap-4">
    <TextField
      label={m.invites_link()}
      hint={m.team_invite_link_hint({ example: `${page.url.host}/teams/join#…` })}
      {error}
      bind:value={link}
      inputmode="url"
      autocomplete="off"
      autocapitalize="none"
      spellcheck={false}
      maxlength={500}
    />
    <Button type="submit" class="self-start">{m.team_invite_open()}</Button>
  </form>
</section>
