# Personal Finance Tracker

Track accounts, movements and investments. Two projects in this repo:

- `api/` — Go REST API (Clean Architecture, SQLite via GORM), serves on `:8080`
- `webapp/` — SolidJS + Tailwind webapp (pnpm), consumes the API over HTTP
- `k8s/` — Kubernetes manifests (colima/k3s deployment, see the `Makefile`)
- `compose.yaml` — Docker/Podman Compose stack for local development

See [AGENTS.md](AGENTS.md) for architecture and conventions.

## Local development with containers

The stack runs with **colima + nerdctl** (not Docker). The compose file builds
both services from the existing `api/Containerfile` and `webapp/Containerfile`.

```sh
colima start                            # once, if the VM is not running
colima nerdctl compose -- up --build    # build images and start both services
```

(The `--` separates colima's own flags from nerdctl's — same style as the
`Makefile` targets.)

- Webapp: http://localhost:8081
- API: http://localhost:8080 (the webapp calls it directly; CORS is open)

The API keeps its SQLite file on the `api-data` named volume, so data survives
restarts. To override the API URL baked into the webapp bundle at build time:

```sh
VITE_API_URL=http://localhost:8080 colima nerdctl compose -- up --build
```

Stop and clean up:

```sh
colima nerdctl compose -- down         # stop; keep the volume (and your data)
colima nerdctl compose -- down -v      # stop and delete the volume too
```

If `nerdctl` is installed directly on the host, the same commands work without
the `colima` prefix or the `--` separator (e.g. `nerdctl compose up --build`).

## Local development without containers

```sh
cd api && go run ./cmd        # API on :8080 (SQLite file: tracker.db; PORT/DB_PATH/JWT_SECRET env override)
cd webapp && pnpm install && pnpm dev   # webapp on :5173
```

## End-to-end tests

```sh
cd webapp
npx playwright install chromium   # once
pnpm test:e2e                     # starts its own API + webapp on test ports, cleans up after itself
```

The suite (`webapp/e2e/smoke.mjs`) drives the real UI in headless Chromium against the
real API: auth guard redirects, register/login/logout, account and movement creation,
balance reflection, persistence across sessions, and per-user isolation.

## Authentication

The API issues JWTs: `POST /auth/register` (email + password) and
`POST /auth/login` return a token to send as `Authorization: Bearer <token>` on
every other endpoint. The webapp has login/register pages at `/login` and
`/register`; it stores the token in `localStorage` and sends it on every request.
Set `JWT_SECRET` to override the built-in development
secret. All data is scoped per user. Accounts created before auth existed are
attached on startup to a legacy user (`LEGACY_USER_EMAIL` / `LEGACY_USER_PASSWORD`,
defaults `legacy@example.com` / `legacy-password`, logged as a warning).
