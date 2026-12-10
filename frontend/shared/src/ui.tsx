import {
  forwardRef,
  useEffect,
  useId,
  useRef,
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
} from "react";
import { createPortal } from "react-dom";
import { Code, ConnectError } from "@connectrpc/connect";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { CloseIcon, RefreshIcon, SearchIcon } from "./icons";

export function cx(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(" ");
}

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

export function Button({
  variant = "secondary",
  size,
  icon,
  children,
  className,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: ButtonVariant;
  size?: "sm";
  icon?: ReactNode;
}) {
  return (
    <button
      {...rest}
      className={cx("ap-btn", `ap-btn-${variant}`, size === "sm" && "ap-btn-sm", className)}
    >
      {icon}
      {children}
    </button>
  );
}

export function IconButton({
  label,
  children,
  className,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { label: string; children: ReactNode }) {
  return (
    <button {...rest} className={cx("ap-icon-btn", className)} aria-label={label} title={label}>
      {children}
    </button>
  );
}

export function SearchInput({
  value,
  onChange,
  placeholder,
  ariaLabel,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  ariaLabel: string;
}) {
  return (
    <label className="ap-search">
      <SearchIcon />
      <input
        type="search"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        aria-label={ariaLabel}
      />
    </label>
  );
}

export function Field({
  label,
  hint,
  htmlFor,
  children,
  className,
}: {
  label: string;
  hint?: string;
  htmlFor?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <div className={cx("ap-field", className)}>
      <label className="ap-label" htmlFor={htmlFor}>
        {label}
      </label>
      {children}
      {hint ? <span className="ap-hint">{hint}</span> : null}
    </div>
  );
}

export const TextInput = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(
  function TextInput(props, ref) {
    return <input {...props} ref={ref} className={cx("ap-input", props.className)} />;
  },
);

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select {...props} className={cx("ap-select", props.className)} />;
}

export function Pill({
  tone = "neutral",
  children,
}: {
  tone?: "neutral" | "positive" | "negative" | "warning" | "accent" | "ink";
  children: ReactNode;
}) {
  return (
    <span className="ap-pill" data-tone={tone}>
      {children}
    </span>
  );
}

export type NavItem = {
  id: string;
  label: string;
  icon: ReactNode;
  count?: number;
};

export function Shell({
  kind,
  nav,
  active,
  onNavigate,
  apiBaseUrl,
  children,
}: {
  kind: "auth" | "proxy";
  nav: NavItem[];
  active: string;
  onNavigate: (id: string) => void;
  apiBaseUrl: string;
  children: ReactNode;
}) {
  const host = safeHost(apiBaseUrl);
  const mark =
    kind === "auth" ? (
      <svg className="ap-mark" viewBox="0 0 28 28" fill="none" stroke="currentColor" strokeWidth={1.5} aria-hidden>
        <path d="M14 3.5 23 7v6.2c0 5.6-3.7 9.5-9 11.3-5.3-1.8-9-5.7-9-11.3V7z" />
        <circle cx="14" cy="12" r="2.4" />
        <path d="M14 14.4v4.2" />
      </svg>
    ) : (
      <svg className="ap-mark" viewBox="0 0 28 28" fill="none" stroke="currentColor" strokeWidth={1.5} aria-hidden>
        <circle cx="7" cy="8" r="2.6" />
        <circle cx="21" cy="20" r="2.6" />
        <path d="M9.6 8h5.2a4 4 0 0 1 4 4v1.2a4 4 0 0 0 4 4h-1.8" />
        <path d="m18.5 20-2-2M18.5 20l-2 2" />
      </svg>
    );

  return (
    <div className="ap-root">
      <div className="ap-shell">
        <aside className="ap-sidebar">
          <div className="ap-brand">
            {mark}
            <div className="ap-brand-text">
              <div className="ap-brand-name">auth-proxy</div>
              <div className="ap-brand-scope">{kind === "auth" ? "Пользователи и доступ" : "Маршруты"}</div>
            </div>
          </div>

          <nav className="ap-nav-group" aria-label="Разделы">
            <div className="ap-nav-label">Управление</div>
            <div className="ap-nav">
              {nav.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  className="ap-nav-item"
                  data-active={item.id === active}
                  aria-current={item.id === active ? "page" : undefined}
                  onClick={() => onNavigate(item.id)}
                >
                  {item.icon}
                  <span>{item.label}</span>
                  {typeof item.count === "number" ? (
                    <span className="ap-mono ap-muted" style={{ marginLeft: "auto" }}>
                      {formatCount(item.count)}
                    </span>
                  ) : null}
                </button>
              ))}
            </div>
          </nav>

          <div className="ap-sidebar-foot">
            <div className="ap-connection">
              <span className="ap-dot" />
              <span>Admin API</span>
            </div>
            <div className="ap-connection-host ap-mono" title={apiBaseUrl}>
              {host}
            </div>
          </div>
        </aside>

        <main className="ap-sheet">{children}</main>
      </div>
    </div>
  );
}

