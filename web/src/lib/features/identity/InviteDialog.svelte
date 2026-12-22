<script lang="ts">
  import { type Snippet, tick } from "svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import CopyButton from "#lib/ui/CopyButton.svelte";
  import Dialog from "#lib/ui/Dialog.svelte";
  import Segmented from "#lib/ui/Segmented.svelte";
  import Select from "#lib/ui/Select.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { type InviteChoice, inviteNoteMax } from "./invites.js";
  import Notice from "./Notice.svelte";

  interface Option {
    value: string;
    label: string;
  }

  interface Props {
    noteHint: string;
    lifetimes: readonly Option[];
    usesLabel: string;
    uses: readonly Option[];
    // Creates the invite and returns its link.
    create: (choice: InviteChoice) => Promise<string>;
    // Why it failed, in words.
    failure?: (error: unknown) => string;
    // What else to choose, above the rest, and how to set it back when the dialog opens again.
    fields?: Snippet;
    onreset?: () => void;
  }

  // Makes an invite, to this site or to a team: the form, then the link, which is shown only once.
  let {
    noteHint,
    lifetimes,
    usesLabel,
    uses,
    create,
    failure = () => m.invites_create_failed(),
    fields,
    onreset,
  }: Props = $props();

  const id = $props.id();

  let open = $state(false);
  let url = $state<string>();
  let note = $state("");
  let lifetime = $state("7");
  let useCount = $state("1");
  let noteError = $state<string>();
  let error = $state<string>();
  let creating = $state(false);
  // Counts the openings: a link that arrives late belongs to choices no longer on screen.
  let opening = 0;

  // Each opening starts over. Not on closing: the dialog still shows while it fades out.
  function setOpen(next: boolean): void {
    if (next) {
      opening += 1;
      creating = false;
      url = undefined;
      note = "";
      lifetime = "7";
      useCount = "1";
      noteError = undefined;
      error = undefined;
      onreset?.();
    }
    open = next;
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    noteError = [...note.trim()].length > inviteNoteMax ? m.invites_note_length() : undefined;
    if (noteError) {
      return;
    }
    const mine = opening;
    creating = true;
    error = undefined;
    try {
      const link = await create({ note: note.trim() || undefined, lifetime, uses: useCount });
      if (mine !== opening) {
        return;
      }
      url = link;
      // The form is gone: put focus on the link, which is what to read and copy now.
      await tick();
      document.querySelector<HTMLInputElement>(`#${id}-created input`)?.focus();
    } catch (reason) {
      if (mine === opening) {
        error = failure(reason);
      }
    } finally {
      if (mine === opening) {
        creating = false;
      }
    }
  }
</script>

<Dialog
  bind:open={() => open, setOpen}
  title={url ? m.invites_created_title() : m.invites_create()}
  description={url ? m.invites_created_body() : undefined}
>
  {#snippet trigger(props)}
    <Button {...props} variant="primary" icon="ui/plus">{m.invites_create()}</Button>
  {/snippet}
  {#if url}
    <div id="{id}-created" class="flex flex-col gap-3">
      <TextField label={m.invites_link()} value={url} readonly />
      <CopyButton text={url} label={m.invites_copy()} />
    </div>
  {:else}
    <form id="{id}-form" onsubmit={submit} novalidate class="flex flex-col gap-4">
      {@render fields?.()}
      <TextField
        label={m.invites_note()}
        hint={noteHint}
        error={noteError}
        bind:value={note}
        maxlength={200}
      />
      <div class="flex flex-col items-start gap-1.5">
        <span id="{id}-lifetime" class="text-ink text-base font-medium"
          >{m.invites_valid_for()}</span
        >
        <Segmented bind:value={lifetime} options={lifetimes} labelledby="{id}-lifetime" />
      </div>
      <div class="flex flex-col gap-1.5">
        <span aria-hidden="true" class="text-ink text-base font-medium">{usesLabel}</span>
        <Select bind:value={useCount} options={uses} label={usesLabel} class="self-start" />
      </div>
      {#if error}
        <Notice>{error}</Notice>
      {/if}
    </form>
  {/if}
  {#snippet footer()}
    {#if url}
      <Button variant="primary" onclick={() => (open = false)}>{m.invites_done()}</Button>
    {:else}
      <Button onclick={() => (open = false)}>{m.cancel()}</Button>
      <Button type="submit" form="{id}-form" variant="primary" disabled={creating}>
        {m.invites_create()}
      </Button>
    {/if}
  {/snippet}
</Dialog>
