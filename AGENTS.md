# Personal Finance Tracker — AGENTS.md

Personal finance tracker, tracked as **two projects** in this repo:

```
api/                 Go REST API (Clean Architecture, SQLite via GORM, stdlib ServeMux)
webapp/              SolidJS webapp — consumes the api over HTTP
```

- `api/` is a self-contained Go module (`api/go.mod`). All Go commands run from `api/`.
- `webapp/` is a separate Vite + SolidJS 2.0 + TypeScript project with its own tooling; it
  must only talk to the API over HTTP (default `http://localhost:8080`, override with
  `VITE_API_URL`), never import Go code.
- **webapp uses pnpm** (pinned via `"packageManager": "pnpm@12.21.0"` in `webapp/package.json`).
  Use `pnpm install` / `pnpm add` / `pnpm test` / `pnpm build` / `pnpm dev` from `webapp/` —
  never npm/yarn there. `pnpm-lock.yaml` is committed; no `package-lock.json`.
- Shared repo files: `README.md`, this `AGENTS.md`, `.gitignore`.

## webapp/ — structure and commands

```
webapp/src/api.ts        typed API client (fetch wrapper, ApiError with status, base URL from VITE_API_URL)
webapp/src/App.tsx      routes table (createRouter route definitions) + AppRoutes + default App (layout: NavBar + <main>)
webapp/src/pages/        one page component per route (AccountsPage, NewAccountPage, AccountDetailPage, NewMovementPage, ...)
webapp/src/components/  UI components organized by atomic design (https://atomicdesign.bradfrost.com/chapter-2/):
  components/atoms/      single-purpose building blocks: RouterLink (<a href> wrapper — the Solid router
                         intercepts plain anchor clicks), Badge, Loading, EmptyState
  components/molecules/  small composed units: NavBar (orange top bar, app name left, logout link
                         when authenticated), PageHeader
                         (title left + primary action right), ListRow (card row, content left / pills right,
                         flex justify-between), FormField (label + input wrapper), RequireAuth (route guard)
  components/organisms/  page-level compositions: AccountList (account rows + empty state)
  Each component has its own colocated <Name>.test.tsx.
webapp/src/index.css     Tailwind CSS v4 (@import "tailwindcss") + @theme brand palette (brand-* = orange, the app's
                         primary color) + @layer component classes (btn-primary, input, card, badge, link)
webapp/src/**/*.test.ts(x)  vitest tests (jsdom); api client tests mock fetch, component tests mock ../api
```

- **Routing: @solidjs/router v2.** `App.tsx` exports the `routes` table; `AppRoutes` mounts
  `createRouter({ routes })` (browser history by default). Routes: `/login` and
  `/register` (public auth pages), `/` accounts list,
  `/accounts/new` create account, `/accounts/:id` account detail with movements and
  investments, `/accounts/:id/movements/new` create movement,
  `/accounts/:id/investments/new` create investment,
  `/accounts/:id/investments/:investmentId` investment detail with transactions,
  `/accounts/:id/investments/:investmentId/transactions/new` create transaction.
  There is no `<Route>`/`A` component in router v2: routes are plain objects with `path` +
  `component`, and links are plain anchors — use `RouterLink` (`src/components/atoms/RouterLink.tsx`,
  maps `to` to `href`). Navigate with `useNavigate`; page params via `useParams`.
  In tests, mount the exported `routes` with a memory history:
  `createRouter({ routes, history: memoryHistory(path) })`.
