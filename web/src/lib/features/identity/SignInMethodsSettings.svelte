<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import { replaceState } from "$app/navigation";
  import { page } from "$app/state";
  import { metaQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Button from "#lib/ui/Button.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import { linkSignInMethod, queryKeys, signInMethodsQuery, unlinkSignInMethod } from "./api.js";
  import { shortDate } from "./invites.js";
  import {
    hasOtherWay,
    isLinkable,
    type LinkProblem,
    linkableMethods,
    linkProblem,
    loginLabel,
    methodName,
    methodRefusal,
    recentDeadline,
  } from "./methods.js";
  import Notice from "./Notice.svelte";

  const meta = metaQuery();
  const methods = signInMethodsQuery(() => true);
  const queryClient = useQueryClient();
  const locale = getLocale();

  // The clock, so the page notices when the session stops being recent.
  let now = $state(Date.now());
  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 15_000);
    return () => clearInterval(timer);
  });
  // Set when the server asked for a new sign-in: its clock decides, not this browser's.
  let staleSession = $state(false);
  const canChange = $derived(
    methods.data !== undefined &&
      !staleSession &&
      now < recentDeadline(methods.dataUpdatedAt, methods.data.recentFor),
  );
  const offered = $derived(meta.data?.signInMethods ?? []);
  const removable = (provider: string): boolean =>
    methods.data !== undefined && hasOtherWay(methods.data, provider, offered);
  // The methods this instance offers to link that the account hasn't.
  const unlinked = $derived(
    linkableMethods.filter(
      (p) => offered.includes(p) && !methods.data?.logins.some((l) => l.provider === p),
    ),
  );

  const problemText: Record<LinkProblem, () => string> = {
    taken: () => m.settings_link_taken(),
    "has-provider": () => m.settings_link_has_provider(),
    expired: () => m.settings_link_expired(),
    failed: () => m.settings_link_failed(),
  };
  let problem = $state<LinkProblem>();
  let refusal = $state<string>();
  let busy = $state(false);
  let removing = $state("");
  let confirmOpen = $state(false);

  // ?linked=… or ?problem=… from the server's callback: said once, then dropped from the address.
  onMount(() => {
    const params = page.url.searchParams;
    const linked = params.get("linked");
    problem = linkProblem(params.get("problem"));
    if (isLinkable(linked)) {
      toasts.show(m.settings_linked({ method: methodName(linked) }));
    }
    if (params.has("linked") || params.has("problem")) {
      replaceState(page.url.pathname, {});
    }
  });

  function refused(error: unknown, fallback: string): void {
    switch (methodRefusal(error)) {
      case "sign-in-again":
        staleSession = true;
        break;
      case "last-method":
        refusal = m.settings_last_method();
        break;
      default:
        toasts.show(fallback);
    }
    void queryClient.invalidateQueries({ queryKey: queryKeys.signInMethods });
  }

  async function link(provider: string): Promise<void> {
    busy = true;
    problem = refusal = undefined;
    try {
      // The provider's page; it comes back to the settings with ?linked=… or ?problem=….
      location.assign(await linkSignInMethod(provider));
    } catch (error) {
      refused(error, m.settings_link_failed());
      busy = false;
    }
  }

  function askRemove(provider: string): void {
    removing = provider;
    confirmOpen = true;
  }

  async function remove(): Promise<void> {
    busy = true;
    problem = refusal = undefined;
    try {
      await unlinkSignInMethod(removing);
      toasts.show(m.settings_removed({ method: methodName(removing) }));
      await queryClient.invalidateQueries({ queryKey: queryKeys.signInMethods });
    } catch (error) {
      refused(error, m.settings_remove_failed());
    } finally {
      busy = false;
    }
  }

  const row = "flex flex-wrap items-center gap-x-4 gap-y-2 py-3";
</script>

<p class="text-ink-muted mt-1 max-w-[72ch] text-sm">{m.settings_methods_hint()}</p>
{#if problem}
  <div class="mt-3 max-w-xl"><Notice>{problemText[problem]()}</Notice></div>
{/if}
{#if refusal}
  <div class="mt-3 max-w-xl"><Notice>{refusal}</Notice></div>
{/if}
{#if methods.isPending || meta.isPending}
  <div aria-busy="true" class="mt-3 flex max-w-xl flex-col gap-3">
    <span class="sr-only">{m.loading()}</span>
    <Skeleton class="h-11 w-full" />
    <Skeleton class="h-11 w-full" />
  </div>
{:else if methods.isError || meta.isError}
  <div class="mt-3 max-w-xl"><Notice>{m.about_unavailable()}</Notice></div>
{:else if methods.data}
  {#if !canChange}
    <div class="mt-3 flex max-w-xl flex-col items-start gap-3">
      <Notice tone="info">{m.settings_methods_again()}</Notice>
      <Button href="/sign-in?again=1&returnTo=%2Fsettings">{m.settings_sign_in_again()}</Button>
    </div>
  {/if}
  <ul class="divide-line border-line mt-3 flex max-w-xl flex-col divide-y border-y">
    {#if methods.data.password}
      <li class={row}>
        <div class="min-w-0 flex-1">
          <p class="text-md text-ink font-medium">{m.method_password()}</p>
          <p class="text-ink-muted text-sm">{m.settings_password_set()}</p>
        </div>
      </li>
    {/if}
    {#each methods.data.logins as login (login.provider)}
      <li class={row}>
        <div class="min-w-0 flex-1">
          <p class="text-md text-ink font-medium">{methodName(login.provider)}</p>
          <p class="text-ink-muted text-sm">
            <span class="font-mono break-all">{loginLabel(login)}</span>
            · {m.settings_linked_on({ date: shortDate(login.linkedAt, locale) })}
          </p>
          {#if !offered.includes(login.provider)}
            <p class="text-ink-muted text-sm">{m.settings_method_off()}</p>
          {/if}
          {#if !removable(login.provider)}
            <p class="text-ink-muted text-sm">{m.settings_last_method()}</p>
          {/if}
        </div>
        <Button
          disabled={busy || !canChange || !removable(login.provider)}
          onclick={() => askRemove(login.provider)}
        >
          {m.settings_remove({ method: methodName(login.provider) })}
        </Button>
      </li>
    {/each}
    {#each unlinked as provider (provider)}
      <li class={row}>
        <div class="min-w-0 flex-1">
          <p class="text-md text-ink font-medium">{methodName(provider)}</p>
          <p class="text-ink-muted text-sm">{m.settings_not_linked()}</p>
        </div>
        <Button disabled={busy || !canChange} onclick={() => link(provider)}>
          {m.settings_link({ method: methodName(provider) })}
        </Button>
      </li>
    {/each}
  </ul>
{/if}

<ConfirmDialog
  bind:open={confirmOpen}
  title={m.settings_remove_title({ method: methodName(removing) })}
  description={m.settings_remove_body({ method: methodName(removing) })}
  confirmLabel={m.settings_remove_confirm()}
  destructive
  onconfirm={remove}
/>
