import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";

import { errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { MeView } from "../api/types";
import { onUnauthorized } from "./events";

export type SignedOutNotice = "expired" | "signed-out" | "deleted";

export type AuthState =
  | { status: "loading" }
  | { status: "unavailable"; error: unknown }
  | { status: "anonymous"; notice?: SignedOutNotice }
  | { status: "authenticated"; me: MeView };

type AuthContextValue = {
  state: AuthState;
  /** Ask the server who is signed in (GET /auth/session). Resolves to the answer. */
  refresh: () => Promise<MeView | null>;
  /** Store a fresher MeView returned by PATCH /me. */
  setMe: (me: MeView) => void;
  /** POST /auth/logout, then forget the learner. Rejects if it could not be sent. */
  signOut: () => Promise<void>;
  /** The account no longer exists (DELETE /me succeeded). */
  markDeleted: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

/**
 * The session lives in an HttpOnly cookie, so this provider never holds a
 * credential: it only remembers the server's last answer to "who is signed
 * in?". That question is GET /auth/session, which answers 200 with `me: null`
 * for a visitor, so a signed-out page load makes no failed request.
 */
export function AuthProvider({ children }: { children: ReactNode }) {
  const client = useApiClient();
  const [state, setState] = useState<AuthState>({ status: "loading" });

  const refresh = useCallback(async (): Promise<MeView | null> => {
    try {
      const { me } = await unwrapData(client.GET("/api/v1/auth/session"));
      if (!me) {
        setState((prev) => dropToAnonymous(prev));
        return null;
      }
      setState({ status: "authenticated", me });
      return me;
    } catch (error) {
      if (errorStatus(error) === 401) {
        setState((prev) => dropToAnonymous(prev));
      } else {
        // Keep what is on screen if we already know the learner; only the
        // very first check has nothing to fall back on.
        setState((prev) => (prev.status === "loading" || prev.status === "unavailable" ? { status: "unavailable", error } : prev));
      }
      return null;
    }
  }, [client]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  useEffect(
    () =>
      onUnauthorized(() => {
        setState((prev) => dropToAnonymous(prev));
      }),
    [],
  );

  const setMe = useCallback((me: MeView) => {
    setState({ status: "authenticated", me });
  }, []);

  const signOut = useCallback(async () => {
    const result = await client.POST("/api/v1/auth/logout");
    if (!result.response.ok && result.response.status !== 401) {
      await unwrapData(Promise.resolve(result));
    }
    setState({ status: "anonymous", notice: "signed-out" });
  }, [client]);

  const markDeleted = useCallback(() => {
    setState({ status: "anonymous", notice: "deleted" });
  }, []);

  const value = useMemo(
    () => ({ state, refresh, setMe, signOut, markDeleted }),
    [state, refresh, setMe, signOut, markDeleted],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

function dropToAnonymous(prev: AuthState): AuthState {
  if (prev.status === "anonymous") {
    return prev;
  }
  return prev.status === "authenticated" ? { status: "anonymous", notice: "expired" } : { status: "anonymous" };
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (value === null) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return value;
}

/** The signed-in learner. Only for components rendered under RequireAuth. */
export function useMe(): MeView {
  const { state } = useAuth();
  if (state.status !== "authenticated") {
    throw new Error("useMe must be used under RequireAuth");
  }
  return state.me;
}
