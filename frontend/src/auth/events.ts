/**
 * A one-way signal from the API client to the auth provider: "the server
 * answered 401, the session cookie is no longer valid". Kept as a tiny
 * module-level emitter so the client does not depend on React state.
 */
type Listener = () => void;

const listeners = new Set<Listener>();

export function onUnauthorized(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function emitUnauthorized(): void {
  for (const listener of listeners) {
    listener();
  }
}
