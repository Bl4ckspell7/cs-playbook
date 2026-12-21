<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import {
    type CreatedInvite,
    createInvite,
    type Invite,
    invitesQuery,
    queryKeys,
    revokeInvite,
  } from "#lib/features/identity/api.js";
  import {
    type InviteLifetime,
    inviteLifetimes,
    inviteNoteMax,
    inviteUseChoices,
    shortDate,
  } from "#lib/features/identity/invites.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Breadcrumb from "#lib/ui/Breadcrumb.svelte";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import CopyButton from "#lib/ui/CopyButton.svelte";
  import Dialog from "#lib/ui/Dialog.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import Segmented from "#lib/ui/Segmented.svelte";
  import Select from "#lib/ui/Select.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextField from "#lib/ui/TextField.svelte";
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
  const lifetimeText: Record<InviteLifetime, () => string> = {
    1: () => m.invites_days_1(),
    7: () => m.invites_days_7(),
    30: () => m.invites_days_30(),
  };
  const lifetimeOptions = inviteLifetimes.map((d) => ({
    value: String(d),
    label: lifetimeText[d](),
  }));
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

  // Creating: the form, then the link, shown once.
  let createOpen = $state(false);
  let created = $state<CreatedInvite>();
  let note = $state("");
  let days = $state("7");
  let uses = $state("1");
  let noteError = $state<string>();
  let createError = $state<string>();
  let creating = $state(false);

  // Each opening starts over. Not on closing: the dialog still shows while it fades out.
  function setCreateOpen(open: boolean): void {
    if (open) {
      created = undefined;
      note = "";
      days = "7";
      uses = "1";
      noteError = undefined;
      createError = undefined;
    }
    createOpen = open;
  }

  async function create(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    noteError = [...note.trim()].length > inviteNoteMax ? m.invites_note_length() : undefined;
    if (noteError) {
      return;
    }
    creating = true;
    createError = undefined;
    try {
      created = await createInvite({
        note: note.trim() || undefined,
        expiresInDays: Number(days),
        maxUses: Number(uses),
      });
      void queryClient.invalidateQueries({ queryKey: queryKeys.invites });
      // The form is gone: put focus on the link, which is what to read and copy now.
      await tick();
      document.querySelector<HTMLInputElement>("#invite-created input")?.focus();
    } catch {
      createError = m.invites_create_failed();
    } finally {
      creating = false;
    }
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
    <Dialog
      bind:open={() => createOpen, setCreateOpen}
      title={created ? m.invites_created_title() : m.invites_create()}
      description={created ? m.invites_created_body() : undefined}
    >
      {#snippet trigger(props)}
        <Button {...props} variant="primary" icon="ui/plus">{m.invites_create()}</Button>
      {/snippet}
      {#if created}
        <div id="invite-created" class="flex flex-col gap-3">
          <TextField label={m.invites_link()} value={created.url} readonly />
          <CopyButton text={created.url} label={m.invites_copy()} />
        </div>
      {:else}
        <form id="invite-form" onsubmit={create} novalidate class="flex flex-col gap-4">
          <TextField
            label={m.invites_note()}
            hint={m.invites_note_hint()}
            error={noteError}
            bind:value={note}
            maxlength={200}
          />
          <div class="flex flex-col gap-1.5">
            <span id="invite-days" class="text-ink text-base font-medium"
              >{m.invites_valid_for()}</span
            >
            <Segmented bind:value={days} options={lifetimeOptions} labelledby="invite-days" />
          </div>
          <div class="flex flex-col gap-1.5">
            <span aria-hidden="true" class="text-ink text-base font-medium">{m.invites_uses()}</span
            >
            <Select
              bind:value={uses}
              options={useOptions}
              label={m.invites_uses()}
              class="self-start"
            />
          </div>
          {#if createError}
            <Notice>{createError}</Notice>
          {/if}
        </form>
      {/if}
      {#snippet footer()}
        {#if created}
          <Button variant="primary" onclick={() => (createOpen = false)}>{m.invites_done()}</Button>
        {:else}
          <Button onclick={() => (createOpen = false)}>{m.cancel()}</Button>
          <Button type="submit" form="invite-form" variant="primary" disabled={creating}>
            {m.invites_create()}
          </Button>
        {/if}
      {/snippet}
    </Dialog>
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
