import { useAuth } from "../auth/AuthContext";
import { Loading } from "../components/States";
import { AppLayout } from "./AppLayout";
import { PublicLayout } from "./PublicLayout";

/** For pages open to everyone: learners keep their navigation, visitors get the public shell. */
export function AdaptiveLayout() {
  const { state } = useAuth();
  if (state.status === "loading") {
    return (
      <div className="boot">
        <Loading />
      </div>
    );
  }
  return state.status === "authenticated" ? <AppLayout /> : <PublicLayout />;
}
