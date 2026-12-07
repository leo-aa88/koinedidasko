const KEY = "kd.pendingEmail";

/**
 * The address a sign-in link was requested for, kept only so the
 * "check your email" screen can show it after a reload. It is not a
 * credential; tokens are never stored.
 */
export function rememberPendingEmail(email: string): void {
  try {
    window.sessionStorage.setItem(KEY, email);
  } catch {
    // Storage may be unavailable (private mode): the router state still has it.
  }
}

export function recallPendingEmail(): string | null {
  try {
    return window.sessionStorage.getItem(KEY);
  } catch {
    return null;
  }
}

export function forgetPendingEmail(): void {
  try {
    window.sessionStorage.removeItem(KEY);
  } catch {
    // Nothing to forget.
  }
}
