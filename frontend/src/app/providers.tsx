import { useEffect, useMemo, type ReactNode } from "react";

import { ApiClientContext, bootstrapCSRF, createAppClient } from "../api/client";
import { AuthProvider } from "../auth/AuthContext";
import { ReleaseStatusProvider } from "./releaseStatus";

export function AppProviders({ children }: { children: ReactNode }) {
  const client = useMemo(() => createAppClient(), []);
  useEffect(() => {
    void bootstrapCSRF();
  }, []);
  return (
    <ApiClientContext.Provider value={client}>
      <AuthProvider>
        <ReleaseStatusProvider>{children}</ReleaseStatusProvider>
      </AuthProvider>
    </ApiClientContext.Provider>
  );
}
