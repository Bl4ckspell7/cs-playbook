<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import type { Snippet } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Breadcrumb from "#lib/ui/Breadcrumb.svelte";
  import Button from "#lib/ui/Button.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import SubNav from "#lib/ui/SubNav.svelte";
  import { queryKeys, type Team, teamQuery } from "./api.js";
  import { teamHref, underSlug } from "./current.js";
  import { memberCount } from "./labels.js";
  import { canManage } from "./roles.js";

  interface Props {
    tab: "overview" | "settings";
    children: Snippet<[Team]>;
  }

  // What every page of a team has around it: loading it, its title and its tabs.
  let { tab, children }: Props = $props();

  const slug = $derived(page.params["team"] ?? "");
  const team = teamQuery(() => slug);
  const me = meQuery();
  const queryClient = useQueryClient();

  // An old address, or one in capitals: go on under the current one. Nothing stays cached under the
  // old one, or coming back to it would bring the team back as it is now.
  $effect(() => {
    if (team.data && team.data.slug !== slug) {
      void moveTo(team.data, slug);
    }
  });

  async function moveTo(found: Team, from: string): Promise<void> {
    queryClient.setQueryData(queryKeys.team(found.slug), found);
    await goto(underSlug(page.url.pathname, found.slug) + page.url.search, { replace: true });
    queryClient.removeQueries({ queryKey: queryKeys.team(from) });
  }

  const title = $derived(
    [
      tab === "settings" && team.data ? m.settings() : "",
      team.data === null ? m.team_not_found_title() : (team.data?.name ?? m.nav_team()),
      "cs-playbook",
    ]
      .filter(Boolean)
      .join(" · "),
  );

  function metaOf(t: Team): string {
    return [
      t.tag,
      t.public ? m.team_public() : m.team_private(),
      t.members === undefined ? "" : memberCount(t.members),
    ]
      .filter(Boolean)
      .join(" · ");
  }
</script>

<svelte:head>
  <title>{title}</title>
</svelte:head>

{#if team.isPending}
  <div aria-busy="true" class="flex flex-col gap-3">
    <span class="sr-only">{m.loading()}</span>
    <Skeleton class="h-4 w-32" />
    <Skeleton class="h-8 w-56" />
    <Skeleton class="mt-6 h-24 w-full max-w-xl" />
  </div>
{:else if team.data}
  <Breadcrumb
    items={[{ label: m.teams_breadcrumb(), href: "/teams" }, { label: team.data.name }]}
  />
  <h1 class="text-ink mt-2 text-xl font-semibold break-words">{team.data.name}</h1>
  <p class="cp-label mt-1">{metaOf(team.data)}</p>
  {#if canManage(team.data.role)}
    <div class="mt-4">
      <SubNav
        label={team.data.name}
        items={[
          { href: teamHref(slug), label: m.team_overview(), current: tab === "overview" },
          {
            href: `${teamHref(slug)}/settings`,
            label: m.settings(),
            current: tab === "settings",
          },
        ]}
      />
    </div>
  {/if}
  {@render children(team.data)}
{:else if team.data === null}
  <h1 class="text-ink text-xl font-semibold">{m.team_not_found_title()}</h1>
  <p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.team_not_found_body()}</p>
  <div class="mt-6">
    {#if me.data === null}
      <Button href={signInHref(page.url)}>{m.sign_in()}</Button>
    {:else}
      <Button href="/teams">{m.teams_title()}</Button>
    {/if}
  </div>
{:else}
  <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
  <div class="mt-3 max-w-xl"><Notice>{m.team_failed()}</Notice></div>
{/if}
