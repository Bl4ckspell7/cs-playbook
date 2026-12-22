<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { goto } from "$app/navigation";
  import { meQuery, metaQuery } from "#lib/api/queries.js";
  import { signOut } from "#lib/features/identity/api.js";
  import SignInMethodsSettings from "#lib/features/identity/SignInMethodsSettings.svelte";
  import { switchAccount } from "#lib/features/identity/session.js";
  import { lastSpace } from "#lib/features/spaces/spaces.svelte.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale, type Locale, locales, setLocale } from "#lib/paraglide/runtime.js";
  import { type OverlayChoice, overlayChoices } from "#lib/settings/overlay.js";
  import { overlay } from "#lib/settings/overlay.svelte.js";
  import { type ThemeChoice, themeChoices } from "#lib/settings/theme.js";
  import { theme } from "#lib/settings/theme.svelte.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import Segmented from "#lib/ui/Segmented.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";

  const themeLabels: Record<ThemeChoice, () => string> = {
    system: () => m.theme_system(),
    dark: () => m.theme_dark(),
    light: () => m.theme_light(),
  };
  const overlayLabels: Record<OverlayChoice, () => string> = {
    auto: () => m.overlay_auto(),
    on: () => m.overlay_on(),
    off: () => m.overlay_off(),
  };
  // Each language in its own words, so it can be found without reading the other.
  const localeNames: Record<Locale, string> = { en: "English", de: "Deutsch" };

  // A language change reloads the page, so the labels never need to follow one.
  const themeOptions = themeChoices.map((c) => ({ value: c, label: themeLabels[c]() }));
  const overlayOptions = overlayChoices.map((c) => ({ value: c, label: overlayLabels[c]() }));
  const localeOptions = locales.map((l) => ({ value: l, label: localeNames[l], lang: l }));

  const meta = metaQuery();
  const me = meQuery();
  const queryClient = useQueryClient();

  let signingOut = $state(false);

  async function signOutNow(): Promise<void> {
    signingOut = true;
    try {
      await signOut();
      // Nothing of the account's may linger in the cache for the next person at this browser.
      switchAccount(queryClient, null);
      lastSpace.use(null);
      toasts.show(m.signed_out());
      await goto("/");
    } catch {
      toasts.show(m.sign_out_failed());
    } finally {
      signingOut = false;
    }
  }
  const locale = getLocale();
  const built = $derived(
    meta.data?.builtAt
      ? new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(
          new Date(meta.data.builtAt),
        )
      : m.about_unknown(),
  );

  const section = "mt-6 flex flex-col items-start gap-3 border-t border-line pt-4";
</script>

<svelte:head>
  <title>{m.settings()} · cs-playbook</title>
</svelte:head>

<h1 class="text-ink text-xl font-semibold">{m.settings()}</h1>
{#if me.data}
  <h2 class="text-ink mt-6 text-lg font-semibold">{m.settings_account()}</h2>
  <div class="mt-3 flex items-center gap-3">
    <Avatar name={me.data.displayName} />
    <div class="min-w-0">
      <p class="text-md text-ink font-medium break-words">{me.data.displayName}</p>
      <p class="text-ink-muted font-mono text-sm">@{me.data.username}</p>
    </div>
  </div>
  <Button class="mt-4" onclick={signOutNow} disabled={signingOut}>{m.sign_out()}</Button>

  <!-- Phones have no TEAM tab, so this is their way to it. -->
  <h2 class="text-ink mt-10 text-lg font-semibold">{m.teams_breadcrumb()}</h2>
  <Button class="mt-3" href="/teams" icon="ui/users">{m.teams_title()}</Button>

  <h2 class="text-ink mt-10 text-lg font-semibold">{m.sign_in_methods()}</h2>
  <SignInMethodsSettings />

  {#if me.data.admin}
    <h2 class="text-ink mt-10 text-lg font-semibold">{m.settings_admin()}</h2>
    <Button class="mt-3" href="/admin/invites" icon="ui/users">{m.admin_invites()}</Button>
  {/if}
{/if}
<h2 class={["text-ink text-lg font-semibold", me.data ? "mt-10" : "mt-6"]}>
  {m.settings_appearance()}
</h2>

<section class={section} aria-labelledby="theme-label">
  <h3 id="theme-label" class="cp-label">{m.settings_theme()}</h3>
  <Segmented
    value={theme.choice}
    options={themeOptions}
    labelledby="theme-label"
    onValueChange={(choice) => theme.set(choice)}
  />
</section>

<section class={section} aria-labelledby="language-label">
  <h3 id="language-label" class="cp-label">{m.settings_language()}</h3>
  <Segmented
    value={locale}
    options={localeOptions}
    labelledby="language-label"
    onValueChange={(l) => setLocale(l)}
  />
</section>

<section class={section} aria-labelledby="overlay-label">
  <h3 id="overlay-label" class="cp-label">{m.settings_overlay()}</h3>
  <p id="overlay-hint" class="text-ink-muted max-w-[72ch] text-sm">{m.settings_overlay_hint()}</p>
  <Segmented
    value={overlay.choice}
    options={overlayOptions}
    labelledby="overlay-label"
    describedby="overlay-hint"
    onValueChange={(choice) => overlay.set(choice)}
  />
</section>

<h2 class="text-ink mt-10 text-lg font-semibold">{m.settings_about()}</h2>
{#if meta.data}
  <dl class="text-md mt-3 grid max-w-md grid-cols-[auto_1fr] gap-x-6 gap-y-1">
    <dt class="text-ink-muted">{m.about_version()}</dt>
    <dd class="text-ink font-mono">{meta.data.version}</dd>
    <dt class="text-ink-muted">{m.about_commit()}</dt>
    <dd class="text-ink font-mono">{meta.data.commit}</dd>
    <dt class="text-ink-muted">{m.about_built()}</dt>
    <dd class="text-ink font-mono">{built}</dd>
  </dl>
{:else if meta.isError}
  <p class="text-md text-warning mt-3">{m.about_unavailable()}</p>
{/if}
