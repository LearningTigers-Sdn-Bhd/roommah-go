<div align="center">

# Roommah

**Property management for Airbnb hosts, homestays, serviced apartments and the companies that run units for owners.**

The short-term-rental sibling of [Estatell](../estatell/estatell) (hotels, hostels, resorts). Built for Malaysia and Southeast Asia first.

![Status](https://img.shields.io/badge/status-setup%20done%2C%20spike%20next-orange)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Laravel for Go](https://img.shields.io/badge/Laravel%20for%20Go-v0.2.0%20beta-FF2D20?logo=laravel&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16%2B-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-optional-DC382D?logo=redis&logoColor=white)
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
- [Status](#status)
- [Tech stack](#tech-stack)
- [Before you start](#before-you-start)
- [First-time setup](#first-time-setup)
- [Daily development](#daily-development)
- [Command reference](#command-reference)
- [Checks before you push](#checks-before-you-push)
- [Project layout](#project-layout)
- [How to contribute](#how-to-contribute)
- [Working with AI agents](#working-with-ai-agents)
- [Milestones](#milestones)
- [Documentation map](#documentation-map)
- [Troubleshooting](#troubleshooting)

## What Roommah is

The company split its products by sector:

| Product | For | Stack |
| --- | --- | --- |
| [Estatell](../estatell/estatell) | Hotels, hostels, resorts | Laravel PHP 13, Inertia, React |
| **Roommah** | Airbnb hosts, homestays, serviced apartments, rental management companies | Laravel for Go, Inertia, React |

Roommah starts from Estatell's feature set and changes it for short-term rentals:

- **Units and owners first.** Most units belong to an owner who gets a share of the revenue and a monthly statement.
- **Channels lead.** Most bookings come from Airbnb and Booking.com through a channel manager (Channex).
- **No front desk.** Guests check in themselves: online pre-check-in, door PINs (TTLock) and a guest app.
- **Cleaning turnovers** between stays instead of daily housekeeping.

Roommah **ports features, not code**. Estatell's docs and tests are the spec. The Go code is written fresh. See [docs/overview.md](docs/overview.md) and the full [feature inventory](docs/features.md).

## Status

| Area | State |
| --- | --- |
| Project scaffold (Laravel for Go, Inertia, React) | Done |
| Agent rules, design contract, feature inventory, roadmap | Done |
| UI foundation: shadcn + coss ui + motion, 6 colour themes, light/dark/system | Done. Preview at `/design` (local only) |
| CI (tests, lint, types, size limits, audits) | Done; first run happens on the first push |
| Phase 0 spike (listing → booking → payment) | **Next** |
| Product features | Not started |

## Tech stack

| Layer | Choice | Notes |
| --- | --- | --- |
| Language | Go 1.27 | |
| Framework | [Laravel for Go](https://laravel.com/go/docs) `go.laravel.com` v0.2.0 | **Beta.** APIs may change before 1.0. Docs ship inside the module (see [below](#framework-docs-offline)) |
| Database | PostgreSQL 16+ | The DB user needs `CREATEDB`: tests create their own copies |
| Cache, sessions, queues | Database by default; Redis optional | Set in `.env` |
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
| PostgreSQL | 16 or newer | `pg_isready` | [DBngin](https://dbngin.com), [Postgres.app](https://postgresapp.com) or Homebrew |
| Laravel CLI | 0.4 or newer | `laravel --version` | [laravel.com/go/docs/installation](https://laravel.com/go/docs/installation) |
| Git + GitHub access | — | `git --version` | Ask the team lead for repo access |
| Redis | optional | `redis-cli ping` | Only if you switch a driver to Redis |

The `laravel` CLI is optional: every command also runs as `go run . <command>`.

If `laravel --version` prints something else, another `laravel` binary (for example the PHP installer) is first on your `PATH`. The [installation guide](https://laravel.com/go/docs/installation) explains how to fix it.

## First-time setup

Run these once, in order, from the project folder.

1. Clone the repo and enter it.

   ```bash
   git clone <repo-url> roommah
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

   Change the user, password or port in `DATABASE_URL` to match your Postgres.

5. Generate the app key. It encrypts cookies and sessions, so never share or commit it.

   ```bash
   laravel key:generate
   ```

6. Create the tables. If the database does not exist yet, `migrate` offers to create it.

   ```bash
   laravel migrate
   ```

7. Start everything (web server, queue worker and Vite).

   ```bash
   laravel dev
   ```

8. Open [http://localhost:8000](http://localhost:8000). Open [http://localhost:8000/design](http://localhost:8000/design) to see the themes.

9. Check your setup passes the same checks as CI. See [Checks before you push](#checks-before-you-push).

## Daily development

```bash
laravel dev
```

`laravel dev` runs three processes together:

| Process | What it does | Run it alone |
| --- | --- | --- |
| Server | Go web server on port 8000. Rebuilds and restarts when a `.go` file, `go.mod`, `go.sum` or `.env` changes | `npm run dev:server` |
| Queue | Runs queued jobs. Restarts with the server | `npm run dev:queue` |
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
| Run all tests | `go test ./...` |
| Run one test | `go test ./tests/feature -run TestTheWelcomePageRenders` |
| Run tests without the cache (after changing `.env`) | `go test -count=1 ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Size limits | `npm run check:size` |

### Framework docs (offline)

The `go.laravel.com` module ships the full docs for the exact installed version. Read these before guessing an API:

```bash
open "$(.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh)"
```

Start with `documentation.md` in that folder.

## Checks before you push

CI runs all of these. Run them locally first, so CI never goes red after a push.

```bash
gofmt -l .
```

```bash
go vet ./...
```

```bash
go test ./...
```

```bash
npm run check:size
```

```bash
npm run check
```

```bash
npm run types:check
```

```bash
npm run build
```

`gofmt -l .` must print nothing. Tests use their own database copies (`db_dev_roommah_test_1`, `_2`, ...), never your dev data.

### Size limits

No god files and no god functions. `npm run check:size` fails on a hard limit:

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
├── handlers/               Request handlers, one package per resource (Index, Show, Store, ...)
├── models/                 Models, their enums and their policies
├── services/               App services, built in services.New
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
├── tests/feature/          HTTP feature tests
├── scripts/sizecheck/      The size-limit check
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

1. **Find it** in [docs/features.md](docs/features.md). Check its scope label. Do not start a **Decide** feature until the user has decided.
2. **Read the Estatell source**: its doc in `../estatell/estatell/docs/`, its tests, and its code for behaviour only.
3. **Write the spec** in `docs/specs/<feature>.md` from [the template](docs/specs/_template.md). Every money rule gets real numbers. Get it agreed before coding.
4. **Build it** in Go, following [AGENTS.md](AGENTS.md) and the skills in `.agents/skills/`. You may copy and adapt Estatell's React pages.
5. **Test it.** Port each money rule with a Go test that uses the same numbers as the Estatell test.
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

## Milestones

From [docs/roadmap.md](docs/roadmap.md). Feature scope from [docs/features.md](docs/features.md).

- [x] **Setup**: scaffold, agent rules, design contract and themes, feature inventory, CI, size limits
- [ ] **Phase 0 — Spike (1–2 weeks):** one property, two units, one rate plan; book, post nightly charges, take a payment, show the folio. Proves the beta framework. Write what broke in `docs/decisions.md`
- [ ] **Phase 1 — Foundation:** platform admins, accounts and two-factor, properties, staff and roles, property groups, catalogues (charge items, taxes, payment methods), routing, activity log
- [ ] **Phase 2 — Inventory and bookings:** unit types, units, blocks, rate plans and calendar, availability, guests and ID documents, reservations, folio, payments (Curlec), business dates and nightly posting
- [ ] **Phase 3 — Short-term-rental core:** Channex channel manager with Airbnb, unit owners and owner portal, owner statements, TTLock door PINs, online pre-check-in and registration cards, concierge guest app, stay calendar, cleaning turnovers, legal reports (police, tourism tax)
- [ ] **Phase 4 — Port the rest:** onboarding wizard, booking engine, commissions, e-invoice (LHDN MyInvois), accounting, AI assistant, reports, webhooks and API, guest requests, group mode
- [ ] **Phase 5 — New rental features** (after the user confirms each): iCal sync, security deposits, cleaner app, automated guest messages, unified inbox, dynamic pricing, owner blocks, mid-term stays

Open decisions that block parts of these are listed in [docs/decisions.md](docs/decisions.md#open).

## Documentation map

| File | What it holds |
| --- | --- |
| [AGENTS.md](AGENTS.md) | Rules for agents and people: porting, architecture, size limits, approvals, definition of done |
| [DESIGN.md](DESIGN.md) | UI contract, components, themes |
| [docs/overview.md](docs/overview.md) | Product background, stack, what to avoid, glossary |
| [docs/features.md](docs/features.md) | Every Estatell feature with its Roommah scope |
| [docs/roadmap.md](docs/roadmap.md) | Build phases and open questions |
| [docs/decisions.md](docs/decisions.md) | Decisions made and still open |
| [docs/production.md](docs/production.md) | Notes for running in production: build, memory, workers, database |
| [docs/specs/](docs/specs/) | One spec per feature, from `_template.md` |

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `laravel: command not found` | Install the Laravel CLI, or use `go run . <command>` |
| `laravel` runs the PHP installer | Another `laravel` is first on your `PATH`. Put the Laravel for Go CLI first |
| `migrate` cannot connect | Check Postgres is running (`pg_isready`) and `DATABASE_URL` in `.env` |
| Tests fail with "permission denied to create database" | Give your Postgres user `CREATEDB` |
| Tests pass but should not after an `.env` change | Go cached the result. Run `go test -count=1 ./...` |
| A new job, listener or command does nothing | It is not registered in its `All` slice |
| Page shows old styles | Check `laravel dev` (Vite) is running, then hard-refresh |
| Port 8000 already in use | Another `laravel dev` (Estatell or a second Roommah) is running. Stop it first |
| Mac slows down, freezes or reboots during builds | Too many Go builds at once (often several dev servers or AI agents). Run one `laravel dev`, test with `go test -p 4 ./...`, and add `export GOFLAGS=-p=4` to `~/.zshrc`. See "Protect the developer machine" in `AGENTS.md` |
| `npm install` refuses a package | `.npmrc` blocks versions younger than 7 days. For an urgent security fix: `npm install <pkg>@<version> --min-release-age=0` |

## License

Proprietary. Internal to the company. The `LICENSE.md` file came with the framework scaffold and is still to be replaced.
