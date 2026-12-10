import { useEffect, useState, type FormEvent } from "react";
import type { User } from "@contracts/auth/v1/auth_pb";
import {
  Button,
  ConfirmDialog,
  Drawer,
  Field,
  Pill,
  Select,
  TextInput,
  errorMessage,
  formatDate,
  formatDateTime,
  roleLabel,
  roleTone,
} from "@shared";
import type { AuthAdminClient } from "./api";

const ROLE_OPTIONS = [
  { value: "user", label: "Пользователь" },
  { value: "admin", label: "Администратор" },
  { value: "superadmin", label: "Супер-админ" },
];

type ConfirmAction = "delete" | "reset" | "revoke" | "toggle";

export function UserDrawer({
  client,
  user,
  onClose,
  onChanged,
  onDeleted,
  onSecret,
  onToast,
}: {
  client: AuthAdminClient;
  user: User;
  onClose: () => void;
  onChanged: (user: User) => void;
  onDeleted: () => void;
  onSecret: (login: string, password: string) => void;
  onToast: (message: string, tone?: "success" | "error") => void;
}) {
  const [email, setEmail] = useState(user.email);
  const [fullName, setFullName] = useState(user.fullName);
  const [role, setRole] = useState(user.role);
  const [saving, setSaving] = useState(false);
  const [action, setAction] = useState<ConfirmAction | null>(null);
  const [confirm, setConfirm] = useState<ConfirmAction | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setEmail(user.email);
    setFullName(user.fullName);
    setRole(user.role);
  }, [user]);

  const dirty = email !== user.email || fullName !== user.fullName || role !== user.role;
  const busy = saving || action !== null;

  async function save(event?: FormEvent<HTMLFormElement>) {
    event?.preventDefault();
    if (!dirty) return;
    setSaving(true);
    setError(null);
    try {
      const response = await client.updateUser({
        id: user.id,
        email: email.trim(),
        fullName: fullName.trim(),
        role,
      });
      if (response.user) {
        onChanged(response.user);
        onToast("Профиль обновлён");
      }
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setSaving(false);
    }
  }

  async function runConfirm() {
    if (!confirm) return;
    setAction(confirm);
    setError(null);
    try {
      switch (confirm) {
        case "delete": {
          await client.deleteUser({ id: user.id });
          onDeleted();
          onToast("Пользователь удалён");
          break;
        }
        case "reset": {
          const response = await client.resetUserPassword({ id: user.id, password: "" });
          if (response.user) onChanged(response.user);
          onSecret(user.login, response.initialPassword);
          onToast("Пароль сброшен, все сессии завершены");
          break;
        }
        case "revoke": {
          await client.revokeUserSessions({ id: user.id });
          onToast("Все сессии пользователя завершены");
          break;
        }
        case "toggle": {
          const response = await client.setUserDisabled({ id: user.id, disabled: !user.disabled });
          if (response.user) onChanged(response.user);
          onToast(response.user?.disabled ? "Пользователь отключён" : "Пользователь включён");
          break;
        }
      }
      setConfirm(null);
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setAction(null);
    }
  }

  const confirmCopy = confirm ? confirmDescription(confirm, user) : null;

  return (
    <>
      <Drawer
        title={user.login}
        subtitle={
          <span>
            #{user.id.toString()} · создан {formatDate(user.createdAt)}
          </span>
        }
        onClose={busy ? () => undefined : onClose}
        footer={
          <>
            <Button type="button" onClick={onClose} disabled={busy}>
              Закрыть
            </Button>
            <Button
              type="submit"
              form="user-form"
              variant="primary"
              disabled={!dirty || busy}
            >
              {saving ? "Сохраняем…" : "Сохранить"}
            </Button>
          </>
        }
      >
        <form id="user-form" onSubmit={save}>
          <div className="ap-stack">
            {error ? (
              <div className="ap-notice" data-tone="error" role="alert">
                {error}
              </div>
            ) : null}

            {user.disabled ? (
              <div className="ap-notice">Пользователь отключён и не может войти.</div>
            ) : null}
            <div className="ap-pill-row">
              <Pill tone={roleTone(user.role)}>{roleLabel(user.role)}</Pill>
              <Pill tone={user.disabled ? "negative" : "positive"}>
                {user.disabled ? "Отключён" : "Активен"}
              </Pill>
              <span className="ap-hint">ранг {user.roleRank}</span>
            </div>

            <dl className="ap-kv">
              <dt>Последний вход</dt>
              <dd>{formatDateTime(user.lastLoginAt)}</dd>
              <dt>Обновлён</dt>
              <dd>{formatDateTime(user.updatedAt)}</dd>
              <dt>Создан</dt>
              <dd>{formatDateTime(user.createdAt)}</dd>
            </dl>

            <div className="ap-divider" />

            <div className="ap-section-title">Профиль</div>
            <Field label="Email" htmlFor="user-email">
              <TextInput
                id="user-email"
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                autoComplete="off"
                disabled={busy}
              />
            </Field>
            <Field label="Полное имя" htmlFor="user-full-name">
              <TextInput
                id="user-full-name"
                value={fullName}
                onChange={(event) => setFullName(event.target.value)}
                autoComplete="off"
                disabled={busy}
              />
            </Field>

            <div className="ap-divider" />

            <div className="ap-section-title">Доступ</div>
            <Field
              label="Роль"
              htmlFor="user-role"
              hint={
                role !== user.role
                  ? "После сохранения все сессии пользователя будут завершены."
                  : "Одна роль на пользователя. Роль определяет доступ к маршрутам proxy."
              }
            >
              <Select
                id="user-role"
                value={role}
                onChange={(event) => setRole(event.target.value)}
                disabled={busy}
              >
                {ROLE_OPTIONS.map((option) => (
                  <option value={option.value} key={option.value}>
                    {option.label}
                  </option>
                ))}
              </Select>
            </Field>

            <div className="ap-divider" />

            <div className="ap-section-title">Сессии и пароль</div>
            <div className="ap-inline">
              <Button type="button" onClick={() => setConfirm("revoke")} disabled={busy}>
                Завершить все сессии
              </Button>
              <Button
                type="button"
                onClick={() => setConfirm("reset")}
                disabled={busy}
              >
                Сбросить пароль
              </Button>
            </div>
            <div className="ap-hint">
              Сброс пароля и смена роли завершают активные сессии. Новый пароль показывается один раз.
            </div>

            <div className="ap-danger-zone">
              <div className="ap-danger-title">Опасные действия</div>
              <div className="ap-inline">
                <Button
                  type="button"
                  variant={user.disabled ? "secondary" : "danger"}
                  onClick={() => setConfirm("toggle")}
                  disabled={busy}
                >
                  {user.disabled ? "Включить пользователя" : "Отключить пользователя"}
                </Button>
                <Button
                  type="button"
                  variant="danger"
                  onClick={() => setConfirm("delete")}
                  disabled={busy}
                >
                  Удалить
                </Button>
              </div>
            </div>
          </div>
        </form>
      </Drawer>

      {confirm && confirmCopy ? (
        <ConfirmDialog
          title={confirmCopy.title}
          description={confirmCopy.description}
          confirmLabel={confirmCopy.label}
          danger={
            confirm === "delete" ||
            confirm === "reset" ||
            (confirm === "toggle" && !user.disabled)
          }
          busy={action !== null}
          onClose={() => (action === null ? setConfirm(null) : undefined)}
          onConfirm={runConfirm}
        />
      ) : null}
    </>
  );
}

