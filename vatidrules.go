package legalparty

import (
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Spec constants for the per-jurisdiction VAT rules: named so the regulation
// numbers they encode stay greppable next to their use sites.
const (
	atUIDMarker = "U" // the Austrian UID is U plus 8 digits (python-stdnum, stdnum/at/uid.py)
	atUIDLength = 8   // Austrian UID digits behind the U; the last one is the check digit
	atPayload   = 7   // Austrian UID digits the check digit is computed over
	atCheckBase = 6   // the Austrian check digit is (6 - luhn) mod 10

	chVATLength = 9 // Swiss UID digits behind CHE; the last one is the check digit (stdnum/ch/uid.py)
	chModulus   = 11
	// chUnassignableCheckDigit: the Swiss formula can yield 10, which no
	// single digit can hold, so such numbers are never issued.
	chUnassignableCheckDigit = 10

	luhnWeight = 2 // the Luhn sum doubles every second digit from the right
	luhnCarry  = 9 // a doubled digit above 9 contributes its digit sum (18 becomes 9)

	decimalBase = 10

	iso7064Seed   = 5  // ISO 7064 Mod 11,10 seed (python-stdnum reference)
	iso7064Weight = 2  // ISO 7064 Mod 11,10 digit weight
	iso7064Mod11  = 11 // ISO 7064 Mod 11,10 intermediate modulus
	iso7064Mod10  = 10 // ISO 7064 Mod 11,10 final radix
)

// vatChecksum turns a checksum predicate into the rule's check: a failed
// checksum rejects with legalparty.vat_id.checksum_failed and names the
// national part and the identifier it belongs to.
func vatChecksum(name string, valid func(national string) bool) func(national string) error {
	return func(national string) error {
		if !valid(national) {
			return errorfamily.NewRejection("legalparty.vat_id.checksum_failed",
				name+" "+national+" fails its checksum")
		}

		return nil
	}
}

// canonicalATVAT maps the typed Austrian national part onto the official
// ATU form. The UID is U plus 8 digits, written with or without the AT, and
// the bare 8-digit spelling gets its U back so both spellings store alike.
func canonicalATVAT(national string) string {
	if strings.HasPrefix(national, atUIDMarker) {
		return national
	}

	return atUIDMarker + national
}

// canonicalCHEVAT strips the language-dependent VAT suffix Swiss invoices
// print behind the UID: the identifier is the UID itself.
func canonicalCHEVAT(national string) string {
	// The language-dependent markers Swiss invoices print behind the UID to
	// say it is VAT-registered (python-stdnum, stdnum/ch/vat.py).
	suffixes := [...]string{"MWST", "TVA", "IVA", "TPV"}

	for _, suffix := range suffixes {
		if body, found := strings.CutSuffix(national, suffix); found {
			return body
		}
	}

	return national
}

// validDEVATChecksum applies the ISO 7064 Mod 11,10 checksum to the full
// nine-digit German national part. Faithful port of the published reference
// implementation (python-stdnum, stdnum/iso7064/mod_11_10.py): the checksum
// runs over ALL digits with a seed of 5 and is valid iff it equals 1.
// Verified vectors: BMF/BZSt example DE136695976 validates, DE136695978
// fails, calc('79462') == '3', calc('00200667308') == '5'.
func validDEVATChecksum(national string) bool {
	check := iso7064Seed

	for i := range len(national) {
		d := int(national[i] - '0')

		base := check
		if base == 0 {
			base = iso7064Mod10
		}

		check = ((base*iso7064Weight)%iso7064Mod11 + d) % iso7064Mod10
	}

	return check == 1
}

// validATVATChecksum applies the Austrian UID check digit to the canonical
// national part (U plus 8 digits): the last digit is (6 - luhn) mod 10 over
// the seven digits before it, the Luhn sum doubling every second digit from
// the right. Port of python-stdnum stdnum/at/uid.py, which gobl's regimes/at
// computes the same way. Verified vectors: ATU13585627 validates,
// ATU13585626 fails; gobl pins U38516405 and U64727905.
func validATVATChecksum(national string) bool {
	body := strings.TrimPrefix(national, atUIDMarker)

	sum := 0

	double := false

	for i := atPayload - 1; i >= 0; i-- {
		digit := int(body[i] - '0')

		if double {
			digit *= luhnWeight

			if digit >= decimalBase {
				digit -= luhnCarry
			}
		}

		double = !double
		sum += digit
	}

	check := (atCheckBase + decimalBase - sum%decimalBase) % decimalBase

	return check == int(body[atUIDLength-1]-'0')
}

// validCHEUIDChecksum applies the Swiss UID check digit: the first eight
// digits are weighted 5-4-3-2-7-6-5-4 and the ninth is 11 minus their sum
// mod 11. The formula can yield 10, which no digit can hold: such numbers
// are never issued and fail. Port of python-stdnum stdnum/ch/uid.py, which
// gobl's regimes/ch computes the same way. Verified vectors: CHE-100.155.212,
// CHE-107.787.577 and CHE-113.690.319 validate, CHE-100.155.213 fails.
func validCHEUIDChecksum(national string) bool {
	// The weights, applied left to right to the first eight digits.
	weights := [8]int{5, 4, 3, 2, 7, 6, 5, 4}

	sum := 0

	for i, weight := range weights {
		sum += int(national[i]-'0') * weight
	}

	check := (chModulus - sum%chModulus) % chModulus

	return check != chUnassignableCheckDigit && check == int(national[chVATLength-1]-'0')
}
