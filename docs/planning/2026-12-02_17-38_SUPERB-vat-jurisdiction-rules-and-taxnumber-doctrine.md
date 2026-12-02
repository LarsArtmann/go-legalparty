# SUPERB — VAT jurisdiction rules and the TaxNumber doctrine (AT + CH demanded)

**Created:** 2026-12-02 17:38 CET · pareto-planning skill (agent, glm-5.4, Crush)
**Inputs:** session probe of all eleven findings (2026-12-02 17:0x), `TODO_LIST.md`
(empty), `ROADMAP.md`, `CHANGELOG.md` head, plans
`docs/planning/2026-11-22_19-05_pareto-execution-plan.md` and
`2026-11-22_19-38_pareto-execution-plan-v2-verified-backlog.md`, status reports
`docs/status/2026-11-23_05-03_character-class-dedup-session-status.md` and
`2026-11-23_02-57_pareto-v2-closure-v0.3.0-release-status.md`.
**Git state at planning time:** clean tree @ `2ed26c8`, `master` level with
`origin/master`, tests green.
**Demand signal:** owner asked for AT and Swiss support ("We should"), then
ordered this plan executed end to end.

## Why this plan is Markdown

The skill's step 4 asks for a styled HTML report. The owner's instruction for
this session names a `.md` file with a Mermaid or D2 execution graph, and both
earlier plans in this directory are Markdown. The instruction wins.

## Errata — verified before ranking (skill step 0)

| Backlog or earlier claim                                                                             | Verdict                                                                                                                                                                     | Evidence                                                                                                |
| ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| "PL VATID checksum is demand-gated" (`ROADMAP.md:21`)                                                | **Lifted by this session.** The owner reviewed the list that named it and ordered execution; the consumers' PL fixtures are checksum-valid NIPs, so nothing they pin breaks | `company-master-data` fixtures `PL1090007212`, `PL1090007229` re-computed by hand; sweep in M8 confirms |
| "ES currently falls to the generic 8-12 shape check" (`ROADMAP.md:26`)                               | **False.** A Spanish VAT ID carries letters and is rejected outright (`legalparty.vat_id.national_invalid`)                                                                 | probe: `ESB86218445`, `IE6388047V` both rejected (`vatid.go:86`)                                        |
| "company-master-data keeps a local REGON checksum" (`README.md:50`, `STACK.md:32`, AGENTS consumers) | **Stale since v0.2.0 adoption**                                                                                                                                             | `company-master-data/internal/domain/checksum.go:57` calls `legalparty.ParseRegon`                      |
| "Jurisdiction rule seam is speculative — do not build it" (`ROADMAP.md:45`)                          | **Trigger reached.** This session adds three checksums, three letter-bearing shapes and three new prefixes; the switch would accrete to eight cases                         | ROADMAP's own trigger: "a third or fourth jurisdiction grows real per-country rules"                    |
| "The leading U is display format, not part of the identifier" (`vatid.go:46`)                        | **Wrong.** The Austrian UID is U plus 8 digits whose last digit is a check digit; the library enforces neither the U nor the check digit                                    | python-stdnum 2.2 `stdnum/at/uid.py` (installed to `/tmp/stdnum` for this session)                      |
| Finding 9 (all-zero placeholders pass) and finding 5 (no Firmenbuch type)                            | **Still open, parked below** with the exact unblock condition                                                                                                               | no regulatory source reachable this session; see "Parked"                                               |
| Earlier session answer: AT is "a shape check only (8 digits, no checksum)"                           | True of the code. A check digit exists and is now enforced (M2)                                                                                                             | `stdnum/at/uid.py` doctest: `calc_check_digit('U1358562') == '7'`                                       |

## Goal frame

This library's product IS correctness. Customer value, in order: (a) Austrian
and Swiss parties parse at all, with their real check digits (the owner's
demand); (b) the three fleet consumers never silently break; (c) the type
doctrine in `docs/DOMAIN_LANGUAGE.md` holds — a VAT ID is never a tax number,
and a jurisdiction-dependent answer always has a jurisdiction; (d) the docs
tell the truth about all of it.

