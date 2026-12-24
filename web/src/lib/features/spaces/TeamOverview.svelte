<script lang="ts">
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import { membersQuery, type Team } from "./api.js";
  import AskToJoin from "./AskToJoin.svelte";
  import { teamHref } from "./current.js";
  import { canManage } from "./roles.js";
  import ServerAndVoice from "./ServerAndVoice.svelte";
  import { parseUrl } from "./rules.js";

  let { team }: { team: Team } = $props();

  const manage = $derived(canManage(team.role));
  const members = membersQuery(() => team.slug);
  const empty = $derived(!team.about && team.links.length === 0 && !team.discordInvite);
  const links = $derived([
    ...(team.discordInvite ? [{ label: m.team_discord_join(), url: team.discordInvite }] : []),
    ...team.links,
  ]);

  // Where a link leads, whatever its label says.
  function siteOf(url: string): string {
    return parseUrl(url)?.host ?? url;
  }
</script>

<div class="mt-6 flex max-w-xl flex-col gap-8">
  {#if team.role}
    <ServerAndVoice {team} />
  {:else}
    <AskToJoin {team} />
  {/if}
  {#if empty}
    <EmptyState
      label={m.team_empty_label()}
      text={manage ? m.team_empty_manage() : m.team_empty_text()}
    >
      {#snippet action()}
        {#if manage}
          <Button href="{teamHref(team.slug)}/settings">{m.team_fill_in()}</Button>
        {/if}
      {/snippet}
    </EmptyState>
  {/if}
  {#if team.about}
    <section aria-labelledby="team-about">
      <h2 id="team-about" class="cp-label">{m.team_about()}</h2>
      <p class="text-md text-ink mt-2 break-words whitespace-pre-line">{team.about}</p>
    </section>
  {/if}
  {#if links.length > 0}
    <section aria-labelledby="team-links">
      <h2 id="team-links" class="cp-label">{m.team_links()}</h2>
      <ul class="divide-line border-line mt-2 divide-y border-y">
        {#each links as link, i (i)}
          <li>
            <!-- Written by a team, not by this site: no referrer, no weight for search engines. -->
            <a
              href={link.url}
              target="_blank"
              rel="noopener noreferrer nofollow ugc"
              class="hover:bg-raised flex min-h-13 items-center gap-3 px-1 py-2"
            >
              <Icon name="ui/link" size={20} class="text-ink-muted" />
              <span class="min-w-0 flex-1">
                <span class="text-md text-ink block font-medium break-words">{link.label}</span>
                <span class="text-ink-muted block font-mono text-sm break-all"
                  >{siteOf(link.url)}</span
                >
                <span class="sr-only">({m.opens_new_tab()})</span>
              </span>
            </a>
          </li>
        {/each}
      </ul>
    </section>
  {/if}
  {#if members.data}
    <section aria-labelledby="team-members">
      <h2 id="team-members" class="cp-label">{m.team_members()}</h2>
      <ul class="mt-3 flex flex-wrap gap-x-5 gap-y-3">
        <!-- Outside the team there is no id, and names can repeat. -->
        {#each members.data as member, i (i)}
          <li class="flex max-w-full items-center gap-2">
            <Avatar name={member.displayName} size={26} />
            <span class="text-md text-ink min-w-0 break-words">{member.displayName}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}
</div>
