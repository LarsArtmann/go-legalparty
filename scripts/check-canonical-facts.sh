#!/usr/bin/env bash
# check-canonical-facts.sh — the canonical-facts drift gate.
#
# Pins the README/FEATURES validation-semantics rows to the code that owns
# them. The README table drifted for a full session once (FI VAT length,
# branch/trust classes, PL TaxNumber rule) while claiming "verified"; this
# gate makes that class of drift exit non-zero. Each fact is checked on
# BOTH sides: the doc must carry the claim AND the code must carry the
# anchor that makes it true — a doc edit alone, or a code edit alone,
# trips the gate.
#
# Usage: scripts/check-canonical-facts.sh [repo-root]
# Exit:  0 all canonical facts hold; 1 any drift found.

set -uo pipefail

ROOT="${1:-.}"
cd "$ROOT" || exit 2

failures=0
total=0

ok() {
	printf '[ok]   %s\n' "$1"
	total=$((total + 1))
}
drift() {
	printf '[DRIFT] %s\n' "$1"
	failures=$((failures + 1))
	total=$((total + 1))
}

# check <label> <file> <grep-extended-pattern>
check() {
	local label=$1 file=$2 pattern=$3
	if grep -qE -- "$pattern" "$file" 2>/dev/null; then
		ok "$label"
	else
		drift "$label — pattern not found in $file: $pattern"
	fi
}

# absent <label> <file> <grep-extended-pattern>
absent() {
	local label=$1 file=$2 pattern=$3
	if grep -qE -- "$pattern" "$file" 2>/dev/null; then
		drift "$label — forbidden pattern present in $file: $pattern"
	else
		ok "$label"
	fi
}

# --- Presence: every documented rule has its code anchor -----------------

check "NIP weights row (README) and NIP weights (nip.go)" \
	README.md 'remainder 10 is invalid'
check "NIP weights constant" \
	nip.go '6, 5, 7, 2, 3, 4, 5, 6, 7'

check "REGON remainder-10-encodes-0 row (FEATURES)" \
	FEATURES.md 'Remainder-10-encodes-0'
check "REGON weights constant" \
	regon.go 'weights := \[8\]int\{8, 9, 2, 3, 4, 5, 6, 7\}'
check "REGON serial-unchecked rationale (FEATURES)" \
	FEATURES.md 'serial deliberately unchecked'

check "DE VAT ISO 7064 claim (README)" \
	README.md 'ISO 7064 Mod 11,10'
check "DE VAT checksum function" \
	vatidrules.go 'func validDEVATChecksum'

check "AT, CH and PL checksum claim (README)" \
	README.md 'AT, CH and PL'
check "AT check digit function" \
	vatidrules.go 'func validATVATChecksum'
check "AT canonical U fill" \
	vatidrules.go 'func canonicalATVAT'
check "Swiss UID check digit weights" \
	vatidrules.go 'weights := \[8\]int\{5, 4, 3, 2, 7, 6, 5, 4\}'
check "CH-typed VAT ID runs the Swiss UID rule" \
	vatid.go '"CH": swissVATRule\(\)'
check "PL VAT runs the NIP checksum" \
	vatid.go 'vatChecksum\("Polish NIP", validNIPChecksum\)'
check "VAT-only prefixes claim (README)" \
	README.md 'EL / XI / CHE'
check "VAT-only prefixes in the prefix split" \
	vatid.go '"EL", "XI"'
check "CH is checked as the UID (README)" \
	README.md 'CH checked and stored as typed'
check "CH-typed VAT ID is stored as typed" \
	vatid.go 'UID and stored as typed'

check "NL BTW shape claim (README)" \
	README.md 'NL BTW shape'
check "NL strict-shape rejection message" \
	vatid.go '9 digits, B, and 2 digits'

check "five legal-form classes row (README)" \
	README.md 'natural_person / legal_entity / partnership / public_body / non_profit'
check "legal-form class constant list" \
	legalform.go 'LegalFormNonProfit LegalFormClass = "non_profit"'

check "CountryCode assigned-only claim (README)" \
	README.md 'no XK/EU/ZZ'
check "assigned-country table" \
	country.go 'var assignedCountryCodes'

check "TaxNumber DE-only jurisdiction rule (README)" \
	README.md 'Steuernummer'
check "TaxNumber per-jurisdiction body validator" \
	taxnumber.go 'func validateTaxNumberBody'
