package legalparty

import (
	"regexp"
	"slices"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Spec constants for the VAT ID pipeline: named so the rule each one
// encodes stays greppable next to its use site.
const (
	minVATIDLength = 3 // shortest VAT prefix plus at least one digit

	// swissVATPrefix is the one three-letter VAT prefix. It is matched
	// before the two-letter form so a UID is never split into CH plus a
	// national part that starts with E.
	swissVATPrefix = "CHE"
)

// VATID is a value-added tax identifier in canonical VAT-prefixed form
// ("DE136695976", "ATU13585627", "CHE100155212"). It is deliberately a
// different type from [TaxNumber]: a VAT ID starts with the prefix of its
// jurisdiction, a national tax number never does, and conflating the two
// rejects valid values on both sides.
//
// The prefix is an assigned ISO 3166-1 alpha-2 code, except for the VAT-only
// prefixes EL (Greece), XI (Northern Ireland) and CHE (Switzerland). Germany,
// Austria, Switzerland and Poland validate a real checksum; every other
// jurisdiction in vatRules is shape-checked, and the rest falls back to a
// digits-only window. Unprefixed domestic forms (e.g. a bare NIP) must be
// normalized to the prefixed form by the caller.
type VATID string

// ParseVATID validates and constructs a VATID in canonical prefixed form.
func ParseVATID(s string) (VATID, error) {
	v := normalizeTaxIdentifier(s)
	if len(v) < minVATIDLength {
		return "", errorfamily.NewRejection("legalparty.vat_id.required",
			"a VAT ID carries a country prefix and a national part, got "+s)
	}

	prefix, national, err := splitVATID(v)
	if err != nil {
		return "", err
	}

	national, err = validateVATNationalPart(prefix, national)
	if err != nil {
		return "", err
	}

	return VATID(prefix + national), nil
}

// IsValid reports whether the value parses as a VATID in canonical
// prefixed form, discarding the parsed result. The zero value is not
// valid; unprefixed domestic forms are not guessed.
func (v VATID) IsValid() bool {
	_, err := ParseVATID(string(v))

	return err == nil
}

// splitVATID splits a normalized VAT ID into its VAT prefix and the
// national part behind it. A VAT prefix is an assigned ISO 3166-1 alpha-2
// code unless the VAT scheme adds one outside that set: the EU writes
// Greece as EL and Northern Ireland as XI, Switzerland writes its UID with
// CHE (python-stdnum, stdnum/eu/vat.py and stdnum/ch/uid.py).
func splitVATID(v string) (string, string, error) {
	vatOnlyPrefixes := [...]string{swissVATPrefix, "EL", "XI"}

	prefix, national := v[:2], v[2:]
	if strings.HasPrefix(v, swissVATPrefix) {
		prefix, national = swissVATPrefix, v[len(swissVATPrefix):]
	}

	if !slices.Contains(vatOnlyPrefixes[:], prefix) {
		if _, err := ParseCountryCode(prefix); err != nil {
			return "", "", errorfamily.NewRejection("legalparty.vat_id.prefix_invalid",
				"a VAT ID starts with the prefix of its country: "+rejectionMessage(err))
		}
	}

	return prefix, national, nil
}

// vatRule is one jurisdiction's contract for the national part of a VAT ID.
type vatRule struct {
	// canonical maps the national part as typed onto the spelling VATID
	// stores; nil keeps the typed spelling.
	canonical func(national string) string
	// shape is the alphabet and length the canonical spelling must have.
	shape vatShape
	// check enforces the jurisdiction's checksum and rejects with
	// legalparty.vat_id.checksum_failed; nil means shape-checked only.
	check func(national string) error
}

// vatShape is the shape of a national part: the pattern its canonical
// spelling must match, and that pattern in words for the rejection message.
type vatShape struct {
	matches *regexp.Regexp
	wanted  string
}

// newVatShape compiles a national-part shape: pattern is matched against
// the canonical spelling, wanted names it in the
// legalparty.vat_id.national_invalid message.
func newVatShape(pattern, wanted string) vatShape {
	return vatShape{matches: regexp.MustCompile(pattern), wanted: wanted}
}

// vatRuleTable is the jurisdiction spec behind ParseVATID: the dedicated
// rules by VAT prefix and the generic row every other prefix takes.
type vatRuleTable struct {
	dedicated map[string]vatRule
	generic   vatRule
}

// ruleFor returns the dedicated rule of a VAT prefix, or the generic row.
func (t vatRuleTable) ruleFor(prefix string) vatRule {
	if rule, ok := t.dedicated[prefix]; ok {
		return rule
	}

	return t.generic
}

// vatRules is the jurisdiction table behind ParseVATID: one dedicated rule
// per VAT prefix that has one, a digits window for every other prefix.
//
// AT, CHE and PL are ports of the published reference implementation
// python-stdnum (stdnum/at/uid.py, stdnum/ch/uid.py, stdnum/pl/nip.py); the
// independent gobl library (regimes/at, regimes/ch) computes the same check
// digits. CH is the ISO code behind CHE and takes the Swiss rule too, so a
// UID cannot skip its check digit by the prefix it is typed with. CY, ES and
// IE take their shapes from stdnum/cy/vat.py, stdnum/es/nif.py and
// stdnum/ie/vat.py, where IE is the union with gobl's regimes/ie so neither
// reference's valid numbers are refused; FR takes its shape from gobl's
// regimes/fr. Those four are shape-checked only, by design (ROADMAP:
// checksums are demand-gated).
//
//nolint:gochecknoglobals // hand-maintained jurisdiction table; a copy per call would hide the spec from readers
var vatRules = vatRuleTable{
	generic: vatRule{shape: newVatShape(`^\d{8,12}$`, "8 to 12 digits")},
	dedicated: map[string]vatRule{
		"AT": {
			canonical: canonicalATVAT,
			shape:     newVatShape(`^U\d{8}$`, "U plus 8 digits"),
			check:     vatChecksum("Austrian UID", validATVATChecksum),
		},
		"CHE": swissVATRule(),
		// The ISO code a UID is sometimes typed with: checked as the same
		// UID and stored as typed.
		"CH": swissVATRule(),
		"CY": {shape: newVatShape(`^\d{8}[A-Z]$`, "8 digits plus a letter")},
		"DE": {
			shape: newVatShape(`^\d{9}$`, "9 digits"),
			check: vatChecksum("German USt-IdNr.", validDEVATChecksum),
		},
		"ES": {shape: newVatShape(`^[A-Z0-9]\d{7}[A-Z0-9]$`, "a letter or digit, 7 digits, and a letter or digit")},
		"FR": {shape: newVatShape(`^[A-Z0-9]{2}\d{9}$`, "a two-character tax key plus 9 digits")},
		"IE": {
			shape: newVatShape(
				`^\d(?:[A-Z+*]\d{5}[A-W]|\d{6}[A-W][A-W]?)$`,
				"7 digits plus one or two letters, or a digit, a letter, 5 digits and a letter",
			),
		},
		"NL": {shape: newVatShape(`^\d{9}B\d{2}$`, "9 digits, B, and 2 digits")},
		"PL": {
			shape: newVatShape(`^\d{10}$`, "10 digits"),
			check: vatChecksum("Polish NIP", validNIPChecksum),
		},
	},
}

// swissVATRule is the rule of both Swiss prefixes: CHE, the VAT prefix, and
// CH, the ISO code. The stored spelling is the one typed.
func swissVATRule() vatRule {
	return vatRule{
		canonical: canonicalCHEVAT,
		shape:     newVatShape(`^\d{9}$`, "9 digits"),
		check:     vatChecksum("Swiss UID", validCHEUIDChecksum),
	}
}

// validateVATNationalPart checks the national part against its
// jurisdiction's rule and returns it in the spelling VATID stores.
func validateVATNationalPart(prefix, national string) (string, error) {
	rule := vatRules.ruleFor(prefix)

	typed := national
	if rule.canonical != nil {
		national = rule.canonical(national)
	}

	if !rule.shape.matches.MatchString(national) {
		return "", rejectVATShape(prefix, rule.shape.wanted, typed)
	}

	if rule.check != nil {
		if err := rule.check(national); err != nil {
			return "", err
		}
	}

	return national, nil
}

// rejectVATShape rejects a national part of the wrong alphabet or length
// with legalparty.vat_id.national_invalid, naming the prefix, the wanted
// shape and the part as typed.
func rejectVATShape(prefix, wanted, typed string) error {
	if typed == "" {
		typed = "nothing"
	}

	return errorfamily.NewRejection("legalparty.vat_id.national_invalid",
		"the national part of a VAT ID with prefix "+prefix+" is "+wanted+", got "+typed)
}