export function PageTitle({
  title,
  subtitle,
  actions,
}: {
  title: ReactNode;
  subtitle?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <div className="ap-title-row">
      <div>
        <h1 className="ap-title">{title}</h1>
        {subtitle ? <div className="ap-subtitle">{subtitle}</div> : null}
      </div>
      {actions ? <div className="ap-actions">{actions}</div> : null}
    </div>
  );
}

export function Toolbar({ left, right }: { left: ReactNode; right?: ReactNode }) {
  return (
    <div className="ap-toolbar">
      <div className="ap-toolbar-left">{left}</div>
      {right ? <div className="ap-toolbar-right">{right}</div> : null}
    </div>
  );
}

export function Pager({
  offset,
  limit,
  total,
  onPrev,
  onNext,
  busy,
}: {
  offset: number;
  limit: number;
  total: number;
  onPrev: () => void;
  onNext: () => void;
  busy?: boolean;
}) {
  const from = total === 0 ? 0 : offset + 1;
  const to = Math.min(offset + limit, total);
  return (
    <div className="ap-pager">
      <span>
        {formatCount(from)}–{formatCount(to)} из {formatCount(total)}
      </span>
      <div className="ap-pager-actions">
        <Button size="sm" onClick={onPrev} disabled={busy || offset <= 0}>
          Назад
        </Button>
        <Button size="sm" onClick={onNext} disabled={busy || offset + limit >= total}>
          Дальше
        </Button>
      </div>
    </div>
  );
}

export function Modal({
  title,
  subtitle,
  children,
  footer,
  onClose,
}: {
  title: ReactNode;
  subtitle?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  onClose: () => void;
}) {
  const titleID = useId();
  const panelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    panelRef.current?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  return createPortal(
    <div className="ap-root">
      <div
        className="ap-modal-backdrop"
        onMouseDown={(event) => {
          if (event.target === event.currentTarget) onClose();
        }}
      >
        <div className="ap-modal" role="dialog" aria-modal="true" aria-labelledby={titleID} ref={panelRef} tabIndex={-1}>
          <div className="ap-modal-head">
            <div className="ap-modal-title" id={titleID}>
              {title}
            </div>
            {subtitle ? <div className="ap-modal-sub">{subtitle}</div> : null}
          </div>
          <div className="ap-modal-body">{children}</div>
          {footer ? <div className="ap-modal-foot">{footer}</div> : null}
        </div>
      </div>
    </div>,
    document.body,
  );
}

export function Drawer({
  title,
  subtitle,
  children,
  footer,
  onClose,
}: {
  title: ReactNode;
  subtitle?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  onClose: () => void;
}) {
  const titleID = useId();

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  return createPortal(
    <div className="ap-root">
      <div
        className="ap-drawer-backdrop"
        onMouseDown={(event) => {
          if (event.target === event.currentTarget) onClose();
        }}
      >
        <section className="ap-drawer" role="dialog" aria-modal="true" aria-labelledby={titleID}>
          <div className="ap-drawer-head">
            <div>
              <div className="ap-drawer-title" id={titleID}>
                {title}
              </div>
              {subtitle ? <div className="ap-subtitle">{subtitle}</div> : null}
            </div>
            <IconButton label="Закрыть" onClick={onClose}>
              <CloseIcon />
            </IconButton>
          </div>
          <div className="ap-drawer-body">{children}</div>
          {footer ? <div className="ap-drawer-foot">{footer}</div> : null}
        </section>
      </div>
    </div>,
    document.body,
  );
}

export function ConfirmDialog({
  title,
  description,
  confirmLabel = "Удалить",
  onConfirm,
  onClose,
  busy,
  danger = true,
}: {
  title: string;
  description: ReactNode;
  confirmLabel?: string;
  onConfirm: () => void;
  onClose: () => void;
  busy?: boolean;
  danger?: boolean;
}) {
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button variant={danger ? "danger" : "primary"} onClick={onConfirm} disabled={busy}>
            {busy ? "Выполняем…" : confirmLabel}
          </Button>
        </>
      }
    >
      <div style={{ color: "var(--muted)", fontSize: 13 }}>{description}</div>
    </Modal>
  );
}

export function Toast({
  message,
  tone = "success",
  onDone,
}: {
  message: string;
  tone?: "success" | "error";
  onDone: () => void;
}) {
  useEffect(() => {
    const timer = window.setTimeout(onDone, 4500);
    return () => window.clearTimeout(timer);
  }, [onDone, message]);

  return createPortal(
    <div className="ap-root">
      <div className="ap-toast" data-tone={tone} role={tone === "error" ? "alert" : "status"}>
        {message}
      </div>
    </div>,
    document.body,
  );
}