- **Auth.** `/login` and `/register` are public; every other route is wrapped with
  `withAuth(...)` in `App.tsx`, which mounts `RequireAuth`
  (`src/components/molecules/RequireAuth.tsx`) — no token means a redirect to `/login`.
  The JWT lives in `localStorage` (`token` key) and is managed in `src/api.ts`:
  `getToken()` (synchronous plain-variable read — Solid 2.0 flushes signal writes on a
  microtask, so don't read auth state straight from the signal), `setToken`/`clearToken`,
  `isAuthenticated()` (reactive read for components like the NavBar logout link),
  `login`/`register`/`logout`. The `request()` wrapper adds the `Authorization: Bearer`
  header and, on a 401 from a non-`/auth` path, clears the token and runs the handler
  set via `setUnauthorizedHandler` (wired by `RequireAuth` to navigate to `/login`).
  In `App.test.tsx` the `./api` mock keeps the auth functions real (localStorage-backed);
  `beforeEach` calls `api.setToken("test-token")` so guards let tests through.
- **UI kit: Tailwind CSS v4** (`tailwindcss` + `@tailwindcss/vite`, wired in `vite.config.ts`).
  Styling is utility classes in the JSX plus shared component classes (`btn-primary`, `input`,
  `card`, `badge`, `link`, ...) declared with `@layer components` + `@apply` in
  `src/index.css`. The Vite plugin for Solid is `@solidjs/vite-plugin` (`solid()`); mount with
  `render(() => <App />, root)` from `@solidjs/web` in `main.tsx`. tsconfig uses
  `"jsx": "preserve"` + `"jsxImportSource": "@solidjs/web"`.
- **Solid 2.0 notes:** `onMount`/`splitProps` no longer exist — the component body runs once
  on mount, so kick off data loading directly in the body; access `props.x` directly.
  Signal writes flush on a microtask, so in tests `await Promise.resolve()` after
  `fireEvent.input`/`fireEvent.change` before submitting a form.
- Tests: `pnpm test` (vitest run), `pnpm test:watch`. TDD applies here too: failing test first.
- E2E: `pnpm test:e2e` runs `e2e/smoke.mjs` — a self-contained Playwright smoke suite
  (headless Chromium) that starts the API itself (`go run ./cmd` with a temp `DB_PATH`,
  `JWT_SECRET` and `PORT`, default test ports 18080/15173, override with
  `E2E_API_PORT`/`E2E_WEB_PORT`) plus the Vite dev server, drives the real UI through
  the auth/account/movement flows and per-user isolation checks, then stops both
  servers and deletes the temp DB. Requires `npx playwright install chromium` once.
  Keep it separate from `pnpm test`.
- Component tests use `@solidjs/testing-library` (`render`, `screen`, `fireEvent`, `waitFor`),
  mock the `./api` module with `vi.mock` and assert on the mocked functions;
  API client tests stub `fetch` with `vi.stubGlobal`.
- Build/lint: `pnpm build` (tsc + vite build), `pnpm lint` (oxlint). Dev server: `pnpm dev` (:5173).
- The API sends permissive CORS headers (`Access-Control-Allow-Origin: *`) so the dev server
  can call it cross-origin.

## api/ — Architecture

Clean Architecture (hexagonal). Dependencies point inward only:
`cmd` -> `adapters` -> `usecases` -> `domain`. `domain` must not import anything from
the rest of the project.

```
api/cmd/             composition root: opens SQLite, builds repos + usecases, serves HTTP on :8080
api/adapters/database/  SQLite persistence: GORM models + repositories implementing usecase ports
api/adapters/rest/      HTTP handlers (stdlib http.ServeMux): one file per entity + router.go
api/usecases/           ports (interfaces) at package root, implementations in usecases/<entity>/,
                        generated fakes in usecases/usecasesfakes/
api/domain/             entities, value objects, enums — no project-internal dependencies
api/dtos/               input/output DTOs used by usecases
api/app_errors/         shared error types (e.g. ResourceNotFoundError)
```

### api/domain/

- One file per concept (`account.go`, `movement.go`, ...). Entities are plain structs
  with a doc comment on every field and a `NewX(...)` constructor.
- Value objects and enums live here too (`Money`, `Id`, `Currency`, `AccountType`,
  `MovementType`, ...). Enums are string types with a const block and a `ParseX(s string)` func.
- IDs: use `domain.Id` (uint, SQLite autoincrement) for all entities, including
  `Investment`/`InvestmentTransaction` (migrated off `uuid.UUID`). `Investment.AccountId`
  and `InvestmentTransaction.InvestmentId` are `domain.Id` FKs.
- `Money` is `int64` minor units: the last two digits are always the cents.
  `domain.ParseMoney("12.34")` parses a decimal string into minor units (used by the API).
- Investments: `Investment.CurrentValue` is derived, not stored user input — the
  `Get`/`List` investment usecases fetch the investment's transactions and call
  `inv.UpdateCurrentValue(txs)` before returning the DTO. `InvestmentTransaction.Quantity`
  is also `Money`-style (hundredths of a share), so ETF value = `Price * Quantity / 100`.

### api/usecases/

- Ports are interfaces in the root `usecases` package, one file per entity
  (`account_ports.go`, `movement_ports.go`). Each interface carries a
  `//counterfeiter:generate . XxxYyy` directive. Naming: `<Entity>Creator`,
  `<Entity>Updater`, `<Entity>Getter`, `<Entity>Lister`, `<Entity>Deleter`.
  Methods take `ctx context.Context` first, then `userId domain.Id` (except
  `AccountCreator.Create`, where the userId rides inside `domain.Account.UserId`).
  Child entities are scoped by their parent id
  (e.g. movement ports take `accountId`; investment-transaction ports take both
  `accountId` and `investmentId`, enforced in the repository via a subquery on
  `investments.account_id`). All scoping is enforced in the repositories:
  accounts filter on `user_id`, child rows via `account_id IN (SELECT id FROM
  accounts WHERE user_id = ?)` (see `adapters/database/ownership.go`), and child
  creates verify account ownership first. Updates take a `<Entity>Patch` struct with
  pointer fields (nil = leave unchanged) — partial updates.
- Implementations live in `usecases/<entity>/`, one usecase per file:
  `<verb>_<entity>_usecase.go`, package `<entity>`. Struct `XxxUseCase` holds the ports
  (private fields) plus a `*zap.Logger`; constructor `NewXxxUseCase(ports..., logger)`;
  single entrypoint `Execute(ctx context.Context, ...)`. Map between DTOs and domain
  models inside the usecase; log port calls with `logger.DebugContext(ctx, ...)`.
- Fakes for the ports are generated by counterfeiter into `usecases/usecasesfakes/`
  (`//go:generate go tool counterfeiter -generate` in `usecases/doc.go`). Never edit
  them by hand — run `go generate ./...` after changing a port.

### api/adapters/database/

- GORM models in `models.go` (all embed `gorm.Model`), SQLite via `gorm.io/driver/sqlite`.
- One repository per entity (`AccountRepository`, `MovementRepository`), constructed
  with `NewXxxRepository(db *gorm.DB)`, methods matching the ports exactly.
- Convert between layers with unexported helpers `dbXToDomainX` / `domainXToDBX`
  in the repository file.
- On `Get`/`Update`/`Delete` of a missing row return
  `app_errors.NewResourceNotFoundError("<Entity>", id.String())` (check the error from
  `First` or rows affected == 0). Partial updates use `clause.Assignments` with only the
  non-nil patch fields.

### api/adapters/rest/ (HTTP handlers)

- stdlib router (`net/http.ServeMux`, Go 1.22+ method+path patterns — no chi).
  One handler per entity (`account_handler.go`, `movement_handler.go`); each handler
  exposes `Register(mux *http.ServeMux, prefix string)`, and `router.go`'s `NewRouter`
  wires the prefixes. Path params are read with `r.PathValue(name)`.
- Routes: `POST /auth/register`, `POST /auth/login` (open, issue JWTs);
  `POST/GET /accounts`, `GET/PATCH/DELETE /accounts/{id}`, nested
  `POST/GET /accounts/{accountId}/movements`, `GET/PATCH/DELETE .../movements/{movementId}`,
  nested `POST/GET /accounts/{accountId}/investments`,
  `GET/PATCH/DELETE .../investments/{investmentId}` (numeric id param),
  and nested `.../investments/{investmentId}/transactions[/{transactionId}]`.
  Everything except `/auth/*` sits behind `AuthMiddleware` (`auth_middleware.go`):
  it validates the `Authorization: Bearer <jwt>` header (HS256, secret from the
  `JWT_SECRET` env var) and carries the user id in the request context
  (`ContextWithUserId` / `requireUserId` in `auth_context.go`); handlers read it
  and pass it to the usecases. Missing/invalid tokens get 401.
- Handlers depend on narrow interfaces matching the usecase `Execute` signatures
  (satisfied by the usecase structs). Request/response are JSON wire types defined in
  the handler file; money crosses the wire as a decimal string (`"25.99"`), converted
  with `domain.ParseMoney` / `Money.String()`. Empty money fields in transaction
  create requests mean zero (`parseMoneyParam`).
- Error mapping: `ResourceNotFoundError` -> 404, invalid body/params -> 400,
  `EmailAlreadyRegisteredError` -> 409, `InvalidCredentialsError` -> 401,
  anything else -> 500; error responses are `{"error": "..."}`.
- **Handler tests use the same pattern as usecase tests**: build the real usecase with a
  counterfeiter fake port (`account.NewCreateAccountUseCase(&usecasesfakes.FakeAccountCreator{}, logger)`),
  inject it into the handler, drive requests with `httptest`, and assert on the port via
  `XxxArgsForCall(0)` / `XxxReturns(...)`. Do not hand-write fake usecases.

### api/dtos/ and api/app_errors/

- DTOs are plain structs with `NewXxxDto(...)` constructors; read DTOs like
  `AccountDto` embed the domain entity.
- Application errors live in `app_errors` with `New...Error` constructors and an
  `Error()` method. Usecases propagate port errors unchanged (tests assert with
  `require.ErrorIs`).

## Testing — strict TDD (red -> green -> refactor)

1. Write the failing test first.
2. Implement the minimum to make it pass.
3. Refactor.

Every entity, usecase, repository and handler ships with tests; a feature is not done
without them.

- Test files use the external test package (`package account_test`, `package rest_test`, ...),
  `testing` + `github.com/stretchr/testify/require`, and `t.Run` subtests per scenario
  (happy path + error path).
- Usecase and handler tests fake the ports with `usecasesfakes.FakeXxx`, set behavior with
  `XxxReturns(...)`, and assert calls with `XxxArgsForCall(0)`. Logger:
  `zap.NewExample()` (or `zap.NewNop()` in handler tests); ctx: `context.TODO()`.
- Repository tests run against in-memory SQLite using the `getInMemoryDatabase(t, logger)`
  helper in `adapters/database/database_test.go` (`sqlite.Open(":memory:")` + `AutoMigrate`).
- Domain tests are plain unit tests.

## Commands (run from `api/`)

Verified with Go 1.27:

```
go build ./...
go test ./...
go vet ./...
go generate ./...   # regenerate counterfeiter fakes after changing ports
go run ./cmd        # serve the API on :8080 (SQLite file: tracker.db);
                    # override with PORT / DB_PATH / JWT_SECRET env vars
```

## Tracking — GitHub Projects

- Work on this repo is tracked in the GitHub Project **"Personal Finance Tracker"**
  (use `gh project list --owner PedroDBFlores` to find it, then `gh project item-list`
  / `gh project item-add` / `gh project item-edit` to manage items).
- This needs the **`gh` CLI installed and authenticated** (`gh auth status`), with the
  `read:project` (and `project` for writes) token scopes — if missing, run
  `gh auth refresh -s read:project -s project`.
  When asked about project-level status on GitHub, use `gh project ...` commands —
  and if `gh` is not installed, not logged in, or lacks the project scopes, say so
  explicitly instead of guessing.

## Housekeeping

- Schema changes happen in `api/adapters/database/models.go` (AutoMigrate).
- On startup, pre-auth accounts (`user_id = 0`) are attached to a legacy user so
  existing local data keeps working (`api/cmd/migrate.go`); its credentials come
  from `LEGACY_USER_EMAIL` / `LEGACY_USER_PASSWORD` (defaults logged as a warning).
- The composition root in `api/cmd` opens SQLite directly via
  `gorm.Open(sqlite.Open("tracker.db"), ...)` + `AutoMigrate`.
- `*.db` files are gitignored.
- Git: work on `main`, short imperative commit messages.
