import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { AdminService } from "@contracts/proxy/v1/proxy_pb";

export function createProxyAdminClient(apiBaseUrl: string) {
  const baseUrl = apiBaseUrl.replace(/\/+$/, "");
  const transport = createConnectTransport({
    baseUrl,
    fetch: (input, init) => fetch(input, { ...init, credentials: "include" }),
  });
  return createClient(AdminService, transport);
}

export type ProxyAdminClient = ReturnType<typeof createProxyAdminClient>;
