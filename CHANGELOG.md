# Changelog

All notable changes. Dates are 2026 unless stated.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added

- `scripts/release-smoke.sh vX.Y.Z`: runs a throwaway program against a published tag through the public module proxy and asserts each release's headline behavior (seven assertions, pass on v0.4.0; the three v0.4.0 ones fail on v0.3.0).
- `CONTRIBUTING.md` "Releasing": the seven-step release checklist, including the order (consumers, push, CI green, CHANGELOG and `SECURITY.md`, tag, GitHub Release, smoke test) and the rule that release notes are read end to end before publishing.

### Changed

- The canonical-facts gate grew from 81 to 85 checks: the README clause that `CH` is checked and stored as typed is pinned, a stale "keeps a local REGON checksum" claim is forbidden in `AGENTS.md` too, and the release smoke script must exist and be executable.
- `AGENTS.md`: the `docs-gates` bullet now states the rule (every open report row is rowed or struck; `audit-all` green before a push) instead of a red state; the gobl path names `go env GOMODCACHE`; four gotchas from the v0.4.0 sessions are recorded (the auto-commit daemon racing a commit, proofs on copies only, counting the file with the gating tool, cross-check totals only with a committed driver).
- `docs/architecture-understanding/README.md` states that the diagrams and the modularity report describe the tree of 2026-11-22, before the `vatid.go` split and the rule table.
- Every `§f` row of the 2026-11-22 and 2026-11-23 status reports (16-24, 18-44, 19-59, 02-22, 02-57) and of the 2026-12-03 reports carries a verdict (done with evidence, decided against, foreign repo, or routed to `TODO_LIST.md` / `ROADMAP.md`); `docs-gates rows` is clean on all of `docs/status/`.
- `FEATURES.md` gains a Rejections section (frozen codes, single-tag messages, release smoke test) and corrects four line references that had moved by one.
- `ROADMAP.md` gains a Decisions section (pkg.go.dev suppression accepted, the v0.4.0 post-review additions shipped without a keep-or-revert verdict, consumer cadence) and carries two ideas that only lived in reports (a malformed prefixed VAT ID as a generic tax number, one `got <value>` renderer).
- `docs/DOMAIN_LANGUAGE.md` defines the generic row and "demand-gated".

### Fixed

- The v0.4.0 header carried the last commit's date (2026-12-02); the tag and the release are dated 2026-12-03. Corrected on `master`; the tag itself is unchanged.

## [v0.4.0] - 2026-12-03

### Added

- Swiss VAT IDs: `ParseVATID` accepts the `CHE` prefix and enforces the Swiss UID check digit (weights 5-4-3-2-7-6-5-4 over the first eight digits, the ninth is 11 minus their sum mod 11; a result of 10 is unassignable, so such numbers are never issued). The language-dependent VAT suffix Swiss invoices print behind the UID (`MWST`, `TVA`, `IVA`, `TPV`) is accepted and stripped on store: `CHE-107.787.577 IVA` stores as `CHE107787577`. The ISO spelling `CH` plus 9 digits runs the same check and is stored as typed. Port of python-stdnum `stdnum/ch/uid.py`; gobl's `regimes/ch` computes the same digit.
- Austrian UID check digit: `(6 - luhn) mod 10` over the seven digits before it. Port of python-stdnum `stdnum/at/uid.py`; gobl's `regimes/at` computes the same digit. Until now the Austrian form was shape-checked only.
- `EL` (Greece), `XI` (Northern Ireland) and `CHE` (Switzerland) are accepted as VAT prefixes: a VAT ID no longer has to start with an ISO country code, because three VAT prefixes are not one. `GR` stays accepted and is stored as typed.
- Letter-bearing VAT shapes parse instead of being refused for their letters: French (a two-character tax key that may carry letters, plus nine SIREN digits), Spanish, Irish and Cypriot. Each has its exact length and is shape-checked only; their check digits stay demand-gated (ROADMAP).
- `RegisterRef.IsValid`, which completes the one-call validity surface over every value type.
- Rejection code `legalparty.tax_number.country_invalid`: `ParseTaxNumber` refuses a zero or unassigned country. The country was documented as part of the contract and was never checked.
- The canonical-facts gate pins the frozen rejection-code contract: every `legalparty.*` code a parser emits must be named in `AGENTS.md`, and every code named there must be emitted. The gate grew from 26 to 81 checks, with anchors for every new rule.

