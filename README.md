# auth-proxy

Два независимых Go-сервиса и три React-библиотеки:

- **auth** — JSON API входа, серверные сессии в Redis, пользователи/роли/аудит в Postgres, `/_caddy/auth` для Caddy `forward_auth` и Connect admin API.
- **proxy** — публичный data plane, проверка сессии и ролей по маршрутам из Postgres, Connect admin API маршрутов, TLS-ask для Caddy on-demand TLS.
- **`auth-login.js`** — React-форма входа для портала на `www.example.com`.
- **`auth-admin.js` / `proxy-admin.js`** — React-библиотеки админки для портала.

Все три библиотеки собираются отдельно и раздаются из Yandex Object Storage. JWT нет. Пользователь получает один opaque `sid` в cookie; сессия живёт в Redis фиксированные 2 часа без sliding renewal. Caddy — единственная публичная точка входа.

Старый монолит сохранён в `legacy/` только для справки.

## Архитектура

```text
                         ┌────────────────────────────────────┐
                         │               Caddy                │
                         │  www.example.com   (portal)        │
                         │  auth.example.com  (auth API)      │
                         │  admin.example.com (admin API)     │
                         │  *.example.com     (on-demand TLS) │
                         └───────────────┬────────────────────┘
                                         │ forward_auth /_caddy/auth
                                         ▼
                               ┌──────────────────┐
                               │   auth:6000      │
                               │ JSON login API   │
                               └────────┬─────────┘
                                        │
                          trusted X-Auth-User-* headers
                                        │
                                        ▼
                               ┌──────────────────┐
                               │   proxy:5000     │
                               │ routes + authz   │
                               └───┬──────────┬───┘
                                   │          │
                     admin host    │          │  app host
                                   ▼          ▼
                        auth:6001 / proxy:5001   upstream
```

`www.example.com` — портал, который загружает три JS-библиотеки из S3 и монтирует форму входа. `auth:6001` и `proxy:5001` — внутренние admin-листенеры; наружу их не публикуют. Caddy на `admin.example.com` делает `forward_auth` в auth, затем отправляет запрос в proxy; proxy по префиксу выбирает admin-бэкенд.

Для остальных доменов Caddy использует on-demand TLS и перед выпуском сертификата спрашивает у proxy `GET /_caddy/ask?domain=...`. Proxy отвечает `200`, только если для host есть включённый маршрут с явным `host`.

## Что готово

- Postgres-миграции: `auth.roles`, `auth.users`, `auth.audit_log`, `proxy.proxy_routes`.
- argon2id и bootstrap супер-администратора со случайным паролем.
- Redis-сессии с TTL 2 часа, revoke одной/all сессий, rate limit логина.
- `/api/login`, `/api/logout`, `/user/me`, `/_caddy/auth`, `/healthz`.
- Proxy: маршруты, приоритеты, host/prefix matching, `none`/`session`, роли, redirect, strip-prefix.
- Caddy on-demand TLS ask endpoint `/_caddy/ask`.
- Connect admin API для пользователей, аудита и маршрутов.
- React login-библиотека с `mount(element, { authBaseUrl, next?, onSuccess? })`, `unmount()` и `logout(authBaseUrl)`.
- React admin-библиотеки с `mount(element, { apiBaseUrl })` / `unmount()`.
- Dockerfile/compose/Caddyfile для auth, proxy, Postgres, Redis и Caddy.
- Unit-тесты для сессий, паролей, auth HTTP, маршрутов, proxy и admin-сервисов.

## Структура

```text
auth/backend/         Go-сервис auth
auth/frontend/        Vite-библиотека auth-admin.js
auth/login-frontend/  Vite-библиотека auth-login.js
proxy/backend/        Go-сервис proxy
proxy/frontend/       Vite-библиотека proxy-admin.js
frontend/shared/      общие React-компоненты, стили, форматирование
shared/go/            authz, config, connectutil, hostmatch, httpx, logging,
                      password, postgres, redisx, routepattern
contracts/            proto-контракты и сгенерированные Go/TS типы
deployments/          Dockerfile, compose, Caddyfile, example.env
legacy/               старый монолит
scripts/              загрузка фронтенд-бандлов в S3
.github/workflows/    сборка и публикация бандлов
```

