import { createContext, useContext } from "react";

import { emitUnauthorized } from "../auth/events";
import { apiPath, rewriteAPIRequest } from "./apiPrefix";
import { createGombitClient } from "./generated/client";
import { bufferRetryBody, retryInit } from "./retry";

export type ApiClient = ReturnType<typeof createGombitClient>;

export const ApiClientContext = createContext<ApiClient | null>(null);

export { apiPath } from "./apiPrefix";

/**
 * Wire the generated openapi-fetch client for this app's passwordless,
 * cookie-based auth.
 *
 * - The session is an HttpOnly cookie the browser attaches by itself on
 *   same-origin requests; JavaScript never sees it. "Am I signed in?" is
 *   answered by GET /me, never by client-side state.
 * - Every state-changing request carries the X-CSRF-Token double-submit
 *   header, read at request time from the JS-readable gombit_csrf cookie.
 *   If the cookie does not exist yet, GET /auth/csrf makes the server set it.
 * - A 403 that is a CSRF rejection (rotated or expired cookie) is recovered
 *   once: re-bootstrap the cookie and replay the request from its buffered
 *   body. Other 403s (locked lesson, fresh sign-in required) are passed on.
 * - A 401 from anything but the /auth/* endpoints means the session is gone;
 *   the auth provider is told and drops the app to the landing page. There is
 *   no refresh endpoint in this API.
 */
export function createAppClient(): ApiClient {
  const baseUrl = import.meta.env.VITE_API_URL ?? "";
  const client = createGombitClient({ baseUrl });
  const retryBodies = new WeakMap<Request, ArrayBuffer>();

  client.use({
    async onRequest({ request }) {
      request = rewriteAPIRequest(request);
      if (isUnsafeMethod(request.method)) {
        await bootstrapCSRF();
        const token = readCSRFCookie();
        if (token) {
          request.headers.set("X-CSRF-Token", token);
        }
        await bufferRetryBody(request, retryBodies);
      }
      return request;
    },
    async onResponse({ request, response }) {
      if (
        response.status === 403 &&
        isUnsafeMethod(request.method) &&
        (await isCSRFRejection(response))
      ) {
        await bootstrapCSRF(true);
        const headers = new Headers(request.headers);
        const token = readCSRFCookie();
        if (token) {
          headers.set("X-CSRF-Token", token);
        }
        response = await fetch(request.url, retryInit(request, headers, retryBodies.get(request)));
      }
      if (response.status === 401 && !isAuthURL(request.url)) {
        emitUnauthorized();
      }
      return response;
    },
  });
  return client;
}

let csrfInFlight: Promise<void> | null = null;

/**
 * Ensures the gombit_csrf cookie exists. A no-op when it is already there,
 * so concurrent tabs converge on one shared cookie. Pass force=true to ask
 * the server again even when a cookie is present (403 recovery). Concurrent
 * callers share one in-flight request.
 *
 * The response body is only {data:{ok:true}}: the token is the cookie.
 */
export function bootstrapCSRF(force = false): Promise<void> {
  if (!force && readCSRFCookie()) {
    return Promise.resolve();
  }
  if (csrfInFlight) {
    return csrfInFlight;
  }
  csrfInFlight = (async () => {
    try {
      const baseUrl = import.meta.env.VITE_API_URL ?? "";
      await fetch(baseUrl + apiPath("/auth/csrf"), { credentials: "same-origin" });
    } catch {
      // Offline: the request that needed the token will fail and report it.
    } finally {
      csrfInFlight = null;
    }
  })();
  return csrfInFlight;
}

/**
 * Reads the JS-readable gombit_csrf cookie, the authoritative double-submit
 * value. It is deliberately not HttpOnly so the SPA can echo it.
 */
function readCSRFCookie(): string {
  if (typeof document === "undefined") {
    return "";
  }
  const match = document.cookie.match(/(?:^|;\s*)gombit_csrf=([^;]*)/);
  if (!match) {
    return "";
  }
  // A malformed value must not throw before the request is sent: fall back to
  // the raw value so the server rejects it and 403 recovery replaces it.
  try {
    return decodeURIComponent(match[1]);
  } catch {
    return match[1];
  }
}

/**
 * True when a 403 is the CSRF middleware speaking (or there is no CSRF
 * cookie at all), as opposed to an authorization answer from the app.
 */
async function isCSRFRejection(response: Response): Promise<boolean> {
  if (!readCSRFCookie()) {
    return true;
  }
  try {
    const body: unknown = await response.clone().json();
    if (body !== null && typeof body === "object" && "error" in body) {
      const error = (body as { error?: { message?: unknown } }).error;
      return typeof error?.message === "string" && /csrf/i.test(error.message);
    }
  } catch {
    // Not JSON: not one of ours.
  }
  return false;
}

export function useApiClient(): ApiClient {
  const client = useContext(ApiClientContext);
  if (client === null) {
    throw new Error("useApiClient must be used within AppProviders");
  }
  return client;
}

function isUnsafeMethod(method: string): boolean {
  return method !== "GET" && method !== "HEAD" && method !== "OPTIONS";
}

function isAuthURL(url: string): boolean {
  try {
    return new URL(url, "http://gombit.invalid").pathname.includes("/auth/");
  } catch {
    return url.includes("/auth/");
  }
}
