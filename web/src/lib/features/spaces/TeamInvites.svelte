<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import InviteDialog from "#lib/features/identity/InviteDialog.svelte";
  import {
    type InviteChoice,
    inviteUseChoices,
    shortDate,
  } from "#lib/features/identity/invites.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { lifetimeOptions } from "#lib/features/identity/wording.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import {
    createTeamInvite,
    endTeamInvite,
    type JoinRole,
    queryKeys,
    type Team,
    type TeamInvite,
    teamInvitesQuery,
  } from "./api.js";
  import { refusalCode } from "./errors.js";
  import JoinRequests from "./JoinRequests.svelte";
  import JoinRoleField from "./JoinRoleField.svelte";
  import { roleName } from "./labels.js";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const invites = teamInvitesQuery(() => team.slug);
  const locale = getLocale();

  // Unlike an invite to the site, one to a team can go without a limit.
  const none = "none";
  const lifetimes = [...lifetimeOptions(), { value: none, label: m.invites_days_always() }];
  const uses = [
    ...inviteUseChoices.map((n) => ({ value: String(n), label: String(n) })),
    { value: none, label: m.team_invites_any() },
  ];
  const limit = (value: string): number | undefined => (value === none ? undefined : Number(value));

  let role = $state<JoinRole>("viewer");

  async function create(choice: InviteChoice): Promise<string> {
    const created = await createTeamInvite(team.slug, {
      role,
      note: choice.note,
      expiresInDays: limit(choice.lifetime),
      maxUses: limit(choice.uses),
    });
    void queryClient.invalidateQueries({ queryKey: queryKeys.invites(team.slug) });
    return created.url;
  }

  function failure(error: unknown): string {
    return refusalCode(error) === "too-many-invites"
      ? m.team_invites_too_many()
      : m.invites_create_failed();
  }

  function nameOf(invite: TeamInvite): string {
    return invite.note || m.invites_untitled();
  }

  function metaOf(invite: TeamInvite): string {
    return [
      roleName(invite.role),
      invite.maxUses === null
        ? m.team_invites_used({ uses: invite.uses })
        : m.invites_used({ uses: invite.uses, max: invite.maxUses }),
      invite.expiresAt === null
        ? m.team_invites_no_end()
        : m.invites_expires({ date: shortDate(invite.expiresAt, locale) }),
      m.invites_by({ username: invite.createdBy }),
    ].join(" · ");
  }

  // Revoking, after a confirmation.
  let revoking = $state<TeamInvite>();
  let revokeOpen = $state(false);
  let heading = $state<HTMLHeadingElement>();

  function askRevoke(invite: TeamInvite): void {
    revoking = invite;
    revokeOpen = true;
  }

  async function revoke(): Promise<void> {
    if (!revoking) {
      return;
    }
    try {
      await endTeamInvite(team.slug, revoking.id);
      toasts.show(m.invites_revoked());
    } catch {
      toasts.show(m.invites_revoke_failed());
    }
    await queryClient.invalidateQueries({ queryKey: queryKeys.invites(team.slug) });
    // Its row is gone, and the focus with it.
    heading?.focus();
  }
</script>

<div class="mt-6 flex flex-col gap-10">
  <section aria-labelledby="team-invites" class="max-w-xl">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2
        id="team-invites"
        bind:this={heading}
        tabindex="-1"
        class="text-ink text-lg font-semibold outline-none"
      >
        {m.team_invites()}
      </h2>
      <InviteDialog
        noteHint={m.team_invites_note_hint()}
        {lifetimes}
        usesLabel={m.team_invites_people()}
        {uses}
        {create}
        {failure}
        onreset={() => (role = "viewer")}
      >
        {#snippet fields()}
          <JoinRoleField bind:value={role} />
        {/snippet}
      </InviteDialog>
    </div>
    <p class="text-ink-muted mt-2 text-sm">{m.team_invites_intro()}</p>
    <div class="mt-4">
      {#if invites.isPending}
        <div aria-busy="true" class="flex flex-col gap-2">
          <span class="sr-only">{m.loading()}</span>
          <Skeleton class="h-13 w-full" />
        </div>
      {:else if invites.isError}
        <Notice>{m.invites_list_failed()}</Notice>
      {:else if invites.data.length === 0}
        <EmptyState level={3} label={m.invites_empty_label()} text={m.team_invites_empty_text()} />
      {:else}
        <ul class="divide-line border-line divide-y border-y">
          {#each invites.data as invite (invite.id)}
            <li class="flex min-h-13 items-center gap-3 py-2">
              <div class="min-w-0 flex-1">
                <p class="text-md text-ink font-medium break-words">{nameOf(invite)}</p>
                <p class="cp-label mt-0.5">{metaOf(invite)}</p>
              </div>
              <Button
                size="sm"
                variant="ghost"
                aria-label={m.invites_revoke({ name: nameOf(invite) })}
                onclick={() => askRevoke(invite)}
              >
                {m.invites_revoke_confirm()}
              </Button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </section>

  <JoinRequests {team} />
</div>

<ConfirmDialog
  bind:open={revokeOpen}
  title={m.invites_revoke_title()}
  description={m.team_invites_revoke_body()}
  confirmLabel={m.invites_revoke_confirm()}
  destructive
  onconfirm={revoke}
/>
