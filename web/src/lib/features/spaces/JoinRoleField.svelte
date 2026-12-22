<script lang="ts">
  import { m } from "#lib/paraglide/messages.js";
  import Segmented from "#lib/ui/Segmented.svelte";
  import type { JoinRole } from "./api.js";
  import { roleName } from "./labels.js";

  let { value = $bindable() }: { value: JoinRole } = $props();

  const id = $props.id();
  const roles: readonly JoinRole[] = ["viewer", "editor"];
  const options = roles.map((role) => ({ value: role, label: roleName(role) }));
</script>

<!-- What someone who joins may do. Admins are made later, on the members page. -->
<div class="flex flex-col items-start gap-1.5">
  <span id="{id}-label" class="text-ink text-base font-medium">{m.member_role()}</span>
  <Segmented bind:value {options} labelledby="{id}-label" describedby="{id}-hint" />
  <span id="{id}-hint" class="text-ink-muted text-sm">{m.team_invites_role_hint()}</span>
</div>
