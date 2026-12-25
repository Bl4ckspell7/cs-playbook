<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { DropdownMenu } from "bits-ui";
  import { goto } from "$app/navigation";
  import { meQuery, unanswered } from "#lib/api/queries.js";
  import { shortDate } from "#lib/features/identity/invites.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import IconButton from "#lib/ui/IconButton.svelte";
  import { menuItemClass, menuItemText } from "#lib/ui/menu.js";
  import MenuContent from "#lib/ui/MenuContent.svelte";
  import MenuItem from "#lib/ui/MenuItem.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import {
    dropTeam,
    type GivenRole,
    membersQuery,
    queryKeys,
    refreshTeam,
    removeTeamMember,
    setTeamRole,
    type Team,
    teamDetailsQuery,
    type TeamMember,
  } from "./api.js";
  import { teamHref } from "./current.js";
  import { roleName } from "./labels.js";
  import { rolesFor } from "./roles.js";
  import Roster from "./Roster.svelte";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const me = meQuery();
  const members = membersQuery(() => team.slug);
  const details = teamDetailsQuery(() => team.slug);
  const locale = getLocale();

  // Everything about a member, which only people in the team get.
  type Known = Required<TeamMember>;
  const known = $derived(
    (members.data ?? []).filter((member): member is Known => member.id !== undefined),
  );

  let heading = $state<HTMLHeadingElement>();

  function metaOf(member: Known): string {
    return [
      roleName(member.role),
      m.member_since({ date: shortDate(member.joinedAt, locale) }),
      member.id === me.data?.id ? m.member_you() : "",
    ]
      .filter(Boolean)
      .join(" · ");
  }

  async function setRole(member: Known, role: GivenRole | undefined): Promise<void> {
    if (!role || role === member.role) {
      return;
    }
    try {
      await setTeamRole(team.slug, member.id, role);
      toasts.show(m.member_role_changed());
    } catch {
      toasts.show(m.member_role_failed());
    }
    await refreshTeam(queryClient, team.slug);
  }

  // Removing, after a confirmation.
  let removing = $state<Known>();
  let removeOpen = $state(false);

  // Leaving the team doesn't make anyone forget its passwords.
  const removeBody = $derived(
    details.data?.serverPassword || details.data?.voice
      ? `${m.member_remove_body()} ${m.member_remove_passwords()}`
      : m.member_remove_body(),
  );

  function askRemove(member: Known): void {
    removing = member;
    removeOpen = true;
  }

  async function remove(): Promise<void> {
    const member = removing;
    if (!member) {
      return;
    }
    try {
      await removeTeamMember(team.slug, member.id);
      toasts.show(m.member_removed({ name: member.displayName }));
    } catch {
      toasts.show(m.member_remove_failed({ name: member.displayName }));
    }
    await refreshTeam(queryClient, team.slug);
    // Their row is gone, and the focus with it.
    if (!known.some((k) => k.id === member.id)) {
      heading?.focus();
    }
  }

  let leaveOpen = $state(false);

  async function leave(): Promise<void> {
    const left = team;
    if (!me.data) {
      return;
    }
    try {
      await removeTeamMember(left.slug, me.data.id);
      await goto("/teams", { replace: true });
      dropTeam(queryClient, left);
      toasts.show(m.team_left({ name: left.name }));
      void queryClient.invalidateQueries({ queryKey: queryKeys.spaces });
    } catch {
      toasts.show(m.team_leave_failed());
    }
  }
</script>

<Roster {team} />

<div class="mt-10 max-w-xl">
  <h2 bind:this={heading} tabindex="-1" class="text-ink mb-4 text-lg font-semibold outline-none">
    {m.team_members()}
  </h2>
  {#if members.isPending}
    <div aria-busy="true" class="flex flex-col gap-2">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-13 w-full" />
      <Skeleton class="h-13 w-full" />
    </div>
  {:else if unanswered(members)}
    <Notice>{m.members_failed()}</Notice>
  {:else}
    <ul class="divide-line border-line divide-y border-y">
      {#each known as member (member.id)}
        <li class="flex min-h-13 items-center gap-3 py-2">
          <Avatar name={member.displayName} />
          <div class="min-w-0 flex-1">
            <p class="text-md text-ink break-words">
              <span class="font-medium">{member.displayName}</span>
              <span class="text-ink-muted font-mono text-sm">@{member.username}</span>
            </p>
            <p class="cp-label mt-0.5">{metaOf(member)}</p>
          </div>
          {#if rolesFor(team.role, member.role).length > 0}
            <DropdownMenu.Root>
              <DropdownMenu.Trigger>
                {#snippet child({ props })}
                  <IconButton
                    {...props}
                    icon="ui/dots"
                    label={m.member_change({ name: member.displayName })}
                    tooltip={false}
                  />
                {/snippet}
              </DropdownMenu.Trigger>
              <MenuContent align="end" class="min-w-56">
                <DropdownMenu.RadioGroup
                  value={member.role}
                  onValueChange={(next) =>
                    setRole(
                      member,
                      rolesFor(team.role, member.role).find((r) => r === next),
                    )}
                  aria-label={m.member_role()}
                >
                  {#each rolesFor(team.role, member.role) as role (role)}
                    <DropdownMenu.RadioItem
                      value={role}
                      class={[menuItemClass, menuItemText.sans, "text-ink"]}
                    >
                      <span class="flex-1">{roleName(role)}</span>
                      {#if role === member.role}
                        <Icon name="ui/check" size={16} />
                      {/if}
                    </DropdownMenu.RadioItem>
                  {/each}
                </DropdownMenu.RadioGroup>
                <DropdownMenu.Separator class="bg-line mx-3 my-1 h-px" />
                <MenuItem destructive onSelect={() => askRemove(member)}>
                  {m.member_remove()}
                </MenuItem>
              </MenuContent>
            </DropdownMenu.Root>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<section aria-labelledby="team-leave" class="mt-10 flex max-w-xl flex-col items-start gap-3">
  <h2 id="team-leave" class="text-ink text-lg font-semibold">{m.team_leave()}</h2>
  {#if team.role === "owner"}
    <p class="text-ink-muted text-sm">{m.team_leave_owner()}</p>
    <Button href="{teamHref(team.slug)}/settings">{m.settings()}</Button>
  {:else}
    <p class="text-ink-muted text-sm">{m.team_leave_hint()}</p>
    <Button variant="danger" onclick={() => (leaveOpen = true)}>{m.team_leave()}</Button>
  {/if}
</section>

<ConfirmDialog
  bind:open={removeOpen}
  title={m.member_remove_title({ name: removing?.displayName ?? "" })}
  description={removeBody}
  confirmLabel={m.member_remove_confirm()}
  destructive
  onconfirm={remove}
/>
<ConfirmDialog
  bind:open={leaveOpen}
  title={m.team_leave_title({ name: team.name })}
  description={m.team_leave_hint()}
  confirmLabel={m.team_leave()}
  destructive
  onconfirm={leave}
/>