## Decisions (and the alternative each one rejected)

| #   | Decision                                                                                                   | Rejected alternative                          | Why                                                                                                                                                                                                             |
| --- | ---------------------------------------------------------------------------------------------------------- | --------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1  | One jurisdiction **rule table** behind `ParseVATID`: canonical spelling → shape → checksum, per VAT prefix | Accreting switch cases in `validateVATLength` | The ROADMAP pre-decided the seam for exactly this trigger; a switch would spread letter rules and checksums over three functions                                                                                |
| D2  | AT: bare `AT` + 8 digits is accepted and stored in the official `ATU` form; the check digit is enforced    | Rejecting the U-less spelling                 | Filling the U keeps every value that parsed before parseable (only wrong check digits newly fail), and ends the two-spelling split                                                                              |
| D3  | CHE: the VAT suffix (`MWST`, `TVA`, `IVA`, `TPV`) is stripped on store; the UID is the identifier          | Keeping the suffix                            | The suffix is language-dependent presentation, not identity (`stdnum/ch/vat.py`)                                                                                                                                |
| D4  | `EL` and `XI` are accepted as VAT prefixes; `GR` stays accepted and is NOT rewritten to `EL`               | Canonicalizing `GR` → `EL`                    | A stored-value change nobody asked for; the bug was that `EL` was refused at all                                                                                                                                |
| D5  | ES / IE / CY / FR get exact shapes with letters where the forms carry them, **no checksum**                | Porting their check digits                    | Demand-gated by ROADMAP rule; the shapes alone stop rejecting valid IDs, and a mis-port can only add false rejections                                                                                           |
| D6  | PL VAT IDs run the library's own NIP checksum                                                              | Leaving it shape-only                         | The ROADMAP's "last known message-vs-check gap"; consumers' fixtures verified valid (errata)                                                                                                                    |
| D7  | New rejection code `legalparty.tax_number.country_invalid`                                                 | Reusing `legalparty.country.*`                | House pattern is subject-specific codes (`vat_id.prefix_invalid` wraps the country error the same way); consumers switching on the `tax_number.` prefix keep one namespace                                      |
| D8  | The country check runs after the `required` check                                                          | Country first                                 | An empty value is the user's error to fix first; the contract "empty → required" holds for every country                                                                                                        |
| D9  | TaxNumber refuses a value that is a VAT ID, **or fails only its checksum**, or is two letters plus digits  | Refusing every "VAT prefix + letters" value   | The broad rule rejects Italian codici fiscali (they start with two letters, e.g. `MR…`), which are legitimate tax numbers                                                                                       |
| D10 | All-zero NIP / REGON placeholders stay accepted                                                            | Rejecting `0000000000`                        | Tightening needs a regulatory source; the reference implementation excludes neither (repo rule: "not a vibe")                                                                                                   |
| D11 | No Firmenbuch number type in this session                                                                  | A shape-only type                             | No authoritative check-letter source was reachable; a wrong rule is worse than the opaque `RegisterRef` status quo                                                                                              |
| D12 | Commit and push to `master`, **no tag**                                                                    | Cutting a release                             | The owner asked for commit and push; consumers pin tags, so nothing reaches them until a deliberate release                                                                                                     |
| D13 | The ISO spelling `CH` plus 9 digits runs the Swiss UID check and is stored as typed                        | Leaving `CH` on the generic digits-only rule  | A second, unchecked spelling of the same identifier would be a bypass. No consumer repo carries a `CH`/`CHE` VAT fixture, so nothing pinned breaks; source is the same as D3 (python-stdnum `stdnum/ch/uid.py`) |
| D14 | In `ParseTaxNumber`, `vat_shape` outranks `country_invalid`                                                | Country first                                 | Whether a value is a VAT ID does not depend on the country the caller passed. Every input that takes this path was already refused at HEAD, so only the code of a rejection moves, never an accept              |

## Pareto breakdown

### The 1% that delivers 51%: the rule table, built once, right

