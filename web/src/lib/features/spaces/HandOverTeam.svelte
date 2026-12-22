<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { page } from "$app/state";
  import { signInMethodsQuery } from "#lib/features/identity/api.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { useRecentSignIn } from "#lib/features/identity/recent.svelte.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import Select from "#lib/ui/Select.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import { handOverTeam, membersQuery, refreshTeam, type Team } from "./api.js";
  import { refusalCode } from "./errors.js";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const members = membersQuery(() => team.slug);
  const methods = signInMethodsQuery(() => true);
  const session = useRecentSignIn(methods);
  const signInAgain = $derived(
    `/sign-in?again=1&returnTo=${encodeURIComponent(page.url.pathname)}`,
  );

  const nobody = "nobody";
  // Display names can repeat, usernames can't.
  const others = $derived(
    (members.data ?? [])
      .filter((member) => member.role !== "owner")
      .map((member) => ({
        value: member.id ?? "",
        label: `${member.displayName} @${member.username ?? ""}`,
        name: member.displayName,
      })),
  );
  let chosen = $state(nobody);
  // Someone who left meanwhile isn't chosen any more.
  const next = $derived(others.find((o) => o.value === chosen));

  let open = $state(false);
  let error = $state<string>();
  let busy = $state(false);

  async function handOver(): Promise<void> {
    if (!next) {
      return;
    }
    const { value, name } = next;
    busy = true;
    error = undefined;
    try {
      await handOverTeam(team.slug, value);
      toasts.show(m.team_handed_over({ name }));
    } catch (reason) {
      switch (refusalCode(reason)) {
        case "sign-in-again":
          session.refuse();
          break;
        case "too-many-teams":
          error = m.team_hand_over_too_many({ name });
          break;
        default:
          error = m.team_hand_over_failed();
      }
    }
    // Handed over, this section goes; it stays when the team is still theirs.
    await refreshTeam(queryClient, team.slug);
    busy = false;
  }
</script>

<section aria-labelledby="team-hand-over" class="mt-10 flex max-w-xl flex-col items-start gap-3">
  <h2 id="team-hand-over" class="text-ink text-lg font-semibold">{m.team_hand_over()}</h2>
  <p class="text-ink-muted text-sm">{m.team_hand_over_hint()}</p>
  {#if members.isError}
    <Notice>{m.members_failed()}</Notice>
  {:else if members.data && others.length === 0}
    <p class="text-md text-ink">{m.team_hand_over_nobody()}</p>
  {:else if members.data}
    {#if methods.data && !session.recent}
      <Notice tone="info">{m.team_hand_over_again()}</Notice>
      <Button href={signInAgain}>{m.settings_sign_in_again()}</Button>
    {/if}
    <Select
      bind:value={() => next?.value ?? nobody, (id) => (chosen = id)}
      options={[{ value: nobody, label: m.team_hand_over_choose() }, ...others]}
      label={m.team_hand_over_to()}
      text="sans"
      class="max-w-full text-left"
    />
    {#if error}
      <Notice>{error}</Notice>
    {/if}
    <Button
      variant="danger"
      disabled={!next || !session.recent || busy}
      onclick={() => (open = true)}
    >
      {m.team_hand_over_confirm()}
    </Button>
  {/if}
</section>

<ConfirmDialog
  bind:open
  title={m.team_hand_over_title({ team: team.name, name: next?.name ?? "" })}
  description={m.team_hand_over_body()}
  confirmLabel={m.team_hand_over_confirm()}
  destructive
  onconfirm={handOver}
/>
