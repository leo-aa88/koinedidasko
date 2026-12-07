import { useEffect, useRef, type RefObject } from "react";
import { useLocation } from "react-router";

/**
 * On client-side navigation, scroll to the top and move focus to the main
 * landmark so keyboard and screen-reader users start at the new page.
 */
export function useRouteFocus(mainRef: RefObject<HTMLElement | null>): void {
  const { pathname } = useLocation();
  const previous = useRef(pathname);
  useEffect(() => {
    if (previous.current === pathname) {
      return;
    }
    previous.current = pathname;
    window.scrollTo(0, 0);
    mainRef.current?.focus({ preventScroll: true });
  }, [pathname, mainRef]);
}
