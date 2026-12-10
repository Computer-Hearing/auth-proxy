const stylesID = "auth-proxy-login-styles";

export function ensureStyles(): void {
  if (typeof document === "undefined" || document.getElementById(stylesID)) return;
  const style = document.createElement("style");
  style.id = stylesID;
  style.textContent = css;
  document.head.append(style);
}

const css = `
.al-root {
  --al-ink: #17201f;
  --al-muted: #65706e;
  --al-line: #d8dfdd;
  --al-line-strong: #b9c5c2;
  --al-surface: #ffffff;
  --al-ground: #eef3f1;
  --al-accent: #176b5b;
  --al-accent-strong: #105447;
  --al-danger-bg: #fff1ef;
  --al-danger-line: #f1c7c2;
  --al-danger-ink: #8f231b;
  min-height: 100%;
  display: grid;
  place-items: center;
  box-sizing: border-box;
  padding: 40px 20px;
  color: var(--al-ink);
  background:
    radial-gradient(circle at 16% 12%, rgba(23, 107, 91, 0.1), transparent 30rem),
    linear-gradient(160deg, #f7faf9 0%, var(--al-ground) 100%);
  font-family: "IBM Plex Sans", "Segoe UI", system-ui, -apple-system, sans-serif;
  font-size: 15px;
  line-height: 1.5;
}

.al-root *,
.al-root *::before,
.al-root *::after {
  box-sizing: border-box;
}

.al-card {
  width: min(100%, 420px);
  padding: 34px 36px 30px;
  border: 1px solid rgba(216, 223, 221, 0.9);
  border-radius: 18px;
  background: var(--al-surface);
  box-shadow:
    0 1px 2px rgba(23, 32, 31, 0.04),
    0 24px 64px -32px rgba(23, 32, 31, 0.28);
}

.al-mark {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  margin-bottom: 22px;
  border-radius: 10px;
  color: #ffffff;
  background: var(--al-accent);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.12);
  font-family: "IBM Plex Mono", ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 17px;
  font-weight: 500;
}

.al-eyebrow {
  margin: 0 0 6px;
  color: var(--al-muted);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.09em;
  text-transform: uppercase;
}

.al-title {
  margin: 0;
  font-size: 28px;
  font-weight: 600;
  letter-spacing: -0.025em;
  line-height: 1.15;
}

.al-subtitle {
  margin: 10px 0 0;
  color: var(--al-muted);
  font-size: 14px;
}

.al-form {
  display: grid;
  gap: 16px;
  margin-top: 28px;
}

.al-field {
  display: grid;
  gap: 6px;
}

.al-label {
  color: #34403e;
  font-size: 13px;
  font-weight: 600;
}

.al-input {
  width: 100%;
  height: 44px;
  padding: 0 13px;
  border: 1px solid var(--al-line-strong);
  border-radius: 8px;
  color: var(--al-ink);
  background: #fbfcfc;
  font: inherit;
  outline: none;
  transition:
    border-color 120ms ease,
    box-shadow 120ms ease,
    background-color 120ms ease;
}

.al-input:hover {
  border-color: #9eada9;
}

.al-input:focus {
  border-color: var(--al-accent);
  background: #ffffff;
  box-shadow: 0 0 0 3px rgba(23, 107, 91, 0.14);
}

.al-input:disabled {
  color: var(--al-muted);
  background: #f2f4f3;
}

.al-notice {
  padding: 10px 12px;
  border: 1px solid var(--al-danger-line);
  border-radius: 8px;
  color: var(--al-danger-ink);
  background: var(--al-danger-bg);
  font-size: 13px;
}

.al-submit {
  height: 44px;
  border: 0;
  border-radius: 8px;
  color: #ffffff;
  background: var(--al-accent);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  transition:
    background-color 120ms ease,
    transform 120ms ease;
}

.al-submit:hover:not(:disabled) {
  background: var(--al-accent-strong);
}

.al-submit:active:not(:disabled) {
  transform: translateY(1px);
}

.al-submit:focus-visible {
  outline: 3px solid rgba(23, 107, 91, 0.28);
  outline-offset: 2px;
}

.al-submit:disabled {
  cursor: wait;
  opacity: 0.65;
}

.al-footnote {
  margin: 22px 0 0;
  padding-top: 18px;
  border-top: 1px solid #edf1f0;
  color: var(--al-muted);
  font-size: 12.5px;
}

@media (max-width: 520px) {
  .al-root {
    padding: 20px 14px;
  }

  .al-card {
    padding: 28px 22px 24px;
    border-radius: 14px;
  }

  .al-title {
    font-size: 25px;
  }
}
`;
