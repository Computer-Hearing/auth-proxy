export const stylesID = "auth-proxy-admin-styles";
export const fontsID = "auth-proxy-admin-fonts";

export function ensureFonts(): void {
  if (typeof document === "undefined" || document.getElementById(fontsID)) return;
  const preconnect = document.createElement("link");
  preconnect.rel = "preconnect";
  preconnect.href = "https://fonts.googleapis.com";
  const preconnectStatic = document.createElement("link");
  preconnectStatic.rel = "preconnect";
  preconnectStatic.href = "https://fonts.gstatic.com";
  preconnectStatic.crossOrigin = "anonymous";
  const link = document.createElement("link");
  link.id = fontsID;
  link.rel = "stylesheet";
  link.href =
    "https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500&display=swap";
  document.head.append(preconnect, preconnectStatic, link);
}

export function ensureStyles(): void {
  ensureFonts();
  if (typeof document === "undefined" || document.getElementById(stylesID)) return;
  const style = document.createElement("style");
  style.id = stylesID;
  style.textContent = css;
  document.head.append(style);
}

const css = `
.ap-root {
  --ground: #f6f8f9;
  --surface: #ffffff;
  --raised: #f4f6f8;
  --active: #ebedee;
  --border: #e8eaec;
  --rule: #f0f1f2;
  --control: #cdced1;
  --text: #131416;
  --muted: #5d5f60;
  --accent: #1b6c80;
  --accent-soft: #e7f0f2;
  --positive: #1e7b4f;
  --negative: #c4242a;
  --warning: #92400e;
  --primary: #1d1f20;
  --pill-positive-bg: #dcfae5;
  --pill-positive-ink: #04250e;
  --pill-negative-bg: #ffedea;
  --pill-negative-ink: #831c1e;
  --pill-warning-bg: #fffbeb;
  --pill-warning-ink: #92400e;
  --pill-neutral-bg: #ebedee;
  --pill-neutral-ink: #353736;
  --radius-card: 8px;
  --radius-control: 6px;
  --radius-sheet: 16px;
  --row-height: 48px;
  --sidebar-width: 228px;
  --gap: 24px;
  --pad: 24px;
  --control-height: 32px;
  --fs-title: 22px;
  --fs-section: 16px;
  --fs-body: 14px;
  --fs-small: 12px;
  min-height: 640px;
  color: var(--text);
  background: var(--ground);
  font-family: "IBM Plex Sans", Inter, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  font-size: var(--fs-body);
  line-height: 1.45;
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
}
.ap-root *, .ap-root *::before, .ap-root *::after { box-sizing: border-box; }
.ap-root button, .ap-root input, .ap-root select, .ap-root textarea { font: inherit; }
.ap-root :where(button) { color: inherit; }
.ap-root h1, .ap-root h2, .ap-root h3, .ap-root p { margin: 0; }
.ap-root a { color: var(--accent); text-decoration: none; }
.ap-root a:hover { text-decoration: underline; }

.ap-shell {
  display: grid;
  grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  min-height: 640px;
  background: var(--ground);
}
.ap-sidebar {
  min-width: 0;
  min-height: 0;
  padding: 18px 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 26px;
}
.ap-brand { display: flex; align-items: center; gap: 10px; padding: 4px 10px; min-width: 0; }
.ap-mark { width: 28px; height: 28px; color: var(--accent); flex: none; }
.ap-brand-text { min-width: 0; }
.ap-brand-name { font-size: 14px; font-weight: 600; letter-spacing: -0.01em; white-space: nowrap; }
.ap-brand-scope { font-size: 12px; color: var(--muted); white-space: nowrap; }
.ap-nav-group { min-width: 0; }
.ap-nav-label { padding: 0 10px; margin-bottom: 7px; color: var(--muted); font-size: 12px; }
.ap-nav { display: flex; flex-direction: column; gap: 2px; }
.ap-nav-item {
  width: 100%;
  height: 34px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-control);
  background: transparent;
  color: var(--muted);
  font-size: 14px;
  text-align: left;
  cursor: pointer;
  white-space: nowrap;
}
.ap-nav-item:hover { background: var(--raised); color: var(--text); }
.ap-nav-item[data-active="true"] { background: var(--active); color: var(--text); font-weight: 500; }
.ap-nav-item:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.ap-nav-item svg { width: 16px; height: 16px; flex: none; }
.ap-sidebar-foot {
  margin-top: auto;
  padding: 10px;
  border-radius: var(--radius-card);
  background: var(--raised);
  min-width: 0;
}
.ap-connection { display: flex; align-items: center; gap: 7px; font-size: 12px; color: var(--muted); }
.ap-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--positive); flex: none; }
.ap-dot[data-tone="down"] { background: var(--negative); }
.ap-connection-host { margin-top: 5px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

.ap-sheet {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-sheet);
  margin: 8px 8px 8px 0;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.ap-content { padding: 24px 28px 28px; overflow: auto; flex: 1; min-width: 0; }
.ap-title-row { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; flex-wrap: wrap; }
.ap-title { font-size: var(--fs-title); line-height: 1.2; font-weight: 600; letter-spacing: -0.02em; }
.ap-subtitle { margin-top: 5px; color: var(--muted); font-size: 13px; }
.ap-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }

.ap-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 22px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--rule);
}
.ap-toolbar-left { display: flex; align-items: center; gap: 8px; flex: 1; min-width: 220px; flex-wrap: wrap; }
.ap-toolbar-right { display: flex; align-items: center; gap: 10px; color: var(--muted); font-size: 12px; }
.ap-search { position: relative; width: 300px; max-width: 100%; }
.ap-search input {
  width: 100%;
  height: 34px;
  padding: 0 12px 0 34px;
  border: 1px solid var(--control);
  border-radius: var(--radius-control);
  background: var(--surface);
  color: var(--text);
  font-size: 13px;
}
.ap-search input::placeholder { color: #6b6b6b; }
.ap-search svg { position: absolute; left: 11px; top: 50%; transform: translateY(-50%); width: 15px; height: 15px; color: var(--muted); }

.ap-btn {
  height: 34px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: var(--radius-control);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
}
.ap-btn:disabled { opacity: 0.55; cursor: not-allowed; }
.ap-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.ap-btn svg { width: 15px; height: 15px; }
.ap-btn-primary { background: var(--primary); color: #fff; }
.ap-btn-primary:hover:not(:disabled) { background: #000; }
.ap-btn-secondary { background: var(--surface); color: var(--text); border-color: var(--control); }
.ap-btn-secondary:hover:not(:disabled) { background: var(--raised); }
.ap-btn-ghost { background: transparent; color: var(--muted); }
.ap-btn-ghost:hover:not(:disabled) { background: var(--raised); color: var(--text); }
.ap-btn-danger { background: var(--surface); color: var(--negative); border-color: #e2b7b5; }
.ap-btn-danger:hover:not(:disabled) { background: var(--pill-negative-bg); }
.ap-btn-sm { height: 28px; padding: 0 9px; font-size: 12px; }
.ap-icon-btn { width: 30px; height: 30px; padding: 0; border-radius: var(--radius-control); border: 1px solid transparent; background: transparent; color: var(--muted); display: inline-flex; align-items: center; justify-content: center; cursor: pointer; }
.ap-icon-btn:hover { background: var(--raised); color: var(--text); }
.ap-icon-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.ap-icon-btn svg { width: 16px; height: 16px; }

.ap-table-wrap { overflow: auto; margin-top: 4px; }
.ap-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.ap-table th {
  padding: 12px 12px 10px;
  color: var(--muted);
  font-size: 12px;
  font-weight: 400;
  text-align: left;
  white-space: nowrap;
}
.ap-table th.num, .ap-table td.num { text-align: right; }
.ap-table td { padding: 12px; border-top: 1px solid var(--rule); vertical-align: middle; }
.ap-table tbody tr { cursor: pointer; }
.ap-table tbody tr:hover { background: var(--raised); }
.ap-table tbody tr:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.ap-identity { min-width: 220px; }
.ap-identity-main { font-weight: 500; color: var(--text); overflow-wrap: anywhere; }
.ap-identity-sub { margin-top: 2px; color: var(--muted); font-size: 13px; overflow-wrap: anywhere; }
.ap-mono { font-family: "IBM Plex Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13px; font-variant-numeric: tabular-nums; }
.ap-num { font-variant-numeric: tabular-nums; }
.ap-muted { color: var(--muted); }
.ap-nowrap { white-space: nowrap; }

.ap-pill { display: inline-flex; align-items: center; height: 21px; padding: 0 7px; border-radius: 4px; font-size: 12px; font-weight: 500; white-space: nowrap; }
.ap-pill[data-tone="neutral"] { background: var(--pill-neutral-bg); color: var(--pill-neutral-ink); }
.ap-pill[data-tone="positive"] { background: var(--pill-positive-bg); color: var(--pill-positive-ink); }
.ap-pill[data-tone="negative"] { background: var(--pill-negative-bg); color: var(--pill-negative-ink); }
.ap-pill[data-tone="warning"] { background: var(--pill-warning-bg); color: var(--pill-warning-ink); }
.ap-pill[data-tone="accent"] { background: var(--accent-soft); color: var(--accent); }
.ap-pill[data-tone="ink"] { background: var(--text); color: #fff; }
.ap-pill-row { display: flex; align-items: center; gap: 5px; flex-wrap: wrap; }

.ap-field { display: flex; flex-direction: column; gap: 7px; min-width: 0; }
.ap-label { font-size: 13px; font-weight: 500; }
.ap-hint { color: var(--muted); font-size: 12px; }
.ap-input, .ap-select, .ap-textarea {
  width: 100%;
  height: 38px;
  padding: 0 10px;
  border: 1px solid var(--control);
  border-radius: var(--radius-control);
  background: var(--surface);
  color: var(--text);
  font-size: 13px;
}
.ap-textarea { height: auto; min-height: 76px; padding: 9px 10px; resize: vertical; }
.ap-input::placeholder { color: #6b6b6b; }
.ap-input:focus, .ap-select:focus, .ap-textarea:focus { outline: 2px solid var(--accent); outline-offset: 0; border-color: var(--accent); }
.ap-input:disabled, .ap-select:disabled { background: var(--raised); color: var(--muted); }
.ap-form-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.ap-drawer .ap-form-grid { grid-template-columns: 1fr; }
.ap-drawer .ap-span-2 { grid-column: auto; }
.ap-span-2 { grid-column: 1 / -1; }
.ap-switch { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; cursor: pointer; }
.ap-switch input { width: 16px; height: 16px; accent-color: var(--accent); }
.ap-check-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.ap-check { display: inline-flex; align-items: center; gap: 6px; height: 30px; padding: 0 9px; border: 1px solid var(--control); border-radius: var(--radius-control); background: var(--surface); font-size: 12px; cursor: pointer; }
.ap-check input { accent-color: var(--accent); }

.ap-modal-backdrop, .ap-drawer-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  background: rgba(19, 20, 22, 0.28);
}
.ap-modal { margin: auto; width: min(560px, calc(100vw - 32px)); max-height: calc(100vh - 32px); background: var(--surface); border: 1px solid var(--border); border-radius: 12px; overflow: hidden; display: flex; flex-direction: column; }
.ap-modal-head { padding: 18px 20px 0; }
.ap-modal-title { font-size: 18px; font-weight: 600; letter-spacing: -0.01em; }
.ap-modal-sub { margin-top: 4px; color: var(--muted); font-size: 13px; }
.ap-modal-body { padding: 18px 20px; overflow: auto; }
.ap-modal-foot { padding: 14px 20px; border-top: 1px solid var(--rule); display: flex; justify-content: flex-end; gap: 8px; flex-wrap: wrap; }
.ap-drawer-backdrop { justify-content: flex-end; }
.ap-drawer { width: min(440px, 100vw); background: var(--surface); border-left: 1px solid var(--border); display: flex; flex-direction: column; min-height: 0; }
.ap-drawer-head { padding: 18px 20px 14px; border-bottom: 1px solid var(--rule); display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
.ap-drawer-body { padding: 18px 20px 24px; overflow-x: hidden; overflow-y: auto; flex: 1; }
.ap-drawer-foot { padding: 14px 20px; border-top: 1px solid var(--rule); display: flex; justify-content: flex-end; gap: 8px; flex-wrap: wrap; }
.ap-drawer-title { font-size: 18px; font-weight: 600; letter-spacing: -0.01em; overflow-wrap: anywhere; }

.ap-section { margin-top: 24px; }
.ap-section:first-child { margin-top: 0; }
.ap-section-title { font-size: 14px; font-weight: 600; margin-bottom: 10px; }
.ap-kv { display: grid; grid-template-columns: 118px minmax(0, 1fr); gap: 8px 12px; font-size: 13px; }
.ap-kv dt { color: var(--muted); }
.ap-kv dd { margin: 0; overflow-wrap: anywhere; }
.ap-stack { display: flex; flex-direction: column; gap: 14px; }
.ap-inline { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.ap-divider { height: 1px; background: var(--rule); margin: 18px 0; }
.ap-danger-zone { margin-top: 26px; padding-top: 16px; border-top: 1px solid var(--rule); }
.ap-danger-title { color: var(--negative); font-size: 13px; font-weight: 600; margin-bottom: 8px; }

.ap-work { display: grid; grid-template-columns: minmax(0, 1fr) 300px; gap: 24px; align-items: start; }
.ap-aside { position: sticky; top: 0; padding: 16px; border-radius: var(--radius-card); background: var(--raised); }
.ap-aside-title { margin-bottom: 12px; font-size: 13px; font-weight: 600; }
.ap-aside-row { display: grid; grid-template-columns: 28px minmax(0, 1fr); gap: 10px; padding: 10px 0; border-top: 1px solid var(--border); }
.ap-aside-row:first-child { padding-top: 0; border-top: 0; }
.ap-aside-rank { color: var(--muted); font-family: "IBM Plex Mono", ui-monospace, monospace; font-size: 12px; line-height: 1.5; }
.ap-aside-name { font-size: 13px; font-weight: 500; }
.ap-aside-desc { margin-top: 2px; color: var(--muted); font-size: 13px; line-height: 1.45; }
.ap-aside-foot { margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--border); color: var(--muted); font-size: 12px; line-height: 1.45; }
.ap-system { margin-top: 26px; padding-top: 18px; border-top: 1px solid var(--rule); }
.ap-system-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 12px; }
.ap-system-title { font-size: 13px; font-weight: 600; }
.ap-system-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 28px; }
.ap-system-row { display: flex; align-items: baseline; justify-content: space-between; gap: 14px; padding: 9px 0; border-top: 1px solid var(--border); }
.ap-system-value { color: var(--muted); font-size: 12px; text-align: right; }
.ap-state { padding: 30px 20px; border: 1px dashed var(--control); border-radius: var(--radius-card); text-align: center; color: var(--muted); font-size: 13px; }
.ap-state-title { color: var(--text); font-size: 14px; font-weight: 500; margin-bottom: 4px; }
.ap-state-actions { margin-top: 12px; display: flex; justify-content: center; gap: 8px; }
.ap-notice { padding: 10px 12px; border: 1px solid #fde68a; border-radius: var(--radius-control); background: var(--pill-warning-bg); color: var(--pill-warning-ink); font-size: 13px; }
.ap-notice[data-tone="error"] { border-color: #f5c2c0; background: var(--pill-negative-bg); color: var(--pill-negative-ink); }
.ap-notice[data-tone="success"] { border-color: #b7e4c9; background: var(--pill-positive-bg); color: var(--pill-positive-ink); }
.ap-loading { display: flex; flex-direction: column; gap: 10px; padding: 18px 0; }
.ap-skeleton { height: 12px; border-radius: 3px; background: var(--raised); }
.ap-skeleton-row { display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 16px; align-items: center; padding: 10px 0; border-top: 1px solid var(--rule); }
.ap-skeleton-row:first-child { border-top: 0; }

.ap-pager { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; padding-top: 14px; border-top: 1px solid var(--rule); margin-top: 4px; color: var(--muted); font-size: 12px; }
.ap-pager-actions { display: flex; gap: 6px; }
.ap-toast { position: fixed; right: 20px; bottom: 20px; z-index: 1100; max-width: min(420px, calc(100vw - 32px)); padding: 10px 14px; border-radius: 8px; background: var(--text); color: #fff; font-size: 13px; box-shadow: 0 8px 24px rgba(0,0,0,.14); }
.ap-toast[data-tone="error"] { background: var(--negative); }
.ap-toast[data-tone="success"] { background: #1e6b47; }

.ap-code { font-family: "IBM Plex Mono", ui-monospace, monospace; font-size: 12px; background: var(--raised); border: 1px solid var(--border); border-radius: 4px; padding: 2px 5px; }

@media (max-width: 1100px) {
  .ap-work { grid-template-columns: 1fr; }
  .ap-aside { position: static; }
}

@media (max-width: 900px) {
  .ap-shell { grid-template-columns: 200px minmax(0, 1fr); }
  .ap-content { padding: 22px 20px 24px; }
  .ap-table thead { display: none; }
  .ap-table, .ap-table tbody, .ap-table tr, .ap-table td { display: block; width: 100%; }
  .ap-table tr { padding: 12px 0; border-top: 1px solid var(--rule); }
  .ap-table td { border: 0; padding: 2px 0; }
  .ap-table td[data-label]::before { content: attr(data-label) ": "; color: var(--muted); }
  .ap-table td.num { text-align: left; }
}

@media (max-width: 760px) {
  .ap-shell { grid-template-columns: 1fr; grid-template-rows: auto minmax(0, 1fr); min-height: 100%; }
  .ap-sidebar { flex-direction: row; align-items: center; gap: 10px; padding: 8px 12px; overflow-x: auto; }
  .ap-sidebar-foot, .ap-nav-label { display: none; }
  .ap-brand { padding: 0; flex: none; }
  .ap-brand-scope { display: none; }
  .ap-nav { flex-direction: row; gap: 4px; flex: none; }
  .ap-nav-item { width: auto; padding: 0 9px; }
  .ap-sheet { margin: 0; border-left: 0; border-right: 0; border-bottom: 0; border-radius: 0; min-height: 0; }
  .ap-content { padding: 18px 16px 24px; }
  .ap-title { font-size: 20px; }
  .ap-search { width: 100%; }
  .ap-toolbar-left { width: 100%; }
  .ap-form-grid { grid-template-columns: 1fr; }
  .ap-span-2 { grid-column: auto; }
  .ap-system-head { flex-direction: column; gap: 6px; }
  .ap-system-grid { grid-template-columns: 1fr; }
  .ap-system-row { align-items: flex-start; flex-direction: column; gap: 2px; }
  .ap-system-value { text-align: left; }
  .ap-drawer { width: 100vw; border-left: 0; }
  .ap-modal { width: calc(100vw - 20px); }
}

@media (prefers-reduced-motion: reduce) {
  .ap-root * { transition: none !important; animation: none !important; }
}
`;
