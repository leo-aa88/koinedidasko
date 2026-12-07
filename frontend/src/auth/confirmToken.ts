/**
 * The sign-in token arrives in the URL fragment (/auth/confirm#token=…) so
 * that it never reaches server logs or Referer headers. This module moves it
 * out of the address bar and browser history into a module variable — plain
 * JS memory, never web storage — as early as possible. It is consumed only
 * when the learner presses Continue.
 */
let token: string | null = null;
const listeners = new Set<() => void>();

const CONFIRM_PATH = "/auth/confirm";

/** Capture a token from the current URL, if any, and scrub the fragment. */
export function captureConfirmToken(): void {
  if (typeof window === "undefined" || window.location.pathname !== CONFIRM_PATH) {
    return;
  }
  const hash = window.location.hash;
  if (hash.length <= 1) {
    return;
  }
  const found = new URLSearchParams(hash.slice(1)).get("token");
  // Scrub the fragment whether or not it parsed: nothing in it belongs in history.
  window.history.replaceState(window.history.state, "", window.location.pathname + window.location.search);
  if (found) {
    token = found;
    for (const listener of listeners) {
      listener();
    }
  }
}

export function subscribeConfirmToken(listener: () => void): () => void {
  listeners.add(listener);
  // A second link opened in the same tab only changes the fragment.
  window.addEventListener("hashchange", captureConfirmToken);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("hashchange", captureConfirmToken);
  };
}

export function peekConfirmToken(): string | null {
  return token;
}

export function clearConfirmToken(): void {
  token = null;
  for (const listener of listeners) {
    listener();
  }
}