One structural change — a VAT prefix concept plus a per-prefix rule table —
carries the whole demand. It is the only place where AT, CH, PL, ES, IE, CY,
`EL` and `XI` can be added without the code getting worse, and it closes
findings 1, 2, 3, 4 and 8 of the session's list in one move.

### The 4% that delivers 64%: + the TaxNumber doctrine closure

Three small edits to one function stop VAT IDs passing as tax numbers (the
conflation this library exists to prevent), make the jurisdiction argument
real, and turn one dead-end message into a truthful one. Findings 6, 7, 10.

### The 20% that delivers 80%: + proof, not confidence

The ports are cross-validated against the published reference implementation
itself (python-stdnum, run locally), every new rejection path gets a pinned
vector, the three consumer suites run against this HEAD, and the full
buildflow battery runs once with the result cache off.

### The other 20% to reach 100%

Docs that match the code (README, FEATURES, DOMAIN_LANGUAGE, ROADMAP,
CHANGELOG, AGENTS.md, the canonical-facts gate), the three minors, the plan
file itself, commits, push, and the CI watch. Parked with unblock conditions:
Firmenbuch type, all-zero exclusion, `GR` → `EL`, ES/IE/CY/EL/XI/GB checksums,
GB government forms.

## Execution graph

```mermaid
flowchart TD
    subgraph T1["Tier 1% → 51%"]
        M1["M1 rule-table seam\nvatRule: canonical → shape → check"]
        M5["M5 EL / XI prefixes\nES / IE / CY / FR letter-bearing shapes"]
        M2["M2 Austria\nATU canonical form + check digit"]
        M3["M3 Switzerland\nCHE prefix + UID check digit + suffix"]
        M4["M4 Poland\nNIP checksum inside PL VAT"]
    end
    subgraph T4["Tier 4% → 64%"]
        M6["M6 TaxNumber doctrine\nVAT IDs refused, country validated"]
    end
    subgraph T20["Tier 20% → 80%"]
        X1["X1 differential cross-check\nvs python-stdnum (local)"]
        M8["M8 consumer sweep\ninvoices, company-master-data, legalparty-model"]
        M10["M10 full battery\nrace, vet, canonical-facts, buildflow full"]
    end
    subgraph TR["Rest → 100%"]
        M7["M7 minors\nconst dedupe, ToUpper, RegisterRef.IsValid"]
        M9["M9 docs truth\nREADME, FEATURES, glossary, ROADMAP, CHANGELOG, AGENTS, gate"]
        M11["M11 plan verdicts, commit, push, CI watch"]
    end
    subgraph P["PARKED — source- or demand-gated"]
        P1["P1 Firmenbuch type\nneeds an authoritative algorithm source"]
        P2["P2 all-zero exclusion\nneeds a regulatory source"]
        P3["P3 GR → EL, ES/IE/CY/EL/XI/GB checksums\npolicy / demand"]
    end
    M1 --> M2
    M1 --> M3
    M1 --> M4
    M1 --> M5
    M2 --> X1
    M3 --> X1
    M4 --> X1
    M5 --> X1
    M6 --> M8
    X1 --> M8
    M8 --> M9
    M7 --> M10
    M9 --> M10
    M10 --> M11
    P -.unblock conditions in this plan.-> TR
```

## Comprehensive plan — medium granularity (30–100 min each, ALL todos, sorted)

Sorted by importance → impact → effort → customer value. Every task is in
this repo except M8's three test runs, which only read the consumer repos.

