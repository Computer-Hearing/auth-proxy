export type AuthUser = {
  id: number;
  login: string;
  email: string;
  full_name: string;
  role: string;
  role_rank: number;
};

export type AuthLoginResult = {
  user: AuthUser;
  redirect_to: string;
};

export class AuthLoginError extends Error {
  readonly code: string;
  readonly status: number;

  constructor(code: string, message: string, status = 0) {
    super(message);
    this.name = "AuthLoginError";
    this.code = code;
    this.status = status;
  }
}

export function normalizeAuthBaseUrl(raw: string): string {
  const value = raw?.trim();
  if (!value) {
    throw new Error("auth-login: authBaseUrl is required");
  }

  let url: URL;
  try {
    url = new URL(value);
  } catch {
    throw new Error("auth-login: authBaseUrl must be an absolute http(s) URL");
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    throw new Error("auth-login: authBaseUrl must be an absolute http(s) URL");
  }
  if (url.search || url.hash) {
    throw new Error("auth-login: authBaseUrl must not contain a query or hash");
  }

  return (url.origin + url.pathname).replace(/\/+$/, "");
}

export async function login(
  authBaseUrl: string,
  input: { login: string; password: string; next: string },
): Promise<AuthLoginResult> {
  const base = normalizeAuthBaseUrl(authBaseUrl);
  const response = await fetch(`${base}/api/login`, {
    method: "POST",
    credentials: "include",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
    },
    body: JSON.stringify(input),
  });

  const payload = await readJSON(response);
  if (!response.ok) {
    throw new AuthLoginError(
      readString(payload, "code") || `http_${response.status}`,
      readString(payload, "error") || "login request failed",
      response.status,
    );
  }
  if (!isRecord(payload) || !isRecord(payload.user) || typeof payload.redirect_to !== "string") {
    throw new AuthLoginError("invalid_response", "invalid login response", response.status);
  }

  return payload as AuthLoginResult;
}

export async function logout(authBaseUrl: string): Promise<void> {
  const base = normalizeAuthBaseUrl(authBaseUrl);
  const response = await fetch(`${base}/api/logout`, {
    method: "POST",
    credentials: "include",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
    },
    body: "{}",
  });

  if (response.ok || response.status === 401) {
    return;
  }
  const payload = await readJSON(response);
  throw new AuthLoginError(
    readString(payload, "code") || `http_${response.status}`,
    readString(payload, "error") || "logout request failed",
    response.status,
  );
}

async function readJSON(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return null;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function readString(value: unknown, key: string): string {
  if (!isRecord(value)) return "";
  const field = value[key];
  return typeof field === "string" ? field : "";
}
