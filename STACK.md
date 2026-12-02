# STACK.md — go-legalparty

Decision record per the stack-selection skill.

## Profile

| Axis        | Answer                                                               |
| ----------- | -------------------------------------------------------------------- |
| Shape       | Pure Go library (no CLI/service)                                     |
| Domain      | Legal-party identifier validation (DE/PL/EU, plus AT and CH VAT IDs) |
| Persistence | None                                                                 |
| Interfaces  | Go API only                                                          |
| Constraints | Minimal deps; extraction per ADR-0001 with migration rows            |

## Chosen foundation

| Concern         | Choice                | Why this, not that                                                          | Owning skill  | Revisit trigger                                                                                  |
| --------------- | --------------------- | --------------------------------------------------------------------------- | ------------- | ------------------------------------------------------------------------------------------------ |
| Error taxonomy  | go-error-family v0.12 | Fleet standard; stable machine codes are the point (dashboards key on them) | how-to-golang | —                                                                                                |
| Everything else | stdlib                | checksums + tables need nothing else                                        | how-to-golang | a GLEIF/registry IO client grows here (gleif/ stays in legalparty-model until a second consumer) |

## Deliberately excluded

| Candidate                           | Reason                                                                                                                                                             |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| full extraction of legalparty-model | the decider/fold/events layers are cqrs-htmx concerns; extracting them couples a value library to go-cqrs-lite                                                     |
| golang "validators" libs            | generic; no NIP/HRB/KRS knowledge, no error-family taxonomy                                                                                                        |
| gobl, python-stdnum as dependencies | they are port sources and cross-checks, not imports: a handful of public check-digit algorithms must not drag an e-invoicing library past the one-dependency floor |

## Wiring order

1. `meta set` registration (2026-11-21)
2. Consumers: cqrs-htmx/legalparty-model, invoices, company-master-data — all wired to this library, with no local identifier checksum left in the fleet; history in CHANGELOG