| #   | Task (30–100 min)                                                                                                                                       | Tier | Impact   | Effort | Customer value                                                                   | Depends on |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | -------- | ------ | -------------------------------------------------------------------------------- | ---------- |
| M1  | Rule-table seam: `vatRule` (canonical, shape, check), the prefix split (`CHE` first, then ISO alpha-2 or a VAT-only prefix), generic fallback unchanged | 1%   | Critical | 60m    | AT and CH become expressible at all; five findings closed at root                | —          |
| M2  | Austria: official `ATU` canonical form (U filled in), UID check digit ported from `stdnum/at/uid.py`, vectors                                           | 1%   | Critical | 45m    | The Solcom Austria customer's IDs parse with a real check digit                  | M1         |
| M3  | Switzerland: `CHE` prefix, UID check digit ported from `stdnum/ch/uid.py`, VAT suffix stripped, vectors                                                 | 1%   | Critical | 45m    | Swiss VAT IDs parse for the first time                                           | M1         |
| M4  | Poland: PL VAT IDs run the NIP checksum through one shared `validNIPChecksum`                                                                           | 1%   | High     | 30m    | The library's own checksum stops being skipped in prefixed form                  | M1         |
| M5  | `EL` / `XI` VAT prefixes; ES, IE, CY, FR exact shapes with letters allowed                                                                              | 1%   | High     | 30m    | Greek, Northern Irish, Spanish, Irish, Cypriot and French IDs stop being refused | M1         |
| M6  | TaxNumber: refuse VAT IDs and mistyped ones, validate and normalize the country (new code `tax_number.country_invalid`), truthful message               | 4%   | Critical | 45m    | The type doctrine holds; garbage jurisdictions are rejected                      | —          |
| M8  | Consumer sweep: run invoices, company-master-data and legalparty-model suites against this HEAD through isolated `/tmp` workspaces                      | 20%  | Critical | 45m    | No silent consumer break (the v0.1.1 lesson)                                     | M2–M6      |
| M10 | Battery: `go test -race`, `go vet`, canonical-facts gate, `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --build-mode full`, findings triaged                   | 20%  | High     | 30m    | CI-fidelity before anything is pushed                                            | M1–M9      |
| M9  | Docs truth: README, FEATURES, DOMAIN_LANGUAGE, ROADMAP, CHANGELOG `[Unreleased]`, AGENTS.md, canonical-facts anchors                                    | R    | High     | 60m    | pkg.go.dev face and agent sessions tell the truth                                | M1–M8      |
| M7  | Minors: duplicate constant, redundant `ToUpper`, `RegisterRef.IsValid`                                                                                  | R    | Low      | 30m    | One validity idiom; less noise                                                   | —          |
| M11 | Plan verdicts and errata appended, `git status`, detailed commit(s), push, `gh run watch --exit-status`                                                 | R    | Med      | 30m    | The work lands and is proven green                                               | all        |

## Fine breakdown — at most 12 min per task (ALL todos, execution order)

