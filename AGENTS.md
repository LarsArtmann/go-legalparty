# AGENTS.md — go-legalparty

Pure Go value library: legal-party identifier types with real checksums
(NIP, Regon, VATID, LEI, TaxNumber, RegisterRef, CountryCode,
LegalFormClass) for the DE/PL/EU billing domain, with Austrian and Swiss
VAT IDs. Extracted from `cqrs-htmx/legalparty-model` per ADR-0001 (history
in CHANGELOG). Single flat package `github.com/larsartmann/go-legalparty`,
root-level files per concept (`identifiers.go`, `vatid.go`, `vatidrules.go`,
`taxnumber.go`, `nip.go`, `regon.go`, `country.go`, `legalform.go`).

## Scope boundary (the most important rule)

This library owns **types, parsing, and checksums only** — no IO, no CQRS, no
persistence. The aggregate (decider/fold/events) stays in
`cqrs-htmx/legalparty-model`, which consumes this module. A GLEIF/registry
HTTP client does NOT belong here until a second consumer exists
(STACK.md revisit trigger; `gleif/` stays in legalparty-model). Adding a
dependency requires a stronger reason than "convenient" — the one-dependency
floor (go-error-family) is a deliberate design decision.

## Commands

No `flake.nix`, no Makefile, no justfile — plain Go module on purpose.

- CI (`.github/workflows/ci.yml`, every push and PR): race tests, vet,
  govulncheck, golangci-lint, a consumer-import simulation, dprint check,
  canonical-facts gate, fleet workflow-policy vet. Local equivalents: the
  commands below.
- Tests: `go test ./...` (add `-race` per CONTRIBUTING.md)
- Fuzz: `fuzz_test.go` carries seed-corpus targets (NIP, Regon, VATID, LEI,
  TaxNumber); CI runs seeds only — local `-fuzz` runs are on-demand.
- Vet: `go vet ./...`
- Canonical facts: `bash scripts/check-canonical-facts.sh .` — pins
  README/FEATURES validation-semantics rows to the code anchors that make
  them true (weights, remainder edges, class list, shapes) and the rejection
  code list below to the codes the source emits. Runs as its own CI job;
  docs edits touching validation semantics must keep it green.
- Quality gate: `buildflow` — this repo is covered (the `.gitignore` block is
  buildflow-managed) but has no `.buildflow.yml`, so defaults apply. Use
  `buildflow --fix` for repairs, `buildflow -s <tool> --format finding` to
  drill in. Do not run `golangci-lint --fix` by hand (bypasses verify).
- Formatting: dprint owns markdown/json/yaml (`dprint.json`); Go formatting
  goes through buildflow.

## Tool gotchas

- `.golangci.yml` is buildflow-generated (`-s golangci-lint-auto-configure
  --fix` expands it). Don't hand-curate the linter list; it differs from
  sibling repos by design (per-project tailoring).
- buildflow's result cache can go stale after NEW files appear — a step
  that reports "0 files scanned" right after you add files is lying.
  Re-run with `BUILDFLOW_NO_RESULT_CACHE=1`.
- `dprint.json` fetches its four plugins over the network on first use (a
  cold run can hang on it). Decision (2026-11-23): accept the fetch, cached
  in `~/.cache/dprint`; local `.wasm` paths would break CI portability.
- Lint policy: the three global data tables (`assignedCountryCodes`,
  `countryCodeSet`, `vatRules`) carry `//nolint:gochecknoglobals` with inline
  justifications instead of disabling the linter, and `wsl_v5` stays
  enabled — `golangci-lint: 0 issues` is the steady state, so investigate
  any new finding rather than adding suppressions. Warning-severity
  detect-only findings are triaged, not chased: fuzz-target seed similarity
  (art-dupl), fixed-length-loop bounds analysis (branching-flow), the
  RegisterRef opaque-string swap hazard, go-structure-linter's "use
  internal/" advisory (a pure value library is all-public by design), and
  go-auto-upgrade's `lo.SliceToMap` / `lo.Reduce` suggestions (rejected:
  samber/lo would break the one-dependency floor).
- Full CI-fidelity battery: `BUILDFLOW_NO_RESULT_CACHE=1 buildflow
  --build-mode full` (~1-10 min). The findings gate exits non-zero on
  error-severity findings, and a green run still lists warning-severity
  detect-only ones (art-dupl, branching-flow, govulncheck stdlib) — read the
  summary, not just the exit code. `--build-mode dev` is the fast loop.
