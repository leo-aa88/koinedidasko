import { useEffect } from "react";

export const APP_NAME = "Koine Didasko";

/** The path the server answered; the tags it put in the head are for that page. */
let servedPath: string | undefined;

/**
 * Sets the document title for the current route. A public page's title is also
 * in the HTML the server sends (internal/seo/pages.go); keep the two the same.
 */
export function usePageTitle(title: string): void {
  useEffect(() => {
    document.title = title ? `${title} · ${APP_NAME}` : APP_NAME;
    servedPath ??= window.location.pathname;
    if (window.location.pathname !== servedPath) {
      // After a navigation in the app, the served address names another page,
      // and a browser's Share would send that one.
      document.querySelector('link[rel="canonical"]')?.remove();
    }
  }, [title]);
}
