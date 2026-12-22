<script lang="ts">
  import "../app.css";
  import { QueryCache, QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import { Tooltip } from "bits-ui";
  import type { Snippet } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { isClientError, isUnauthorized, signInHref } from "#lib/api/auth.js";
  import Frame from "#lib/frame/Frame.svelte";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import { applyTheme, theme } from "#lib/settings/theme.svelte.js";
  import Toaster from "#lib/ui/Toaster.svelte";

  let { children }: { children: Snippet } = $props();

  const queryClient = new QueryClient({
    queryCache: new QueryCache({
      // A 401 from any query but `me` means the session is gone: sign in again, then come back.
      // From one that runs on every page it only means that nobody is signed in any more: the page
      // may be public.
      onError: (error, query) => {
        if (!isUnauthorized(error)) {
          return;
        }
        if (query.meta?.["onEveryPage"]) {
          void queryClient.invalidateQueries({ queryKey: ["me"] });
        } else if (page.url.pathname !== "/sign-in") {
          void goto(signInHref(page.url));
        }
      },
    }),
    defaultOptions: {
      queries: { retry: (failures, error) => !isClientError(error) && failures < 2 },
    },
  });

  $effect(() => applyTheme(theme.choice));
  $effect(() => {
    document.documentElement.lang = getLocale();
  });
</script>

<QueryClientProvider client={queryClient}>
  <!-- One provider, so moving from one icon button to the next shows its tooltip at once. -->
  <Tooltip.Provider delayDuration={400}>
    <Frame>
      {@render children()}
    </Frame>
    <Toaster />
  </Tooltip.Provider>
</QueryClientProvider>