| #   | Task (≤12 min)                                                                                                                             | Parent | Est |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------ | ------ | --- |
| F01 | `vatRule` type and `vatRules` table in `vatidrules.go`; DE and NL moved behind it with identical behavior                                  | M1     | 12m |
| F02 | Dispatch `validateVATNationalPart` (canonical → shape → check); delete `validateFixedLengthVAT` and the two-pass character loop            | M1     | 10m |
| F03 | `splitVATID`: `CHE` matched before the two-letter prefix, then assigned ISO code or VAT-only prefix; message names the VAT prefix          | M1     | 10m |
| F04 | `go test ./...` and the buildflow lint leg; every pre-existing vector green before any behavior is added                                   | M1     | 8m  |
| F05 | Port the Austrian check digit `(6 − luhn(body[:7])) mod 10` with named constants; comment cites `stdnum/at/uid.py`                         | M2     | 12m |
| F06 | `canonicalATVAT`: U-less input gets the U filled; stored form is `ATU` + 8 digits                                                          | M2     | 8m  |
| F07 | AT vectors: `ATU13585627` ok, `AT U13585627`, `AT13585627` → `ATU13585627`, `ATU13585626` checksum, short and lettered shapes              | M2     | 12m |
| F08 | Cross-check AT vectors plus 2,000 generated bodies against `stdnum.at.uid`                                                                 | M2     | 12m |
| F09 | Port the Swiss UID check digit (weights 5-4-3-2-7-6-5-4, 11 − sum mod 11, 10 impossible); comment cites `stdnum/ch/uid.py`                 | M3     | 12m |
| F10 | `canonicalCHEVAT` strips `MWST` / `TVA` / `IVA` / `TPV`; stored form is `CHE` + 9 digits                                                   | M3     | 8m  |
| F11 | CHE vectors: the two reference numbers, the two suffix forms, short, unknown suffix, bare UID refused                                      | M3     | 12m |
| F12 | Cross-check CHE vectors plus 2,000 generated numbers against `stdnum.ch.uid` and `stdnum.ch.vat`                                           | M3     | 12m |
| F13 | Extract `validNIPChecksum` in `nip.go` (weights stay a `nip.go` literal: canonical-facts anchor); `ParseNIP` calls it                      | M4     | 10m |
| F14 | PL rule: 10 digits plus the checksum; flip `PL1234567890` to `checksum_failed`, add `PL5260000152` accepted                                | M4     | 10m |
| F15 | Cross-check 2,000 random PL bodies against `stdnum.pl.nip`; all existing NIP vectors still green                                           | M4     | 10m |
| F16 | `vatOnlyPrefixes` (`CHE`, `EL`, `XI`) with source comment; vectors `EL094259216`, `GR094259216`, `XI980780684`                             | M5     | 10m |
| F17 | ES / IE / CY rules: lengths 9 / 8–9 / 9, letters allowed; doctest vectors accepted, wrong lengths rejected                                 | M5     | 12m |
| F18 | Confirm the letter-bearing vectors validate in `stdnum.es.nif`, `stdnum.ie.vat`, `stdnum.cy.vat`                                           | M5     | 8m  |
| F19 | Country check after `required`: `ParseCountryCode`, new code `tax_number.country_invalid`, normalized code feeds the body rule             | M6     | 10m |
| F20 | `rejectVATShapedTaxNumber`: parses as VAT ID, or fails only its checksum, or two letters plus digits → `vat_shape`                         | M6     | 12m |
| F21 | Truthful message when the two-letter prefix is not a country (code unchanged)                                                              | M6     | 8m  |
| F22 | TaxNumber vectors: NL / AT / CHE VAT IDs refused, mistyped CHE refused, country `""`, `XX`, lowercase `de`, dead-end message               | M6     | 12m |
| F23 | Fuzz seeds widened: CHE, bare AT, EL, XI, empty country                                                                                    | M6     | 6m  |
| F24 | Delete `minVATPrefixedLength`, use `minVATIDLength`                                                                                        | M7     | 5m  |
| F25 | Drop the redundant `strings.ToUpper` in `ParseNIP`                                                                                         | M7     | 5m  |
| F26 | `RegisterRef.IsValid` plus vectors and its FEATURES row                                                                                    | M7     | 12m |
| F27 | Isolated `/tmp` workspace for invoices; run its suite against this HEAD; record the verdict                                                | M8     | 12m |
| F28 | Same for company-master-data (copy its `go.work`, add this module)                                                                         | M8     | 12m |
| F29 | Same for cqrs-htmx/legalparty-model                                                                                                        | M8     | 10m |
| F30 | Record per-repo verdicts and the fixtures a future version bump will break                                                                 | M8     | 10m |
| F31 | README: VATID and TaxNumber rows, example lines, stale REGON sentence                                                                      | M9     | 12m |
| F32 | FEATURES: VATID, TaxNumber, IsValid rows and line anchors                                                                                  | M9     | 10m |
| F33 | DOMAIN_LANGUAGE: VAT prefix concept; VATID, TaxNumber, RegisterRef rows                                                                    | M9     | 12m |
| F34 | ROADMAP: fix the false ES statement, move AT / CH / PL out of demand-gated, record the landed seam and the parked items                    | M9     | 12m |
| F35 | CHANGELOG `[Unreleased]`: Added / Changed / Fixed with migration notes                                                                     | M9     | 12m |
| F36 | AGENTS.md: scope line, validation-semantics edges, error contract, stale consumer claim                                                    | M9     | 10m |
| F37 | Canonical-facts gate: re-point moved anchors, add CHE weights, VAT-only prefixes and country-rule checks; prove it trips on a seeded drift | M9     | 12m |
| F38 | `go test -race -count=1 ./...` and `go vet ./...`                                                                                          | M10    | 6m  |
| F39 | `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --build-mode full`; read the findings section, not the exit code                                    | M10    | 12m |
| F40 | Triage every new finding; no new suppressions                                                                                              | M10    | 12m |
| F41 | Append execution verdicts and errata to this plan                                                                                          | M11    | 10m |
| F42 | `git status`; commit with a detailed message                                                                                               | M11    | 10m |
| F43 | Push; `gh run watch --exit-status` in the background from push time; read the result                                                       | M11    | 8m  |
| F44 | Final report table to the owner                                                                                                            | M11    | 5m  |

