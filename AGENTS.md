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
- Release smoke: `scripts/release-smoke.sh vX.Y.Z` runs a throwaway program
  against a published tag through the public proxy (the proxy proof a
  release needs; add an assertion line when a release ships a headline
  behavior). Formatting: dprint owns markdown/json/yaml (`dprint.json`); Go
  formatting goes through buildflow.

## Tool gotchas

- `.golangci.yml` is buildflow-generated (`-s golangci-lint-auto-configure
  --fix` expands it). Don't hand-curate the linter list; it differs from
  sibling repos by design (per-project tailoring).
- buildflow's result cache can go stale after NEW files appear and in
  single-step drill-downs: a step that reports "0 files scanned" is lying.
  Re-run with `BUILDFLOW_NO_RESULT_CACHE=1`.
- `dprint.json` fetches its four plugins over the network on first use (a
  cold run can hang on it). Decision (2026-11-23): accept the fetch, cached
  in `~/.cache/dprint`; local `.wasm` paths would break CI portability.
- Lint policy: the three global data tables (`assignedCountryCodes`,
  `countryCodeSet`, `vatRules`) carry `//nolint:gochecknoglobals` with inline
  justifications, `wsl_v5` stays enabled, and `golangci-lint: 0 issues` is
  the steady state. Warning-severity detect-only findings are triaged, not
  chased: art-dupl (fuzz seed similarity), branching-flow (fixed-length
  loops), govulncheck stdlib advisories, the RegisterRef opaque-string swap
  hazard, "use internal/" (all-public by design), and `lo.SliceToMap` /
  `lo.Reduce` (samber/lo would break the one-dependency floor).
- Full CI-fidelity battery: `BUILDFLOW_NO_RESULT_CACHE=1 buildflow
  --build-mode full` (~1-10 min); `--build-mode dev` is the fast loop. The
  findings gate exits non-zero on error-severity findings; read the
  summary, not just the exit code.
- `docs-gates run .` runs inside buildflow (FATALs without TODO_LIST.md).
  `freshness` and `freshness --audit-all` must both be green before a
  push: every open §f row is rowed in TODO_LIST/ROADMAP or struck as
  `~~row~~ done at <hash>`; a bare "DONE" in prose passes the eye and
  fails the gate. Harvest a report's rows the session it lands.
- Reference implementations are local: python-stdnum via
  `uv pip install --no-deps --target /tmp/stdnum python-stdnum`
  (`PYTHONPATH=/tmp/stdnum/lib`), gobl under
  `$(go env GOMODCACHE)/github.com/invopop/gobl@*/regimes/`. Port from
  stdnum, cross-check against gobl. Quote a cross-check total in a doc only when its
  driver is committed under `scripts/`: the v0.4.0 totals came from a
  `/tmp` driver that died with the machine.
- The auto-commit daemon bypasses the formatting lane (it sweeps the
  working tree unformatted) and can sweep files between `git status` and
  `git commit`, so that commit no-ops. After a sweep run `dprint check`
  before pushing; before committing, run `git status --short` and make the
  commit the first command of its own `&&` chain.
- Proof hygiene: to prove a gate catches a drift, break a COPY under
  `/tmp` and run the gate on it, never `sed -i` the real file. Count this
  file with `buildflow -s go-structure-linter`, not `wc -l` (they differ
  at the 220-line cap).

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
  final check == 1 (port of python-stdnum `mod_11_10`; a leading zero is
  accepted here and refused by stdnum, parked in ROADMAP for a source).
- **AT VAT**: `U` plus 8 digits, check digit `(6 - luhn) mod 10`; bare
  `AT` + 8 digits is accepted and **the U is filled in on store**.
- **CH VAT**: `CHE` or the ISO spelling `CH` plus 9 digits (same check,
  **stored as typed**), weights 5-4-3-2-7-6-5-4, check digit 11 minus the
  sum mod 11, **a result of 10 is unassignable**; the invoice suffix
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
  `ParseTaxNumber` rejects a VAT ID, a VAT ID with a mistyped digit, or two
  letters followed by digits (`legalparty.tax_number.vat_shape`), and that
  check outranks the country check. The guard is narrow on purpose (an
  Italian codice fiscale starts with letters), so a malformed prefixed VAT
  ID can still pass as a generic tax number (ROADMAP).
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
3. `company-master-data` — delegates NIP, REGON, German VAT and LEI checks
   here (`internal/domain/checksum.go`); its `go.work` uses this checkout.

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
- Releases follow CONTRIBUTING.md; the CHANGELOG header carries the tag
  date, not the last commit's.
- `reports/` is a gitignored local artifact dir (coverage output).
