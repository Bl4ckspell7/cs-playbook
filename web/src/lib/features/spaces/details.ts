// The server's rules for the details (backend/internal/modules/spaces/domain), so the form can answer
// in the page's language. The server still decides.

import type { TeamDetails } from "./api.js";

const voiceMax = 500;

// A host name, an IPv4 address, or an IPv6 address in brackets, each with or without a port; or an
// IPv6 address on its own.
const server =
  /^(?:(?:[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?|\[[0-9a-f:.]+\])(?::[1-9]\d{0,4})?|[0-9a-f]*:[0-9a-f:.]*:[0-9a-f:.]*)$/i;

export function isServer(address: string): boolean {
  return address.trim() === "" || server.test(address.trim());
}

// Nothing that would end the password in the console.
export function isServerPassword(password: string): boolean {
  return /^[!-~]{0,64}$/.test(password) && !/["'`;]/.test(password);
}

export function isVoice(voice: string): boolean {
  return [...voice.trim().replaceAll("\r\n", "\n")].length <= voiceMax;
}

// What a player pastes into the game's console. The server only stores addresses and passwords that
// can't carry another command. In quotes, since the console takes // for the start of a comment.
export function connectCommand({ server: address, serverPassword }: TeamDetails): string {
  const connect = `connect ${address}`;
  return serverPassword === "" ? connect : `${connect}; password "${serverPassword}"`;
}

const fields = ["server", "serverPassword", "voice"] as const;

// The fields that differ from what the form was filled with.
export function changedDetails(before: TeamDetails, form: TeamDetails): Partial<TeamDetails> {
  return Object.fromEntries(fields.filter((f) => form[f] !== before[f]).map((f) => [f, form[f]]));
}

// The form once the details are `latest`: what was edited since `before` stays, the rest follows.
export function followDetails(
  before: TeamDetails,
  form: TeamDetails,
  latest: TeamDetails,
): TeamDetails {
  return { ...latest, ...changedDetails(before, form) };
}