## Parked — with the exact unblock condition

| #  | Item                                                                       | Why not now                                                                                                                                                                                             | Unblock condition                                                                                                                               |
| -- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| P1 | Firmenbuch number type (AT register number, check letter)                  | No authoritative check-letter source reachable this session: the web research tool has no credits, python-stdnum ships no `at/firmenbuch` module, local repos mention Firmenbuch only in business terms | A citable algorithm (RIS / BMJ or a stdnum contribution) plus three real numbers to pin                                                         |
| P2 | Rejecting all-zero NIP / REGON placeholders                                | Tightening without a regulatory source is forbidden by the repo's own rule; `stdnum/pl/nip.py` excludes neither                                                                                         | An official statement that office code `000` and all-zero REGONs are never issued, plus the consumer sweep                                      |
| P3 | Canonicalizing `GR` → `EL`; ES / IE / CY / EL / XI / GB check digits       | A stored-value change nobody asked for; checksums are demand-gated by ROADMAP rule                                                                                                                      | Owner call on `GR`; a consumer billing those jurisdictions (reference modules: `es/nif.py`, `ie/vat.py`, `cy/vat.py`, `gr/vat.py`, `gb/vat.py`) |
| P4 | GB government / health forms (`GD`, `HA`: 5 or 11 characters)              | Demand-gated; GB is outside the EU                                                                                                                                                                      | A consumer billing a UK government body                                                                                                         |
| P5 | Malformed prefixed VAT IDs still pass as generic tax numbers               | Pre-existing narrow gap (NL, ATU today); a broad rule would reject Italian codici fiscali                                                                                                               | A jurisdiction-aware tax-number shape rule, with the codice fiscale case pinned                                                                 |
| P6 | invoices fixture `ATU12345678` is not a check-valid UID (`ATU12345675` is) | Foreign repo; invoices does not route AT through this library, so nothing breaks                                                                                                                        | An invoices backlog row                                                                                                                         |
| P7 | Refusing DE VAT IDs that start with `0` (python-stdnum does)               | Pre-existing difference found by the re-run; tightening needs a BMF or VIES source, none was reachable (errata 11)                                                                                      |                                                                                                                                                 |

## Verification battery

| Gate                                                 | Command                                                       | When    |
| ---------------------------------------------------- | ------------------------------------------------------------- | ------- |
| Unit + race                                          | `go test -race -count=1 ./...`                                | M10     |
| Vet                                                  | `go vet ./...`                                                | M10     |
| Docs ↔ code                                          | `bash scripts/check-canonical-facts.sh .`                     | M9, M10 |
| Quality gate (CI fidelity)                           | `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --build-mode full`     | M10     |
| Differential cross-check against the reference ports | local python-stdnum 2.2, throwaway script in `/tmp`           | M2–M5   |
| Consumers                                            | `GOWORK=/tmp/<repo>.work go test ./...` in each consumer repo | M8      |
| CI on the pushed commit                              | `gh run watch <id> --exit-status`                             | M11     |

## Execution verdicts

A gate that was not run is listed as not run.

