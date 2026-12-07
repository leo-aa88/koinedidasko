import { useCallback, useEffect, useRef, useState } from "react";

type Settled<T> =
  | { key: string; nonce: number; ok: true; data: T }
  | { key: string; nonce: number; ok: false; error: unknown };

export type LoadResult<T> =
  | { status: "loading"; data?: undefined; error?: undefined }
  | { status: "error"; data?: undefined; error: unknown }
  | { status: "ready"; data: T; error?: undefined };

export type Loader<T> = LoadResult<T> & {
  /** True while a newer request is in flight and older data is still shown. */
  refreshing: boolean;
  /** Fetch again. Shows the loading state unless `keepPrevious` is set. */
  reload: () => void;
  /** Replace the data with a fresher copy returned by a mutation. */
  mutate: (data: T) => void;
};

/**
 * Minimal data loader: runs `load` whenever `key` changes or `reload` is
 * called, ignores answers that arrive after the key has moved on, and
 * exposes loading / error / ready. With `keepPrevious`, the last good data
 * stays on screen while a refresh is in flight (used for filters).
 */
export function useLoad<T>(
  key: string,
  load: () => Promise<T>,
  options: { keepPrevious?: boolean } = {},
): Loader<T> {
  const [nonce, setNonce] = useState(0);
  const [settled, setSettled] = useState<Settled<T> | null>(null);
  const [lastGood, setLastGood] = useState<T | undefined>(undefined);
  const loadRef = useRef(load);

  useEffect(() => {
    loadRef.current = load;
  });

  useEffect(() => {
    let active = true;
    loadRef.current().then(
      (data) => {
        if (active) {
          setSettled({ key, nonce, ok: true, data });
          setLastGood(data);
        }
      },
      (error: unknown) => {
        if (active) {
          setSettled({ key, nonce, ok: false, error });
        }
      },
    );
    return () => {
      active = false;
    };
  }, [key, nonce]);

  const reload = useCallback(() => {
    setNonce((n) => n + 1);
  }, []);

  const mutate = useCallback(
    (data: T) => {
      setSettled({ key, nonce, ok: true, data });
      setLastGood(data);
    },
    [key, nonce],
  );

  const current = settled !== null && settled.key === key && settled.nonce === nonce;
  let result: LoadResult<T>;
  let refreshing = false;
  if (current) {
    result = settled.ok
      ? { status: "ready", data: settled.data }
      : { status: "error", error: settled.error };
  } else if (options.keepPrevious && lastGood !== undefined) {
    result = { status: "ready", data: lastGood };
    refreshing = true;
  } else {
    result = { status: "loading" };
  }
  return { ...result, refreshing, reload, mutate };
}