export function AsidePanel({
  title,
  children,
  footer,
}: {
  title: string;
  children: ReactNode;
  footer?: ReactNode;
}) {
  return (
    <aside className="ap-aside">
      <div className="ap-aside-title">{title}</div>
      {children}
      {footer ? <div className="ap-aside-foot">{footer}</div> : null}
    </aside>
  );
}

export function AsideRow({
  rank,
  name,
  description,
}: {
  rank: string;
  name: string;
  description: string;
}) {
  return (
    <div className="ap-aside-row">
      <div className="ap-aside-rank">{rank}</div>
      <div>
        <div className="ap-aside-name">{name}</div>
        <div className="ap-aside-desc">{description}</div>
      </div>
    </div>
  );
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="ap-state">
      <div className="ap-state-title">{title}</div>
      {description ? <div>{description}</div> : null}
      {action ? <div className="ap-state-actions">{action}</div> : null}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="ap-state" role="alert">
      <div className="ap-state-title">Не удалось загрузить данные</div>
      <div>{message}</div>
      {onRetry ? (
        <div className="ap-state-actions">
          <Button size="sm" icon={<RefreshIcon />} onClick={onRetry}>
            Повторить
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export function LoadingTable({ rows = 6 }: { rows?: number }) {
  return (
    <div className="ap-loading" aria-label="Загрузка" aria-busy="true">
      {Array.from({ length: rows }, (_, index) => (
        <div className="ap-skeleton-row" key={index}>
          <div className="ap-skeleton" style={{ width: `${58 + (index % 3) * 9}%` }} />
          <div className="ap-skeleton" style={{ width: "62%" }} />
          <div className="ap-skeleton" style={{ width: "48%" }} />
        </div>
      ))}
    </div>
  );
}

export function formatCount(value: number | bigint): string {
  return new Intl.NumberFormat("ru-RU").format(typeof value === "bigint" ? Number(value) : value);
}

function timestampMillis(ts?: Timestamp): number | null {
  if (!ts) return null;
  const seconds = typeof ts.seconds === "bigint" ? Number(ts.seconds) : Number(ts.seconds ?? 0);
  if (!Number.isFinite(seconds) || seconds <= 0) return null;
  return seconds * 1000 + Math.floor((ts.nanos ?? 0) / 1_000_000);
}

export function formatDateTime(ts?: Timestamp): string {
  const ms = timestampMillis(ts);
  if (ms === null) return "—";
  return new Intl.DateTimeFormat("ru-RU", {
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(ms));
}

export function formatDate(ts?: Timestamp): string {
  const ms = timestampMillis(ts);
  if (ms === null) return "—";
  return new Intl.DateTimeFormat("ru-RU", { day: "2-digit", month: "short", year: "numeric" }).format(
    new Date(ms),
  );
}

export function roleLabel(role: string): string {
  switch (role) {
    case "user":
      return "Пользователь";
    case "admin":
      return "Администратор";
    case "superadmin":
      return "Супер-админ";
    default:
      return role || "—";
  }
}

export function roleTone(role: string): "neutral" | "accent" | "ink" {
  switch (role) {
    case "superadmin":
      return "ink";
    case "admin":
      return "accent";
    default:
      return "neutral";
  }
}

export function authMethodLabel(method: string): string {
  switch (method) {
    case "none":
      return "Без входа";
    case "session":
      return "Сессия";
    default:
      return method || "—";
  }
}

export function rolesLabel(roles: string[]): string {
  if (!roles.length) return "Любая роль";
  return roles.map(roleLabel).join(", ");
}

export function errorMessage(error: unknown): string {
  if (error instanceof ConnectError) {
    switch (error.code) {
      case Code.Unauthenticated:
        return "Сессия истекла или ещё не создана. Войдите через auth.";
      case Code.PermissionDenied:
        return "Недостаточно прав для этого действия.";
      case Code.NotFound:
        return "Запись не найдена.";
      case Code.AlreadyExists:
        return "Такая запись уже существует.";
      case Code.InvalidArgument:
        return error.rawMessage || "Проверьте заполненные поля.";
      case Code.FailedPrecondition:
        return error.rawMessage || "Действие сейчас невозможно.";
      case Code.Unavailable:
        return "Admin API недоступен.";
      default:
        return error.rawMessage || error.message;
    }
  }
  if (error instanceof DOMException && error.name === "AbortError") {
    return "Запрос отменён.";
  }
  if (error instanceof Error) return error.message;
  return "Неизвестная ошибка.";
}

export async function copyToClipboard(value: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(value);
    return true;
  } catch {
    return false;
  }
}

function safeHost(value: string): string {
  try {
    return new URL(value).host;
  } catch {
    return value;
  }
}