| #   | Verdict                    | Evidence                                                                                                                                                                                                                                                                            |
| --- | -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| M1  | DONE                       | `vatid.go`: `vatRuleTable` (nine dedicated rows, one generic row) and `splitVATID`; every pre-existing vector stayed green, with the one intended flip (`PL1234567890`)                                                                                                             |
| M2  | DONE                       | 4,000 generated `ATU` numbers: verdict and stored form agree with `stdnum.at.uid`; gobl's `U64727905` pinned                                                                                                                                                                        |
| M3  | DONE                       | 4,000 generated `CHE` numbers and 4,000 `CH`-typed numbers agree with `stdnum.ch.uid`; 32 suffixed forms agree with `stdnum.ch.vat`; re-run after the review pass (D13)                                                                                                             |
| M4  | DONE                       | 4,000 generated `PL` numbers agree with `stdnum.pl.nip`; the `ParseNIP` vectors are unchanged                                                                                                                                                                                       |
| M5  | DONE                       | Every reference-valid number is accepted with its typed spelling: 1,500 CY, 3,000 EL/GR, 600 ES, 600 IE, 4 FR, 1 XI. Re-run after the review pass: 25,737 inputs, 25,691 in exact agreement; the 46 others are DE numbers starting with zero (errata 11)                            |
| M6  | DONE                       | 35 TaxNumber vectors and 56 VATID vectors pin all codes; 13 message vectors pin the prose (the offending input present, exactly one machine tag); fuzz ran 25 s each on VATID, TaxNumber and NIP, re-run after the review pass, without a failure                                   |
| M7  | DONE                       | `RegisterRef.IsValid`; the duplicate constant and the redundant `ToUpper` are gone                                                                                                                                                                                                  |
| M8  | DONE, one unrelated red    | invoices: 47 packages ok, `TestCatalogEventCatalogTreeFresh` fails identically on its pinned release with `GOWORK=off` (EventCatalog `package.json` drift, not this change); company-master-data 10/10 against this tree; legalparty-model 3/3 with race; no consumer repo modified |
| M9  | DONE                       | canonical-facts 81/81 after re-pointing (five anchors added for the review pass, one of them a line-order check for D14); seeded code and doc drifts trip their checks; `docs-gates freshness` green again                                                                          |
| M10 | DONE, one pre-existing red | race, vet, `golangci-lint` 0 issues, shellcheck clean; full battery: every step green, the findings gate exits 69 on `docs-gates audit-all` (errata 3). The battery was re-run after the review pass                                                                                |
| M11 | pushed; CI verdict below   | see "CI on the pushed commit"                                                                                                                                                                                                                                                       |

## Errata — what changed under this plan

