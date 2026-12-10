import { useMemo, useState } from "react";
import { RouteIcon, Shell, Toast, type NavItem } from "@shared";
import { createProxyAdminClient } from "./api";
import { RoutesView } from "./RoutesView";

export function ProxyAdminApp({ apiBaseUrl }: { apiBaseUrl: string }) {
  const client = useMemo(() => createProxyAdminClient(apiBaseUrl), [apiBaseUrl]);
  const [toast, setToast] = useState<{ message: string; tone: "success" | "error" } | null>(null);

  const nav: NavItem[] = [{ id: "routes", label: "Маршруты", icon: <RouteIcon /> }];

  return (
    <>
      <Shell
        kind="proxy"
        nav={nav}
        active="routes"
        onNavigate={() => undefined}
        apiBaseUrl={apiBaseUrl}
      >
        <RoutesView
          client={client}
          onToast={(message, tone = "success") => setToast({ message, tone })}
        />
      </Shell>
      {toast ? (
        <Toast message={toast.message} tone={toast.tone} onDone={() => setToast(null)} />
      ) : null}
    </>
  );
}