### Changed

- Polish VAT IDs run the NIP checksum (the Polish VAT ID is the NIP). `PL1234567890`, a sequential placeholder that fails the checksum, was accepted and is now rejected with `legalparty.vat_id.checksum_failed`; fixtures must use a checksum-valid value such as `PL5260000152`.
- Austrian VAT IDs store in the official `ATU` form: bare `AT` plus 8 digits is accepted and gets its U back, so `AT13585627` and `ATU13585627` no longer store as two different values.
- `ParseTaxNumber` refuses a value that is a VAT ID, or a VAT ID with a mistyped digit, instead of accepting it as a tax number. The Dutch, Austrian and Swiss forms used to slip through because the old guard only recognized digits-only national parts. The guard stays narrow on purpose: tax numbers that merely start with two letters (an Italian codice fiscale does) are unaffected.
- `ParseTaxNumber` normalizes the country it is given, so a lowercase `CountryCode("de")` now gets the German 10-13 digit rule instead of the generic one.
- `ParseVATID` is driven by one jurisdiction rule table: `vatRules` in `vatid.go` holds one row per VAT prefix (canonical spelling, shape, checksum, with its source named), and the checksum ports live in the new `vatidrules.go`. A new jurisdiction is one row. This replaces the country switch and the two-pass alphabet-then-length validation.
- FR, ES, IE and CY VAT IDs have exact lengths (11, 9, 8-9 and 9 characters behind the prefix); other lengths under those prefixes are rejected.
- Rejection messages name the jurisdiction, the wanted shape and what was typed ("the national part of a VAT ID with prefix AT is U plus 8 digits, got 12345678") or the failing identifier ("Polish NIP 1234567890 fails its checksum"). Every body message ends with the offending input.
- Rejection messages no longer contain a second machine tag: an inner rejection (a country code, a VAT shape) is quoted as its bare prose through `rejectionMessage`, so `Error()` reads `[rejection:legalparty.tax_number.vat_shape] XY12345678 looks like ...` once, not twice. Messages are human-facing prose and the codes are unchanged.
- A bad country code is quoted in its message: `invalid country code "XY" (want an ISO 3166-1 alpha-2 code)`, so a blank or whitespace input is visible.
- The two-letter-prefix refusal in `ParseTaxNumber` keeps its code (`legalparty.tax_number.vat_shape`) but no longer claims "parse it as a VAT ID" when the prefix is no country: the hint names the real reason (`XY12345678 looks like a VAT ID, but a VAT ID starts with the prefix of its country: country code XY is not an officially assigned ISO 3166-1 alpha-2 code`), and a mistyped VAT ID names its checksum failure.
- `legalparty.tax_number.vat_shape` outranks `legalparty.tax_number.country_invalid`: a VAT ID typed into a tax-number field is reported as such whatever country the caller passed. Every input that takes this path was already refused before.
- `ParseNIP` shares its checksum with the PL VAT rule through `validNIPChecksum`; its behavior is unchanged.

### Fixed

- Swiss VAT IDs were rejected in every spelling.
- Dutch, Austrian and Swiss VAT IDs were accepted as tax numbers, the exact conflation the type doctrine forbids.
- `ParseTaxNumber` accepted a zero or unassigned country.
- `ROADMAP.md` claimed Spanish VAT IDs fall through to the generic shape check; they were rejected for their letters.
- `README.md`, `STACK.md` and `AGENTS.md` still said company-master-data keeps a local REGON checksum; it has delegated to `ParseRegon` since v0.2.0.

### Verification