- `docs-gates run .` runs inside buildflow and FATALs if TODO_LIST.md is
  missing. `docs-gates freshness` must stay green: harvest a report's open
  §f rows into TODO_LIST/ROADMAP before it is seven days old.
  `freshness --audit-all` is red on items older reports carry by reference
  (owner-gated HARVEST-or-annotate, question g3 of report 2026-11-23_05-03).
- Reference implementations are on this machine, no web needed: python-stdnum
  via `uv pip install --no-deps --target /tmp/stdnum python-stdnum`
  (`PYTHONPATH=/tmp/stdnum/lib`, docstrings carry vectors); gobl in the Go
  module cache (`~/go/pkg/mod/github.com/invopop/gobl@*/regimes/`). Port from
  stdnum, cross-check against gobl on generated numbers (pattern: the
  2026-12-02 plan in `docs/planning/`); the web research tool can be dry.
- The auto-commit daemon bypasses the formatting lane: it sweeps whatever
  is in the working tree, unformatted tables included (two master
  docs-format reds in one day from exactly this). After a daemon sweep
  lands, run `dprint check` before anything gets pushed.

## Error contract (public API, treat as frozen)

Every rejection is `errorfamily.NewRejection` with a stable machine code
`legalparty.<subject>.<cause>`. Dashboards key on these codes; consumers
switch on them. Changing a code is a breaking release. Messages are
human-facing prose and carry the offending input. Tests pin exact codes via
the `errorCode` helper — a new rejection path needs a `wantCode` vector.
The complete set (the canonical-facts gate fails when the source and this
list disagree): `legalparty.nip.invalid`, `legalparty.nip.checksum_failed`,
`legalparty.regon.invalid`, `legalparty.regon.checksum_failed`,
`legalparty.vat_id.required`, `legalparty.vat_id.prefix_invalid`,
`legalparty.vat_id.national_invalid`, `legalparty.vat_id.checksum_failed`,
`legalparty.tax_number.required`, `legalparty.tax_number.country_invalid`,
`legalparty.tax_number.vat_shape`, `legalparty.tax_number.national_invalid`,
`legalparty.lei.invalid`, `legalparty.lei.checksum_failed`,
`legalparty.register.registry_required`, `legalparty.register.number_required`,
`legalparty.country.invalid`, `legalparty.country.unassigned`,
`legalparty.legal_form.invalid`.

## Validation semantics that look wrong but are correct

These encode regulation edges; do not "fix" them without a regulatory source:

- **NIP**: weights 6,5,7,2,3,4,5,6,7 mod 11; **remainder 10 is invalid**
  (checksum space excludes it — the mod-11 result must equal the check digit
  as-is). Hand-rolled copies that map remainder 10 to check digit 0 accept
  invalid NIPs — that bug class is why this library exists.
- **Regon**: weights 8,9,2,3,4,5,6,7 mod 11; **remainder 10 encodes check
  digit 0** — the opposite edge from NIP. The 14-digit local-unit form
  checks only the 9-digit parent prefix; the documented 13-weight serial
  check is deliberately NOT enforced (KRS-published branch REGONs falsify
  it — real master data fails that scheme).
- **DE VAT**: ISO 7064 Mod 11,10 over all 9 digits, **seed 5**, valid iff
  final check == 1. Faithful port of python-stdnum `mod_11_10`; verified
  vectors live in the `validDEVATChecksum` doc comment (BMF example
  DE136695976 passes, DE136695978 fails).
- **AT VAT**: `U` plus 8 digits, check digit `(6 - luhn) mod 10`; bare
  `AT` + 8 digits is accepted and **the U is filled in on store** (the
  official `ATU` form, so both spellings compare equal).
- **CH VAT**: `CHE` plus 9 digits, or the ISO spelling `CH` (same check,
  stored as typed), weights 5-4-3-2-7-6-5-4, check digit 11 minus the sum
  mod 11, **a result of 10 is unassignable**; the invoice suffix
  (`MWST`, `TVA`, `IVA`, `TPV`) is **stripped on store**.
- **VAT prefix is not a CountryCode**: `EL` (Greece), `XI` (Northern
  Ireland) and `CHE` (Switzerland) are VAT prefixes outside ISO; `GR` is
  accepted and stored as typed (no `EL` rewrite: open policy call, ROADMAP).
- **PL VAT** runs the NIP checksum (the placeholder `PL1234567890` fails
  it); **FR / ES / IE / CY** are shape-checked only (check digits
  demand-gated). All-zero `NIP` / `REGON` placeholders pass their checksums;
  excluding them needs a source (ROADMAP).
