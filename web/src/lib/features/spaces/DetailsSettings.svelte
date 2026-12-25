<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick, untrack } from "svelte";
  import { ApiError } from "#lib/api/client.js";
  import { unanswered } from "#lib/api/queries.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextArea from "#lib/ui/TextArea.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import {
    queryKeys,
    type Team,
    type TeamDetails,
    teamDetailsQuery,
    updateTeamDetails,
  } from "./api.js";
  import { changedDetails, followDetails, isServer, isServerPassword, isVoice } from "./details.js";
  import { refusalCode } from "./errors.js";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const details = teamDetailsQuery(() => team.slug);
  // Their key is gone: the form starts empty, for entering them again.
  const unreadable = $derived(refusalCode(details.error) === "details-unreadable");

  let before: TeamDetails = { server: "", serverPassword: "", voice: "" };
  let form = $state<TeamDetails>({ ...before });

  // The cached details are on screen first, then the fresh ones; someone else may change them, too.
  $effect(() => {
    const latest = details.data;
    if (latest) {
      untrack(() => take(before, latest));
    }
  });

  function take(since: TeamDetails, latest: TeamDetails): void {
    form = followDetails(since, form, latest);
    before = latest;
  }

  let errors = $state<Partial<Record<keyof TeamDetails, string>>>({});
  let formError = $state<string>();
  let saving = $state(false);
  let formElement = $state<HTMLFormElement>();

  // Only what changed. When the stored details are still unreadable, as this page says, all of them:
  // not at once, since someone may have entered them again, or put the key back.
  async function send(sent: TeamDetails, change: Partial<TeamDetails>): Promise<TeamDetails> {
    try {
      return await updateTeamDetails(team.slug, change);
    } catch (error) {
      if (unreadable && refusalCode(error) === "details-unreadable") {
        return updateTeamDetails(team.slug, sent);
      }
      throw error;
    }
  }

  async function save(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    formError = undefined;
    errors = {
      server: isServer(form.server) ? undefined : m.details_server_invalid(),
      serverPassword: isServerPassword(form.serverPassword)
        ? undefined
        : m.details_password_invalid(),
      voice: isVoice(form.voice) ? undefined : m.details_voice_length(),
    };
    if (errors.server || errors.serverPassword || errors.voice) {
      await tick();
      formElement?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
      return;
    }
    const sent = { ...form };
    const change = changedDetails(before, sent);
    if (unreadable && Object.keys(change).length === 0) {
      return; // nothing entered: the stored ones may still come back with their key
    }
    saving = true;
    try {
      const saved = await send(sent, change);
      // Whatever was typed while it saved stays, as a new edit.
      take(sent, saved);
      // A fetch already on its way may carry the details from before the change.
      await queryClient.cancelQueries({ queryKey: queryKeys.details(team.slug) });
      queryClient.setQueryData(queryKeys.details(team.slug), saved);
      toasts.show(m.details_saved());
    } catch (error) {
      // A rule only the server knows: trying again won't help, its reason will.
      formError =
        error instanceof ApiError && error.status === 400 ? error.message : m.details_save_failed();
      if (refusalCode(error) === "details-unreadable") {
        void details.refetch();
      }
    } finally {
      saving = false;
    }
  }
</script>

<section aria-labelledby="server-and-voice" class="mt-10 max-w-xl">
  <h2 id="server-and-voice" class="text-ink text-lg font-semibold">{m.details_title()}</h2>
  <p class="text-ink-muted mt-2 text-sm">{m.details_settings_hint()}</p>
  {#if details.isPending}
    <div aria-busy="true" class="mt-4">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-24 w-full" />
    </div>
  {:else if unanswered(details) && !unreadable}
    <div class="mt-4"><Notice>{m.details_failed()}</Notice></div>
  {:else}
    {#if unreadable}
      <div class="mt-4"><Notice>{m.details_unreadable()}</Notice></div>
    {/if}
    <form
      bind:this={formElement}
      onsubmit={save}
      novalidate
      aria-labelledby="server-and-voice"
      class="mt-4 flex flex-col gap-5"
    >
      <TextField
        label={m.details_server_optional()}
        hint={m.details_server_hint()}
        error={errors.server}
        bind:value={form.server}
        inputmode="url"
        autocomplete="off"
        autocapitalize="none"
        spellcheck={false}
        maxlength={300}
      />
      <!-- new-password: or the browser fills in the person's own. -->
      <PasswordField
        label={m.details_password_optional()}
        error={errors.serverPassword}
        bind:value={form.serverPassword}
        autocomplete="new-password"
        maxlength={200}
      />
      <TextArea
        label={m.details_voice_optional()}
        hint={m.details_voice_hint()}
        error={errors.voice}
        bind:value={form.voice}
        rows={3}
      />
      {#if formError}
        <Notice>{formError}</Notice>
      {/if}
      <Button type="submit" class="self-start" disabled={saving}>{m.details_save()}</Button>
    </form>
  {/if}
</section>
