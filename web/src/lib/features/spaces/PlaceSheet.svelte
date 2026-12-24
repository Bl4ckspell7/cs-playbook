<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { RadioGroup } from "bits-ui";
  import { tick, untrack } from "svelte";
  import { ApiError } from "#lib/api/client.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import Chip from "#lib/ui/Chip.svelte";
  import { type PlayerColour, playerColours } from "#lib/ui/player.js";
  import PlayerToken from "#lib/ui/PlayerToken.svelte";
  import RemovableChip from "#lib/ui/RemovableChip.svelte";
  import Select from "#lib/ui/Select.svelte";
  import Sheet from "#lib/ui/Sheet.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import {
    membersQuery,
    queryKeys,
    type RosterPlace,
    type Team,
    updateRosterPlace,
  } from "./api.js";
  import {
    alsoChanged,
    changeOfPlace,
    followPlace,
    formOfPlace,
    isPlayerName,
    isRole,
    noAccount,
    nobody,
    rolesMax,
    suggestedRoles,
    withRole,
  } from "./roster.js";

  interface Props {
    open: boolean;
    team: Team;
    // As it is now: it follows what others change while the sheet is open.
    place: RosterPlace;
    places: readonly RosterPlace[];
  }

  let { open = $bindable(), team, place, places }: Props = $props();

  const queryClient = useQueryClient();
  const members = membersQuery(() => team.slug);
  const id = $props.id();

  let before = untrack(() => formOfPlace(place));
  let form = $state(untrack(() => formOfPlace(place)));
  let own = $state("");
  let nameError = $state<string>();
  let ownError = $state<string>();
  let error = $state<string>();
  let saving = $state(false);

  // Each opening starts from the place as it is. Not on closing: the sheet still shows while it leaves.
  $effect(() => {
    if (open) {
      untrack(() => {
        before = formOfPlace(place);
        form = formOfPlace(place);
        own = "";
        nameError = undefined;
        ownError = undefined;
        error = undefined;
      });
    }
  });

  $effect(() => {
    const latest = formOfPlace(place);
    untrack(() => {
      form = followPlace(before, form, latest);
      before = latest;
    });
  });

  const colours: Record<PlayerColour, () => string> = {
    blue: () => m.colour_blue(),
    green: () => m.colour_green(),
    yellow: () => m.colour_yellow(),
    orange: () => m.colour_orange(),
    purple: () => m.colour_purple(),
  };
  const palette = Object.keys(playerColours) as PlayerColour[];

  const players = $derived([
    { value: nobody, label: m.roster_nobody() },
    ...(members.data ?? []).flatMap((member) =>
      member.id === undefined
        ? []
        : [{ value: member.id, label: `${member.displayName} @${member.username ?? ""}` }],
    ),
    { value: noAccount, label: m.roster_no_account() },
  ]);
  const others = $derived(alsoChanged(places, place.number, form));
  const ownRoles = $derived(form.roles.filter((r) => !suggestedRoles.some((s) => s === r)));
  const full = $derived(form.roles.length >= rolesMax);

  function toggle(role: string, on: boolean): void {
    form.roles = on ? withRole(form.roles, role) : form.roles.filter((r) => r !== role);
  }

  function pickColour(next: string): void {
    form.colour = palette.find((c) => c === next) ?? form.colour;
  }

  function addOwn(): boolean {
    ownError = isRole(own) ? undefined : m.roster_role_length();
    if (ownError) {
      return false;
    }
    form.roles = withRole(form.roles, own);
    own = "";
    return true;
  }

  async function save(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (saving) {
      return;
    }
    nameError =
      form.player === noAccount && !isPlayerName(form.name) ? m.roster_name_length() : undefined;
    // A role typed but not added yet is meant, too.
    const ownOk = own.trim() === "" || full || addOwn();
    if (nameError || !ownOk) {
      await tick();
      document.querySelector<HTMLElement>(`#${id}-form [aria-invalid='true']`)?.focus();
      return;
    }
    saving = true;
    error = undefined;
    try {
      const change = changeOfPlace(before, form);
      const saved = await updateRosterPlace(team.slug, place.number, change);
      await queryClient.cancelQueries({ queryKey: queryKeys.roster(team.slug) });
      queryClient.setQueryData(queryKeys.roster(team.slug), saved);
      open = false;
      toasts.show(m.roster_saved());
    } catch (reason) {
      if (reason instanceof ApiError && reason.status === 409) {
        error = m.roster_gone();
        void queryClient.invalidateQueries({ queryKey: queryKeys.team(team.slug) });
      } else {
        error = m.roster_save_failed();
      }
    } finally {
      saving = false;
    }
  }
