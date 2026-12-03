# Roadmap

> Long-term direction and raw ideas NOT yet refined into actionable tasks.
> When an idea becomes bounded and actionable, it graduates to `TODO_LIST.md`.

## Themes

### Registry IO (demand-gated)

A GLEIF/registry lookup client does not belong in this library until a
**second consumer** exists (decision record: `STACK.md` "Deliberately
excluded"; the `gleif/` code lives on in `cqrs-htmx/legalparty-model`).
Trigger: any second repo needing registry resolution — then extract, with its
own STACK.md row.

### More jurisdiction rules

- **REGON shipped in v0.2.0** (9-digit and 14-digit forms, remainder-10-means-0
  edge); company-master-data delegates to `ParseRegon`, so no local
  identifier checksum is left in the fleet.
- **Shipped in v0.4.0**: the jurisdiction rule table
  (`vatRules` in `vatid.go`) with the AT, CH and PL check digits (ports of
  python-stdnum, agreeing with gobl and with 16,000 generated numbers), the
  VAT-only prefixes `EL`, `XI` and `CHE`, and the letter-bearing shapes of
  FR, ES, IE and CY.
- **Check digits for the shape-only jurisdictions** (FR, ES, IE, CY, EL/XI,
  GB) are demand-gated: add one only when a consumer bills that jurisdiction.
  The reference modules are named at the table (python-stdnum `es/nif.py`,
  `ie/vat.py`, `cy/vat.py`, `gr/vat.py`; gobl `regimes/fr`, `regimes/gb`).
  NL is shape-checked only as well; its 11-test is the same gate.
- **TaxNumber rules beyond DE** (the Austrian area-code form, per-jurisdiction
  length tables) ride the same demand gate as the UK UTR.
- **DE VAT IDs that start with `0`**: python-stdnum refuses them, this library
  accepts them (46 of 4,000 generated numbers in the 2026-12-02 cross-check,
  whose driver is lost; `TODO_LIST.md` carries the rewrite). Published
  behavior since v0.4.0; tightening needs a BMF or VIES source that names
  the rule and would be a later minor.
- **GB government and health forms** (`GD` / `HA`: 5 or 11 characters) stay
  refused by the generic digits window until a consumer bills a UK public
  body.
- **All-zero placeholders** (`NIP` 0000000000, `REGON` 000000000) pass their
  checksums. Excluding them is a tightening and needs a regulatory source
  (the reference implementation excludes neither).
- **Firmenbuch number type** (the Austrian register number with its check
  letter): blocked on an authoritative algorithm source; `RegisterRef` stays
  the opaque carrier until then.
- TaxNumber jurisdiction rules beyond DE's 10-13 digits (UK UTR) — same
  demand gate.
- **A malformed prefixed VAT ID as a tax number**: `DE13669597A` (a letter
  inside the digits) is not VAT-shaped and passes as a generic tax number.
  A narrower rule must spare the Italian codice fiscale; no design yet
  (plan `docs/planning/2026-12-02_17-38_…md`, parked P5).
- **One `got <value>` renderer for NIP, REGON and LEI messages**, so an
  empty input reads "nothing" there too, as the VAT and TaxNumber messages
  already do.

### GLEIF vector cadence (report 19-26 §f/38)

The LEI vectors pin live GLEIF records as constants so tests need no network;
nothing re-validates them when those records change or lapse upstream. A
scripted refresh (re-fetch pinned LEIs, regenerate vectors, diff) turns that
cadence manual-now, automatic-later. Trigger: first time a pinned record's
status changes, or a second LEI-carrying consumer appears — whichever first.

### Jurisdiction rule table (deepening candidate 2 — landed in v0.4.0)

`vatRules` (`vatid.go`) holds one row per VAT prefix with a dedicated
rule; a new jurisdiction is one row. Origin:
`docs/architecture-understanding/2026-11-22_19-10_value-library-deepening.html`.

### Modularization revisit triggers

The single-module verdict (`docs/modularization/2026-11-22_SINGLE_MODULE_VERDICT.html`)
holds while all of these stay false. Revisit the split if any fires:

- a second independent consumer appears for a strict subset (same trigger as
  registry IO extraction),
- a jurisdiction explosion makes the identifier files unwieldy (rule seam
  above lands first),
- any IO dependency (registry client, cache) forces a physical boundary.

### Explicitly out of scope

- Fleet domain-language census (report 16-24 §f/23): dropped for this repo —
  the fleet-wide census is owned by the `census-digest` skill at `~/projects`
  scope; this repo's vocabulary lives in `docs/DOMAIN_LANGUAGE.md` and needs
  no separate census row.

## Decisions (owner calls that outlive the reports)

- **pkg.go.dev godoc**: the proprietary LICENSE means pkg.go.dev never
  renders the API docs. Accepted suppression (decided 2026-11-23), not a
  packaging bug; the module page itself renders.
- **Post-review additions of v0.4.0** (the `CH` rule, the message rewrites):
  released in v0.4.0 on the owner's request; no keep-or-revert
  verdict is recorded, and an independent re-read on 2026-12-03 found
  no bug. Treated as shipped until the owner rules.
- **Consumer cadence**: each consumer repo bumps on its own rhythm
  (invoices v0.1.1, company-master-data v0.2.0, legalparty-model v0.3.0 at
  the time of v0.4.0); the weekly Dependabot wave carries adoption.

## Open questions

- Should `RegisterRef.Registry` ever grow a controlled vocabulary, or does
  opacity remain the contract? (Current decision: opaque by design —
  `identifiers.go`. Revisit only if two consumers disagree on registry
  codes.)
- Should `GR`-prefixed VAT IDs be stored as the EU's official `EL` spelling?
  (Current decision: both spellings parse and are stored as typed; a
  rewrite would change stored values nobody asked to change.)
- Should `RegisterRef` brand its two string fields (`RegistryCode`,
  `RegisterNumber`) so a swap cannot compile, or does the opaque
  `(registry, number)` pair stay the contract? (Current decision: opaque
  pair; branching-flow flags the swap hazard as a detect-only finding.)
