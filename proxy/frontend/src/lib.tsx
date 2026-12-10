import { createRoot, type Root } from "react-dom/client";
import { ensureStyles } from "@shared";
import { ProxyAdminApp } from "./App";

export type ProxyAdminMountOptions = {
  apiBaseUrl: string;
};

let root: Root | null = null;

export function mount(element: HTMLElement, options: ProxyAdminMountOptions): void {
  if (!(element instanceof HTMLElement)) {
    throw new Error("proxy-admin: mount element is required");
  }
  const apiBaseUrl = options?.apiBaseUrl?.trim();
  if (!apiBaseUrl) {
    throw new Error("proxy-admin: apiBaseUrl is required");
  }
  if (root) unmount();
  ensureStyles();
  root = createRoot(element);
  root.render(<ProxyAdminApp apiBaseUrl={apiBaseUrl} />);
}

export function unmount(): void {
  if (!root) return;
  root.unmount();
  root = null;
}

export { ProxyAdminApp };
