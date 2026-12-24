<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick, untrack } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { ApiError } from "#lib/api/client.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import IconButton from "#lib/ui/IconButton.svelte";
  import Switch from "#lib/ui/Switch.svelte";
  import TextArea from "#lib/ui/TextArea.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import { queryKeys, storeTeam, type Team, updateTeam } from "./api.js";
  import { teamHref } from "./current.js";
  import DeleteTeam from "./DeleteTeam.svelte";
  import DetailsSettings from "./DetailsSettings.svelte";
  import {
    aboutError,
    discordError,
    linkLabelError,
    linkUrlError,
    nameError,
    slugError,
    slugRefusal,
    tagError,
  } from "./errors.js";
  import HandOverTeam from "./HandOverTeam.svelte";
  import { canDelete } from "./roles.js";
  import { changeOf, follow, formOf, linksMax, type TeamForm, tidy } from "./rules.js";

  // One instance per team: RestrictedTab keys it by the team's id.
  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();

  interface LinkRow {
    id: number;
    label: string;
    url: string;
  }
  let nextRow = 0;
  const rowsOf = (list: TeamForm["links"]): LinkRow[] => list.map((l) => ({ id: nextRow++, ...l }));

  // The team the form was last filled from, the texts, and the links as rows.
  let before = untrack(() => formOf(team));
  let form = $state(untrack(() => textsOf(before)));
  let links = $state(untrack(() => rowsOf(before.links)));

  function textsOf({ links: _, ...texts }: TeamForm): Omit<TeamForm, "links"> {
    return texts;
  }

  function typed(): TeamForm {
    return { ...form, links: links.map(({ label, url }) => ({ label, url })) };
  }

  // Brings the form to `latest`, except for what was edited since it was `since`.
  function take(since: TeamForm, latest: TeamForm): void {
    const now = typed();
    const next = follow(since, now, latest);
    form = textsOf(next);
    if (next.links !== now.links) {
      links = rowsOf(next.links);
    }
    before = latest;
  }

  // The cached team is on screen first, then the fresh one; someone else may change it, too.
  $effect(() => {
    const latest = formOf(team);
    untrack(() => take(before, latest));
  });

  let errors = $state<Partial<Record<Exclude<keyof TeamForm, "links">, string>>>({});
  let linkErrors = $state<Record<number, { label?: string; url?: string }>>({});
  let formError = $state<string>();
  let saving = $state(false);
  let formElement = $state<HTMLFormElement>();

  const isEmpty = (l: LinkRow): boolean => l.label.trim() === "" && l.url.trim() === "";

  function check(): boolean {
    errors = {
      name: nameError(form.name),
      tag: tagError(form.tag),
      slug: slugError(form.slug.trim().toLowerCase()),
      about: aboutError(form.about),
      discordInvite: discordError(form.discordInvite),
    };
    linkErrors = Object.fromEntries(
      links.map((l) => [l.id, { label: linkLabelError(l.label), url: linkUrlError(l.url) }]),
    );
    return (
      Object.values(errors).every((e) => e === undefined) &&
      Object.values(linkErrors).every((e) => e.label === undefined && e.url === undefined)
    );
  }

  async function focusFirstError(): Promise<void> {
    await tick();
    formElement?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
  }

  async function save(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    formError = undefined;
    links = links.filter((l) => !isEmpty(l));
    if (!check()) {
      await focusFirstError();
      return;
    }
    const sent = tidy(typed());
    const change = changeOf(before, sent);
    saving = true;
    try {
      const saved = Object.keys(change).length > 0 ? await updateTeam(team.slug, change) : team;
      const oldSlug = team.slug;
      // Whatever was typed while it saved stays, as a new edit.
      take(sent, formOf(saved));
      await storeTeam(queryClient, saved);
      if (saved.slug !== oldSlug) {
        await goto(`${teamHref(saved.slug)}/settings`, { replace: true, reset: false });
        queryClient.removeQueries({ queryKey: queryKeys.team(oldSlug) });
      }
      toasts.show(m.team_saved());
    } catch (error) {
      const refusal = slugRefusal(error);
      if (refusal) {
        errors.slug = refusal;
        await focusFirstError();
      } else {
        // A rule only the server knows: trying again won't help, its reason will.
        formError =
          error instanceof ApiError && error.status === 400 ? error.message : m.team_save_failed();
      }
    } finally {
      saving = false;
    }
  }

  async function addLink(): Promise<void> {
    links.push({ id: nextRow++, label: "", url: "" });
    await tick();
    formElement?.querySelector<HTMLElement>("#team-links li:last-child input")?.focus();
  }

  async function removeLink(id: number): Promise<void> {
    links = links.filter((l) => l.id !== id);
    // Its button is gone, so the focus goes to what is left to press.
    await tick();
    formElement?.querySelector<HTMLElement>("#team-link-add")?.focus();
  }

  let switching = $state(false);

  // Takes effect at once, apart from the form.
  async function setPublic(next: boolean): Promise<void> {
    switching = true;
    try {
      await storeTeam(queryClient, await updateTeam(team.slug, { public: next }));
      toasts.show(next ? m.team_now_public() : m.team_now_private());
    } catch {
      toasts.show(m.team_save_failed());
    } finally {
      switching = false;
    }
  }
