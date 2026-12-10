import { useState, type FormEvent } from "react";
import type { Route } from "@contracts/proxy/v1/proxy_pb";
import { Button, Modal, errorMessage } from "@shared";
import type { ProxyAdminClient } from "./api";
import { emptyRouteForm, RouteFormFields, type RouteFormValues } from "./RouteForm";

export function CreateRouteDialog({
  client,
  onClose,
  onCreated,
}: {
  client: ProxyAdminClient;
  onClose: () => void;
  onCreated: (route: Route) => void;
}) {
  const [values, setValues] = useState<RouteFormValues>(emptyRouteForm);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const response = await client.createRoute({
        host: values.host.trim(),
        prefix: values.prefix.trim(),
        target: values.target.trim(),
        redirect: values.redirect,
        stripFirstPrefix: values.stripFirstPrefix,
        authMethod: values.authMethod,
        requiredRoles: values.authMethod === "none" ? [] : values.requiredRoles,
        enabled: values.enabled,
        priority: values.priority,
      });
      if (!response.route) {
        setError("Proxy не вернул созданный маршрут.");
        return;
      }
      onCreated(response.route);
    } catch (cause) {
      setError(errorMessage(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal
      title="Новый маршрут"
      subtitle="Сначала проверяются приоритет, host и самый длинный prefix."
      onClose={busy ? () => undefined : onClose}
      footer={
        <>
          <Button type="button" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="create-route-form" variant="primary" disabled={busy}>
            {busy ? "Создаём…" : "Создать маршрут"}
          </Button>
        </>
      }
    >
      <form id="create-route-form" onSubmit={submit}>
        {error ? (
          <div className="ap-notice" data-tone="error" role="alert" style={{ marginBottom: 16 }}>
            {error}
          </div>
        ) : null}
        <RouteFormFields idPrefix="create-route" values={values} onChange={setValues} disabled={busy} />
      </form>
    </Modal>
  );
}
