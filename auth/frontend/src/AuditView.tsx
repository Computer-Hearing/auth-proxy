import { useCallback, useEffect, useState } from "react";
import type { AuditEntry } from "@contracts/auth/v1/auth_pb";
import {
  Button,
  EmptyState,
  ErrorState,
  LoadingTable,
  PageTitle,
  Pager,
  RefreshIcon,
  Select,
  Toolbar,
  errorMessage,
  formatCount,
  formatDateTime,
} from "@shared";
import type { AuthAdminClient } from "./api";

const PAGE = 50;

const ACTION_LABELS: Record<string, string> = {
  "user.create": "Создание пользователя",
  "user.update": "Изменение пользователя",
  "user.set_disabled": "Блокировка или разблокировка",
  "user.delete": "Удаление пользователя",
  "user.reset_password": "Сброс пароля",
  "user.revoke_sessions": "Завершение сессий",
  "route.create": "Создание маршрута",
  "route.update": "Изменение маршрута",
  "route.delete": "Удаление маршрута",
  login: "Вход",
  logout: "Выход",
  "password.change": "Смена пароля",
};

const ENTITY_LABELS: Record<string, string> = {
  user: "Пользователь",
  route: "Маршрут",
  session: "Сессия",
};

export function AuditView({ client }: { client: AuthAdminClient }) {
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [entity, setEntity] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);

  const refresh = useCallback(() => setRefreshKey((value) => value + 1), []);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    client
      .listAuditLog(
        { limit: PAGE, offset, entity, entityId: "" },
        { signal: controller.signal },
      )
      .then((response) => {
        setEntries(response.entries);
        setTotal(Number(response.total));
      })
      .catch((cause) => {
        if (!controller.signal.aborted) setError(errorMessage(cause));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [client, entity, offset, refreshKey]);

  return (
    <div className="ap-content">
      <PageTitle
        title="Аудит"
        subtitle="Действия администраторов и изменения доступа"
        actions={
          <Button size="sm" icon={<RefreshIcon />} onClick={refresh} disabled={loading}>
            Обновить
          </Button>
        }
      />

      <Toolbar
        left={
          <Select
            value={entity}
            onChange={(event) => {
              setEntity(event.target.value);
              setOffset(0);
            }}
            aria-label="Фильтр по сущности"
            style={{ width: 190 }}
          >
            <option value="">Все сущности</option>
            <option value="user">Пользователи</option>
            <option value="route">Маршруты</option>
          </Select>
        }
        right={<span>{loading ? "Обновляем…" : `Всего: ${formatCount(total)}`}</span>}
      />

      {loading && entries.length === 0 ? (
        <LoadingTable rows={8} />
      ) : error && entries.length === 0 ? (
        <ErrorState message={error} onRetry={refresh} />
      ) : entries.length === 0 ? (
        <div style={{ marginTop: 18 }}>
          <EmptyState
            title="Событий пока нет"
            description="Здесь появятся входы, смены паролей и изменения пользователей."
          />
        </div>
      ) : (
        <>
          {error ? (
            <div className="ap-notice" data-tone="error" style={{ marginTop: 12 }} role="alert">
              <div className="ap-inline">
                <span style={{ flex: 1 }}>{error}</span>
                <Button size="sm" variant="ghost" onClick={refresh}>
                  Повторить
                </Button>
              </div>
            </div>
          ) : null}

          <div className="ap-table-wrap">
            <table className="ap-table">
              <thead>
                <tr>
                  <th>Время</th>
                  <th>Действие</th>
                  <th>Объект</th>
                  <th>Актор</th>
                  <th>IP</th>
                </tr>
              </thead>
              <tbody>
                {entries.map((entry) => (
                  <tr key={entry.id.toString()} style={{ cursor: "default" }}>
                    <td className="ap-nowrap ap-muted" data-label="Время">
                      {formatDateTime(entry.createdAt)}
                    </td>
                    <td data-label="Действие">
                      <div>{ACTION_LABELS[entry.action] ?? entry.action}</div>
                      {ACTION_LABELS[entry.action] ? (
                        <div className="ap-identity-sub ap-mono">{entry.action}</div>
                      ) : null}
                    </td>
                    <td data-label="Объект">
                      {entry.entity ? (
                        <>
                          <span>{ENTITY_LABELS[entry.entity] ?? entry.entity}</span>
                          {entry.entityId ? (
                            <span className="ap-mono ap-muted"> #{entry.entityId}</span>
                          ) : null}
                        </>
                      ) : (
                        <span className="ap-muted">—</span>
                      )}
                    </td>
                    <td className="ap-mono" data-label="Актор">
                      {entry.actorId === 0n ? "system" : `#${entry.actorId.toString()}`}
                    </td>
                    <td className="ap-mono ap-muted" data-label="IP" title={entry.userAgent || undefined}>
                      {entry.ip || "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <Pager
            offset={offset}
            limit={PAGE}
            total={total}
            busy={loading}
            onPrev={() => setOffset((value) => Math.max(0, value - PAGE))}
            onNext={() => setOffset((value) => value + PAGE)}
          />
        </>
      )}
    </div>
  );
}
