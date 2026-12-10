import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { AdminService } from "@contracts/auth/v1/auth_pb";

export function createAuthAdminClient(apiBaseUrl: string) {
  const baseUrl = apiBaseUrl.replace(/\/+$/, "");
  const transport = createConnectTransport({
    baseUrl,
    fetch: (input, init) => fetch(input, { ...init, credentials: "include" }),
  });
  return createClient(AdminService, transport);
}

export type AuthAdminClient = ReturnType<typeof createAuthAdminClient>;
