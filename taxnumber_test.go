package legalparty

import (
	"strings"
	"testing"
)

// The Steuernummer vectors pin the shape contract: Germany takes the
// 10-13 digit national forms (format-checked — no public checksum exists),
// everyone else 5-16 characters, and a VAT-shaped value is refused rather
// than silently accepted as a tax number.
func TestParseTaxNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		country  CountryCode
		in       string
		want     string
		wantCode string
	}{
		{"german 10-digit form", "DE", "2185150872", "2185150872", ""},
		{"german 11-digit form with separators", "DE", "218/515/08723", "21851508723", ""},
		{"german 13-digit ELSTER form", "DE", "2185150872312", "2185150872312", ""},
		{"german 9 digits is too short", "DE", "218515087", "", "legalparty.tax_number.national_invalid"},
		{"german 14 digits is too long", "DE", "21851508723123", "", "legalparty.tax_number.national_invalid"},
		{"generic jurisdiction 10 digits", "FR", "1234567890", "1234567890", ""},
		{"generic jurisdiction lower bound 5", "FR", "12345", "12345", ""},
		{"generic jurisdiction upper bound 16", "FR", "1234567890123456", "1234567890123456", ""},
		{"generic jurisdiction 4 chars is too short", "FR", "1234", "", "legalparty.tax_number.national_invalid"},
		{
			"generic jurisdiction 17 chars is too long",
			"FR",
			"12345678901234567",
			"",
			"legalparty.tax_number.national_invalid",
		},
		{"letters survive in generic form", "GB", "1234567890A", "1234567890A", ""},
		{"non-separator punctuation rejects", "GB", "12345678_9", "", "legalparty.tax_number.national_invalid"},
		{"spaces and dots strip first", "DE", " 218.515.087 23 ", "21851508723", ""},
		{"vat-shaped value refused", "DE", "DE136695976", "", "legalparty.tax_number.vat_shape"},
		{"vat shape catches lowercase prefix", "PL", "pl1234567890", "", "legalparty.tax_number.vat_shape"},
		{"vat shape is country-independent", "FR", "FR123456789", "", "legalparty.tax_number.vat_shape"},
		{"dutch VAT ID is refused", "NL", "NL123456789B01", "", "legalparty.tax_number.vat_shape"},
		{"austrian VAT ID is refused", "AT", "ATU13585627", "", "legalparty.tax_number.vat_shape"},
		{"austrian bare-digits VAT ID is refused", "AT", "AT13585627", "", "legalparty.tax_number.vat_shape"},
		{"swiss VAT ID is refused", "CH", "CHE-100.155.212", "", "legalparty.tax_number.vat_shape"},
		{"spanish CIF is refused", "ES", "ESB64717838", "", "legalparty.tax_number.vat_shape"},
		{"mistyped VAT ID is refused", "CH", "CHE100155213", "", "legalparty.tax_number.vat_shape"},
		{"prefix that is no country still refuses digits", "DE", "XY12345678", "", "legalparty.tax_number.vat_shape"},
		{"CH-typed swiss VAT ID is refused", "CH", "CH100155212", "", "legalparty.tax_number.vat_shape"},
		{"CH-typed mistyped UID is refused", "CH", "CH100155213", "", "legalparty.tax_number.vat_shape"},
		{"a truncated VAT ID is refused", "DE", "DE123", "", "legalparty.tax_number.vat_shape"},
		{"a VAT ID outranks a zero country", "", "DE136695976", "", "legalparty.tax_number.vat_shape"},
		{
			"a mistyped VAT ID outranks an unassigned country",
			"XX",
			"CHE100155213",
			"",
			"legalparty.tax_number.vat_shape",
		},
		{"codice fiscale is not VAT-shaped", "IT", "MRTMTT25D09F443X", "MRTMTT25D09F443X", ""},
		{"zero country", "", "12345", "", "legalparty.tax_number.country_invalid"},
		{"unassigned country", "XX", "12345", "", "legalparty.tax_number.country_invalid"},
		{"lowercase country takes the DE rule", "de", "218/515/08723", "21851508723", ""},
		{"lowercase country takes the DE bounds", "de", "218515087", "", "legalparty.tax_number.national_invalid"},
		{"empty", "DE", "", "", "legalparty.tax_number.required"},
		{"only separators is empty", "DE", "  /-. ", "", "legalparty.tax_number.required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseTaxNumber(tt.country, tt.in)
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("ParseTaxNumber(%q, %q) must accept: %v", tt.country, tt.in, err)
				}

				if string(got) != tt.want {
					t.Fatalf("ParseTaxNumber(%q, %q) = %q, want %q", tt.country, tt.in, got, tt.want)
				}

				return
			}

			if err == nil {
				t.Fatalf("ParseTaxNumber(%q, %q) must reject, got %q", tt.country, tt.in, got)
			}

			if code := errorCode(t, err); code != tt.wantCode {
				t.Fatalf("error code: got %q, want %q", code, tt.wantCode)
			}
		})
	}
}

