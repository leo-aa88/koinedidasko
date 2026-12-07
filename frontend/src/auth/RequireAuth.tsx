import { Navigate, Outlet } from "react-router";

import { ErrorState, Loading } from "../components/States";
import { useAuth } from "./AuthContext";

/**
 * Gate for learner routes. Authentication is whatever GET /me last said;
 * any 401 from an API call flips the state and lands here, which sends the
 * visitor to the landing page.
 */
export function RequireAuth() {
  const { state, refresh } = useAuth();
  if (state.status === "loading") {
    return (
      <div className="boot">
        <Loading label="Opening your course" />
      </div>
    );
  }
  if (state.status === "unavailable") {
    return (
      <div className="boot">
        <ErrorState error={state.error} onRetry={() => void refresh()} />
      </div>
    );
  }
  if (state.status === "anonymous") {
    return <Navigate to="/" replace />;
  }
  return <Outlet />;
}
