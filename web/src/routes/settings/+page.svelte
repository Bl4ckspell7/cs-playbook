<script lang="ts">
  import { metaQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale, type Locale, locales, setLocale } from "#lib/paraglide/runtime.js";
  import { type OverlayChoice, overlayChoices } from "#lib/settings/overlay.js";
  import { overlay } from "#lib/settings/overlay.svelte.js";
  import { type ThemeChoice, themeChoices } from "#lib/settings/theme.js";
  import { theme } from "#lib/settings/theme.svelte.js";
  import Segmented from "#lib/ui/Segmented.svelte";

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
<h2 class="text-ink mt-6 text-lg font-semibold">{m.settings_appearance()}</h2>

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
