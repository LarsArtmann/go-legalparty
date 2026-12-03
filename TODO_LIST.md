# TODO List

> Short-term, actionable, bounded work items, verified against the actual
> code (and, for migration rows, against the consumer repos). When an item
> ships, remove it here and record it in `CHANGELOG.md` under the version it
> shipped in. For long-term and demand-gated ideas, see `ROADMAP.md`.

**Created:** 2026-11-22 · docs-health BUILD pass (agent, glm-5.3) · backlog
basis: code sweep + consumer-repo verification (`cqrs-htmx/legalparty-model`,
`invoices`, `company-master-data`) + session report
`docs/status/2026-11-22_16-24_agents-md-doc-corpus-gate-green.md` §f (rows
marked R§f/N derive from it).

**Last updated:** 2026-12-03 · docs-health AUDIT pass after the v0.4.0
release (agent, glm-5.4). Every open row of all twelve status reports is
rowed here, in `ROADMAP.md`, routed, or carries a `done at` verdict in its
report (`docs-gates freshness --audit-all` at zero unharvested items;
`docs-gates rows` clean on `docs/status/`).
Sources are `docs/status/<date> §f <row>`.

## High Impact

| # | Task                                                                                                                                                                                                                                                                                                                                                  | Effort | Category    | Source           |
| - | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ----------- | ---------------- |
| 1 | Bump the consumers to v0.4.0 and repair the fixtures it turns red: `invoices` (on v0.1.1) uses `PL1234567890` in `internal/stammdaten/stammdaten_test.go` and `ATU12345678` (fails the new UID check) in four test files; `company-master-data` is on v0.2.0, `cqrs-htmx/legalparty-model` on v0.3.0 (repo: invoices, company-master-data, cqrs-htmx) | M      | Maintenance | 12-03 06-27 §f 4 |

## Medium Impact

| # | Task                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Effort | Category    | Source           |
| - | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ----------- | ---------------- |
| 1 | Rewrite the python-stdnum differential driver and commit it under `scripts/` (AT, CHE, CH, PL, DE, 4,000 generated each, plus the shape sets): the `/tmp/lp-cross2` original is gone, so the CHANGELOG's 25,737-input total cannot be re-derived                                                                                                                                                                                                                                                                                          | M      | Proof       | 12-03 05-40 §f 5 |
| 2 | Find a BMF or VIES source for the DE leading-zero rule, then tighten with a `wantCode` vector or record that stdnum is wrong                                                                                                                                                                                                                                                                                                                                                                                                              | M      | Correctness | 12-03 05-40 §f 7 |
| 3 | Fleet check of the nested-tag bug class (a Rejection's `Error()` embedded in another Rejection's prose). Candidates from a grep on 2026-12-03: `crush-daily/internal/domain/decider.go:163`, `journal/internal/app/book_opening.go:45`, `journal/internal/app/book_draft.go:174`, `plugmarket/marketplace/es_tenant.go:90`, `plugmarket/marketplace/es_app.go:87`, and the `bank-sync` / `journal` multi-line sites. A site is a bug only where the inner error is itself a Rejection (repo: journal, bank-sync, plugmarket, crush-daily) | M      | Correctness | 12-03 05-40 §f 8 |
| 4 | Prove branching-flow's fixed-length-loop warnings structurally impossible (`nip.go`, `regon.go`, `vatidrules.go`), or add bounds asserts                                                                                                                                                                                                                                                                                                                                                                                                  | S      | Quality     | 05-03 §f 9       |
| 5 | Coverage floor decision + CI surfacing (full mode already computes it)                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | S      | Quality     | 05-03 §f 13      |

## Low Impact

| # | Task                                                                                                                                                                                            | Effort | Category      | Source                |
| - | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------------- | --------------------- |
| 1 | Check the pkg.go.dev page of v0.4.0: it returned 404 on 2026-12-03, three hours after the release (v0.3.0 renders; godoc stays suppressed by the license policy)                                | S      | Release       | 12-03 06-27 §f 3      |
| 2 | `example_test.go` with runnable NIP/VATID/LEI godoc examples                                                                                                                                    | S      | Documentation | 05-03 §f 12           |
| 3 | Gate check that every `vatRules` row has one accept and one reject vector (today "covers every row" is a claim in FEATURES, not a check)                                                        | S      | Quality       | 12-03 05-40 §f 26     |
| 4 | Fuzz seeds for the new rejection shapes (`CH10015521`, `XY12345678`, `DE123`)                                                                                                                   | S      | Testing       | 12-03 05-40 §f 13     |
| 5 | Vectors from the v0.4.0 re-read: `CH100155212MWST` (ISO prefix plus VAT suffix), and one rejection code for a bare `CH` and a bare `CHE` (today `required` vs `national_invalid`)               | S      | Testing       | this list, 2026-12-03 |
| 6 | Edit the v0.4.0 GitHub Release notes so they open with the version heading (the `awk` range dropped it) and read them once end to end (repo: GitHub release)                                    | S      | Release       | 12-03 06-27 §f 2      |
| 8 | Rename `wrap2` in `cqrs-htmx/legalparty-model/identifiers_test.go` to an honest name (repo: cqrs-htmx)                                                                                          | S      | Cleanup       | 11-23 02-22 §f 10     |
| 7 | GOWORK-isolation lesson (a temporary `go.work` let three consumer suites run against this tree without a write in any of them) to the crush-config `references/lessons.md` (repo: crush-config) | S      | Documentation | 11-23 02-57 §f 22     |

### Host hygiene (not repo work — carried here so it has a home)

_(none)_
