<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import {
    createInvite,
    type Invite,
    invitesQuery,
    queryKeys,
    revokeInvite,
  } from "#lib/features/identity/api.js";
  import {
    type InviteChoice,
    inviteUseChoices,
    shortDate,
  } from "#lib/features/identity/invites.js";
  import InviteDialog from "#lib/features/identity/InviteDialog.svelte";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { lifetimeOptions } from "#lib/features/identity/wording.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Breadcrumb from "#lib/ui/Breadcrumb.svelte";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";

  const me = meQuery();
  const isAdmin = $derived(me.data?.admin === true);
  const invites = invitesQuery(() => isAdmin);
  const queryClient = useQueryClient();
  const locale = getLocale();

  // Signed out: sign in, then come back.
  $effect(() => {
    if (me.isSuccess && me.data === null) {
      void goto(signInHref(page.url), { replaceState: true });
    }
  });

  const statusText: Record<Invite["status"], () => string> = {
    active: () => m.invite_status_active(),
    used: () => m.invite_status_used(),
    expired: () => m.invite_status_expired(),
    revoked: () => m.invite_status_revoked(),
  };
  const useOptions = inviteUseChoices.map((n) => ({ value: String(n), label: String(n) }));

  function nameOf(invite: Invite): string {
    if (invite.note) {
      return invite.note;
    }
    return invite.grantsAdmin ? m.invites_bootstrap() : m.invites_untitled();
  }

  function metaOf(invite: Invite): string {
    const date = shortDate(invite.expiresAt, locale);
    // A bootstrap link has no author; its name already says what it is.
    return [
      m.invites_used({ uses: invite.uses, max: invite.maxUses }),
      invite.status === "expired" ? m.invites_expired_on({ date }) : m.invites_expires({ date }),
      invite.createdBy ? m.invites_by({ username: invite.createdBy }) : "",
    ]
      .filter(Boolean)
      .join(" · ");
  }

  async function create(choice: InviteChoice): Promise<string> {
    const created = await createInvite({
      note: choice.note,
      expiresInDays: Number(choice.lifetime),
      maxUses: Number(choice.uses),
    });
    void queryClient.invalidateQueries({ queryKey: queryKeys.invites });
    return created.url;
  }

  // Revoking, after a confirmation.
  let revoking = $state<Invite>();
  let revokeOpen = $state(false);
  let heading = $state<HTMLHeadingElement>();

  function askRevoke(invite: Invite): void {
    revoking = invite;
    revokeOpen = true;
  }

  async function revoke(): Promise<void> {
    const invite = revoking;
    if (!invite) {
      return;
    }
    try {
      await revokeInvite(invite.id);
      toasts.show(m.invites_revoked());
      await queryClient.invalidateQueries({ queryKey: queryKeys.invites });
      // Its button is gone with its active status; the page heading takes the focus.
      heading?.focus();
    } catch {
      toasts.show(m.invites_revoke_failed());
    }
  }
</script>

<svelte:head>
  <title>{m.admin_invites()} · cs-playbook</title>
</svelte:head>

<Breadcrumb items={[{ label: m.settings(), href: "/settings" }, { label: m.admin_invites() }]} />

{#if me.isPending || !me.data}
  <div aria-busy="true" class="mt-4 flex flex-col gap-3">
    <span class="sr-only">{m.loading()}</span>
    <Skeleton class="h-8 w-48" />
    <Skeleton class="h-14 w-full" />
  </div>
{:else if !isAdmin}
  <h1 class="text-ink mt-2 text-xl font-semibold">{m.admin_only_title()}</h1>
  <p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.admin_only_body()}</p>
{:else}
  <div class="mt-2 flex flex-wrap items-center justify-between gap-3">
    <h1 bind:this={heading} tabindex="-1" class="text-ink text-xl font-semibold outline-none">
      {m.admin_invites()}
    </h1>
    <InviteDialog
      noteHint={m.invites_note_hint()}
      lifetimes={lifetimeOptions()}
      usesLabel={m.invites_uses()}
      uses={useOptions}
      {create}
    />
  </div>
  <p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.invites_intro()}</p>

  {#if invites.isPending}
    <div aria-busy="true" class="mt-6 flex flex-col gap-2">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-13 w-full" />
      <Skeleton class="h-13 w-full" />
    </div>
  {:else if invites.isError}
    <div class="mt-6"><Notice>{m.invites_list_failed()}</Notice></div>
  {:else if invites.data.length === 0}
    <div class="mt-6">
      <EmptyState label={m.invites_empty_label()} text={m.invites_empty_text()} />
    </div>
  {:else}
    <ul class="border-line mt-6 border-t">
      {#each invites.data as invite (invite.id)}
        <li class="border-line flex min-h-13 items-center gap-3 border-b py-2">
          <div class="min-w-0 flex-1">
            <p class="text-md text-ink font-medium break-words">{nameOf(invite)}</p>
            <p class="cp-label mt-0.5">{metaOf(invite)}</p>
          </div>
          <span
            class={[
              "tracking-label shrink-0 border px-1.5 py-0.5 font-mono text-xs uppercase",
              invite.status === "active"
                ? "border-line-control text-ink"
                : "border-line text-ink-muted",
            ]}
          >
            {statusText[invite.status]()}
          </span>
          {#if invite.status === "active"}
            <!-- Text, not an icon: a desktop tooltip would open on the focus the confirmation
                 hands back, on a button that its own revoking then removes. -->
            <Button
              size="sm"
              variant="ghost"
              aria-label={m.invites_revoke({ name: nameOf(invite) })}
              onclick={() => askRevoke(invite)}
            >
              {m.invites_revoke_confirm()}
            </Button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  <ConfirmDialog
    bind:open={revokeOpen}
    title={m.invites_revoke_title()}
    description={m.invites_revoke_body()}
    confirmLabel={m.invites_revoke_confirm()}
    destructive
    onconfirm={revoke}
  />
{/if}