## Auth: HTTP API

Auth не отдаёт HTML. Единственный пользовательский UI входа — `auth-login.js` на портале.

| Метод | Путь | Назначение |
|---|---|---|
| `GET` | `/healthz` | health |
| `POST` | `/api/login` | JSON-проверка пароля, создание сессии и cookie |
| `POST` | `/api/logout` | удалить сессию и cookie |
| `GET` | `/user/me` | JSON текущего пользователя |
| `GET` | `/_caddy/auth` | internal endpoint для Caddy |

`POST /api/login`:

```json
{
  "login": "alice",
  "password": "secret",
  "next": "https://app.example.com/dashboard"
}
```

Ответ:

```json
{
  "user": {
    "id": 1,
    "login": "alice",
    "email": "",
    "full_name": "",
    "role": "user",
    "role_rank": 10
  },
  "redirect_to": "https://app.example.com/dashboard"
}
```

`next` проходит через allowlist `ALLOWED_REDIRECT_HOSTS`; небезопасное значение превращается в `/`. Cookie ставится на `SESSION_COOKIE_DOMAIN`, поэтому после входа на `www.example.com` сессия видна на `auth.example.com` и защищённых поддоменах.

Пример curl:

```bash
curl -i -c cookies.txt \
  -H 'Content-Type: application/json' \
  -H 'Origin: https://www.example.com' \
  -d '{"login":"alice","password":"secret","next":"https://app.example.com/"}' \
  https://auth.example.com/api/login

curl -i -b cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{}' \
  https://auth.example.com/api/logout
```

`/_caddy/auth` не отдаётся на публичном auth-домене: Caddy отвечает на него `404`. Для анонимной сессии эндпоинт возвращает `200` без заголовков. При ошибке Redis — `500` (fail closed).

`/user/me` возвращает объект пользователя из ответа выше без `redirect_to`.

## Admin API

Connect-сервисы:

- `auth.v1.AdminService` — `ListUsers`, `GetUser`, `CreateUser`, `UpdateUser`, `SetUserDisabled`, `DeleteUser`, `ResetUserPassword`, `RevokeUserSessions`, `ListAuditLog`.
- `proxy.v1.AdminService` — `ListRoutes`, `GetRoute`, `CreateRoute`, `UpdateRoute`, `DeleteRoute`.

Пути на `admin.example.com`:

```text
/auth.v1.AdminService/*   → auth:6001
/proxy.v1.AdminService/*  → proxy:5001
```

Admin API принимает только сессию с ролью `admin` или `superadmin`. Proxy проверяет роль по `X-Auth-User-Role` перед forwarding, а admin-бэкенды повторно проверяют актора через общий `connectutil` interceptor.

Ограничения ролей:

- `admin` управляет только пользователями с ролью `user`;
- `superadmin` управляет всеми ролями;
- последнего активного `superadmin` нельзя удалить, отключить или понизить;
- пользователь не может удалить или отключить себя;
- смена роли, сброс пароля, отключение и удаление завершают все сессии пользователя;
- если пароль при создании/сбросе не передан, auth генерирует его и возвращает один раз в ответе;
- пользовательской смены пароля нет: пароль меняет администратор через `ResetUserPassword`.

Аудит (`auth.audit_log`) хранит actor, action, entity, IP, user-agent и JSON before/after. Хеши паролей в JSON не попадают.

## Proxy routes

Маршруты лежат в `proxy.proxy_routes` и редактируются через admin API.

Поля:

| Поле | Смысл |
|---|---|
| `host` | точный host или wildcard `*.example.com`; пусто — любой host |
| `prefix` | обязательный prefix, начинается с `/`; `*` — один сегмент, `**` — сколько угодно |
| `target` | абсолютный `http(s)` URL upstream или redirect |
| `redirect` | вернуть `302` вместо reverse proxy |
| `strip_first_prefix` | убрать первый сегмент пути перед upstream |
| `auth_method` | `none` или `session` |
| `required_roles` | роли для `session`; пусто — любая авторизованная роль |
| `enabled` | выключенный маршрут не участвует в обработке |
| `priority` | большее значение проверяется раньше |

Порядок выбора: `priority DESC` → точный host → wildcard host → любой host → самый длинный литеральный head → самый длинный pattern.

Для `auth_method=none` proxy не требует сессию и **не передаёт** `X-Auth-User-*` в upstream. Клиентские `X-Auth-User-*` вырезаются всегда; для `session` proxy заново ставит только проверенные значения.

### Caddy on-demand TLS

TLS-уровень не знает path, поэтому ask проверяет только host:

```text
GET /_caddy/ask?domain=grafana.example.com
```

- `200` — есть включённый route с точным или wildcard host;
- `404` — маршрута нет или host не проходит `TLS_ALLOWED_HOSTS`;
- catch-all routes с пустым `host` для TLS-ask игнорируются.

Caddy:

```caddyfile
{
	on_demand_tls {
		ask http://proxy:5000/_caddy/ask
	}
}

grafana.example.com {
	tls {
		on_demand
	}
	# forward_auth + reverse_proxy proxy:5000
}
```

`www.example.com` и `auth.example.com` остаются обычными статическими сайтами. Path и роль проверяются уже после TLS, в proxy.

## Admin-библиотеки

Сборка:

```bash
npm install
npm run typecheck
npm run build
```

Результат ровно три ES-модуля:

```text
auth/frontend/dist/auth-admin.js
auth/login-frontend/dist/auth-login.js
proxy/frontend/dist/proxy-admin.js
```

Портал загружает их сам.

### Логин

```js
const authLogin = await import(
  "https://storage.yandexcloud.net/computer-hearing/auth-login/auth-login.js?v=2026-12-10"
);
authLogin.mount(document.getElementById("login"), {
  authBaseUrl: "https://auth.example.com",
  // next можно не передавать: библиотека возьмёт ?next= из URL портала
  next: new URLSearchParams(location.search).get("next") || "",
});

// после успешного входа библиотека сама сделает location.assign(redirect_to),
// либо вызовите onSuccess(result) и навигацию сделайте сами.
```

`authBaseUrl` обязателен и должен быть абсолютным: это `https://auth.example.com`, а не `window.location.origin` портала. Запросы идут с `credentials: "include"`.

Выход:

```js
await authLogin.logout("https://auth.example.com");
location.assign("/login");
```

### Admin

`apiBaseUrl` обязателен: `window.location.origin` — это origin портала, а не admin API.

```js
const authAdmin = await import(
  "https://storage.yandexcloud.net/computer-hearing/auth-admin/auth-admin.js?v=2026-12-09"
);
authAdmin.mount(document.getElementById("auth-admin"), {
  apiBaseUrl: "https://admin.example.com",
});

// при размонтировании
authAdmin.unmount();
```

`mount()` повторно использует один root на модуль: повторный вызов сначала размонтирует предыдущий. Обе admin-библиотеки используют одинаковый CSS и шрифты, поэтому стили вставляются один раз. `auth-login` использует собственные минимальные стили.

### Публикация в S3

GitHub Action `.github/workflows/frontend-s3.yml` на push в `main` и по ручному запуску делает `npm ci`, `typecheck`, `build` и запускает скрипт публикации. Нужны repository secrets/variables:

- secrets: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`;
- variables: `S3_BUCKET`, `S3_ENDPOINT`, `S3_REGION`, `S3_ALLOWED_ORIGINS`.

Локально:

```bash
export S3_BUCKET=computer-hearing
export S3_ENDPOINT=https://storage.yandexcloud.net
export S3_REGION=ru-central1
export AWS_ACCESS_KEY_ID=...
export AWS_SECRET_ACCESS_KEY=...
export S3_ALLOWED_ORIGINS=https://www.example.com

