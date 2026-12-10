import { useState, type FormEvent } from "react";
import { AuthLoginError, login, type AuthLoginResult } from "./http";

type LoginAppProps = {
  authBaseUrl: string;
  next?: string;
  onSuccess?: (result: AuthLoginResult) => void;
};

export function LoginApp({ authBaseUrl, next = "", onSuccess }: LoginAppProps) {
  const [loginValue, setLoginValue] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;

    setError(null);
    setBusy(true);
    try {
      const result = await login(authBaseUrl, {
        login: loginValue,
        password,
        next,
      });
      if (onSuccess) {
        setBusy(false);
        onSuccess(result);
      } else {
        window.location.assign(result.redirect_to || "/");
      }
    } catch (err) {
      setError(loginErrorMessage(err));
      setBusy(false);
    }
  }

  return (
    <div className="al-root">
      <section className="al-card" aria-labelledby="al-title">
        <div className="al-mark" aria-hidden="true">
          A
        </div>
        <p className="al-eyebrow">Единый вход</p>
        <h1 className="al-title" id="al-title">
          Вход в аккаунт
        </h1>
        <p className="al-subtitle">
          Используйте учётную запись, выданную администратором.
        </p>

        <form className="al-form" onSubmit={handleSubmit} noValidate>
          {error ? (
            <div className="al-notice" role="alert">
              {error}
            </div>
          ) : null}

          <div className="al-field">
            <label className="al-label" htmlFor="al-login">
              Логин
            </label>
            <input
              className="al-input"
              id="al-login"
              name="login"
              type="text"
              autoComplete="username"
              autoCapitalize="none"
              spellCheck={false}
              autoFocus
              disabled={busy}
              value={loginValue}
              onChange={(event) => setLoginValue(event.target.value)}
            />
          </div>

          <div className="al-field">
            <label className="al-label" htmlFor="al-password">
              Пароль
            </label>
            <input
              className="al-input"
              id="al-password"
              name="password"
              type="password"
              autoComplete="current-password"
              disabled={busy}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </div>

          <button className="al-submit" type="submit" disabled={busy}>
            {busy ? "Проверяем…" : "Войти"}
          </button>
        </form>

        <p className="al-footnote">
          Пароль изменяет администратор через админ-панель.
        </p>
      </section>
    </div>
  );
}

function loginErrorMessage(error: unknown): string {
  if (error instanceof AuthLoginError) {
    switch (error.code) {
      case "invalid_credentials":
        return "Неверный логин или пароль.";
      case "rate_limited":
        return "Слишком много попыток входа. Попробуйте позже.";
      case "forbidden":
        return "Вход с этого домена запрещён.";
      case "unavailable":
        return "Сервис входа временно недоступен.";
      case "invalid_request":
      case "unsupported_media_type":
        return "Проверьте логин и пароль.";
      default:
        return "Не удалось войти. Попробуйте ещё раз.";
    }
  }
  if (error instanceof TypeError) {
    return "Нет связи с сервисом входа.";
  }
  return "Не удалось войти. Попробуйте ещё раз.";
}
