import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "./styles/fonts.css";
import "./styles/tokens.css";
import "./styles/base.css";
import "./styles/components.css";
import "./styles/bricks.css";
import "./styles/pages.css";
import "./styles/focus.css";

import { AppProviders } from "./app/providers";
import { AppRouter } from "./app/router";
import { captureConfirmToken } from "./auth/confirmToken";

// Before anything renders: take a sign-in token out of the address bar.
captureConfirmToken();

const root = document.querySelector("#root");
if (!(root instanceof HTMLElement)) {
  throw new Error("missing #root");
}

createRoot(root).render(
  <StrictMode>
    <AppProviders>
      <AppRouter />
    </AppProviders>
  </StrictMode>,
);
