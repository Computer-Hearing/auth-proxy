import { useEffect, useState, type FormEvent } from "react";
import type { Route } from "@contracts/proxy/v1/proxy_pb";
import {
  Button,
  ConfirmDialog,
  Drawer,
  Pill,
  authMethodLabel,
  errorMessage,
  formatDateTime,
  rolesLabel,
} from "@shared";
import type { ProxyAdminClient } from "./api";
import { RouteFormFields, routeToForm, type RouteFormValues } from "./RouteForm";

export function RouteDrawer({
  client,
  route,
  onClose,
  onChanged,
  onDeleted,
  onToast,
}: {
  client: ProxyAdminClient;
  route: Route;
  onClose: () => void;
  onChanged: (route: Route) => void;
  onDeleted: () => void;
  onToast: (message: string, tone?: "success" | "error") => void;
}) {
  const [values, setValues] = useState<RouteFormValues>(() => routeToForm(route));
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setValues(routeToForm(route));
  }, [route]);

  const dirty = hasChanges(values, routeToForm(route));
  const busy = saving || deleting;

  async function save(event?: FormEvent<HTMLFormElement>) {
    event?.preventDefault();
    if (!dirty) return;
    setSaving(true);
    setError(null);
    try {
      const response = await client.updateRoute({
        id: route.id,
        host: values.host.trim(),
        prefix: values.prefix.trim(),
        target: values.target.trim(),
        redirect: values.redirect,
        stripFirstPrefix: values.stripFirstPrefix,
        authMethod: values.authMethod,
        requiredRoles: values.authMethod === "none" ? [] : values.requiredRoles,
        enabled: values.enabled,
        priority: values.priority,
        replaceRequiredRoles: true,
      });
      if (response.route) {
        onChanged(response.route);
        onToast("Маршрут обновлён");
      }
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setSaving(false);
    }
  }

  async function remove() {
    setDeleting(true);
    setError(null);
    try {
      await client.deleteRoute({ id: route.id });
      setConfirmDelete(false);
      onDeleted();
      onToast("Маршрут удалён");
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setDeleting(false);
    }
  }

  const routeName = `${route.host || "*"}${route.prefix}`;

  return (
    <>
      <Drawer
        title={<span className="ap-mono">{route.host || "любой host"}</span>}
        subtitle={
          <span className="ap-mono">
            {route.prefix} · #{route.id.toString()}
          </span>
        }
        onClose={busy ? () => undefined : onClose}
        footer={
          <>
            <Button type="button" onClick={onClose} disabled={busy}>
              Закрыть
            </Button>
            <Button type="submit" form="route-form" variant="primary" disabled={!dirty || busy}>
              {saving ? "Сохраняем…" : "Сохранить"}
            </Button>
          </>
        }
      >
        <form id="route-form" onSubmit={save}>
          <div className="ap-stack">
            {error ? (
              <div className="ap-notice" data-tone="error" role="alert">
                {error}
              </div>
            ) : null}

            {!route.enabled ? (
              <div className="ap-notice">Маршрут выключен и не участвует в обработке запросов.</div>
            ) : null}

            <div className="ap-pill-row">
              <Pill tone={route.enabled ? "positive" : "neutral"}>
                {route.enabled ? "Включён" : "Выключен"}
              </Pill>
              <Pill tone={route.authMethod === "none" ? "neutral" : "accent"}>
                {authMethodLabel(route.authMethod)}
              </Pill>
              <Pill tone="neutral">приоритет {route.priority}</Pill>
              {route.redirect ? <Pill tone="neutral">302</Pill> : null}
            </div>

            <dl className="ap-kv">
              <dt>Доступ</dt>
              <dd>{route.authMethod === "none" ? "Публичный" : rolesLabel(route.requiredRoles)}</dd>
              <dt>Создан</dt>
              <dd>{formatDateTime(route.createdAt)}</dd>
              <dt>Обновлён</dt>
              <dd>{formatDateTime(route.updatedAt)}</dd>
            </dl>

            <div className="ap-divider" />

            <RouteFormFields
              idPrefix="edit-route"
              values={values}
              onChange={setValues}
              disabled={busy}
            />

            <div className="ap-danger-zone">
              <div className="ap-danger-title">Опасные действия</div>
              <Button type="button" variant="danger" onClick={() => setConfirmDelete(true)} disabled={busy}>
                Удалить маршрут
              </Button>
            </div>
          </div>
        </form>
      </Drawer>

      {confirmDelete ? (
        <ConfirmDialog
          title="Удалить маршрут?"
          description={
            <>
              Маршрут <b className="ap-mono">{routeName}</b> будет удалён. Запросы перестанут попадать в{" "}
              <span className="ap-mono">{route.target}</span>.
            </>
          }
          confirmLabel="Удалить маршрут"
          busy={deleting}
          onClose={() => (deleting ? undefined : setConfirmDelete(false))}
          onConfirm={remove}
        />
      ) : null}
    </>
  );
}

function hasChanges(left: RouteFormValues, right: RouteFormValues): boolean {
  return (
    left.host !== right.host ||
    left.prefix !== right.prefix ||
    left.target !== right.target ||
    left.redirect !== right.redirect ||
    left.stripFirstPrefix !== right.stripFirstPrefix ||
    left.authMethod !== right.authMethod ||
    left.requiredRoles.join("\u0000") !== right.requiredRoles.join("\u0000") ||
    left.enabled !== right.enabled ||
    left.priority !== right.priority
  );
}
