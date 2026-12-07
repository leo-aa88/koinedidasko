import { ContractError, unwrap } from "./generated/client";

type FetchResult<T> = { data?: T; error?: unknown; response: Response };

/**
 * Resolve one typed client call to the payload inside the `{data: …}`
 * envelope, or throw a ContractError carrying the server's status, code and
 * learner-safe message.
 */
export async function unwrapData<D>(pending: Promise<FetchResult<{ data: D }>>): Promise<D> {
  const result = await pending;
  const body = await unwrap(result);
  if (body === undefined) {
    throw ContractError.fromResponse(result.response, undefined);
  }
  return body.data;
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ContractError ? error.status : undefined;
}

/** The message to show a learner for any failure of an API call. */
export function describeError(error: unknown): string {
  if (error instanceof ContractError) {
    if (error.status >= 500 || error.code === "error") {
      return "The server had a problem answering. Please try again in a moment.";
    }
    return error.message;
  }
  return "Could not reach the server. Check your connection and try again.";
}

/** Per-field validation messages from a 422, flattened for display. */
export function fieldMessages(error: unknown): string[] {
  if (!(error instanceof ContractError) || error.fields === undefined) {
    return [];
  }
  return Object.values(error.fields).flatMap((messages) => messages ?? []);
}