function confirmDescription(action: ConfirmAction, user: User) {
  switch (action) {
    case "delete":
      return {
        title: "Удалить пользователя?",
        description: (
          <>
            Пользователь <b>{user.login}</b> будет удалён без возможности восстановления. Все его
            сессии завершатся.
          </>
        ),
        label: "Удалить пользователя",
      };
    case "reset":
      return {
        title: "Сбросить пароль?",
        description: (
          <>
            Для <b>{user.login}</b> будет сгенерирован новый пароль. Все активные сессии завершатся.
          </>
        ),
        label: "Сбросить пароль",
      };
    case "revoke":
      return {
        title: "Завершить все сессии?",
        description: (
          <>
            Все активные сессии <b>{user.login}</b> будут удалены. Пользователю придётся войти снова.
          </>
        ),
        label: "Завершить сессии",
      };
    case "toggle":
      return user.disabled
        ? {
            title: "Включить пользователя?",
            description: (
              <>
                <b>{user.login}</b> снова сможет войти, если пароль действителен.
              </>
            ),
            label: "Включить",
          }
        : {
            title: "Отключить пользователя?",
            description: (
              <>
                <b>{user.login}</b> не сможет войти, а все его активные сессии завершатся.
              </>
            ),
            label: "Отключить",
          };
  }
}