check "TaxNumber refuses VAT IDs claim (README)" \
	README.md 'a VAT ID is refused'
check "TaxNumber VAT-shape refusal" \
	taxnumber.go 'func rejectVATShapedTaxNumber'
check "TaxNumber country rule claim (README)" \
	README.md 'must be an assigned ISO code'
check "TaxNumber country rejection code" \
	taxnumber.go 'legalparty.tax_number.country_invalid'
check "RegisterRef IsValid" \
	identifiers.go 'func \(r RegisterRef\) IsValid'

# --- Rejection messages: prose that carries the input, one machine tag ---

check "bare-message helper (no nested machine tag)" \
	identifiers.go 'func rejectionMessage'
check "country codes are quoted in messages" \
	country.go 'strconv.Quote'
check "VAT shape message carries the typed national part" \
	vatid.go 'func rejectVATShape'
vat_shape_line=$(grep -n 'rejectVATShapedTaxNumber(v)' taxnumber.go | head -1 | cut -d: -f1)
country_line=$(grep -n 'legalparty.tax_number.country_invalid' taxnumber.go | head -1 | cut -d: -f1)
if [ -n "$vat_shape_line" ] && [ -n "$country_line" ] && [ "$vat_shape_line" -lt "$country_line" ]; then
	ok "VAT shape check runs before the country check"
else
	drift "VAT shape check must run before the country check (taxnumber.go)"
fi

# --- Rejection codes: AGENTS.md's frozen list is exactly the source's set ----

source_codes=$(grep -ohE --exclude='*_test.go' 'legalparty\.[a-z_]+\.[a-z_]+' ./*.go | sort -u)
for code in $source_codes; do
	check "rejection code $code is in the AGENTS.md list" \
		AGENTS.md "${code//./\\.}"
done
for code in $(grep -oE 'legalparty\.[a-z_]+\.[a-z_]+' AGENTS.md | sort -u); do
	if printf '%s\n' "$source_codes" | grep -qx "$code"; then
		ok "rejection code $code in AGENTS.md is emitted by a parser"
	else
		drift "rejection code $code is named in AGENTS.md but emitted by no parser"
	fi
done

# --- Absence: the three drifts that burned a session, and status honesty --

absent "no branch/trust class naming (README)" \
	README.md 'branch/trust'
absent "no FI fixed-length VAT row (README)" \
	README.md '`FI`.*fixed|fixed.*`FI`'
absent "no PL NIP-linked TaxNumber rule claim (README)" \
	README.md 'PL NIP-linked'
absent "no bare 'two-letter country prefix' claim for VAT IDs (README)" \
	README.md 'two-letter assigned CC prefix'
absent "no 'keeps a local REGON checksum' claim (README, STACK)" \
	README.md 'keeps a local REGON'
absent "no 'keeps a local REGON checksum' claim (STACK)" \
	STACK.md 'REGON stays local'
absent "no 'keeps a local REGON checksum' claim (AGENTS)" \
	AGENTS.md 'keeps a local REGON'
# Status honesty: the legend (lines 13-16) DEFINES the four status words;
# the checks below forbid them as STATUS ROWS (a row carries a feature-name
# cell before the marker cell, the legend has the marker first).
absent "FEATURES has zero PARTIALLY_FUNCTIONAL rows" \
	FEATURES.md '\|[^|]+\|\s*🟡'
absent "FEATURES has zero BROKEN rows" \
	FEATURES.md '\|[^|]+\|\s*🔴'
absent "FEATURES has zero DISABLED rows" \
	FEATURES.md '\|[^|]+\|\s*🔵'
absent "no MIT license claim (README)" \
	README.md '\bMIT\b'

# --- License truth --------------------------------------------------------

if [ -x scripts/release-smoke.sh ]; then
	ok "release smoke script present and executable"
else
	drift "scripts/release-smoke.sh is missing or not executable"
fi
if [ -f LICENSE ]; then
	ok "LICENSE file present"
else
	drift "LICENSE file missing"
fi

# --- Verdict ---------------------------------------------------------------

printf '\n'
if [ "$failures" -eq 0 ]; then
	printf 'canonical-facts: CANONICAL (%d checks green)\n' "$total"
	exit 0
fi
printf 'canonical-facts: DRIFT (%d of %d checks red) — docs and code disagree; fix the docs or the code, not the gate\n' "$failures" "$total"
exit 1
