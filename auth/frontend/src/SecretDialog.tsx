import { useRef, useState } from "react";
import { Button, Field, Modal, TextInput, copyToClipboard } from "@shared";

export function SecretDialog({
  title,
  login,
  password,
  onClose,
}: {
  title: string;
  login: string;
  password: string;
  onClose: () => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [copied, setCopied] = useState(false);

  async function copy() {
    const ok = await copyToClipboard(password);
    if (ok) {
      setCopied(true);
      return;
    }
    inputRef.current?.focus();
    inputRef.current?.select();
  }

  return (
    <Modal
      title={title}
      subtitle="Пароль показывается только один раз. Сохраните его сейчас."
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Готово</Button>
          <Button variant="primary" onClick={copy}>
            {copied ? "Скопировано" : "Скопировать пароль"}
          </Button>
        </>
      }
    >
      <div className="ap-stack">
        <div className="ap-notice">
          Если закрыть окно, восстановить этот пароль будет нельзя. Его можно только сбросить заново.
        </div>
        <Field label="Логин">
          <TextInput value={login} readOnly className="ap-mono" />
        </Field>
        <Field label="Пароль" hint="Передайте его пользователю по защищённому каналу.">
          <TextInput
            ref={inputRef}
            value={password}
            readOnly
            className="ap-mono"
            onFocus={(event) => event.currentTarget.select()}
          />
        </Field>
        <div className="ap-hint">
          Пароль действует до следующего сброса в админ-панели. Пользовательской смены пароля нет.
        </div>
      </div>
    </Modal>
  );
}
