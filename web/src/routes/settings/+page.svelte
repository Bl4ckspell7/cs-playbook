<script lang="ts">
  import { metaQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale, type Locale, locales, setLocale } from "#lib/paraglide/runtime.js";
  import { type OverlayChoice, overlayChoices } from "#lib/settings/overlay.js";
  import { overlay } from "#lib/settings/overlay.svelte.js";
  import { type ThemeChoice, themeChoices } from "#lib/settings/theme.js";
  import { theme } from "#lib/settings/theme.svelte.js";

  // Plain radio groups until the UI kit brings the segmented control (M1-5).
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

  const meta = metaQuery();
  const locale = getLocale();
  const built = $derived(
    meta.data?.builtAt
      ? new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(
          new Date(meta.data.builtAt),
        )
      : m.about_unknown(),
  );

  const fieldset = "mt-6 border-t border-line pt-4";
  const legend = "font-mono text-2xs uppercase tracking-label text-ink-muted";
  const option = "flex min-h-11 items-center gap-3 text-md text-ink";
</script>

<svelte:head>
  <title>{m.settings()} · cs-playbook</title>
</svelte:head>

<h1 class="text-ink text-xl font-semibold">{m.settings()}</h1>
<h2 class="text-ink mt-6 text-lg font-semibold">{m.settings_appearance()}</h2>

<fieldset class={fieldset}>
  <legend class={legend}>{m.settings_theme()}</legend>
  {#each themeChoices as choice (choice)}
    <label class={option}>
      <input
        type="radio"
        name="theme"
        value={choice}
        checked={theme.choice === choice}
        onchange={() => theme.set(choice)}
        class="accent-marker size-4"
      />
      {themeLabels[choice]()}
    </label>
  {/each}
</fieldset>

<fieldset class={fieldset}>
  <legend class={legend}>{m.settings_language()}</legend>
  {#each locales as l (l)}
    <label class={option} lang={l}>
      <input
        type="radio"
        name="language"
        value={l}
        checked={locale === l}
        onchange={() => setLocale(l)}
        class="accent-marker size-4"
      />
      {localeNames[l]}
    </label>
  {/each}
</fieldset>

<fieldset class={fieldset}>
  <legend class={legend}>{m.settings_overlay()}</legend>
  <p class="text-ink-muted mt-1 max-w-[72ch] text-sm">{m.settings_overlay_hint()}</p>
  {#each overlayChoices as choice (choice)}
    <label class={option}>
      <input
        type="radio"
        name="overlay"
        value={choice}
        checked={overlay.choice === choice}
        onchange={() => overlay.set(choice)}
        class="accent-marker size-4"
      />
      {overlayLabels[choice]()}
    </label>
  {/each}
</fieldset>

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