- **LEI**: ISO 17442 — map A=10..Z=35, whole string mod 97 must equal 1.
- **CountryCode**: officially-assigned ISO 3166-1 alpha-2 **only**. XK, EU,
  ZZ are deliberately absent from `assignedCountryCodes`; a billing
  jurisdiction must resolve to an assigned country. The table is
  hand-maintained — additions need an ISO source, not a vibe.
- **RegisterRef.Registry** is opaque by design: the domain never inspects its
  semantics (jurisdiction codes are owned by whoever resolves the reference).

## Type separation doctrine

`VATID`, `TaxNumber`, and `NIP` are deliberately distinct string types:

- A VAT ID starts with a VAT prefix; a national tax number never does.
  `ParseTaxNumber` rejects a value that is a VAT ID, a VAT ID with a
  mistyped digit, or two letters followed by digits
  (`legalparty.tax_number.vat_shape`). The guard is narrow on purpose: a
  broad "prefix plus letters" rule would also refuse tax numbers that merely
  start with two letters (an Italian codice fiscale does), so a malformed
  prefixed VAT ID can still pass as a generic tax number (ROADMAP).
- A tax number is validated for a country, which must be an assigned ISO
  code (`legalparty.tax_number.country_invalid`).
- Unprefixed domestic forms (bare NIP) must be normalized to prefixed form by
  the caller — `ParseVATID` will not guess a country.
- Normalization convention (fleet-wide): uppercase, trim, strip separators
  (space, `-`, `.`, `/`) via `normalizeTaxIdentifier`. Stored forms are
  canonical: `VATID` keeps its prefix (AT fills the U in, CHE drops the VAT
  suffix), `NIP` and `Regon` store bare digits (PL prefix accepted on input,
  stripped on store).

## Consumers (blast radius of semantic changes)

1. `cqrs-htmx/legalparty-model` — the CQRS aggregate layer over these types
   (`aliases.go` bridges; its duplicate value sources are gone).
2. `invoices` — delegates its checksum validation (Polish NIP, German VAT
   ID) to this library via `internal/models/tax_id_validation.go`.
3. `company-master-data` — direct dependency; delegates its NIP, REGON,
   German VAT and LEI checks to this library (`internal/domain/checksum.go`);
   its own `go.work` uses this checkout, so its suite runs against the tree.

Loosening a validator here can silently un-fix a bug in a consumer; tighten
only with a regulatory reference and update the three consumers' tests.

## Documentation model

`README` sells, `STACK.md` records dependency decisions, `CHANGELOG.md` is
append-only history, `TODO_LIST.md` holds open bounded work only (done rows
are REMOVED and recorded in CHANGELOG), `FEATURES.md` is the honest status
inventory, `ROADMAP.md` holds demand-gated ideas, `docs/DOMAIN_LANGUAGE.md`
is the glossary (this library is vocabulary — its types ARE the fleet's
canonical identifier terms). Verify doc claims against code before trusting
them; fix drift on sight.

Snapshot convention: `docs/status/` holds point-in-time session reports —
immutable once written; superseding work gets a NEW report, and open items
in old reports are resolved by inline annotation (done-at verdicts), never
by rewriting history. The review-artifact dirs (`docs/architecture-understanding/`,
`docs/reviews/`, `docs/modularization/`) are the same class of artifact:
append-only, indexed by `docs/architecture-understanding/README.md`, and
tracked by docs-gates for annotation (never freshness-regressed by new
commits).

## Testing pattern

Table-driven, `t.Parallel()` on every test and subtest. `wantCode == ""`
means the input must be accepted AND normalize to `want` exactly; otherwise
the input must reject with exactly that machine code. Vectors are pinned
regulatory examples — the Polish MoF NIP (5260000152), the BMF DE VAT
example, live GLEIF records carried as constants, the python-stdnum and
gobl vectors behind the AT / CH / PL ports — so tests need no network.

## Repo conventions

- Go 1.27; modern idioms are expected (`for i := range 9` int-range loops).
- Branch mainline is `master`; PRs gate on CI — cut the PR branch BEFORE
  committing anything meant for it (a PR merged from an older branch tip
  strands later commits; that is how the five-skill review artifacts missed
  PR #1).
- Dependabot: weekly gomod + github-actions updates, minor+patch grouped.
- Releases: CHANGELOG entry + annotated tag.
- `reports/` is a gitignored local artifact dir (coverage output).
