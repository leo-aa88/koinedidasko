import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useAuth } from "../auth/AuthContext";

const ReleaseStatusContext = createContext<string | undefined>(undefined);

/**
 * The content's release status, for the "preview content" banner. A signed-in
 * learner's GET /me already carries it; visitors get it from the public
 * GET /sources, fetched once.
 */
export function ReleaseStatusProvider({ children }: { children: ReactNode }) {
  const client = useApiClient();
  const { state } = useAuth();
  const [publicStatus, setPublicStatus] = useState<string | undefined>(undefined);
  const needsPublic = state.status === "anonymous" && publicStatus === undefined;

  useEffect(() => {
    if (!needsPublic) {
      return;
    }
    let active = true;
    unwrapData(client.GET("/api/v1/sources")).then(
      (sources) => {
        if (active) {
          setPublicStatus(sources.releaseStatus);
        }
      },
      () => {
        // The banner is informational; the Sources page reports load errors.
      },
    );
    return () => {
      active = false;
    };
  }, [client, needsPublic]);

  const status = state.status === "authenticated" ? state.me.releaseStatus : publicStatus;
  return <ReleaseStatusContext.Provider value={status}>{children}</ReleaseStatusContext.Provider>;
}

export function useReleaseStatus(): string | undefined {
  return useContext(ReleaseStatusContext);
}