- 25,737 inputs cross-checked against python-stdnum 2.2: AT, CHE, CH and PL verdicts agree on 16,000 generated numbers (about one in ten accepted, so the check is not vacuous), and every reference-valid ES, IE, CY, EL and FR number is accepted with its canonical form. The 4,000 generated DE numbers agree on 3,954; the other 46 start with a zero, which stdnum refuses and this library accepts. That difference predates this change and stays open until a regulatory source names the rule (ROADMAP).
- gobl's own regime vectors (AT: `U38516405`, `U64727905`; CH: `CHE-284.156.502`, `CHE-432.825.998` and four more; FR: `0L433754066`; IE: five numbers) agree with this library's verdicts.
- Three consumer suites (invoices, company-master-data, cqrs-htmx/legalparty-model) run against this tree; the verdicts are recorded in `docs/planning/2026-12-02_17-38_SUPERB-vat-jurisdiction-rules-and-taxnumber-doctrine.md`.

## [v0.3.0] - 2026-11-23

### Added

- Canonical-facts drift gate (`scripts/check-canonical-facts.sh`, 26 checks) plus a CI job: every documented validation rule must carry its code anchor and every drift that once burned a session is asserted absent — docs and code can no longer disagree silently.
- Uniform `IsValid` surface: `LEI.IsValid`, `VATID.IsValid`, `NIP.IsValid`, `Regon.IsValid`, and `TaxNumber.IsValidFor(cc)` — the one-call validity idiom from the type-model review's top finding, parse-and-discard semantics, zero value never valid, TaxNumber validity deliberately country-dependent. Vectors cover valid, invalid, and zero values per type plus the wrong-country case.

### Changed

- `VATID` extracted from `identifiers.go` into `vatid.go` (file-size gate; keeps the root-level file-per-concept convention, mirroring the `taxnumber.go`/`nip.go` precedent). Shared helpers (`normalizeTaxIdentifier`, rune-class checks) stay in `identifiers.go`.
- Consumer adoption sweep complete: `company-master-data` deleted its hand-rolled REGON checksum and delegates to `ParseRegon` (v0.2.0) — the last identifier family in the fleet no longer has a duplicate validator; `cqrs-htmx/legalparty-model` replaced its duplicated identifier vectors with a compact alias-wiring pin (canonical vectors are owned here).

## [v0.2.0] - 2026-11-22

### Added

- `Regon` type with `ParseRegon`: the Polish business registry identifier in both forms — 9-digit entity and 14-digit local unit (checksum weights 8-9-2-3-4-5-6-7 mod 11 over the parent prefix). Remainder 10 encodes check digit 0, the opposite regulation edge from NIP; the 14-digit serial is deliberately not checked against the documented 13-weight scheme (KRS-published branch records falsify it). Vectors pin algorytm.org's official numbers, real KRS odpis records, and the remainder-10 edge in both directions.
- `TestParseTaxNumber` (18 vectors): all three `tax_number.*` rejection codes, the DE 10-13 digit bounds, generic-jurisdiction 5-16 bounds, separator stripping, and the VAT-shape refusal — including the lowercase-prefix and country-independent cases. `TestNewRegisterRef`: both `register.*` rejection codes, constructor trimming, and the zero-value `Validate` ordering. Every shipped parse path now carries vectors; FEATURES shows zero `PARTIALLY_FUNCTIONAL` rows.
- CI workflow (`.github/workflows/ci.yml`): race-enabled tests, go vet, govulncheck, golangci-lint, a consumer-import simulation, dprint docs-format check, and the fleet cue workflow-policy vet — every push and PR now gated; SECURITY.md's scanning claim is true.
- Fuzz targets (`fuzz_test.go`) for the checksum parsers (NIP, Regon, VATID, LEI, TaxNumber), seed-corpus mode in CI; closes the last fleet-pattern gap (go-error-family carries 16 fuzz targets, this repo had zero).
- `.config/**` excluded from dprint (machine-managed project-meta metadata, not project docs — `dprint check` passes bare, which CI relies on).
- Consumer verification sweep (2026-11-22, post-v0.1.1): all three fleet consumers (invoices, cqrs-htmx/legalparty-model, company-master-data) built and race-tested against this HEAD — the v0.1.1 tightenings (NL strict shape, AllowsLEI deny-on-invalid) break nothing; regression fixtures pinned in invoices.