</script>

<form
  bind:this={formElement}
  onsubmit={save}
  novalidate
  class="mt-6 flex max-w-xl flex-col gap-5"
  aria-label={m.settings()}
>
  <TextField
    label={m.team_name()}
    hint={m.team_name_hint()}
    error={errors.name}
    bind:value={form.name}
    autocomplete="off"
    maxlength={200}
  />
  <TextField
    label={m.team_tag()}
    hint={m.team_tag_hint()}
    error={errors.tag}
    bind:value={form.tag}
    autocomplete="off"
    autocapitalize="characters"
    spellcheck={false}
    maxlength={32}
  />
  <TextField
    label={m.team_slug()}
    hint={m.team_slug_change_hint({ url: `${page.url.host}/s/${form.slug}` })}
    error={errors.slug}
    bind:value={form.slug}
    autocomplete="off"
    autocapitalize="none"
    spellcheck={false}
    maxlength={64}
  />
  <TextArea
    label={m.team_about()}
    hint={m.team_about_hint()}
    error={errors.about}
    bind:value={form.about}
    rows={6}
  />

  <fieldset id="team-links" class="flex min-w-0 flex-col gap-3">
    <legend class="text-ink text-base font-medium">{m.team_links()}</legend>
    <p class="text-ink-muted text-sm">{m.team_links_none()}</p>
    {#if links.length > 0}
      <ul class="flex flex-col gap-3">
        {#each links as link, i (link.id)}
          <li class="border-line border p-3">
            <fieldset class="flex min-w-0 flex-col gap-3">
              <legend class="sr-only">{m.team_link_n({ n: i + 1 })}</legend>
              <div class="flex items-start gap-2">
                <TextField
                  class="min-w-0 flex-1"
                  label={m.team_link_label()}
                  error={linkErrors[link.id]?.label}
                  bind:value={link.label}
                  autocomplete="off"
                  maxlength={200}
                />
                <!-- Beside the field, below its label. -->
                <IconButton
                  class="mt-7"
                  icon="ui/x"
                  label={m.team_link_remove({ n: i + 1 })}
                  tooltip={false}
                  onclick={() => removeLink(link.id)}
                />
              </div>
              <TextField
                label={m.team_link_url()}
                error={linkErrors[link.id]?.url}
                bind:value={link.url}
                type="url"
                inputmode="url"
                placeholder="https://"
                autocomplete="off"
                maxlength={2048}
              />
            </fieldset>
          </li>
        {/each}
      </ul>
    {/if}
    <Button
      id="team-link-add"
      icon="ui/plus"
      class="self-start"
      disabled={links.length >= linksMax}
      onclick={addLink}
    >
      {m.team_link_add()}
    </Button>
  </fieldset>

  <TextField
    label={m.team_discord_invite()}
    hint={m.team_discord_hint()}
    error={errors.discordInvite}
    bind:value={form.discordInvite}
    inputmode="url"
    autocomplete="off"
    spellcheck={false}
    maxlength={200}
  />

  {#if formError}
    <Notice>{formError}</Notice>
  {/if}
  <Button type="submit" variant="primary" class="self-start" disabled={saving}>
    {m.team_save()}
  </Button>
</form>

<DetailsSettings {team} />

<section aria-labelledby="team-visibility" class="mt-10 max-w-xl">
  <h2 id="team-visibility" class="text-ink text-lg font-semibold">{m.team_visibility()}</h2>
  <Switch
    class="mt-2"
    label={m.team_visibility_switch()}
    bind:checked={() => team.public, (next) => void setPublic(next)}
    disabled={switching}
  />
  <p class="text-ink-muted text-sm">{m.team_visibility_hint()}</p>
</section>

{#if canDelete(team.role)}
  <HandOverTeam {team} />
  <DeleteTeam {team} />
{/if}
