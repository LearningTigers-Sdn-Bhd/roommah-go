# Decisions

Each decision, when it was made, and why. Add new ones at the bottom. Change an old one only by adding a new entry that replaces it.

| # | Date | Decision | Why |
| --- | --- | --- | --- |
| 1 | 2026-12-04 | Split by sector: Estatell stays the hotel product, Roommah is the Airbnb and short-term-rental product | Company decision. The two markets need different workflows (units and owners, channels first, self check-in) |
| 2 | 2026-12-04 | Build Roommah in Go, not PHP | Team preference. Go is fast enough for a database-bound booking app, quick to learn, builds in seconds, and is easier to hire for than Rust |
| 3 | 2026-12-04 | Use Laravel for Go (beta, `go.laravel.com` v0.2.0) | The same conventions the team knows from Laravel PHP, plus Inertia support so Estatell's React pages can be reused. It sits on `net/http`, so plain Go is the fallback if the beta stalls |
| 4 | 2026-12-04 | Not Rust (including Laravel Rust) | Rust pays off for CPU-bound work. Roommah waits on Postgres and OTA APIs. Rust would slow feature work for speed nobody would notice. One hot service can move to Rust later if needed |
| 5 | 2026-12-04 | Port features, not code | Estatell is PHP. Its docs and tests are the spec; Roommah code is written fresh in Go |
| 6 | 2026-12-04 | Start with a 1–2 week spike (listing → booking → payment) before the full build | Proves the beta framework can carry the product. See [roadmap.md](roadmap.md) phase 0 |
| 7 | 2026-12-04 | UI: shadcn/ui (Nova on Base UI) + coss ui + `motion` | Same base as Estatell, so components port. coss ui adds more polished components on the same API. A different kit would mean rewriting every page |
| 8 | 2026-12-04 | Own brand, separate from Estatell. Default colour theme Orchid, plus Horizon, Tangerine, Peach, Ponk and Absinthe | Roommah is sold as its own product. 16 other palettes were rejected; reasons are in [DESIGN.md](../DESIGN.md#1-themes) |
| 9 | 2026-12-04 | Light, dark and system mode for everyone | Requested by the user |
| 10 | 2026-12-04 | Size limits enforced by `scripts/sizecheck` (Go file 400, function 70, TS file 300 lines hard) | Stop god files and god functions early. The limits match Estatell Keyport's Go standard |
| 11 | 2026-12-04 | Use "unit" and "unit type" as the domain terms (replacing Estatell's "room" and "room type") | Confirmed by the user for short-term rentals |
| 12 | 2026-12-04 | Phase 0 payments are manual/cash only, with no payment gateway | Confirmed by the user to keep the spike focused on proving Laravel for Go |
| 13 | 2026-12-04 | Phase 0 uses `stays` + `stay_nights` (one unit per stay) and `properties.business_date` + `rate_plans.nightly_rate` | Keeps the spike schema lean while preserving Estatell's per-night quote snapshot, live availability, and business-date posting rules. Phase 2 expands to multi-unit reservations, `business_dates`, and `daily_rates` |
| 14 | 2026-12-04 | Scope staff users to one property via `users.property_id` for Phase 0 and enforce property access with `404` across properties | Matches Estatell's tenant isolation rule (`404` over `403`) without pulling Phase 1's full roles/property-groups system into the spike |
| 15 | 2026-12-04 | Add `POST /p/{code}/business-date` in Phase 0 to advance `properties.business_date` by 1 day | Preserves Estatell's strict `service_date <= posting_date` CHECK constraint on `folio_lines` while letting staff post multi-night stays end to end before Phase 2's night audit |
| 16 | 2026-12-04 | Phase 0 exit: Laravel for Go `v0.2.0` passed with zero blockers; proceed to Phase 1 | `numeric.Decimal` (half-away-from-zero `Round(2)`), `date.Date`, `auth.DenyAsNotFound`, `db.TransactionValue`, `laraveltest.RefreshDatabase`, and Inertia v3 + Base UI + coss ui (`FolioRowsTable` ported from Estatell) all worked cleanly. Minor gaps: no schema-builder helper for partial unique indexes or Postgres triggers (solved cleanly with `db.Exec`/`db.Unprepared` in migrations) |
| 17 | 2026-12-04 | Use Laravel for Go's built-in `go.laravel.com/feature` (scoped to `property:{id}`) for per-property feature flags, and defer TOTP 2FA until a Go TOTP module is approved | Keeps `go.mod` free of unapproved dependencies (per `AGENTS.md`) while delivering the full database-backed per-property feature flag system |
| 18 | 2026-12-04 | Phase 1 short-term-rental defaults: default roles `owner`, `manager`, `operations`, `cleaning`, `finance`; starter charge item `Cleaning fee` (`CLEANING`); invitations mounted at `/p/{code}/settings/invitations` | Adapts hotel labels (`front_desk`/`housekeeping`) and starter items to short-term rentals while avoiding Go `net/http.ServeMux` wildcard ambiguity with `/settings/staff/{user}/deactivations` |
| 19 | 2026-12-04 | Implement TOTP 2FA using `github.com/pquerna/otp` (encrypted secrets via `go.laravel.com/crypt`, bcrypt-hashed one-time recovery codes, step replay guard, optional by default with `SUPPORT_REQUIRE_2FA` switch) and new-device email OTP for users without confirmed TOTP (15-min expiry, 5 tries, 60s resend, 90-day `roommah_device` cookie) | Matches Estatell's exact values (`config/fortify.php`, `config/estatell.php`, `NewDeviceCodes`, `TrustedDevices`) while using Go's standard TOTP library and preventing TOTP code replay |
| 20 | 2026-12-04 | Phase 2 extends `stays`/`stay_nights` in place (adding `short_code`, `booking_source_id`, `stay_guests`, `stay_remarks`, and pricing/override breakdowns), keeps beds/day-use out of Phase 2, backs `nextPropertySequence` with `document_sequences` for invoices/refunds/reservations, and runs Curlec in sandbox `test` mode only with server-computed amounts | Preserves Phase 0 compatibility without duplicate booking tables, keeps Decide features (beds/day-use) unbuilt until decided, prevents numbering drift on filtered tables (invoices/refunds), and keeps Curlec safe in sandbox mode |
| 21 | 2026-12-04 | Mount Curlec sandbox webhook at `POST /api/webhooks/curlec/test` (API router skips CSRF), render folio invoices as an Inertia page (`Stays/Invoice.tsx`) without adding an unapproved PDF library, and enforce closed business date immutability across all posting actions (`PostNightCharge`, `PostManualCharge`, `RecordPayment`, `RefundPayment`) alongside a daily `night-audit:run` command | Matches Laravel for Go's API router semantics for external webhooks, respects `AGENTS.md` dependency approval rules for PDF generation, and guarantees Estatell's immutable closed-business-date ledger invariant |

## Open

Decisions still waiting for the user. Move each one to the table when it is made.

- Which **Decide** features in [features.md](features.md) are in scope.
- Which old system Roommah customers move from (decides whether the wastays import is needed).
- Fonts (draft: Geist).
- The staff app's main areas (navigation).
- Whether Roommah shares any data or login with Estatell.
- Free Stay rule for owner statements (still open in Estatell too).
