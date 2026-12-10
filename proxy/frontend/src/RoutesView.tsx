import { useCallback, useEffect, useState } from "react";
import type { Route } from "@contracts/proxy/v1/proxy_pb";
import {
  AsidePanel,
  AsideRow,
  Button,
  EmptyState,
  ErrorState,
  LoadingTable,
  PageTitle,
  Pager,
  Pill,
  PlusIcon,
  RefreshIcon,
  SearchInput,
  Toolbar,
  authMethodLabel,
  errorMessage,
  formatCount,
  rolesLabel,
} from "@shared";

import type { ProxyAdminClient } from "./api";
import { CreateRouteDialog } from "./CreateRouteDialog";
import { RouteDrawer } from "./RouteDrawer";

const PAGE = 50;

export function RoutesView({
  client,
  onToast,
}: {
  client: ProxyAdminClient;
  onToast: (message: string, tone?: "success" | "error") => void;
}) {
  const [query, setQuery] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [offset, setOffset] = useState(0);
  const [routes, setRoutes] = useState<Route[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [selectedID, setSelectedID] = useState<string | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  const selectedRoute = selectedID ? routes.find((route) => route.id.toString() === selectedID) ?? null : null;

  const refresh = useCallback(() => setRefreshKey((value) => value + 1), []);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedQuery(query.trim());
      setOffset(0);
    }, 250);
    return () => window.clearTimeout(timer);
  }, [query]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    client
      .listRoutes(
        { query: debouncedQuery, limit: PAGE, offset },
        { signal: controller.signal },
      )
      .then((response) => {
        setRoutes(response.routes);
        setTotal(Number(response.total));
      })
      .catch((cause) => {
        if (!controller.signal.aborted) setError(errorMessage(cause));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [client, debouncedQuery, offset, refreshKey]);

  useEffect(() => {
    if (selectedID && !loading && !routes.some((route) => route.id.toString() === selectedID)) {
      setSelectedID(null);
    }
  }, [loading, routes, selectedID]);

  const handleChanged = (updated: Route) => {
    setRoutes((current) => current.map((route) => (route.id === updated.id ? updated : route)));
  };

  const handleDeleted = () => {
    setSelectedID(null);
    refresh();
  };

  const handleCreated = (route: Route) => {
    setCreateOpen(false);
    onToast(`Маршрут ${route.host || "*"}${route.prefix} создан`);
    refresh();
  };

  return (
    <>
      <div className="ap-content">
        <PageTitle
          title="Маршруты"
          subtitle={`Всего: ${formatCount(total)} · host, prefix и правила доступа`}
          actions={
            <Button variant="primary" icon={<PlusIcon />} onClick={() => setCreateOpen(true)}>
              Добавить маршрут
            </Button>
          }
        />

        <Toolbar
          left={
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder="Host, prefix или target"
              ariaLabel="Поиск маршрутов"
            />
          }
          right={
            <>
              {loading ? <span>Обновляем…</span> : null}
              <Button size="sm" icon={<RefreshIcon />} onClick={refresh} disabled={loading}>
                Обновить
              </Button>
            </>
          }
        />

        {error && routes.length > 0 ? (
          <div className="ap-notice" data-tone="error" style={{ marginTop: 12 }} role="alert">
            <div className="ap-inline">
              <span style={{ flex: 1 }}>{error}</span>
              <Button size="sm" variant="ghost" onClick={refresh}>
                Повторить
              </Button>
            </div>
          </div>
        ) : null}

        <div className="ap-work">
          <div>
            {loading && routes.length === 0 ? (
              <LoadingTable />
            ) : error && routes.length === 0 ? (
              <ErrorState message={error} onRetry={refresh} />
            ) : routes.length === 0 ? (
              <EmptyState
                title={debouncedQuery ? "Ничего не найдено" : "Маршрутов пока нет"}
                description={
                  debouncedQuery
                    ? "Попробуйте изменить запрос."
                    : "Добавьте первый маршрут, чтобы proxy начал проксировать трафик."
                }
                action={
                  debouncedQuery ? (
                    <Button size="sm" onClick={() => setQuery("")}>
                      Сбросить поиск
                    </Button>
                  ) : (
                    <Button size="sm" variant="primary" icon={<PlusIcon />} onClick={() => setCreateOpen(true)}>
                      Добавить маршрут
                    </Button>
                  )
                }
              />
            ) : (
              <>
                <div className="ap-table-wrap">
                  <table className="ap-table">
                    <thead>
                      <tr>
                        <th>Маршрут</th>
                        <th>Куда</th>
                        <th>Доступ</th>
                        <th className="num">Приоритет</th>
                        <th>Состояние</th>
                      </tr>
                    </thead>
                    <tbody>
                      {routes.map((route) => (
                        <tr
                          key={route.id.toString()}
                          tabIndex={0}
                          onClick={() => setSelectedID(route.id.toString())}
                          onKeyDown={(event) => {
                            if (event.key === "Enter" || event.key === " ") {
                              event.preventDefault();
                              setSelectedID(route.id.toString());
                            }
                          }}
                        >
                          <td className="ap-identity" data-label="Маршрут">
                            <div className="ap-identity-main ap-mono">{route.host || "*"}</div>
                            <div className="ap-identity-sub ap-mono">{route.prefix}</div>
                          </td>
                          <td data-label="Куда">
                            <div className="ap-inline" style={{ gap: 6 }}>
                              {route.redirect ? <Pill tone="neutral">302</Pill> : null}
                              <span className="ap-mono" style={{ overflowWrap: "anywhere" }}>
                                {route.target || "—"}
                              </span>
                            </div>
                            {route.stripFirstPrefix ? (
                              <div className="ap-identity-sub">без первого сегмента пути</div>
                            ) : null}
                          </td>
                          <td data-label="Доступ">
                            <Pill tone={route.authMethod === "none" ? "neutral" : "accent"}>
                              {authMethodLabel(route.authMethod)}
                            </Pill>
                            <div className="ap-identity-sub">
                              {route.authMethod === "none" ? "—" : rolesLabel(route.requiredRoles)}
                            </div>
                          </td>
                          <td className="num ap-num" data-label="Приоритет">
                            {route.priority}
                          </td>
                          <td data-label="Состояние">
                            <Pill tone={route.enabled ? "positive" : "neutral"}>
                              {route.enabled ? "Включён" : "Выключен"}
                            </Pill>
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

          <AsidePanel
            title="Как выбирается маршрут"
            footer="X-Auth-User-* добавляются только для session. Публичный маршрут получает запрос без доверенных заголовков."
          >
            <AsideRow rank="1" name="Приоритет" description="Большее значение проверяется раньше." />
            <AsideRow rank="2" name="Host" description="Точный host важнее wildcard, wildcard важнее любого." />
            <AsideRow rank="3" name="Prefix" description="Самый длинный литеральный префикс выигрывает." />
            <AsideRow rank="4" name="Порядок" description="При равенстве решает порядок в таблице." />
          </AsidePanel>
        </div>

        <SystemRoutesPanel />
      </div>

      {selectedRoute ? (
        <RouteDrawer
          client={client}
          route={selectedRoute}
          onClose={() => setSelectedID(null)}
          onChanged={handleChanged}
          onDeleted={handleDeleted}
          onToast={onToast}
        />
      ) : null}

      {createOpen ? (
        <CreateRouteDialog
          client={client}
          onClose={() => setCreateOpen(false)}
          onCreated={handleCreated}
        />
      ) : null}
    </>
  );
}

function SystemRoutesPanel() {
  return (
    <section className="ap-system">
      <div className="ap-system-head">
        <div>
          <div className="ap-system-title">Системные маршруты</div>
          <div className="ap-hint">
            Admin API обрабатывается proxy до таблицы маршрутов и не хранится в proxy_routes.
          </div>
        </div>
        <Pill tone="neutral">только admin host</Pill>
      </div>
      <div className="ap-system-grid">
        <div className="ap-system-row">
          <span className="ap-mono">/auth.v1.AdminService/*</span>
          <span className="ap-system-value">auth admin</span>
        </div>
        <div className="ap-system-row">
          <span className="ap-mono">/proxy.v1.AdminService/*</span>
          <span className="ap-system-value">proxy admin</span>
        </div>
        <div className="ap-system-row">
          <span className="ap-mono">OPTIONS *</span>
          <span className="ap-system-value">CORS preflight без forward_auth</span>
        </div>
        <div className="ap-system-row">
          <span className="ap-mono">другие пути</span>
          <span className="ap-system-value">404, без fallback в proxy_routes</span>
        </div>
      </div>
    </section>
  );
}