</script>

<Sheet bind:open title={m.roster_place({ n: place.number })}>
  <form id="{id}-form" onsubmit={save} novalidate class="flex flex-col gap-6 p-4">
    <div class="flex flex-col items-start gap-1.5">
      <span aria-hidden="true" class="text-ink text-base font-medium">{m.roster_player()}</span>
      <Select
        bind:value={form.player}
        options={players}
        label={m.roster_player()}
        text="sans"
        class="max-w-full text-left"
      />
      {#if others.left}
        <p class="text-ink-muted text-sm">
          {m.roster_moves({ name: others.left.name ?? "", n: others.left.number })}
        </p>
      {/if}
      {#if form.player === noAccount}
        <TextField
          class="mt-3 w-full"
          label={m.roster_name()}
          error={nameError}
          bind:value={form.name}
          autocomplete="off"
          maxlength={128}
        />
      {/if}
    </div>

    <div class="flex flex-col gap-1.5">
      <span id="{id}-colour" class="text-ink text-base font-medium">
        {m.roster_colour()}: {colours[form.colour]()}
      </span>
      <RadioGroup.Root
        value={form.colour}
        onValueChange={pickColour}
        orientation="horizontal"
        aria-labelledby="{id}-colour"
        class="flex gap-1"
      >
        {#each palette as colour (colour)}
          <RadioGroup.Item
            value={colour}
            aria-label={colours[colour]()}
            class="data-[state=checked]:border-ink grid size-11 place-items-center rounded-xs border border-transparent"
          >
            <PlayerToken number={place.number} {colour} size={32} />
          </RadioGroup.Item>
        {/each}
      </RadioGroup.Root>
      {#if others.swapped}
        <p class="text-ink-muted text-sm">
          {m.roster_colour_swap({
            n: others.swapped.number,
            colour: colours[place.colour](),
          })}
        </p>
      {/if}
    </div>

    <fieldset class="flex min-w-0 flex-col gap-3">
      <legend class="text-ink text-base font-medium">{m.roster_roles()}</legend>
      <p class="text-ink-muted text-sm">{m.roster_roles_hint()}</p>
      <div class="flex flex-wrap gap-2">
        {#each suggestedRoles as role (role)}
          <Chip
            label={role}
            disabled={full && !form.roles.includes(role)}
            bind:pressed={() => form.roles.includes(role), (on) => toggle(role, on)}
          />
        {/each}
        {#each ownRoles as role (role)}
          <RemovableChip label={role} onremove={() => toggle(role, false)} />
        {/each}
      </div>
      <div class="flex items-start gap-2">
        <TextField
          class="min-w-0 flex-1"
          label={m.roster_role_own()}
          error={ownError}
          bind:value={own}
          disabled={full}
          autocomplete="off"
          maxlength={80}
        />
        <!-- Beside the field, below its label. -->
        <Button class="mt-[1.6rem]" disabled={full || own.trim() === ""} onclick={addOwn}>
          {m.roster_role_add()}
        </Button>
      </div>
    </fieldset>
    {#if error}
      <Notice>{error}</Notice>
    {/if}
  </form>
  {#snippet footer()}
    <Button type="submit" form="{id}-form" variant="primary" disabled={saving}>
      {m.roster_save()}
    </Button>
  {/snippet}
</Sheet>
