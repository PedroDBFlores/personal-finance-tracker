This section describes the static structure of the Personal Finance Tracker, decomposed
into building blocks from the top level down to the internals of the two main
artifacts (the Go API and the SolidJS webapp). Dependencies always point inward:
outer blocks depend on inner blocks, never the other way around.

## 5.1 Level 1 — Overall System

```mermaid
flowchart TB
    subgraph webapp["Webapp (SolidJS SPA, served by Vite)"]
        ui["UI components + pages"]
        client["API client (api.ts)"]
        ui --> client
    end
    subgraph api["API (Go, Clean Architecture)"]
        rest["adapters/rest"]
        usecases["usecases"]
        domain["domain"]
        rest --> usecases --> domain
    end
    db[("SQLite database")]

	client -- HTTP --> rest
    usecases --> db
```

| Building block | Responsibility                                                                                              | Interfaces / technology                                        |
| -------------- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Webapp         | Single-page UI for managing accounts, movements, investments and transactions; talks to the API over HTTP only | SolidJS 2.0 + Vite + TypeScript + Tailwind CSS v4, @solidjs/router v2 |
| API            | REST API exposing CRUD for accounts, movements, investments and investment transactions; owns all business rules and persistence | Go stdlib `http.ServeMux`, GORM + SQLite                            |
| Database       | Persistence of all entities                                                                                  | SQLite file (`tracker.db`, path overridable via `DB_PATH`)      |

## 5.2 Level 2 — API (Clean Architecture / hexagonal)

The API is layered so that `domain` has no project-internal dependencies and every
outer layer depends only on the layer inside it:

```mermaid
flowchart LR
    cmd["cmd (composition root)"] --> rest["adapters/rest"]
    cmd --> database["adapters/database"]
    rest --> usecases["usecases"]
    database --> usecases
    usecases --> domain["domain"]
    usecases --> dtos["dtos"]
    usecases --> app_errors["app_errors"]
```

| Building block       | Responsibility                                                                                                                                          |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd`                | Composition root: opens SQLite, runs `AutoMigrate`, wires repositories into usecases into handlers, serves HTTP on `:8080`                              |
| `adapters/rest`      | HTTP layer: one handler per entity (`account`, `movement`, `investment`, `investment_transaction`) + `router.go` wiring prefixes on a stdlib `ServeMux` (Go 1.22+ method+path patterns). JSON wire types; money crosses the wire as a decimal string. Maps `ResourceNotFoundError`→404, invalid input→400, else→500 |
| `adapters/database`  | Persistence: GORM models (`models.go`) + one repository per entity implementing the usecase ports. Partial updates via `clause.Assignments`; missing rows → `ResourceNotFoundError` |
| `usecases`           | Application layer: ports (interfaces, one file per entity, e.g. `account_ports.go`) at package root; implementations in `usecases/<entity>/`, one usecase per file with a single `Execute(ctx, ...)` entrypoint. Child entities are scoped by parent id (e.g. movements by `accountId`, transactions by `accountId` + `investmentId`) |
| `domain`             | Core: entities (`Account`, `Movement`, `Investment`, `InvestmentTransaction`) with validating `NewX(...)` constructors; value objects (`Money` as int64 minor units, `Id`, `Currency`, `YearMonth`) and enums (`AccountType`, `MovementType`, `InvestmentType`, `InvestmentTransactionType`) with `ParseX` funcs. No project-internal imports |
| `dtos`               | Plain input/output structs exchanged between usecases and adapters; read DTOs embed the domain entity |
| `app_errors`         | Shared error types (e.g. `ResourceNotFoundError`) propagated unchanged through the layers |

### Level 3 — Domain entities

| Entity                   | Key fields                                                                                                                            |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------- |
| `Account`                | `Id`, `Name`, `Type` (bank/brokerage/credit card), `Currency` (USD/EUR/GBP), `CreatedAt`                                                |
| `Movement`               | `Id`, `AccountId`, `Type` (credit/debit), `Amount` (`Money`), `Description`, `Date`                                                    |
| `Investment`             | `Id`, `AccountId`, `Name`, `Type`, `CurrentValue` (derived from its transactions via `UpdateCurrentValue`, not stored user input)     |
| `InvestmentTransaction`  | `Id`, `InvestmentId`, `Type` (buy/sell/deposit/withdraw), `Price`, `Quantity` (hundredths of a share, so ETF value = `Price * Quantity / 100`), `Date` |

## 5.3 Level 2 — Webapp (Atomic Design)

```mermaid
flowchart TB
    subgraph webapp["webapp/src"]
        app["App.tsx (routes table + layout)"]
        pages["pages/ (one component per route)"]
        organisms["components/organisms/"]
        molecules["components/molecules/"]
        atoms["components/atoms/"]
        api["api.ts (typed fetch client)"]
        app --> pages --> organisms --> molecules --> atoms
        pages --> api
    end
    api -- "HTTP/JSON" --> ext["API :8080"]
```

| Building block              | Responsibility                                                                                                                                          |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `api.ts`                    | Typed API client: fetch wrapper, `ApiError` with HTTP status, base URL from `VITE_API_URL` (default `http://localhost:8080`). The only module that talks to the API |
| `App.tsx` / `main.tsx`      | Route table (plain objects, `@solidjs/router` v2 — no `<Route>`/`<A>` components; links are plain anchors via the `RouterLink` atom) and app layout (`NavBar` + `<main>`) |
| `pages/`                    | One page component per route: `AccountsPage`, `NewAccountPage`, `AccountDetailPage`, `NewMovementPage`, `NewInvestmentPage`, `NewInvestmentTransactionPage`, `InvestmentDetailPage` |
| `components/atoms/`         | Single-purpose blocks: `RouterLink`, `Badge`, `Loading`, `EmptyState`                                                                                   |
| `components/molecules/`     | Small compositions: `NavBar`, `PageHeader`, `ListRow`, `FormField`                                                                                       |
| `components/organisms/`     | Page-level compositions: `AccountList`, `MovementMonthBrowser`                                                                                           |

Shared styling lives in `index.css` as Tailwind v4 component classes (`btn-primary`,
`input`, `card`, `badge`, `link`) over a brand-orange `@theme` palette. Each component
has a colocated `<Name>.test.tsx` (vitest + jsdom, API module mocked).
