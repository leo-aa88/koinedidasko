import { useEffect, useMemo, type ReactNode } from "react";

import { ApiClientContext, bootstrapCSRF, createAppClient } from "../api/client";
import { AuthProvider } from "../auth/AuthContext";

export function AppProviders({ children }: { children: ReactNode }) {
  const client = useMemo(() => createAppClient(), []);
  useEffect(() => {
    void bootstrapCSRF();
  }, []);
  return (
    <ApiClientContext.Provider value={client}>
      <AuthProvider>{children}</AuthProvider>
    </ApiClientContext.Provider>
  );
}
