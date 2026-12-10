import { createRoot, type Root } from "react-dom/client";
import { ensureStyles } from "@shared";
import { AuthAdminApp } from "./App";

export type AuthAdminMountOptions = {
  apiBaseUrl: string;
};

let root: Root | null = null;

export function mount(element: HTMLElement, options: AuthAdminMountOptions): void {
  if (!(element instanceof HTMLElement)) {
    throw new Error("auth-admin: mount element is required");
  }
  const apiBaseUrl = options?.apiBaseUrl?.trim();
  if (!apiBaseUrl) {
    throw new Error("auth-admin: apiBaseUrl is required");
  }
  if (root) unmount();
  ensureStyles();
  root = createRoot(element);
  root.render(<AuthAdminApp apiBaseUrl={apiBaseUrl} />);
}

export function unmount(): void {
  if (!root) return;
  root.unmount();
  root = null;
}

export { AuthAdminApp };
