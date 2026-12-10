import { createRoot, type Root } from "react-dom/client";
import { LoginApp } from "./LoginApp";
import { logout as logoutRequest, normalizeAuthBaseUrl, type AuthLoginResult } from "./http";
import { ensureStyles } from "./styles";

export type AuthLoginMountOptions = {
  authBaseUrl: string;
  next?: string;
  onSuccess?: (result: AuthLoginResult) => void;
};

let root: Root | null = null;

export function mount(element: HTMLElement, options: AuthLoginMountOptions): void {
  if (!(element instanceof HTMLElement)) {
    throw new Error("auth-login: mount element is required");
  }
  if (!options || typeof options !== "object") {
    throw new Error("auth-login: mount options are required");
  }

  const authBaseUrl = normalizeAuthBaseUrl(options.authBaseUrl);
  const next = options.next ?? nextFromLocation();

  if (root) unmount();
  ensureStyles();
  root = createRoot(element);
  root.render(<LoginApp authBaseUrl={authBaseUrl} next={next} onSuccess={options.onSuccess} />);
}

export function unmount(): void {
  if (!root) return;
  root.unmount();
  root = null;
}

export async function logout(authBaseUrl: string): Promise<void> {
  await logoutRequest(authBaseUrl);
}

function nextFromLocation(): string {
  if (typeof window === "undefined") return "";
  return new URLSearchParams(window.location.search).get("next") ?? "";
}

export type { AuthLoginResult };