func TestTaxNumberIsValidFor(t *testing.T) {
	t.Parallel()

	if !TaxNumber("217/8150/8173").IsValidFor("DE") {
		t.Fatal("separator-carrying Steuernummer must be valid for DE")
	}

	if TaxNumber("123456789").IsValidFor("DE") {
		t.Fatal("9 digits must be invalid for DE (Steuernummer has 10-13)")
	}

	if !TaxNumber("123456789").IsValidFor("FR") {
		t.Fatal("9 digits must be valid for a generic jurisdiction (5-16)")
	}

	if !TaxNumber("123456").IsValidFor("FR") {
		t.Fatal("generic 5-16 input must be valid for a non-DE jurisdiction")
	}

	if TaxNumber("DE136695976").IsValidFor("DE") {
		t.Fatal("VAT-shaped input must be invalid as a tax number")
	}

	if TaxNumber("").IsValidFor("DE") {
		t.Fatal("zero value must be invalid for any country")
	}

	if TaxNumber("12345").IsValidFor("") || TaxNumber("12345").IsValidFor("XX") {
		t.Fatal("a zero or unassigned country must be invalid for any value")
	}

	if TaxNumber("ATU13585627").IsValidFor("AT") || TaxNumber("CHE100155212").IsValidFor("CH") {
		t.Fatal("a VAT ID must be invalid as a tax number for its own country")
	}

	if TaxNumber("DE136695976").IsValidFor("") {
		t.Fatal("a VAT ID stays invalid as a tax number for a zero country")
	}
}

// The message is the caller's only clue, so every rejection carries the
// offending value and the vat_shape one says where the value belongs. For a
// value the VAT parser refuses too, it names that failure instead of
// sending the caller to a parser that will refuse it again.
func TestParseTaxNumberRejectionMessages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		country CountryCode
		in      string
		code    string
		message string
	}{
		{
			"a VAT ID is routed to its parser",
			"DE",
			"DE136695976",
			"legalparty.tax_number.vat_shape",
			"a tax number carries no country prefix; parse DE136695976 as a VAT ID instead",
		},
		{
			"a mistyped VAT ID names its checksum failure",
			"CH",
			"CHE100155213",
			"legalparty.tax_number.vat_shape",
			"CHE100155213 looks like a VAT ID, but Swiss UID 100155213 fails its checksum",
		},
		{
			"a truncated VAT ID names its shape failure",
			"DE",
			"DE123",
			"legalparty.tax_number.vat_shape",
			"DE123 looks like a VAT ID, but the national part of a VAT ID with prefix DE is 9 digits, got 123",
		},
		{
			"a prefix that is no country names that",
			"DE",
			"XY12345678",
			"legalparty.tax_number.vat_shape",
			`XY12345678 looks like a VAT ID, but a VAT ID starts with the prefix of its country: ` +
				`country code XY is not an officially assigned ISO 3166-1 alpha-2 code`,
		},
		{
			"a zero country is quoted as empty",
			"",
			"12345",
			"legalparty.tax_number.country_invalid",
			`a tax number is validated for its country: invalid country code "" (want an ISO 3166-1 alpha-2 code)`,
		},
		{
			"a short generic body names its bounds",
			"FR",
			"1234",
			"legalparty.tax_number.national_invalid",
			"a tax number with country code FR is 5 to 16 characters after separator removal, got 1234",
		},
		{
			"a short Steuernummer names its bounds",
			"DE",
			"218515087",
			"legalparty.tax_number.national_invalid",
			"a German Steuernummer has 10 to 13 digits (legacy or ELSTER form), got 218515087",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseTaxNumber(tt.country, tt.in)
			if code := errorCode(t, err); code != tt.code {
				t.Fatalf("error code: got %q, want %q", code, tt.code)
			}

			if !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("message %q must contain %q", err, tt.message)
			}

			if strings.Count(err.Error(), "[rejection:") != 1 {
				t.Fatalf("message %q nests another rejection's machine tag", err)
			}
		})
	}
}
