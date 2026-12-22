<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { createTeam, storeTeam } from "#lib/features/spaces/api.js";
  import { teamHref } from "#lib/features/spaces/current.js";
  import {
    nameError,
    refusalCode,
    slugError,
    slugRefusal,
    tagError,
  } from "#lib/features/spaces/errors.js";
  import OpenInvite from "#lib/features/spaces/OpenInvite.svelte";
  import { suggestSlug } from "#lib/features/spaces/rules.js";
  import { m } from "#lib/paraglide/messages.js";
  import Breadcrumb from "#lib/ui/Breadcrumb.svelte";
  import Button from "#lib/ui/Button.svelte";
  import TextField from "#lib/ui/TextField.svelte";

  const queryClient = useQueryClient();

  // Signed out: sign in, then come back.
  const me = meQuery();
  $effect(() => {
    if (me.data === null) {
      void goto(signInHref(page.url), { replace: true });
    }
  });

  let name = $state("");
  let tag = $state("");
  // The address follows the name until someone edits it.
  let typedSlug = $state<string>();
  const slug = $derived(typedSlug ?? suggestSlug(name));

  let errors = $state<{ name?: string; tag?: string; slug?: string }>({});
  let formError = $state<string>();
  let busy = $state(false);
  let form = $state<HTMLFormElement>();

  async function focusFirstError(): Promise<void> {
    await tick();
    form?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const address = slug.trim().toLowerCase();
    errors = { name: nameError(name), tag: tagError(tag), slug: slugError(address) };
    formError = undefined;
    if (errors.name || errors.tag || errors.slug) {
      await focusFirstError();
      return;
    }
    busy = true;
    try {
      const team = await createTeam({ name: name.trim(), tag: tag.trim(), slug: address });
      await storeTeam(queryClient, team);
      await goto(teamHref(team.slug), { replace: true });
    } catch (error) {
      const refusal = slugRefusal(error);
      if (refusal) {
        errors.slug = refusal;
        await focusFirstError();
      } else {
        formError =
          refusalCode(error) === "too-many-teams" ? m.team_too_many() : m.team_create_failed();
      }
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{m.teams_create()} · cs-playbook</title>
</svelte:head>

<Breadcrumb
  items={[{ label: m.teams_breadcrumb(), href: "/teams" }, { label: m.teams_create() }]}
/>
<h1 class="text-ink mt-2 text-xl font-semibold">{m.teams_create()}</h1>
<p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.team_new_intro()}</p>

<form bind:this={form} onsubmit={submit} novalidate class="mt-6 flex max-w-xl flex-col gap-5">
  <TextField
    label={m.team_name()}
    hint={m.team_name_hint()}
    error={errors.name}
    bind:value={name}
    autocomplete="off"
    maxlength={200}
  />
  <TextField
    label={m.team_tag()}
    hint={m.team_tag_hint()}
    error={errors.tag}
    bind:value={tag}
    autocomplete="off"
    autocapitalize="characters"
    spellcheck={false}
    maxlength={32}
  />
  <TextField
    label={m.team_slug()}
    hint={m.team_slug_hint({ url: `${page.url.host}/s/${slug || "…"}` })}
    error={errors.slug}
    bind:value={() => slug, (next) => (typedSlug = next)}
    autocomplete="off"
    autocapitalize="none"
    spellcheck={false}
    maxlength={64}
  />
  {#if formError}
    <Notice>{formError}</Notice>
  {/if}
  <div class="flex flex-wrap gap-2">
    <Button type="submit" variant="primary" disabled={busy}>{m.team_create_submit()}</Button>
    <Button href="/teams">{m.cancel()}</Button>
  </div>
</form>

<OpenInvite />
