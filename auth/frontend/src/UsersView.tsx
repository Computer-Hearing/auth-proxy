import { useCallback, useEffect, useState } from "react";
import type { User } from "@contracts/auth/v1/auth_pb";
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
  errorMessage,
  formatCount,
  formatDateTime,
  roleLabel,
  roleTone,
} from "@shared";
import type { AuthAdminClient } from "./api";
import { CreateUserDialog } from "./CreateUserDialog";
import { SecretDialog } from "./SecretDialog";
import { UserDrawer } from "./UserDrawer";

const PAGE = 50;

export function UsersView({
  client,
  onToast,
}: {
  client: AuthAdminClient;
  onToast: (message: string, tone?: "success" | "error") => void;
}) {
  const [query, setQuery] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [offset, setOffset] = useState(0);
  const [users, setUsers] = useState<User[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [selectedID, setSelectedID] = useState<string | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [secret, setSecret] = useState<{ title: string; login: string; password: string } | null>(null);

  const selectedUser = selectedID ? users.find((user) => user.id.toString() === selectedID) ?? null : null;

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
      .listUsers(
        { query: debouncedQuery, limit: PAGE, offset },
        { signal: controller.signal },
      )
      .then((response) => {
        setUsers(response.users);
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
    if (selectedID && !loading && !users.some((user) => user.id.toString() === selectedID)) {
      setSelectedID(null);
    }
  }, [loading, selectedID, users]);

  const handleChanged = (updated: User) => {
    setUsers((current) => current.map((user) => (user.id === updated.id ? updated : user)));
  };

  const handleDeleted = () => {
    setSelectedID(null);
    refresh();
  };

  const handleCreated = (user: User, initialPassword: string) => {
    setCreateOpen(false);
    if (initialPassword) {
      setSecret({ title: "Пользователь создан", login: user.login, password: initialPassword });
    } else {
      onToast(`Пользователь ${user.login} создан`);
    }
    refresh();
  };

  return (
    <>
      <div className="ap-content">
        <PageTitle
          title="Пользователи"
          subtitle={`Всего: ${formatCount(total)} · роли, доступ и пароли`}
          actions={
            <Button variant="primary" icon={<PlusIcon />} onClick={() => setCreateOpen(true)}>
              Создать пользователя
            </Button>
          }
        />

        <Toolbar
          left={
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder="Логин, имя или email"
              ariaLabel="Поиск пользователей"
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

        {error && users.length > 0 ? (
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
            {loading && users.length === 0 ? (
              <LoadingTable />
            ) : error && users.length === 0 ? (
              <ErrorState message={error} onRetry={refresh} />
            ) : users.length === 0 ? (
              <EmptyState
                title={debouncedQuery ? "Ничего не найдено" : "Пользователей пока нет"}
                description={
                  debouncedQuery
                    ? "Попробуйте изменить запрос."
                    : "Создайте первого пользователя и назначьте ему роль."
                }
                action={
                  debouncedQuery ? (
                    <Button size="sm" onClick={() => setQuery("")}>
                      Сбросить поиск
                    </Button>
                  ) : (
                    <Button size="sm" variant="primary" icon={<PlusIcon />} onClick={() => setCreateOpen(true)}>
                      Создать пользователя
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
                        <th>Пользователь</th>
                        <th>Роль</th>
                        <th>Состояние</th>
                        <th>Последний вход</th>
                        <th className="num">ID</th>
                      </tr>
                    </thead>
                    <tbody>
                      {users.map((user) => (
                        <tr
                          key={user.id.toString()}
                          tabIndex={0}
                          onClick={() => setSelectedID(user.id.toString())}
                          onKeyDown={(event) => {
                            if (event.key === "Enter" || event.key === " ") {
                              event.preventDefault();
                              setSelectedID(user.id.toString());
                            }
                          }}
                        >
                          <td className="ap-identity" data-label="Пользователь">
                            <div className="ap-identity-main">{user.fullName || user.login}</div>
                            <div className="ap-identity-sub">
                              {user.login}
                              {user.email ? ` · ${user.email}` : ""}
                            </div>
                          </td>
                          <td data-label="Роль">
                            <Pill tone={roleTone(user.role)}>{roleLabel(user.role)}</Pill>
                          </td>
                          <td data-label="Состояние">
                            <UserState user={user} />
                          </td>
                          <td className="ap-muted" data-label="Последний вход">
                            {formatDateTime(user.lastLoginAt)}
                          </td>
                          <td className="num ap-mono ap-muted" data-label="ID">
                            #{user.id.toString()}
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
            title="Роли доступа"
            footer="Одна роль на пользователя. Смена роли, пароля или блокировка завершает все его сессии."
          >
            <AsideRow
              rank="30"
              name="Супер-админ"
              description="Управляет всеми пользователями и ролями."
            />
            <AsideRow
              rank="20"
              name="Администратор"
              description="Управляет только пользователями с ролью user."
            />
            <AsideRow
              rank="10"
              name="Пользователь"
              description="Доступ к маршрутам, где разрешена эта роль."
            />
          </AsidePanel>
        </div>
      </div>

      {selectedUser ? (
        <UserDrawer
          client={client}
          user={selectedUser}
          onClose={() => setSelectedID(null)}
          onChanged={handleChanged}
          onDeleted={handleDeleted}
          onSecret={(login, password) =>
            setSecret({ title: "Пароль сброшен", login, password })
          }
          onToast={onToast}
        />
      ) : null}

      {createOpen ? (
        <CreateUserDialog
          client={client}
          onClose={() => setCreateOpen(false)}
          onCreated={handleCreated}
        />
      ) : null}

      {secret ? (
        <SecretDialog
          title={secret.title}
          login={secret.login}
          password={secret.password}
          onClose={() => setSecret(null)}
        />
      ) : null}
    </>
  );
}

function UserState({ user }: { user: User }) {
  if (user.disabled) return <Pill tone="negative">Отключён</Pill>;
  return <Pill tone="positive">Активен</Pill>;
}
