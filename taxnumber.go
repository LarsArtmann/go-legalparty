package legalparty

import (
	errorfamily "github.com/larsartmann/go-error-family"
)

// TaxNumber is a national direct-tax number (the German Steuernummer, UK
// UTR, ...). Deliberately a different type from [VATID]: tax numbers carry
// no country prefix, so a prefixed VAT-shaped value is rejected here rather
// than silently accepted. Germany validates the 10-13 digit national forms;
// other jurisdictions are format-checked.
type TaxNumber string

// ParseTaxNumber validates and constructs a TaxNumber for the given
// jurisdiction. The country is part of the contract: it must be an assigned
// ISO 3166-1 alpha-2 code (it is normalized, never guessed). A value that is
// a VAT ID, or a mistyped one, is refused whatever the country: a tax number
// carries no prefix, so that is the caller's error to fix first.
func ParseTaxNumber(country CountryCode, s string) (TaxNumber, error) {
	v := normalizeTaxIdentifier(s)
	if v == "" {
		return "", errorfamily.NewRejection("legalparty.tax_number.required",
			"a tax number is required")
	}

	if err := rejectVATShapedTaxNumber(v); err != nil {
		return "", err
	}

	cc, err := ParseCountryCode(string(country))
	if err != nil {
		return "", errorfamily.NewRejection("legalparty.tax_number.country_invalid",
			"a tax number is validated for its country: "+rejectionMessage(err))
	}

	if err := validateTaxNumberBody(cc, v); err != nil {
		return "", err
	}

	return TaxNumber(v), nil
}

// IsValidFor reports whether the value parses as a tax number for the
// given country, discarding the parsed result. The country is part of the
// contract: a tax number has no prefix, so validity without a jurisdiction
// is not answerable. The zero value is not valid for any country.
func (t TaxNumber) IsValidFor(country CountryCode) bool {
	_, err := ParseTaxNumber(country, string(t))

	return err == nil
}

// rejectVATShapedTaxNumber refuses a value that is a VAT ID, a VAT ID with
// a mistyped digit, or a two-letter prefix followed by digits: a tax number
// carries no country prefix, and accepting the prefixed form silently
// conflates the two types the domain keeps apart. The rejection names why
// the value is no tax number and where it belongs. The check stays narrow on
// purpose: a broader "prefix plus letters" rule would also refuse tax
// numbers that merely start with two letters (an Italian codice fiscale
// does).
func rejectVATShapedTaxNumber(v string) error {
	_, err := ParseVATID(v)

	isVATID := err == nil || errorfamily.Code(err) == "legalparty.vat_id.checksum_failed"
	if !isVATID && !isPrefixedVATShape(v) {
		return nil
	}

	// A value the VAT rules refuse is still the VAT ID the caller meant: the
	// hint names that failure instead of pointing at a parser that refuses
	// the value too.
	hint := "parse " + v + " as a VAT ID instead"
	if err != nil {
		hint = v + " looks like a VAT ID, but " + rejectionMessage(err)
	}

	return errorfamily.NewRejection("legalparty.tax_number.vat_shape",
		"a tax number carries no country prefix; "+hint)
}

// validateTaxNumberBody enforces the per-jurisdiction shape after separator
// removal: Germany takes the 10-13 digit national forms, everyone else is
// format-checked.
func validateTaxNumberBody(country CountryCode, v string) error {
	if country == "DE" {
		if len(v) < 10 || len(v) > 13 {
			return errorfamily.NewRejection("legalparty.tax_number.national_invalid",
				"a German Steuernummer has 10 to 13 digits (legacy or ELSTER form), got "+v)
		}
	} else if len(v) < 5 || len(v) > 16 {
		return errorfamily.NewRejection("legalparty.tax_number.national_invalid",
			"a tax number with country code "+string(country)+" is 5 to 16 characters after separator removal, got "+v)
	}

	if !isAllUpperAlphaNumeric(v) {
		return errorfamily.NewRejection("legalparty.tax_number.national_invalid",
			"a tax number carries only letters and digits after separator removal, got "+v)
	}

	return nil
}

// isPrefixedVATShape reports whether the value is a two-letter prefix
// followed by digits only, the shape of a digits-only VAT ID.
func isPrefixedVATShape(v string) bool {
	if len(v) < minVATIDLength {
		return false
	}

	return isAllUpperAlpha(v[:2]) && isAllDigits(v[2:])
}
