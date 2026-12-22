<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInMethodsQuery } from "#lib/features/identity/api.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { useRecentSignIn } from "#lib/features/identity/recent.svelte.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import Dialog from "#lib/ui/Dialog.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import { deleteTeam, dropTeam, queryKeys, type Team } from "./api.js";
  import { refusalCode } from "./errors.js";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const methods = signInMethodsQuery(() => true);
  const session = useRecentSignIn(methods);
  const signInAgain = $derived(
    `/sign-in?again=1&returnTo=${encodeURIComponent(page.url.pathname)}`,
  );

  let open = $state(false);
  let typed = $state("");
  let error = $state<string>();
  let deleting = $state(false);
  const matches = $derived(typed.trim().toLowerCase() === team.slug);

  // Each opening starts over. Not on closing: the dialog still shows while it fades out.
  function setOpen(next: boolean): void {
    if (next) {
      typed = "";
      error = undefined;
    }
    open = next;
  }

  async function remove(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (!matches || deleting) {
      return;
    }
    const gone = team;
    deleting = true;
    error = undefined;
    try {
      await deleteTeam(gone.slug);
      open = false;
      await goto("/teams", { replace: true });
      dropTeam(queryClient, gone);
      toasts.show(m.team_deleted());
      void queryClient.invalidateQueries({ queryKey: queryKeys.spaces });
    } catch (reason) {
      if (refusalCode(reason) === "sign-in-again") {
        open = false;
        session.refuse();
      } else {
        error = m.team_delete_failed();
      }
    } finally {
      deleting = false;
    }
  }
</script>

<section aria-labelledby="team-delete" class="mt-10 flex max-w-xl flex-col items-start gap-3">
  <h2 id="team-delete" class="text-ink text-lg font-semibold">{m.team_delete()}</h2>
  <p class="text-ink-muted text-sm">{m.team_delete_hint()}</p>
  {#if methods.data && !session.recent}
    <Notice tone="info">{m.team_delete_again()}</Notice>
    <Button href={signInAgain}>{m.settings_sign_in_again()}</Button>
  {/if}
  <Dialog
    bind:open={() => open, setOpen}
    title={m.team_delete_title({ name: team.name })}
    description={m.team_delete_body()}
  >
    {#snippet trigger(props)}
      <Button {...props} variant="danger" disabled={!session.recent}>{m.team_delete()}</Button>
    {/snippet}
    <form id="team-delete-form" onsubmit={remove} novalidate class="flex flex-col gap-4">
      <TextField
        label={m.team_delete_type({ slug: team.slug })}
        bind:value={typed}
        autocomplete="off"
        autocapitalize="none"
        spellcheck={false}
      />
      {#if error}
        <Notice>{error}</Notice>
      {/if}
    </form>
    {#snippet footer()}
      <Button onclick={() => (open = false)}>{m.cancel()}</Button>
      <Button
        type="submit"
        form="team-delete-form"
        variant="danger"
        disabled={!matches || deleting}
      >
        {m.team_delete()}
      </Button>
    {/snippet}
  </Dialog>
</section>
