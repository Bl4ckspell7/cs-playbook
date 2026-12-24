<script lang="ts">
  import { unanswered } from "#lib/api/queries.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import CopyButton from "#lib/ui/CopyButton.svelte";
  import IconButton from "#lib/ui/IconButton.svelte";
  import { type Team, teamDetailsQuery } from "./api.js";
  import { teamHref } from "./current.js";
  import { connectCommand } from "./details.js";
  import { refusalCode } from "./errors.js";
  import { canManage } from "./roles.js";

  // For the team's members only.
  let { team }: { team: Team } = $props();

  const details = teamDetailsQuery(() => team.slug);
  const d = $derived(details.data);
  const none = $derived(d && !d.server && !d.serverPassword && !d.voice);

  // Hidden at first: people stream, and the overlay sits over the game.
  let shown = $state(false);
</script>

{#snippet secret(value: string, mono: boolean)}
  {#if shown}
    <span class={["break-words whitespace-pre-line", mono && "font-mono"]}>{value}</span>
  {:else}
    <!-- Always as many dots: the length is nobody's business either. -->
    <span aria-hidden="true" class="text-ink-muted font-mono">••••••••</span>
    <span class="sr-only">{m.details_hidden()}</span>
  {/if}
{/snippet}

{#if unanswered(details)}
  <Notice>
    {refusalCode(details.error) === "details-unreadable"
      ? m.details_unreadable()
      : m.details_failed()}
  </Notice>
{:else if d && (!none || canManage(team.role))}
  <section aria-labelledby="team-details">
    <div class="flex min-h-9 items-center justify-between gap-3">
      <h2 id="team-details" class="cp-label">{m.details_title()}</h2>
      {#if d.serverPassword || d.voice}
        <!-- One name with a pressed state, so the control reads the same whether shown or not. -->
        <IconButton
          icon={shown ? "ui/eyeOff" : "ui/eye"}
          label={m.details_show()}
          tooltip={false}
          aria-pressed={shown}
          onclick={() => (shown = !shown)}
        />
      {/if}
    </div>
    {#if none}
      <p class="text-md text-ink mt-2">{m.details_none()}</p>
      <Button class="mt-3" href="{teamHref(team.slug)}/settings#server-and-voice">
        {m.details_add()}
      </Button>
    {:else}
      <dl class="text-md text-ink divide-line border-line mt-2 divide-y border-y">
        {#if d.server}
          <div class="py-2">
            <dt class="text-ink-muted text-sm">{m.details_server()}</dt>
            <dd class="font-mono break-all">{d.server}</dd>
          </div>
        {/if}
        {#if d.serverPassword}
          <div class="py-2">
            <dt class="text-ink-muted text-sm">{m.details_password()}</dt>
            <dd>{@render secret(d.serverPassword, true)}</dd>
          </div>
        {/if}
        {#if d.voice}
          <div class="py-2">
            <dt class="text-ink-muted text-sm">{m.details_voice()}</dt>
            <dd>{@render secret(d.voice, false)}</dd>
          </div>
        {/if}
      </dl>
      <div class="mt-3 flex flex-wrap gap-2">
        {#if d.server}
          <CopyButton text={connectCommand(d)} label={m.details_copy_connect()} />
        {/if}
        {#if d.voice}
          <CopyButton text={d.voice} label={m.details_copy_voice()} />
        {/if}
      </div>
    {/if}
  </section>
{/if}
