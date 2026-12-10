# Production notes

Things to get right before Roommah runs for customers. Add to this file as you learn. Each item says what to do and why.

Nothing here is deployed yet. Hosting is not decided.

## Build

- **Build once, in CI.** Compile the Go binary and the Vite assets in CI, then ship the artifacts. Never run `go build`, `go run` or `npm run build` on a production server: compiling takes far more memory than serving.
- **Reuse the binary for repeated local commands.** `laravel <command>` invokes a Go build before running the command. With unchanged Go code, run the existing binary directly, such as `./app list` or `.\app.exe list` on Windows.
- **Small static binary.** Build with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`. Smaller image, faster start, no C toolchain on the server.
- **No dev tools in the image.** No `air`, Node, Vite dev server or Go toolchain at runtime. Use a multi-stage Docker build or ship only the binary and `public/build`.
- **One build in development too.** `npm run dev` runs a single `air` that compiles once with `go build -p 4` and starts the web server and the queue worker from that binary (`scripts/devprocs`, a small Go launcher that runs on Windows, Linux and macOS). The framework default ran two `air` watchers that each compiled the whole app on every save, which overloaded an 8-core, 8 GB laptop.

## Memory and CPU

- **Set `GOMEMLIMIT`** to about 80–90% of the container's memory limit (for example `GOMEMLIMIT=900MiB` for a 1 GiB container). Without it, the Go garbage collector does not know the container limit and the process can be killed.
- **Set `GOMAXPROCS`** to the container's CPU limit. Go 1.25+ reads cgroup CPU limits by default; check the running Go version does, or set it.
- **Give every container a memory and CPU limit.** One runaway process must not take the host down.
- **Limit Go's worker threads for local full checks.** On the 8-CPU development laptop, parallel Go linking with the dev server already running exceeded the repository's load limit. The full Redis-enabled suite passed with `GOMAXPROCS=2 REDIS_TESTS=1 go test -p 4 -count=1 ./...`.
- **Parallel agents share one build lock.** With three agents each running `go test` at once on the 8-CPU laptop (idle load about 8 from desktop apps), the one-minute load reached 20 to 26. `scripts/heavy` now queues every heavy command across all worktrees, so only one compile runs at a time.
- **Keep the Go build cache warm during a phase.** `laravel dev` runs two air watchers (server and queue), and each rebuilds the app on every Go change, outside the lock. That is the framework's standard setup, so leave it as is. With a warm cache those rebuilds are incremental and cheap. After `go clean -cache`, landing a large branch made both watchers compile from scratch next to the test suite, and the load reached 52 to 135. Clear the cache only at the end of a phase. `scripts/heavy` runs at `nice 10` (except on Windows) and sets `GOFLAGS=-p=4` unless the caller sets `-p`, so queued commands leave cores for the desktop.
- **Measure compile and test time separately.** The company billing full check took over two minutes for `go test -p 2 ./...` with an isolated Postgres database. Each package reported under 30 seconds of test time.
- **Profile the ledger tests first on Windows.** The full `go test -p 4 ./...` run passed but exceeded two minutes. The ledger test binary reported 57 seconds. Measure database fixture setup separately from the tests that use it.

## Web, queue and scheduler

- **Run web, queue worker and scheduler as separate processes** (not `laravel dev`). Scale web and workers independently.
- **Cap queue concurrency.** Channel sync and email jobs can pile up. Set a fixed worker count per queue and measure memory per worker before raising it.
- **Graceful shutdown.** On deploy, stop taking new requests and jobs, finish the current ones, then exit. Postings must not be cut halfway (they are idempotent, but a half-done sync is still noise).
- **Timeouts on every outbound call** (OTA APIs, payment gateways, email). A slow partner must not hold workers forever.
- **AI chat.** The per-thread cache lock covers the whole reply. PostgreSQL connections are released between writes while the OpenAI request is in flight. The framework takes atomic locks on the primary cache store when cache failover is configured.
- **Email delivery status.** In Resend, add a webhook to `https://<host>/api/webhooks/resend` for the sent, delivered, bounced, complained, failed and suppressed events. Set its signing secret as `RESEND_WEBHOOK_SECRET`. Without it, the endpoint answers 401 and statuses stay at queued.
- **Outgoing webhooks.** The worker allows 10 seconds for each HTTPS request. The scheduler requeues overdue deliveries every five minutes and prunes delivery bodies and attempts after 30 days.

## Redis

- **Required.** Sessions (encrypted) and the cache, which holds rate limits, run on Redis. The queue stays in Postgres: jobs are as durable as the data, and Laravel for Go only sends a job after its transaction commits.
- **Use a managed Redis with replication and automatic failover**, in the same region as the app, over TLS (`REDIS_URL=rediss://...`).
- **Cache failover.** `CACHE_STORE=failover` with `CACHE_FAILOVER_STORES=redis,database` keeps the app and its rate limits working on Postgres if Redis is down. Sessions have no fallback: a Redis outage signs staff out.
- **Eviction policy `volatile-lru` or `noeviction`**, never `allkeys-*`, so session keys are not evicted under memory pressure.
- **Watch** memory use, evictions, connected clients and command latency.

## Database

- **Size the connection pool.** Total connections across all web and worker processes must stay under Postgres `max_connections`. Use PgBouncer if the process count grows.
- **Statement timeout** on the app's database role, so one bad query cannot lock the database.
- **Indexes for every property-scoped query.** Most queries filter by `property_id`; index it first in composite indexes.
- **Backups and a tested restore.** The ledger is immutable and is the money record. A backup nobody has restored is not a backup.

## Observability

- **Health and readiness endpoints** for the load balancer.
- **Structured logs** with property code and request id. Never log guest documents, card data, tokens or OTA credentials.
- **Metrics:** request latency, queue depth and age, memory per process, database pool usage, failed jobs.
- **Alerts** on failed postings, channel sync falling behind, and memory near the limit.

## Demo environment

Deploy a second copy of the application with `APP_ENV=demo`. Give it a separate hostname, `APP_KEY`, Postgres database and role, Redis instance or isolated namespace, and storage volume. The database role must have access to the demo database only.

- Set `MAIL_MAILER=log` and `SMS_SENDER=log`. Leave Curlec test and live keys, Channex keys, and TTLock credentials empty. Leave MyInvois and Bukku provider credentials and per-property connections empty.
- Set `DEMO_PASSWORD` through the deployment's secret settings. Demo staff accounts are `host@demo.roommah.test` and `garden@demo.roommah.test`.
- Run migrations and `laravel db:seed demo` on the empty demo database. The seed builds a group with two properties, shared unit ownership, issued statements, OTA bookings, a Free Stay, guest requests and turnovers.
- Keep the ordinary worker and scheduler running. The night audit advances each property normally.

For a manual reset, take the demo offline and stop its worker and scheduler. Verify that the configured connection uses the dedicated database and role. Run `laravel migrate:fresh --seeder=demo` in the demo deployment. The command replaces the demo database contents and reseeds the sample data. Clear the dedicated demo uploads and session store, then restart the demo services. Visitor changes persist until an operator runs this reset.

## Open

- Hosting provider and region (Malaysia data residency for guest data?).
- Docker or plain binaries with systemd.
- Whether Roommah and Estatell share any infrastructure.
