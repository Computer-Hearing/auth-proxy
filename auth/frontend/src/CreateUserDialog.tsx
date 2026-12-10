import { useState, type FormEvent } from "react";
import type { User } from "@contracts/auth/v1/auth_pb";
import { Button, Field, Modal, Select, TextInput, errorMessage } from "@shared";
import type { AuthAdminClient } from "./api";

const ROLE_OPTIONS = [
  { value: "user", label: "Пользователь" },
  { value: "admin", label: "Администратор" },
  { value: "superadmin", label: "Супер-админ" },
];

export function CreateUserDialog({
  client,
  onClose,
  onCreated,
}: {
  client: AuthAdminClient;
  onClose: () => void;
  onCreated: (user: User, initialPassword: string) => void;
}) {
  const [login, setLogin] = useState("");
  const [email, setEmail] = useState("");
  const [fullName, setFullName] = useState("");
  const [role, setRole] = useState("user");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!login.trim()) {
      setError("Укажите логин.");
      return;
    }
    if (password && password.length < 12) {
      setError("Пароль должен быть не короче 12 символов.");
      return;
    }

    setBusy(true);
    setError(null);
    try {
      const response = await client.createUser({
        login: login.trim(),
        email: email.trim(),
        fullName: fullName.trim(),
        role,
        password,
      });
      if (!response.user) {
        setError("Auth не вернул созданного пользователя.");
        return;
      }
      onCreated(response.user, response.initialPassword);
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal
      title="Новый пользователь"
      subtitle="Пароль можно задать вручную или сгенерировать автоматически."
      onClose={busy ? () => undefined : onClose}
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="create-user-form" variant="primary" disabled={busy}>
            {busy ? "Создаём…" : "Создать"}
          </Button>
        </>
      }
    >
      <form id="create-user-form" onSubmit={submit}>
        <div className="ap-stack">
          {error ? (
            <div className="ap-notice" data-tone="error" role="alert">
              {error}
            </div>
          ) : null}

          <div className="ap-form-grid">
            <Field label="Логин" htmlFor="create-login" hint="3–64 символа: буквы, цифры, точка, _ или -">
              <TextInput
                id="create-login"
                value={login}
                onChange={(event) => setLogin(event.target.value)}
                autoComplete="off"
                autoFocus
                required
              />
            </Field>
            <Field label="Роль" htmlFor="create-role">
              <Select id="create-role" value={role} onChange={(event) => setRole(event.target.value)}>
                {ROLE_OPTIONS.map((option) => (
                  <option value={option.value} key={option.value}>
                    {option.label}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Email" htmlFor="create-email">
              <TextInput
                id="create-email"
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                autoComplete="off"
              />
            </Field>
            <Field label="Полное имя" htmlFor="create-full-name">
              <TextInput
                id="create-full-name"
                value={fullName}
                onChange={(event) => setFullName(event.target.value)}
                autoComplete="off"
              />
            </Field>
            <Field
              label="Пароль"
              htmlFor="create-password"
              hint="Оставьте пустым — сгенерируем 24-символьный пароль и покажем один раз."
              className="ap-span-2"
            >
              <TextInput
                id="create-password"
                type="text"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
                placeholder="Необязательно"
              />
            </Field>
          </div>

          <div className="ap-hint">
            Передайте пароль пользователю по защищённому каналу. Сменить его можно только сбросом в админ-панели.
          </div>
        </div>
      </form>
    </Modal>
  );
}
