# <Feature name>

**Scope:** Core | Port | Adapt | New (from [features.md](../features.md))
**Status:** Draft | Agreed | Building | Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/NN-module/NN-feature.md`
- Code (read for behaviour only): `app/Actions/<Module>/...`
- Tests (the expected results): `tests/Feature/<Module>/...`

## What changes for short-term rentals

What is different from Estatell, and why. Write "None" if it is a straight port.

## Behaviour

What the user can do, step by step. Include who may do it (role or permission).

## Rules

Money, tax, status and date rules. Give real numbers for every money rule.

## Data

Tables and columns. Say which follow the architecture rules in `AGENTS.md`: property scope, immutable ledger, idempotency key, decimal money.

## Pages and routes

Inertia pages and routes. Name any Estatell React page that can be copied and adapted.

## Tests

The Go tests that prove the rules. Map each to the Estatell test it ports.

| Roommah test | Estatell test | Case |
| --- | --- | --- |

## Open questions

Questions for the user. Remove each one once it is answered.
