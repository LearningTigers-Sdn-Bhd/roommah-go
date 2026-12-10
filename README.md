<div align="center">

# Roommah

**Property management for Airbnb hosts, homestays, serviced apartments and the companies that run units for owners.**

Bookings, channels, owners, cleaning and guest self check-in in one system. Built for Malaysia and Southeast Asia first.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Laravel for Go](https://img.shields.io/badge/Laravel%20for%20Go-v0.3.0%20beta-FF2D20?logo=laravel&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-8-DC382D?logo=redis&logoColor=white)
<br>
![Inertia](https://img.shields.io/badge/Inertia-3-9553E9?logo=inertia&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)
![Tailwind CSS](https://img.shields.io/badge/Tailwind%20CSS-4-06B6D4?logo=tailwindcss&logoColor=white)
![Vite Plus](https://img.shields.io/badge/Vite%20Plus-1.8-646CFF?logo=vite&logoColor=white)
<br>
![shadcn/ui](https://img.shields.io/badge/shadcn%2Fui-Nova%20%C2%B7%20Base%20UI-000000?logo=shadcnui&logoColor=white)
![coss ui](https://img.shields.io/badge/coss%20ui-registry-111111)
![Motion](https://img.shields.io/badge/Motion-14-FFF312?logo=framer&logoColor=black)
![Lucide](https://img.shields.io/badge/icons-Lucide-F56565?logo=lucide&logoColor=white)

</div>

---

## Contents

- [What Roommah is](#what-roommah-is)
- [Features](#features)
- [Tech stack](#tech-stack)
- [Before you start](#before-you-start)
- [First-time setup](#first-time-setup)
- [Daily development](#daily-development)
- [Command reference](#command-reference)
- [Checks before you push](#checks-before-you-push)
- [Project layout](#project-layout)
- [How to contribute](#how-to-contribute)
- [Working with AI agents](#working-with-ai-agents)
- [Roadmap](#roadmap)
- [Documentation map](#documentation-map)
- [Troubleshooting](#troubleshooting)

## What Roommah is

Roommah is a property management system (PMS) for short-term rentals: Airbnb hosts, homestays, serviced apartments, and the companies that run units for their owners.

- **Units and owners first.** Most units belong to an owner who gets a share of the revenue and a monthly statement.
- **Channels lead.** Most bookings come from Airbnb and Booking.com through a channel manager (Channex), plus a direct booking engine.
- **No front desk.** Guests check in themselves: online pre-check-in, door PINs (TTLock) and a guest stay page.
- **Cleaning turnovers** between stays instead of daily housekeeping.
- **Malaysian rules built in:** MYR, SST and tourism tax, police and non-national guest registers, Curlec payments, PDPA.

See [docs/overview.md](docs/overview.md) and the full [feature inventory](docs/features.md).

## Features

| Area | What works today |
| --- | --- |
| Accounts and security | Login, password reset, TOTP two-factor, new-device email codes, platform admins, activity log |
| Properties and staff | Property settings, roles and permissions, staff invitations, property groups, catalogues (charge items, taxes, payment methods) |
| Onboarding | Owner self sign-up, guided setup, sample test drive, go-live review by platform admins |
| Inventory and rates | Unit types, units, blocks, rate plans, daily rates and calendar, length-of-stay discounts, availability |
| Reservations and guests | Bookings, booking sources, guest profiles, encrypted ID documents, PDPA privacy tools |
| Folio and payments | Immutable ledger, nightly charges, invoices, voids, refunds, Curlec online payments with queued webhooks |
| Night audit | Business dates, readiness checks, automatic nightly posting, statistics snapshot |
| Front office | Dashboard, stay calendar with drag-to-move, arrivals, departures and in-house lists |
| Cleaning | Turnover tasks, cleaner board, inspections |
| Guest communication | Queued guest emails and templates, mail log, staff notifications |
| Guest self-service | Signed pre-check-in links, registration cards with signatures, guest stay page and concierge |
| Channels | Channex channel manager, Airbnb, ARI sync, booking import with overbooking handling |
| Door locks | TTLock timed passcodes sent to guests |
| Owners | Unit owners and shares, encrypted bank accounts, owner portal, property costs, monthly statements, payouts |
| Legal reports | Guest register for police, non-national guests, tourism tax, logged CSV exports |
| Direct bookings | Booking engine with Curlec checkout, holds, cancellation policies and refunds, property microsite, API-only mode for a property's own website |
| Billing and accounting | Commission fees, LHDN MyInvois e-invoices, Bukku accounting journal push |
| Reservation and folio depth | Group bookings, add-ons, payment schedules, derived rates, child prices, routing rules, moves and splits, folio discounts, tax waivers, opening balances, guest matching and merge |
| City ledger | Companies, AR invoices and credit notes, AR payments and allocation, credit control, company portal, company billing sync |
| Reports and operations | Reports with charts and CSV exports, guest requests, group mode, platform extras and partners |
| Hotel extras | Dorm beds, meals and meal counts, packages, day use |
| API and AI | API tokens, idempotent API writes, outgoing webhooks, AI assistant with threads, usage caps and evals |
| Kiosks and hardware (server side) | Kiosk pairing, check-in and door PINs, MyKad reader ingest, eLock and Keyport card jobs |
| Resort extras | Boat routes, sailings and the boat board, land transfers and van runs, boat and transfer manifests, facility and activity bookings, events with their own folios, guides and boats |

## Tech stack

| Layer | Choice | Notes |
| --- | --- | --- |
| Language | Go 1.27 | |
| Framework | [Laravel for Go](https://laravel.com/go/docs) `go.laravel.com` v0.3.0 | **Beta.** APIs may change before 1.0. Docs ship inside the module (see [below](#framework-docs-offline)) |
| Database | PostgreSQL 18 | The DB user needs `CREATEDB`: tests create their own copies |
| Cache and sessions | Postgres locally, Redis 8 in production | Production cache falls back to Postgres if Redis is down. Sessions are encrypted |
| Queue | PostgreSQL | Jobs are sent only after their transaction commits |
| Frontend | Inertia 3, React 19, TypeScript 5.9 | Pages in `resources/js/pages/` |
| Styling | Tailwind CSS 4 | Semantic tokens only, see [DESIGN.md](DESIGN.md) |
| Components | shadcn/ui (Nova, Base UI) + coss ui | Installed with the shadcn CLI into `resources/js/components/ui/` |
| Motion | `motion` | Short transitions, respects reduced motion |
| Icons | Lucide | |
| Build | Vite Plus (`vp`) | Also runs lint and format (`npm run check`) |
| Hot reload (Go) | air | Started by `laravel dev` |
| CI | GitHub Actions | `.github/workflows/tests.yml`, `audit.yml` |

## Before you start

Install these once:

| Tool | Version | Check | Get it |
| --- | --- | --- | --- |
| Go | 1.27 or newer | `go version` | [go.dev/dl](https://go.dev/dl) |
| Node.js | 22.18+, 24.11+ or 26+ | `node -v` | [nodejs.org](https://nodejs.org) |
| PostgreSQL | 18 | `pg_isready` | [DBngin](https://dbngin.com), [Postgres.app](https://postgresapp.com) or Homebrew |
| Laravel CLI | 0.4 or newer | `laravel --version` | [laravel.com/go/docs/installation](https://laravel.com/go/docs/installation) |
| Git + GitHub access | — | `git --version` | Ask the team lead for repo access |
| Redis (optional locally) | 8 | `redis-cli ping` | Production only by default. Homebrew (`brew install redis`), or `apt install redis-server` in WSL |

The `laravel` CLI is optional: every command also runs as `go run . <command>`.

If `laravel --version` prints something else, another `laravel` binary (for example the PHP installer) is first on your `PATH`. The [installation guide](https://laravel.com/go/docs/installation) explains how to fix it.

## First-time setup

Run these once, in order, from the project folder.

1. Clone the repo and enter it.

   ```bash
   git clone git@github.com:LearningTigers-Sdn-Bhd/roommah.git roommah
   ```

   ```bash
   cd roommah
   ```

2. Install frontend packages. `.npmrc` blocks install scripts and package versions younger than 7 days.

   ```bash
   npm install
   ```

3. Create your env file.

   ```bash
   cp .env.example .env
   ```

4. Open `.env` and set:

   ```dotenv
   APP_NAME=Roommah
   DATABASE_URL=postgres://postgres@127.0.0.1/db_dev_roommah
   ```

   Change the user, password or port in `DATABASE_URL` to match your Postgres. Redis is not needed locally: `.env.example` runs sessions, cache and queue on Postgres. To use Redis, set `SESSION_DRIVER=redis`, `CACHE_STORE=failover` and `REDIS_URL`.

5. Generate the app key. It encrypts cookies and sessions, so never share or commit it.

   ```bash
   laravel key:generate
   ```

6. Create the tables. If the database does not exist yet, `migrate` offers to create it. Run this before `laravel dev`: sessions and cache live in Postgres, so the app cannot serve a page without the `sessions` and `cache` tables.

   ```bash
   laravel migrate
   ```

7. Start everything (web server, queue worker and Vite).

   ```bash
   laravel dev
   ```

   > **Windows:** Redis has no native Windows build, so keep the Postgres defaults above. `ERR_CONNECTION_REFUSED` in the browser means `laravel dev` is not running.

8. Open [http://localhost:8000](http://localhost:8000). Open [http://localhost:8000/design](http://localhost:8000/design) to see the themes.

9. Check your setup passes the same checks as CI. See [Checks before you push](#checks-before-you-push).

## Daily development

```bash
laravel dev
```

`laravel dev` runs the app and Vite together. It works the same on Windows, Linux and macOS. The app side compiles once and starts the server and the queue worker from that binary:

| Process | What it does | Run it alone |
| --- | --- | --- |
| Server | Go web server on port 8000. Rebuilds and restarts when a `.go` file, `go.mod`, `go.sum` or `.env` changes | `npm run dev:app` (also starts the queue) |
| Queue | Runs queued jobs. Restarts with the server | `npm run dev:app` |
| Vite | Serves frontend assets with hot reload | `npm run dev:vite` |

After you change `.env`, the server restarts by itself. After you add a migration, run `laravel migrate`.

## Command reference

Laravel for Go is new, and its commands differ from Laravel PHP. There is no `php artisan`: use `laravel <command>` or `go run . <command>`. Run `laravel list` for the full list.

### Running the app

| Task | Command |
| --- | --- |
| Start server, queue and Vite | `laravel dev` |
| Start only the server (no hot reload) | `laravel serve` |
| Process queued jobs | `laravel queue:work` |
| Run the scheduler every minute | `laravel schedule:work` |
| Start the WebSocket server (Reverb) | `laravel reverb:start` |
| Maintenance mode on / off | `laravel down` / `laravel up` |

### Database

| Task | Command |
| --- | --- |
| Run pending migrations | `laravel migrate` |
| Show migration status | `laravel migrate:status` |
| Drop every table and migrate again (**deletes all data**) | `laravel migrate:fresh` |
| Seed the database | `laravel db:seed` |
| Dump the schema to a file | `laravel schema:dump` |

Migrations are forward-only. There is no rollback command; fix a mistake with a new migration.

### Generating code

| Task | Command |
| --- | --- |
| New migration | `laravel make:migration create_units_table` |
| New queued job | `laravel make:job SyncChannelRates` |
| New console command | `laravel make:command SendOwnerStatements` |

Laravel for Go does **not** auto-discover files. Every job, listener, workflow, command and migration must be listed in its `All` slice (`jobs.All`, `listeners.All`, `migrations.All`, ...). The `make:` commands do this for you. If you create a file by hand, register it, or it silently does nothing.

### Inspecting

| Task | Command |
| --- | --- |
| List routes | `laravel route:list` |
| List scheduled tasks | `laravel schedule:list` |
| List failed jobs / retry them | `laravel queue:failed` / `laravel queue:retry` |
| List workflow runs | `laravel workflow:list` |
| Clear the cache | `laravel cache:clear` |

### Frontend and UI

| Task | Command |
| --- | --- |
| Build assets for production | `npm run build` |
| Lint and format check | `npm run check` |
| Fix lint and format | `npm run check:fix` |
| TypeScript check | `npm run types:check` |
| Add a coss ui component | `npx shadcn add @coss/<name>` (for example `@coss/dialog`) |
| Add a shadcn component | `npx shadcn add <name>` |

### Go

| Task | Command |
| --- | --- |
| Run every test | `laravel test` |
| Test only what you changed (fast) | `laravel test simple` |
| Run every check, then every test | `laravel test full` |
| Run one domain's tests | `laravel test booking` |
| Run one test | `laravel test platform --run TestTheWelcomePageRenders` |
| Test when the app does not compile | `go run ./scripts/test` |
| Run tests without the cache (after changing `.env`) | `go test -p 4 -count=1 ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Size limits (optional) | `npm run check:size` |

### Framework docs (offline)

The `go.laravel.com` module ships the full docs for the exact installed version. Read these before guessing an API:

```bash
go list -m -f "{{.Dir}}" go.laravel.com
```

Start with `docs/documentation.md` in the folder it prints.

## Checks before you push

Run everything locally first, so CI never goes red after a push.

```bash
laravel test full
```

It runs the same checks as CI: Go format, `go vet`, frontend lint, TypeScript, the frontend build, then every test. It stops at the first failed check.

While you work, `laravel test simple` is faster. It compares your code with `origin/main` and runs only the test domains your changes are likely to break. It can miss a test that reaches your change indirectly, so do a full run before you push. Changes to migrations, `bootstrap/`, `guards/` or `go.mod` run every test.

Tests use their own database copies (`db_dev_roommah_test_1`, `_2`, ...), never your dev data.

### Size limits

No god files and no god functions. `npm run check:size` reports what is over a limit. It is optional: `laravel test` and CI do not run it.

| Thing | Soft | Hard |
| --- | --- | --- |
| Go file | 250 lines | 400 lines |
| Go test file | 400 lines | 700 lines |
| Go function | 40 lines | 70 lines |
| TS / TSX file | 200 lines | 300 lines |

A real exception needs a `// why: <reason>` comment. Details in [AGENTS.md](AGENTS.md#size-limits-no-god-files-no-god-functions).

## Project layout

```
roommah/
├── bootstrap/app.go        App wiring: routes, middleware, drivers, migrations, jobs, commands
├── routes/                 web.go, api.go, channels.go
├── actions/                Business logic, one package per domain (core, access, inventory, ledger, booking, ...)
├── handlers/               Request handlers grouped by domain, one package per resource (Index, Show, Store, ...)
├── guards/                 Request guards: property access, permissions, owner portal, guest links
├── models/                 Models, their enums and their policies
├── services/               Wires config into services.New (services.From(ctx))
├── integrations/           API clients: curlec/, channex/, ttlock/
├── jobs/  events/  listeners/  commands/
├── database/               migrations/, seeders/, factories/, schema/
├── resources/
│   ├── css/app.css         Tokens and the 6 colour themes
│   ├── views/app.html      Root HTML (applies the saved theme before first paint)
│   └── js/
│       ├── pages/          Inertia pages (Module/Page.tsx)
│       ├── components/ui/  shadcn and coss ui components (CLI-managed)
│       ├── components/pms/ Shared Roommah components
│       └── lib/            Helpers (cn, appearance)
├── tests/feature/          HTTP feature tests, one package per domain
├── tests/fixtures/         Helpers shared by several test packages
├── tests/architecture/     Layout rules checked by tests
├── scripts/test/           The `laravel test` runner
├── scripts/heavy/          Runs one heavy command at a time
├── scripts/sizecheck/      The optional size-limit check
├── docs/                   Overview, features, roadmap, decisions, specs
├── .agents/skills/         Framework skills for AI agents
├── AGENTS.md               Rules for agents and people (CLAUDE.md points here)
└── DESIGN.md               UI contract and themes
```

## How to contribute

### Your first week

1. Finish [First-time setup](#first-time-setup) and get every check green.
2. Read, in this order:
   1. [AGENTS.md](AGENTS.md): the rules. Architecture, size limits, what needs approval, definition of done.
   2. [docs/overview.md](docs/overview.md): what Roommah is and the mistakes to avoid.
   3. [DESIGN.md](DESIGN.md): before any UI work.
   4. [docs/roadmap.md](docs/roadmap.md): what we build next.
3. Skim the [Laravel for Go docs](#framework-docs-offline): `structure.md`, `handlers.md`, `models.md`, `testing.md`, `inertia.md`.
4. Pick a task from the current milestone with the team lead.

### How to build a feature

1. **Find it** in [docs/features.md](docs/features.md) and check its scope label.
2. **Read the reference docs** for that module (the path is in [AGENTS.md](AGENTS.md)). Port the behaviour, never the code.
3. **Write the spec** in `docs/specs/<feature>.md` from [the template](docs/specs/_template.md). Every money rule gets real numbers. Get it agreed before coding.
4. **Build it** in Go, following [AGENTS.md](AGENTS.md) and the skills in `.agents/skills/`. Match the existing pages and components.
5. **Test it.** Cover each money rule with a Go test that uses the reference numbers.
6. **Update the docs** in the same change: the spec, the row in `features.md`, and `decisions.md` if you decided something.
7. **Run every check** in [Checks before you push](#checks-before-you-push).

### Rules that are easy to miss

- Every query is scoped by property.
- Money is `numeric.Decimal`, never `float64`.
- The ledger is immutable: corrections are reversal lines, never edits.
- Every automatic posting has a unique idempotency key.
- Register every job, listener, command and migration in its `All` slice.
- Ask before adding a Go module or npm package, or a new top-level folder.

### Branches, commits and pull requests

- Branch from `main`: `feat/<short-name>`, `fix/<short-name>`, `docs/<short-name>`.
- Follow [Conventional Commits](AGENTS.md#commits): `<type>(<scope>): <summary>`, for example `feat(units): add unit types` or `fix(owner-statements): round owner share to the sen`.
- Open a pull request into `main`. Describe what changed, how you verified it (the commands), and what is still open.
- CI must be green before merge.
- Never commit `.env`, keys, tokens or customer data.

## Working with AI agents

Claude Code, Codex, Cursor, Amp and other agents read [AGENTS.md](AGENTS.md) (`CLAUDE.md` imports it) and load the skills in `.agents/skills/` on demand:

| Skill | For |
| --- | --- |
| `writing-laravel-go-apps` | Finding the version-matched docs, handlers, structure |
| `database-and-models` | Models, migrations, queries, factories |
| `validation-and-input` | Typed request input and validation |
| `auth-and-authorization` | Login, sessions, policies |
| `queues-and-workflows` | Jobs, workflows, events, scheduling |
| `testing-laravel-go-apps` | Feature tests and fakes |
| `inertia-frontend` | Inertia pages, forms, shared props |
| `upgrading-laravel-go` | Upgrading `go.laravel.com` |

Agents must read the installed framework docs instead of guessing from Laravel PHP. Review agent work against the same checks as human work.

## Roadmap

From [docs/roadmap.md](docs/roadmap.md). Feature scope from [docs/features.md](docs/features.md).

- [x] Core ledger: bookings, nightly charges, payments and folio on the Laravel for Go beta
- [x] Foundation: accounts and two-factor, properties, staff and roles, catalogues, activity log
- [x] Inventory and bookings: units, rates, availability, guests, reservations, folio, Curlec payments, night audit
- [x] Short-term-rental core: Channex with Airbnb, owners and statements, TTLock, pre-check-in, concierge, stay calendar, cleaning, legal reports
- [x] Onboarding and go-live review
- [x] Direct booking engine and microsite
- [x] Commission fees, e-invoice (LHDN MyInvois) and accounting journal
- [x] Reports, charts and exports, guest requests, group mode
- [x] Platform extras and partners
- [x] Reservation and folio depth
- [x] City ledger and company portal
- [x] Beds, meals, packages and day use
- [x] Webhooks, API tokens and AI assistant
- [x] Kiosks, MyKad reading and eLock, server side
- [x] Transportation and boats, facilities and events
- [ ] Finish the system: feature sweep, dependency alerts, staging with sandbox integrations, browser pass
- [ ] Backlog: POS, and the kiosk, Keyport and MyKad client apps
- [ ] New rental features: iCal sync, security deposits, cleaner app, automated guest messages, unified inbox, dynamic pricing, owner blocks, mid-term stays

Open decisions are listed in [docs/decisions.md](docs/decisions.md#open).

## Documentation map

| File | What it holds |
| --- | --- |
| [AGENTS.md](AGENTS.md) | Rules for agents and people: porting, architecture, size limits, approvals, definition of done |
| [DESIGN.md](DESIGN.md) | UI contract, components, themes |
| [docs/overview.md](docs/overview.md) | Product background, stack, what to avoid, glossary |
| [docs/features.md](docs/features.md) | Every feature with its scope and status |
| [docs/roadmap.md](docs/roadmap.md) | Build order and open questions |
| [docs/decisions.md](docs/decisions.md) | Decisions made and still open |
| [docs/production.md](docs/production.md) | Notes for running in production: build, memory, workers, database |
| [docs/specs/](docs/specs/) | One spec per feature, from `_template.md` |

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `laravel: command not found` | Install the Laravel CLI, or use `go run . <command>` |
| `laravel` runs the PHP installer | Another `laravel` is first on your `PATH`. Put the Laravel for Go CLI first |
| `migrate` cannot connect | Check Postgres is running (`pg_isready`) and `DATABASE_URL` in `.env` |
| Sessions fail or `connection refused` on port 6379 | Set `SESSION_DRIVER=database` and `CACHE_STORE=database` in `.env`, or start Redis (`brew services start redis`, or `sudo service redis-server start` in WSL) and check `REDIS_URL` |
| Tests fail with "permission denied to create database" | Give your Postgres user `CREATEDB` |
| Tests pass but should not after an `.env` change | Go cached the result. Run `go test -p 4 -count=1 ./...` |
| A new job, listener or command does nothing | It is not registered in its `All` slice |
| Page shows old styles | Check `laravel dev` (Vite) is running, then hard-refresh |
| Port 8000 already in use | Another `laravel dev` (a second Roommah or another project) is running. Stop it first |
| Mac slows down, freezes or reboots during builds | Too many Go builds at once (often several dev servers or AI agents). Run one `laravel dev`, test with `go test -p 4 ./...`, and add `export GOFLAGS=-p=4` to `~/.zshrc`. See "Protect the developer machine" in `AGENTS.md` |
| `npm install` refuses a package | `.npmrc` blocks versions younger than 7 days. For an urgent security fix: `npm install <pkg>@<version> --min-release-age=0` |

## License

Proprietary. Internal to the company. The `LICENSE.md` file came with the framework scaffold and is still to be replaced.