npm run deploy:frontends   # build + upload
# или только upload уже собранного:
npm run upload:frontends
```

Скрипт кладёт:

```text
s3://computer-hearing/auth-admin/auth-admin.js
s3://computer-hearing/proxy-admin/proxy-admin.js
s3://computer-hearing/auth-login/auth-login.js
```

с `Content-Type: application/javascript; charset=utf-8`, `Cache-Control: public, max-age=300`, `Content-Disposition: inline` и `ACL: public-read` (отключается `S3_ACL=none`). Затем выставляет bucket CORS на `GET/HEAD` для `S3_ALLOWED_ORIGINS` (по умолчанию `https://www.example.com`).

Для обновления без старого кеша портал может добавлять версию в query string при импорте.

## Данные

Postgres:

- `auth.roles` — фиксированная лесенка `user(10)`, `admin(20)`, `superadmin(30)`;
- `auth.users` — логин, argon2id-хеш, роль, disabled;
- `auth.audit_log` — аудит админских действий;
- `proxy.proxy_routes` — маршруты proxy;
- `auth.schema_migrations` и `proxy.schema_migrations` — отдельные таблицы применённых миграций каждого сервиса.

Redis:

- `auth:sess:<sha256(sid)>` — JSON сессии, TTL 2 часа;
- `auth:user:<uid>:sessions` — набор сессий пользователя;
- `auth:ratelimit:*` — счётчики логина: 10 попыток за 15 минут на IP и на логин.

## Bootstrap-администратор

Если таблица `auth.users` пуста, auth создаёт `admin` со случайным паролем и один раз пишет его в лог:

```text
WARN bootstrap admin created; change the password in the admin panel login=admin password=... user_id=1
```

Принудительной смены пароля нет. Пароль меняется через админку, повторно bootstrap-пароль не генерируется.

## Конфигурация

### auth

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `ENV` | `development` | `production` включает JSON-логи и Secure-cookie |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `AUTH_PUBLIC_ADDR` | `:6000` | публичный listener |
| `AUTH_ADMIN_ADDR` | `:6001` | admin listener, только внутренняя сеть |
| `PUBLIC_BASE_URL` | `http://localhost:6000` | внешний URL auth |
| `POSTGRES_DSN` | локальный DSN | Postgres |
| `REDIS_ADDR` | `localhost:6379` | Redis |
| `REDIS_PASSWORD` | пусто | Redis |
| `REDIS_DB` | `0` | Redis DB |
| `SESSION_TTL` | `2h` | фиксированный TTL |
| `SESSION_COOKIE_NAME` | `sid` | имя cookie |
| `SESSION_COOKIE_DOMAIN` | пусто | например `.example.com` |
| `SESSION_COOKIE_SECURE` | `true` в production | Secure-cookie |
| `CORS_ALLOWED_ORIGINS` | пусто | точные origin портала через запятую |
| `ALLOWED_REDIRECT_HOSTS` | host из `PUBLIC_BASE_URL` + localhost | allowlist для `next`, поддерживает `*.example.com` |
| `BOOTSTRAP_ADMIN_LOGIN` | `admin` | логин первого админа |
| `ARGON2_MEMORY` | `65536` | KiB |
| `ARGON2_ITERATIONS` | `3` | |
| `ARGON2_THREADS` | `2` | |
| `ARGON2_SALT_LENGTH` | из defaults | |
| `ARGON2_KEY_LENGTH` | из defaults | |
| `SHUTDOWN_TIMEOUT` | `10s` | graceful shutdown |

