# Roommah

Roommah is a property management system for short-term rentals in Malaysia and Southeast Asia: Airbnb hosts, homestays, serviced apartments, vacation rentals and the management companies that run units for owners. It is the short-term-rental sibling of [Estatell](../estatell/estatell), which stays the product for hotels, hostels and resorts.

It is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Read first (token-lean)

Read only what the task needs.

| Task | Read |
| --- | --- |
| Any change | This file, then the skill under `.agents/skills/` for the area |
| UI work | `DESIGN.md` |
| Background, rules, what to avoid | `docs/overview.md` |
| Is a feature in scope, and where is its Estatell reference | `docs/features.md` |
| What to build next | `docs/roadmap.md` |
| Deploying, performance, memory, workers | `docs/production.md` |
| Build a feature | Its spec in `docs/specs/` (start from `docs/specs/_template.md`) |

If the docs and the code disagree, stop and ask the user. Do not silently follow either.

## Porting from Estatell

Roommah ports **features, not code**. Estatell is PHP. Roommah is Go.

- Estatell is the reference for behaviour, money rules and edge cases. Its feature docs live in `../estatell/estatell/docs/{NN-module}/`. Its tests in `../estatell/estatell/tests/` show the expected results.
- Before you build a feature, write or update its spec in `docs/specs/`. List the Estatell docs and tests it comes from.
- Port each money rule (tax, fees, owner shares, refunds, commissions) with a Go test that uses the same numbers as the Estatell test.
- The React pages in `../estatell/estatell/resources/js/` are the same language. You may copy and adapt them, but match Roommah's Inertia v3 setup and design rules.
- Do not copy Estatell's PHP structure (Actions/Services classes). Follow Laravel for Go conventions below.
- Do not change Estatell from this repo. If Estatell has a bug, tell the user.

## Architecture rules

These rules carry over from Estatell. They are product rules, not framework rules.

- **Every domain query is scoped by property.** Staff URLs carry the property code. Prefer `404` over `403` across properties.
- **The ledger is immutable.** Folio lines, payments and owner-statement entries are never edited or deleted. Corrections are reversal lines.
- **Postings are idempotent.** Every automatic posting (nightly charges, channel bookings, payment webhooks) has a unique idempotency key stored in a real column.
- **Closed periods are immutable.** A closed business date or an issued owner statement does not change.
- **Money uses `numeric.Decimal`**, never `float64`. A property has one currency; do not store currency per row.
- **The server decides** prices, availability, tax and balances. The browser only displays them.
- **Statuses are typed enums** with labels and allowed transitions. No free-text statuses.
- **Store data once.** No copied guest fields, no copied room-number strings, no stored derived totals (calculate balances from the ledger).
- **jsonb only for:** raw payment gateway payloads, raw channel booking revisions, audit diffs, frozen snapshots on issued documents, and raw AI provider messages.
- **Never store third-party passwords** (OTA extranet logins). Use API keys or OAuth tokens, encrypted.
- **Settings items are never deleted** once records point at them. Turn them off instead.
- **Guest-facing errors are specific.** Name the problem and the next step (for example "This booking is already checked in. Your door PIN is 4821."). Never a generic "please see the front desk".

## Size limits (no god files, no god functions)

| Thing | Soft limit | Hard limit | If you hit it |
| --- | --- | --- | --- |
| Go file (not a test) | 250 lines | 400 lines | Split by responsibility into sibling files, or a sub-package if the pieces have their own API |
| Go test file | 400 lines | 700 lines | Split by behaviour (`booking_create_test.go`, `booking_cancel_test.go`) |
| Go function | 40 lines | 70 lines | Extract named steps |
| TypeScript or TSX file | 200 lines | 300 lines | Split into components in `components/pms/{feature}/` |
| Handler package | 7 CRUD actions | — | Add a sub-resource package, not a custom verb |

- `npm run check:size` (`go run ./scripts/sizecheck`) reports files and functions over a limit. It is optional: neither `laravel test` nor CI runs it.
- A real exception needs a `// why: <reason>` comment: on the line above the function, or in the first 5 lines of the file. Say so in your report.
- `resources/js/components/ui/` is exempt. Those files come from shadcn and coss ui, and you update them with the CLI, not by hand.
- One model, one enum set, one policy per file. No `utils.go` or `helpers.ts` dumping grounds: name files by what they do.

## Decisions that need the user

Ask before you:

- Add, remove or upgrade a Go module or npm package.
- Create a new top-level folder.
- Change a decision recorded in `docs/`.
- Mark a feature in `docs/features.md` as in or out of scope.
- Do anything destructive (delete data, drop tables, remove files you did not create).

## Definition of done

1. `laravel test full` passes. It runs `gofmt`, `go vet`, `npm run check`, `npm run types:check`, `npm run build` and every Go test, and stops at the first failed check.
2. The matching spec in `docs/specs/` and the row in `docs/features.md` are updated in the same change.
3. Run all checks locally before you push. CI must not go red after a push.

## Protect the developer machine

Go builds use a lot of memory and CPU. These rules keep the developer machine responsive.

