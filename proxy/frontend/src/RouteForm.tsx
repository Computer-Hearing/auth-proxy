import type { Route } from "@contracts/proxy/v1/proxy_pb";
import { Field, Select, TextInput } from "@shared";

export type RouteFormValues = {
  host: string;
  prefix: string;
  target: string;
  redirect: boolean;
  stripFirstPrefix: boolean;
  authMethod: string;
  requiredRoles: string[];
  enabled: boolean;
  priority: number;
};

const ROLE_OPTIONS = [
  { value: "user", label: "Пользователь" },
  { value: "admin", label: "Администратор" },
  { value: "superadmin", label: "Супер-админ" },
];

export function emptyRouteForm(): RouteFormValues {
  return {
    host: "",
    prefix: "/",
    target: "",
    redirect: false,
    stripFirstPrefix: false,
    authMethod: "session",
    requiredRoles: [],
    enabled: true,
    priority: 0,
  };
}

export function routeToForm(route: Route): RouteFormValues {
  return {
    host: route.host,
    prefix: route.prefix,
    target: route.target,
    redirect: route.redirect,
    stripFirstPrefix: route.stripFirstPrefix,
    authMethod: route.authMethod || "session",
    requiredRoles: [...route.requiredRoles],
    enabled: route.enabled,
    priority: route.priority,
  };
}

export function RouteFormFields({
  idPrefix,
  values,
  onChange,
  disabled,
}: {
  idPrefix: string;
  values: RouteFormValues;
  onChange: (values: RouteFormValues) => void;
  disabled?: boolean;
}) {
  function patch<K extends keyof RouteFormValues>(key: K, value: RouteFormValues[K]) {
    onChange({ ...values, [key]: value });
  }

  function toggleRole(role: string) {
    patch(
      "requiredRoles",
      values.requiredRoles.includes(role)
        ? values.requiredRoles.filter((value) => value !== role)
        : [...values.requiredRoles, role],
    );
  }

  function setAuthMethod(value: string) {
    onChange({ ...values, authMethod: value, requiredRoles: value === "none" ? [] : values.requiredRoles });
  }

  return (
    <div className="ap-stack">
      <div className="ap-form-grid">
        <Field
          label="Host"
          htmlFor={`${idPrefix}-host`}
          hint="Пусто — любой host. Поддерживается *.example.com."
        >
          <TextInput
            id={`${idPrefix}-host`}
            value={values.host}
            onChange={(event) => patch("host", event.target.value)}
            placeholder="app.computer-hearing.ru"
            autoComplete="off"
            disabled={disabled}
          />
        </Field>
        <Field
          label="Prefix"
          htmlFor={`${idPrefix}-prefix`}
          hint="Начинается с /. Поддерживаются * и **."
        >
          <TextInput
            id={`${idPrefix}-prefix`}
            value={values.prefix}
            onChange={(event) => patch("prefix", event.target.value)}
            placeholder="/api"
            autoComplete="off"
            disabled={disabled}
            required
          />
        </Field>
        <Field
          label="Target"
          htmlFor={`${idPrefix}-target`}
          hint="Абсолютный http(s) URL без userinfo."
          className="ap-span-2"
        >
          <TextInput
            id={`${idPrefix}-target`}
            value={values.target}
            onChange={(event) => patch("target", event.target.value)}
            placeholder="http://service:8080"
            autoComplete="off"
            disabled={disabled}
            required
          />
        </Field>
      </div>

      <div className="ap-form-grid">
        <Field
          label="Проверка доступа"
          htmlFor={`${idPrefix}-auth-method`}
          hint={
            values.authMethod === "none"
              ? "Маршрут публичный: proxy не проверяет сессию."
              : "Proxy требует сессию; роли ниже ограничивают доступ."
          }
        >
          <Select
            id={`${idPrefix}-auth-method`}
            value={values.authMethod}
            onChange={(event) => setAuthMethod(event.target.value)}
            disabled={disabled}
          >
            <option value="session">Сессия</option>
            <option value="none">Без входа</option>
          </Select>
        </Field>
        <Field label="Приоритет" htmlFor={`${idPrefix}-priority`} hint="Больше — раньше в таблице.">
          <TextInput
            id={`${idPrefix}-priority`}
            type="number"
            value={Number.isFinite(values.priority) ? values.priority : 0}
            onChange={(event) => patch("priority", Number(event.target.value) || 0)}
            disabled={disabled}
            min={-100000}
            max={100000}
          />
        </Field>
      </div>

      <Field
        label="Роли"
        hint={
          values.authMethod === "none"
            ? "Для публичного маршрута роли не применяются."
            : values.requiredRoles.length === 0
              ? "Любая роль, прошедшая аутентификацию."
              : "Доступ только для выбранных ролей."
        }
      >
        <div className="ap-check-row">
          {ROLE_OPTIONS.map((role) => (
            <label className="ap-check" key={role.value}>
              <input
                type="checkbox"
                checked={values.requiredRoles.includes(role.value)}
                onChange={() => toggleRole(role.value)}
                disabled={disabled || values.authMethod === "none"}
              />
              {role.label}
            </label>
          ))}
        </div>
      </Field>

      <div className="ap-check-row">
        <label className="ap-switch">
          <input
            type="checkbox"
            checked={values.enabled}
            onChange={(event) => patch("enabled", event.target.checked)}
            disabled={disabled}
          />
          Маршрут включён
        </label>
        <label className="ap-switch">
          <input
            type="checkbox"
            checked={values.redirect}
            onChange={(event) => patch("redirect", event.target.checked)}
            disabled={disabled}
          />
          Редирект на target
        </label>
        <label className="ap-switch">
          <input
            type="checkbox"
            checked={values.stripFirstPrefix}
            onChange={(event) => patch("stripFirstPrefix", event.target.checked)}
            disabled={disabled}
          />
          Убрать первый сегмент пути
        </label>
      </div>

      <div className="ap-hint">
        {values.redirect
          ? "Proxy ответит 302 на target с сохранением пути, вместо обратного проксирования."
          : "Proxy передаст запрос в target и добавит доверенные X-Auth-User-* только для session."}
      </div>
    </div>
  );
}