### Fixed

- README carried an MIT license badge while LICENSE is proprietary — badge removed.

## [v0.1.1] - 2026-11-22

### Added

- Repo doc corpus for agent and docs-gates operation: `AGENTS.md` (session context: scope boundary, frozen rejection-code contract, regulation edges, consumer blast radius), `TODO_LIST.md` (REGON support; test vectors for the untested parse paths), `FEATURES.md` (honest inventory — TaxNumber, RegisterRef, and the LegalFormClass rule methods are `PARTIALLY_FUNCTIONAL` pending vectors), `ROADMAP.md` (demand-gated: registry IO, more jurisdiction checksums), `docs/DOMAIN_LANGUAGE.md` (glossary + anti-language).
- `.golangci.yml` seeded and expanded via buildflow's `golangci-lint-auto-configure` (the repo previously carried no lint config).
- README installation section and example coverage for `TaxNumber` + `RegisterRef`.

### Fixed

- README validation table drifted from code: `LegalFormClass` listed "branch/trust" (actual classes: public_body, non_profit), `VATID` claimed an FI fixed length (only AT/PL exist), `TaxNumber` claimed a PL NIP-linked rule (only DE has jurisdiction rules). All rows now match `legalform.go`/`identifiers.go`.
- SECURITY.md carried template drift from another repo: supported-version table claimed v0.1.2 (v0.1.0 is current), the vulnerability-report advisory URL pointed at `go-must` instead of `go-legalparty`, and the practices list claimed CI scanning with no CI present.
- `LegalFormClass.AllowsLEI` returned true for values that never passed `ParseLegalFormClass` (an unknown class allowed a LEI while `RequiresRegistryAnchor` denied the same input — the two rules disagreed). Invalid classes now allow nothing; pinned by `TestLegalFormRules`.
- `ParseVATID` accepted Dutch national parts with letters in the nine digit positions (e.g. `NLA23456789B01`) even though its own rejection message promises 9 digits, B, 2 digits. The NL check now enforces that exact shape.

### Changed

- Migration narrative single-homed: README/STACK/AGENTS state current consumer truth, this CHANGELOG owns the history — cqrs-htmx/legalparty-model consumes this library with its duplicate value sources removed, invoices delegates its checksums here (remainder-10 NIP bug fixed), company-master-data adopts directly with only REGON still local.
- AGENTS.md hardened per the docs-health agents-quality guide: temporal qualifiers stripped, dprint remote-plugin and stale-cache gotchas added, the go-structure-linter "use internal/" advisory recorded as a deliberate non-fix.
- Character-class checks (digits, uppercase letters, alphanumerics) single-homed into `isAllDigits`/`isAllUpperAlpha`/`isAllUpperAlphaNumeric`; the five hand-rolled rune loops now share one implementation. `validateFixedLengthVAT` drops its per-call map allocation for a plain switch.
- `TaxNumber` extracted from `identifiers.go` into `taxnumber.go` (file-size gate; keeps the root-level file-per-concept convention, mirroring `nip.go`).

## [v0.1.0] - 2026-11-21

### Added

- Extracted from `cqrs-htmx/legalparty-model`: `CountryCode` (assigned ISO 3166-1 alpha-2 only), `LegalFormClass`, `LEI` (ISO 17442 mod-97), `VATID` (DE ISO 7064 Mod 11,10 checksum; NL BTW; fixed-length; generic EU), `TaxNumber`, `RegisterRef` — separator normalization and go-error-family rejection codes throughout.
- New `NIP` with the regulation-correct weighted checksum (weights 6-5-7-2-3-4-5-6-7 mod 11, remainder 10 invalid) — fixing the class of bug in hand-rolled copies that mapped remainder 10 to check digit 0.
- Checksum-vector tests pinning live GLEIF records, the BMF DE example, and the MoF PL example.