### proxy

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `ENV` | `development` | окружение |
| `LOG_LEVEL` | `info` | логи |
| `PROXY_DATA_ADDR` | `:5000` | data listener |
| `PROXY_ADMIN_ADDR` | `:5001` | admin listener, только внутренняя сеть |
| `ADMIN_HOST` | `admin.localhost` | на каком host включать admin system routes |
| `LOGIN_URL` | `http://localhost:5175/login` | куда редиректить анонимный HTML-запрос |
| `AUTH_PUBLIC_URL` | `http://auth.localhost` | публичный URL auth (справочно) |
| `AUTH_ADMIN_URL` | `http://auth:6001` | auth admin backend |
| `PROXY_ADMIN_URL` | `http://127.0.0.1:5001` | proxy admin backend |
| `POSTGRES_DSN` | локальный DSN | Postgres |
| `CORS_ALLOWED_ORIGINS` | пусто | origin портала через запятую |
| `TLS_ALLOWED_HOSTS` | пусто | allowlist для `/_caddy/ask`, например `*.example.com` |
| `SHUTDOWN_TIMEOUT` | `10s` | graceful shutdown |

### Caddy

`deployments/Caddyfile` использует:

- `AUTH_ADDR` — публичный auth API, по умолчанию `http://auth.localhost`;
- `APP_ADDR` — приложение, по умолчанию `http://app.localhost`;
- `ADMIN_ADDR` — admin API, по умолчанию `http://admin.localhost`.

Caddy вырезает клиентские `X-Auth-User-Id`/`X-Auth-User-Role` до `forward_auth`, копирует только заголовки ответа auth и не проксирует `/_caddy/auth` на публичном auth-домене. OPTIONS для app/admin уходит в proxy без `forward_auth`, чтобы CORS preflight работал.

Глобальный блок `on_demand_tls` направляет ask в `http://proxy:5000/_caddy/ask`. Для каждого on-demand домена в Caddy нужно `tls { on_demand }` и обычный `forward_auth` + `reverse_proxy` на proxy.

## Локальный запуск

### Docker compose

```bash
cp deployments/example.env deployments/.env
docker compose -f deployments/docker-compose.yaml --env-file deployments/example.env up --build
```

Caddy поднимает:

- `http://auth.localhost` — JSON API входа;
- `http://app.localhost` — приложение;
- `http://admin.localhost` — admin API.

Пользователь, база и пароль Postgres задаются через `POSTGRES_USER`, `POSTGRES_DB` и `POSTGRES_PASSWORD` в `.env`.

Форма входа локально запускается отдельно на `http://localhost:5175` (см. ниже); `LOGIN_URL` в `example.env` уже указывает туда.

Пароль bootstrap-админа:

```bash
docker compose -f deployments/docker-compose.yaml logs auth | grep "bootstrap admin"
```

Порты наружу публикует только Caddy. Auth/proxy доступны только внутри compose-сетей.

### Admin frontends в dev

```bash
npm install
# auth admin
VITE_ADMIN_API_URL=http://admin.localhost npm run dev -w @auth-proxy/auth-admin
# proxy admin
VITE_ADMIN_API_URL=http://admin.localhost npm run dev -w @auth-proxy/proxy-admin
# login form
VITE_AUTH_BASE_URL=http://auth.localhost npm run dev -w @auth-proxy/auth-login
```

Vite поднимется на `5173`, `5174` и `5175`. Для реального admin API нужен залогиненный супер-админ и cookie, доступный на `admin.localhost`. В `CORS_ALLOWED_ORIGINS` для локальной разработки должны быть `http://localhost:5173`, `http://localhost:5174` и `http://localhost:5175` (они уже есть в `deployments/example.env`).

**Важно для localhost:** Chrome/Edge не принимают `Domain=localhost` для `*.localhost`, поэтому cookie с `auth.localhost` не уходит на `admin.localhost`. Полноценный локальный admin e2e требует общего домена (например, `auth.example.test`, `app.example.test`, `admin.example.test` и `SESSION_COOKIE_DOMAIN=.example.test`) либо одного host с разными портами. В production используйте `.example.com`.

### Без Docker

Нужны локальные Postgres и Redis:

```bash
createdb auth
export POSTGRES_DSN='postgres://auth:auth@localhost:5432/auth?sslmode=disable'
export REDIS_ADDR='localhost:6379'
export PUBLIC_BASE_URL='http://localhost:6000'
export ALLOWED_REDIRECT_HOSTS='localhost,127.0.0.1'
cd auth/backend && go run ./cmd
```

Proxy отдельно:

```bash
export POSTGRES_DSN='postgres://auth:auth@localhost:5432/auth?sslmode=disable'
export AUTH_PUBLIC_URL='http://localhost:6000'
export LOGIN_URL='http://localhost:5175/login'
export AUTH_ADMIN_URL='http://127.0.0.1:6001'
export PROXY_ADMIN_URL='http://127.0.0.1:5001'
export ADMIN_HOST='admin.localhost'
cd proxy/backend && go run ./cmd
```

## Сборка и проверки

Go-модули независимы. Из корня работает `go.work`, но `go test ./...` запускайте внутри модуля:

```bash
cd shared/go && go test ./... && go vet ./...
cd ../../contracts/gen/go && go test ./...
cd ../../auth/backend && go test ./... && go vet ./...
cd ../../proxy/backend && go test ./... && go vet ./...
```

Proto:

```bash
cd contracts
buf lint
buf generate
cd ..
npm run generate:ts
```

Frontend:

```bash
npm run typecheck
npm run build
```

Проверьте, что в `dist` ровно `auth-admin.js`, `proxy-admin.js` и `auth-login.js`.

## Production checklist

1. Задайте `ENV=production`, `SESSION_COOKIE_SECURE=true`, `SESSION_COOKIE_DOMAIN=.example.com`.
2. Поставьте `PUBLIC_BASE_URL=https://auth.example.com`, `AUTH_PUBLIC_URL=https://auth.example.com`, `LOGIN_URL=https://www.example.com/login`.
3. Настройте Caddy: `AUTH_ADDR=https://auth.example.com`, `APP_ADDR=https://app.example.com`, `ADMIN_ADDR=https://admin.example.com`, `www.example.com` — портал.
4. Задайте `ADMIN_HOST=admin.example.com`, `AUTH_ADMIN_URL=http://auth:6001`, `PROXY_ADMIN_URL=http://127.0.0.1:5001`.
5. Оставьте `AUTH_ADMIN_ADDR` и `PROXY_ADMIN_ADDR` только во внутренней сети; наружу публикуйте только Caddy.
6. Укажите `CORS_ALLOWED_ORIGINS=https://www.example.com`, `ALLOWED_REDIRECT_HOSTS=example.com,*.example.com` для auth и `TLS_ALLOWED_HOSTS=*.example.com` для proxy.
7. В Caddy включите `on_demand_tls { ask http://proxy:5000/_caddy/ask }` и `tls { on_demand }` для защищённых поддоменов.
8. Соберите и загрузите фронтенд-бандлы: `npm run deploy:frontends` или дождитесь GitHub Action.
9. Пропишите в портале `VITE_AUTH_ADMIN_URL`, `VITE_PROXY_ADMIN_URL`, `VITE_ADMIN_API_URL=https://admin.example.com`, `VITE_AUTH_LOGIN_URL`, `VITE_AUTH_BASE_URL=https://auth.example.com`.
10. Проверьте, что `/_caddy/auth` возвращает `404` на публичном auth-домене.
11. Проверьте, что клиентские `X-Auth-User-*` не доходят до upstream, а `auth_method=none` не получает identity.

## Ограничения

- Docker и Caddy локально не запускались; compose/Caddy e2e ещё нужно прогнать на машине с Docker.
- Нет интеграционных тестов с реальными Postgres/Redis: unit-тесты используют miniredis и фейки.
- Нет e2e на подделку заголовков, совместные cookie и admin role checks через Caddy.
- CSP/security headers для admin-библиотек задаёт портал; библиотеки не управляют заголовками страницы.
