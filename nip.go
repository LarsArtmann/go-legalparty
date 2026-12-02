package legalparty

import (
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// NIP is a Polish Numer Identyfikacji Podatkowej: 10 digits whose last
// digit is a weighted checksum (weights 6,5,7,2,3,4,5,6,7 mod 11; a
// remainder of 10 is invalid by regulation, not zero — the checksum
// space deliberately excludes it). Carried unprefixed or as PL+digits.
type NIP string

// nipLength is the digit count of a NIP; the tenth digit is the checksum.
const (
	nipLength  = 10
	nipModulus = 11
)

// ParseNIP validates and normalizes a Polish NIP: separators stripped
// (the fleet's identifier-normalization convention), an optional PL
// prefix accepted, checksum verified.
func ParseNIP(s string) (NIP, error) {
	v := normalizeTaxIdentifier(s)
	v = strings.TrimPrefix(v, "PL")

	if len(v) != nipLength {
		return "", errorfamily.NewRejection("legalparty.nip.invalid",
			"a Polish NIP is 10 digits (optionally PL-prefixed), got "+s)
	}

	if !isAllDigits(v) {
		return "", errorfamily.NewRejection("legalparty.nip.invalid",
			"a Polish NIP carries digits only, got "+s)
	}

	if !validNIPChecksum(v) {
		return "", errorfamily.NewRejection("legalparty.nip.checksum_failed",
			"NIP "+v+" fails the weighted checksum (weights 657234567, mod 11; remainder 10 is invalid)")
	}

	return NIP(v), nil
}

// validNIPChecksum reports whether the tenth digit equals the weighted sum
// of the first nine, mod 11. Remainder 10 is INVALID by Polish regulation
// (the checksum space excludes it): the mod-11 result must equal the check
// digit as-is, so a hand-rolled copy that maps the remainder to 0 accepts
// invalid NIPs. The Polish VAT ID reuses this check (see vatRules).
func validNIPChecksum(v string) bool {
	// The regulation's weights for the nine payload digits.
	weights := [9]int{6, 5, 7, 2, 3, 4, 5, 6, 7}

	sum := 0

	for i, weight := range weights {
		sum += int(v[i]-'0') * weight
	}

	return sum%nipModulus == int(v[nipLength-1]-'0')
}

// IsValid reports whether the value parses as a NIP, discarding the
// parsed result. The zero value is not valid; a PL prefix is accepted and
// normalized away on store.
func (n NIP) IsValid() bool {
	_, err := ParseNIP(string(n))

	return err == nil
}
