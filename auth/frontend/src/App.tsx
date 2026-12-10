import { useMemo, useState } from "react";
import { AuditIcon, Shell, Toast, UsersIcon, type NavItem } from "@shared";
import { createAuthAdminClient } from "./api";
import { AuditView } from "./AuditView";
import { UsersView } from "./UsersView";

type View = "users" | "audit";

export function AuthAdminApp({ apiBaseUrl }: { apiBaseUrl: string }) {
  const client = useMemo(() => createAuthAdminClient(apiBaseUrl), [apiBaseUrl]);
  const [view, setView] = useState<View>("users");
  const [toast, setToast] = useState<{ message: string; tone: "success" | "error" } | null>(null);

  const nav: NavItem[] = [
    { id: "users", label: "Пользователи", icon: <UsersIcon /> },
    { id: "audit", label: "Аудит", icon: <AuditIcon /> },
  ];

  return (
    <>
      <Shell
        kind="auth"
        nav={nav}
        active={view}
        onNavigate={(id) => setView(id === "audit" ? "audit" : "users")}
        apiBaseUrl={apiBaseUrl}
      >
        {view === "users" ? (
          <UsersView client={client} onToast={(message, tone = "success") => setToast({ message, tone })} />
        ) : (
          <AuditView client={client} />
        )}
      </Shell>
      {toast ? (
        <Toast message={toast.message} tone={toast.tone} onDone={() => setToast(null)} />
      ) : null}
    </>
  );
}