- **Never start `laravel dev`, `go run .` (the server) or `npm run dev`.** The user runs one `laravel dev` on port 8000. Use it. If it is not running, ask the user to start it.
- **Cap Go build parallelism.** `laravel test` runs tests with `-p 4`. While working, prefer `laravel test simple`, or one domain or test (`laravel test booking --run Hold`), and run `laravel test full` once before a commit.
- **One heavy command at a time, through the lock.** Run every `go test`, `go build`, `npm run build` and `vp check` through `go run ./scripts/heavy` (for example `go run ./scripts/heavy go test -p 2 ./tests/feature/ledger`). `laravel test` already does. It lets one command run at a time across every checkout and worktree on the machine; the others wait in line. Never run them in the background or in parallel.
- **Parallel agents.** At most 3 agents work at once. Each runs only its own package tests (`-p 2`). The full suite runs once, at merge, in the main checkout.
- **No watchers.** Do not start `air`, `vite`, `go test` in watch mode, `nodemon` or a loop that re-runs commands. The user's `laravel dev` already watches files.
- **Local email.** To read sign-in codes or open invitation and reset links, run Mailpit locally and set `MAIL_MAILER=smtp` and `MAIL_SMTP_ADDRESS=127.0.0.1:1025` in `.env`. Open Mailpit's inbox at `http://127.0.0.1:8025`. The log mailer records delivery metadata only. Tests read messages with `mailtest.New(client)`.
- **Clean up.** Anything you start (a one-off server for a check, a background job) you stop before you finish. Before you start a long command, check nothing of yours is still running: `pgrep -fl 'go-build|compile|vite'`.
- **Stop when the machine is slow.** If a command hangs, or `uptime` shows a load average above three times the CPU count for more than two minutes, stop your work and tell the user. A short spike while your own command compiles is expected. Do not retry in a loop.
- **Keep it fast as the code grows.** If the full test suite takes longer than 2 minutes, or a single package longer than 30 seconds, tell the user and propose a fix (shared fixtures, fewer database copies, splitting slow tests). Do not just wait it out.

Production has its own limits. Write anything you learn about memory, CPU, workers or build cost into `docs/production.md`.

## Commits

Every commit follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). Always, for every agent and every person.

```
<type>(<scope>): <summary>

<body: what changed and why, wrapped at 72 characters>

<footer: BREAKING CHANGE:, Refs:, Co-Authored-By:>
```

| Type | Use for |
| --- | --- |
| `feat` | A new feature for users |
| `fix` | A bug fix |
| `refactor` | A code change that neither fixes a bug nor adds a feature |
| `perf` | A performance improvement |
| `test` | Adding or fixing tests only |
| `docs` | Documentation only |
| `style` | Formatting only, no code change |
| `build` | Dependencies, build tooling, `go.mod`, `package.json` |
| `ci` | CI workflows |
| `chore` | Other maintenance (repo setup, config) |
| `revert` | Reverting an earlier commit |

Rules:

- **Summary:** imperative mood, lower case, no full stop, 72 characters or fewer. `feat(reservations): add group bookings`, not `Added group bookings.`
- **Scope:** the module or area in kebab case, matching `docs/features.md` where it can: `units`, `rates`, `reservations`, `folio`, `channels`, `owner-statements`, `ui`, `ci`, `deps`. Leave it out only when the change has no single area.
- **Body:** say what changed and why, not how. Required for anything bigger than a one-line change.
- **Breaking change:** add `!` after the type or scope (`feat(api)!: ...`) and a `BREAKING CHANGE:` footer that says what callers must change.
- **One logical change per commit.** Do not mix a feature with an unrelated refactor or formatting.
- Commit only after the [definition of done](#definition-of-done) checks pass.
- Never commit `.env`, keys, tokens or customer data.
- Commit or push only when the user asks.

## Writing style (docs and messages)

- Plain English, short sentences, active voice.
- Tables for comparisons, lists for steps. No filler.
- When reporting work: what was done, what was verified (with the command), and what is still open.

# Laravel for Go

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `actions/` — Business logic, one package per domain. A package imports only packages in lower layers, so an import cycle fails the build:
  - layer 0: `core` (activity log, sequences, settings, notifications, mail log, signed guest links, shared helpers)
  - layer 1: `access`, `inventory`, `doorlocks`, `housekeeping`
  - layer 2: `ledger` (stays, guests, folios, payments, refunds, night audit, guest emails)
  - layer 3: `booking`, `channels`, `owners`, `guestapp`, `operations`, `reports`, `transport`
  - layer 4: `onboarding`, `gateway`, `kiosk`

  Put new code in the lowest package that has everything it needs. If two packages in one layer need each other, move the shared part down a layer. Functions ending in `Tx` expect the caller's transaction and locks; only code inside `actions/` may call them (`tests/architecture` checks this).
- `handlers/` — Request handler packages grouped into domain folders (`handlers/booking/bookingclients`, `handlers/folio/payments`). One package per resource; package names stay unique so routes read `bookingclients.Store`.
- `guards/` — Request guards and the current property, role and owner helpers (`guards.CurrentProperty(r)`).
- `models/` — Database models (and `CurrentUser`).
- `services/` — Wires config into the services built in `services.New` and accessed via `services.From(ctx)`. API clients live in `integrations/curlec`, `integrations/channex` and `integrations/ttlock`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/<domain>/` — Feature and direct component tests using `tests.New(t)`, one package per domain (`access`, `booking`, `channels`, `ledger`, ...). Each package is its own small test binary, so run only the domain you changed while working. Helpers used by more than one domain live in `tests/fixtures`; helpers used by one domain stay in that package. `tests.New` runs every test in parallel inside its own rolled-back transaction. A test that must commit (for example a lock race) works in its own uniquely named schema, as `tests/feature/booking/booking_hold_concurrency_test.go` does. Never rely on another test's rows or on process-wide state such as `os.Setenv`.

## Commands

- Run every test: `laravel test`. Only the tests your changes need: `laravel test simple`. Every check, then every test: `laravel test full`. One domain: `laravel test ledger` (one test: add `--run TestName`). If the app does not compile: `go run ./scripts/test`. `laravel test simple` is a quick check, not proof: it can miss tests that reach your change indirectly. Never start the dev server; see "Protect the developer machine"
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
