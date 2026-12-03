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

**Last updated:** 2026-12-02 · four rows harvested from the latest session
report (`docs/status/2026-11-23_05-03_character-class-dedup-session-status.md`
§f 9, 11, 12, 13) once `docs-gates freshness` turned red on them. The
rejection-code list is pinned by the canonical-facts gate since 2026-12-02,
so that report's freeze-test row is shipped. Open long-term ideas live in
`ROADMAP.md`.

## High Impact

_(none — the table is empty by convention: shipped rows are removed, not
ticked)_

## Medium Impact

| # | Task                                                                                                                          | Effort | Category    | Source           |
| - | ----------------------------------------------------------------------------------------------------------------------------- | ------ | ----------- | ---------------- |
| 1 | Prove branching-flow's fixed-length-loop warnings structurally impossible, or add bounds asserts                              | S      | Quality     | 05-03 §f 9       |
| 2 | Coverage floor decision + CI surfacing (full mode already computes it)                                                        | S      | Quality     | 05-03 §f 13      |
| 3 | Commit the stdnum differential driver to `scripts/` so the CHANGELOG cross-check totals can be re-derived                     | M      | Proof       | 12-03 §f 5       |
| 4 | Independent re-read of `b64d63d` limited to the post-review additions (CH row, `rejectionMessage`, the `vat_shape` hint)      | S      | Quality     | 12-03 §f 6       |
| 5 | Find a BMF or VIES source for the DE leading-zero rule, then tighten with a `wantCode` vector or record that stdnum is wrong  | M      | Correctness | 12-03 §f 7       |
| 6 | Consumer fixture audit before the release: `PL1234567890`, `AT` + 8 digits without U, `CH`-typed and wrong-length `CH` values | M      | Release     | 12-03 §f 9       |
| 7 | Owner call: keep or revert the post-review additions (CH rule, message rewrites), now on `master`                             | S      | Decision    | 12-03 §f 1, §g 1 |

## Low Impact

| # | Task                                                                                                                                 | Effort | Category      | Source      |
| - | ------------------------------------------------------------------------------------------------------------------------------------ | ------ | ------------- | ----------- |
| 1 | Re-check pkg.go.dev v0.3.0 page after crawl lag                                                                                      | S      | Release       | 05-03 §f 11 |
| 2 | `example_test.go` with runnable NIP/VATID/LEI godoc examples                                                                         | S      | Documentation | 05-03 §f 12 |
| 3 | Re-run the full buildflow battery on `e150598` (only the `audit-all` red allowed); it was not re-run after the last doc-only commits | S      | Quality       | 12-03 §f 4  |
| 4 | Gate check that every `vatRules` row has one accept and one reject vector                                                            | S      | Quality       | 12-03 §f 26 |
| 5 | Fuzz seeds for the new rejection shapes (`CH10015521`, `XY12345678`, `DE123`)                                                        | S      | Testing       | 12-03 §f 13 |
| 6 | README anchor in the canonical-facts gate for "CH checked and stored as typed"                                                       | S      | Quality       | 12-03 §f 30 |
| 7 | A copy rule for seeded-drift proofs in the AGENTS.md tool gotchas, inside the 220-line cap                                           | S      | Documentation | 12-03 §f 25 |

### Host hygiene (not repo work — carried here so it has a home)

_(none — the buildflow binary was rebuilt and reinstalled from
BuildFlow HEAD `f129f43` once that tree settled; doctor is green)_