| #  | What                                                                                                                                                                                                                                                                                                                                                                                                       |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | FR is letter-bearing too (gobl `regimes/fr`: `^[A-Z\d]{2}\d{9}$`, a tax key that may carry letters). Found while cross-checking; FR got its own row with the exact 11-character shape, so D5 and M5 were amended                                                                                                                                                                                           |
| 2  | The IE shape is the union of the stdnum and gobl shapes: gobl restricts the second trailing letter to `A` or `H`, stdnum does not, so the looser union refuses neither reference's valid numbers                                                                                                                                                                                                           |
| 3  | `docs-gates freshness` had turned red on the latest report's four unharvested rows (the seven-day window; nothing to do with this change). They are harvested into `TODO_LIST.md`. `freshness --audit-all` stays red on 26 items that older reports carry by reference: an owner-gated HARVEST-or-annotate decision (question g3 of report `2026-11-23_05-03`), recorded in `AGENTS.md`, not resolved here |
| 4  | `AGENTS.md` crossed the 220-line structure gate after its first draft (242 lines); rewritten to 219 lines without dropping a fact; the review pass brought it to 221, so two passages were tightened to 217                                                                                                                                                                                                |
| 5  | Near miss: the seeded-drift proof for the code list ran `sed -i` on the real `AGENTS.md` for a few seconds instead of a copy. Restored at once and re-verified (76/76). Seeded proofs must only ever touch copies                                                                                                                                                                                          |
| 6  | gobl's PL pattern also refuses NIPs that start with `000`; not adopted, a tightening without a regulatory source (P2)                                                                                                                                                                                                                                                                                      |
| 7  | invoices' fixture `ATU12345678` is not a check-valid UID; stdnum confirms `ATU12345675` is (P6)                                                                                                                                                                                                                                                                                                            |
| 8  | The cross-check ran 4,000 numbers per checksum jurisdiction instead of the planned 2,000                                                                                                                                                                                                                                                                                                                   |
| 9  | The rejection-code set became machine-checked (the gate grew to 76 checks), which covers the code-list half of report 05-03's "rejection-code freeze test" row; a per-vector freeze test is still open                                                                                                                                                                                                     |
| 10 | An independent review of the full diff found no blocker and four nits. All four were applied, plus the gaps below: the `vatShape` closure factory became a struct (`{matches, wanted}`) so the wanted shape can be printed; the `vat_shape` hint no longer claims "parse it as a VAT ID" when the value fails the VAT parser too; body messages carry the typed value                                      |
| 11 | Differential check against stdnum on DE: 46 of 4,000 generated numbers disagree, all starting with `0`. stdnum `de/vat.py` refuses a leading zero; this library does not, at HEAD and now. Pre-existing, not a regression, not tightened here: no regulatory source was reachable (P7, ROADMAP)                                                                                                            |
| 12 | A rejection message that embedded another rejection's `Error()` carried a second `[rejection:...]` tag. Fixed with `rejectionMessage` (bare `Message()`), pinned by `strings.Count == 1` in both message tests                                                                                                                                                                                             |
| 13 | The cross-check driver must live outside the repo (it relied on a trashed in-repo test). It now runs as `/tmp/lp-cross2` (a module with a `replace` directive, `main.go`, `cross2.py`, seed 20261202); the first re-run reported 710 false failures from an inverted assertion in the driver, not in the library                                                                                           |
| 14 | Process miss, recorded in `docs/status/2026-12-02_19-11_vat-jurisdiction-rules-post-review-status.md`: the tree stayed red on one self-written test row for about 40 minutes while the scope widened. Fix and verify must stay atomic                                                                                                                                                                      |

## Independent review

A second agent re-read the full diff (code, tests, gate script) against HEAD
and reported no blocker and four nits. All four were applied before the
commit, together with the gaps found while applying them (errata 10 to 13):

| Finding                                                   | Verdict | Change                                                                                   |
| --------------------------------------------------------- | ------- | ---------------------------------------------------------------------------------------- |
| `CH` as typed stayed on the generic digits rule           | Gap     | `swissVATRule()` behind both spellings (D13); three vectors, 4,000 cross-checked numbers |
| `vat_shape` hint said "parse it as a VAT ID" untruthfully | Nit     | the hint names the VAT parser's real failure; pinned by 7 message vectors                |
| `vat_shape` was checked after the country                 | Nit     | order swapped (D14); line-order check in the gate                                        |
| Messages did not carry the typed value everywhere         | Nit     | every body message ends with `got <value>`; country codes are quoted                     |
| Nested `[rejection:...]` tags inside messages             | Gap     | `rejectionMessage`; pinned with `strings.Count == 1` (errata 12)                         |

## CI on the pushed commit

Pushed as three commits (`b64d63d` code and tests, `d7c052e` docs and gate,
`49b539a` this plan): `master` `2ed26c8..49b539a`.

| Job                          | Result  | Notes                                                   |
| ---------------------------- | ------- | ------------------------------------------------------- |
| test (race, vet, fuzz seeds) | success |                                                         |
| lint                         | success | 0 issues                                                |
| canonical-facts              | success | 81 checks                                               |
| docs-format                  | success | dprint                                                  |
| consumer-simulation          | success | the import of this module builds in a fresh module      |
| Workflow Policy (cue vet)    | success |                                                         |
| govulncheck                  | success | runs inside `test`; green on the stdlib version CI pins |

Run watched with `gh run watch --exit-status`, exit 0. Not run in CI and run
locally instead: the full buildflow battery (exit 69 only on the known
`docs-gates audit-all`), the differential check, the consumer suites.
