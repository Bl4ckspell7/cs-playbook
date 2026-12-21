<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount, tick } from "svelte";
  import { goto, replaceState } from "$app/navigation";
  import { ApiError } from "#lib/api/client.js";
  import {
    type PasswordSet,
    passwordResetQuery,
    resetPassword,
  } from "#lib/features/identity/api.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { passwordProblem, passwordProblemOf } from "#lib/features/identity/password.js";
  import RecoveryCodes from "#lib/features/identity/RecoveryCodes.svelte";
  import { switchAccount } from "#lib/features/identity/session.js";
  import { passwordText } from "#lib/features/identity/wording.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";

  // The token travels in the link's fragment, which no server or Referer sees. Once read, it leaves
  // the address bar too, so it isn't kept in the history or copied along with the address.
  let token = $state("");
  let read = $state(false);
  onMount(() => {
    token = decodeURIComponent(location.hash.slice(1));
    if (token !== "") {
      replaceState(location.pathname, {});
    }
    read = true;
  });

  const check = passwordResetQuery(() => token);
  const queryClient = useQueryClient();

  let password = $state("");
  let passwordError = $state<string>();
  let formError = $state<string>();
  let gone = $state(false);
  let busy = $state(false);
  let done = $state<PasswordSet>();

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const username = check.data?.username ?? "";
    const problem = passwordProblem(password, username);
    passwordError = problem && passwordText(problem);
    formError = undefined;
    if (passwordError) {
      await tick();
      document.querySelector<HTMLElement>("#reset [aria-invalid='true']")?.focus();
      return;
    }
    busy = true;
    try {
      done = await resetPassword(token, password);
      switchAccount(queryClient, done.account);
    } catch (error) {
      const broken = passwordProblemOf(error);
      if (broken) {
        passwordError = passwordText(broken);
      } else if (error instanceof ApiError && error.status === 410) {
        gone = true;
      } else {
        formError = m.password_set_failed();
      }
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{done ? m.recovery_codes_title() : m.recover_title()} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if done}
    <RecoveryCodes
      codes={done.recoveryCodes}
      username={done.account.username}
      oncontinue={() => goto("/", { replaceState: true })}
    />
  {:else if !read || (token !== "" && check.isPending)}
    <div aria-busy="true" class="flex flex-col gap-3">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-8 w-2/3" />
      <Skeleton class="h-11 w-full" />
    </div>
  {:else if check.isError}
    <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
    <Notice>{m.about_unavailable()}</Notice>
  {:else if !check.data || gone}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.reset_invalid_title()}</h1>
      <p class="text-md text-ink-muted mt-1">{m.reset_invalid_body()}</p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {:else}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.recover_title()}</h1>
      <p class="text-md text-ink-muted mt-1">
        {m.reset_body({ username: check.data.username })}
      </p>
    </div>
    <form id="reset" onsubmit={submit} novalidate class="flex flex-col gap-4">
      <!-- For password managers: the password belongs to this username. -->
      <input type="text" autocomplete="username" value={check.data.username} hidden readonly />
      <PasswordField
        label={m.password_new()}
        hint={m.password_hint()}
        error={passwordError}
        bind:value={password}
        autocomplete="new-password"
        maxlength={1024}
      />
      {#if formError}
        <Notice>{formError}</Notice>
      {/if}
      <Button type="submit" variant="primary" class="w-full" disabled={busy}>
        {m.recover_submit()}
      </Button>
    </form>
  {/if}
</div>
