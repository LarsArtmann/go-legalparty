package legalparty

import (
	"strings"
	"testing"
)

func TestVATIDIsValid(t *testing.T) {
	t.Parallel()

	if !VATID("DE136695976").IsValid() {
		t.Fatal("BMF example DE136695976 must be valid")
	}

	if VATID("DE136695978").IsValid() {
		t.Fatal("wrong DE checksum must be invalid")
	}

	if VATID("NLA23456789B01").IsValid() {
		t.Fatal("letters in NL digit positions must be invalid")
	}

	if VATID("").IsValid() || VATID("5260000152").IsValid() {
		t.Fatal("zero value and prefix-less input must be invalid (no country is guessed)")
	}

	if !VATID("AT13585627").IsValid() || VATID("ATU13585626").IsValid() {
		t.Fatal("the bare AT spelling must be valid and a wrong Austrian check digit invalid")
	}

	if !VATID("CHE-100.155.212").IsValid() || VATID("CHE100155213").IsValid() {
		t.Fatal("the reference Swiss UID must be valid and its tampered form invalid")
	}

	if VATID("PL1234567890").IsValid() {
		t.Fatal("a PL VAT ID whose NIP checksum fails must be invalid")
	}

	if !VATID("FR0L433754066").IsValid() || !VATID("ESB64717838").IsValid() {
		t.Fatal("a French tax key with a letter and a Spanish CIF must be valid")
	}
}

func TestParseVATID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       string
		want     string
		wantCode string
	}{
		{"BMF example passes checksum", "DE136695976", "DE136695976", ""},
		{"tampered checksum rejected", "DE136695978", "", "legalparty.vat_id.checksum_failed"},
		{"separators normalize", "de 136 695 976", "DE136695976", ""},
		{"austrian UID format", "ATU13585627", "ATU13585627", ""},
		{"austrian UID with AT and separators", "AT U135 856 27", "ATU13585627", ""},
		{"austrian bare digits get the U back", "AT13585627", "ATU13585627", ""},
		{"austrian gobl vector", "ATU64727905", "ATU64727905", ""},
		{"austrian wrong check digit", "ATU13585626", "", "legalparty.vat_id.checksum_failed"},
		{"austrian seven digits", "ATU1358562", "", "legalparty.vat_id.national_invalid"},
		{"austrian letter in the digits", "ATUX3585627", "", "legalparty.vat_id.national_invalid"},
		{"polish MoF NIP as VAT ID", "PL5260000152", "PL5260000152", ""},
		{"polish checksum-invalid VAT", "PL1234567890", "", "legalparty.vat_id.checksum_failed"},
		{"polish tampered check digit", "PL5260000153", "", "legalparty.vat_id.checksum_failed"},
		{"polish remainder 10 is invalid", "PL1000000160", "", "legalparty.vat_id.checksum_failed"},
		{"dutch BTW", "NL123456789B01", "NL123456789B01", ""},
		{"dutch letters in digit positions", "NLA23456789B01", "", "legalparty.vat_id.national_invalid"},
		{"dutch B misplaced", "NL123456B78901", "", "legalparty.vat_id.national_invalid"},
		{"swiss UID with separators", "CHE-100.155.212", "CHE100155212", ""},
		{"swiss UID wrong check digit", "CHE-100.155.213", "", "legalparty.vat_id.checksum_failed"},
		{"swiss VAT suffix IVA strips", "CHE-107.787.577 IVA", "CHE107787577", ""},
		{"swiss VAT suffix TVA strips", "CHE100155212TVA", "CHE100155212", ""},
		{"swiss VAT suffix on a wrong check digit", "CHE-107.787.578 MWST", "", "legalparty.vat_id.checksum_failed"},
		{"swiss UID the gobl suite pins as invalid", "CHE100426306", "", "legalparty.vat_id.checksum_failed"},
		{"swiss UID without separators or suffix", "CHE113690319", "CHE113690319", ""},
		{"swiss eight digits", "CHE10015521", "", "legalparty.vat_id.national_invalid"},
		{"swiss unknown VAT suffix", "CHE100155212VAT", "", "legalparty.vat_id.national_invalid"},
		{"swiss bare UID is not guessed", "100.155.212", "", "legalparty.vat_id.prefix_invalid"},
		{"CH is checked as the same UID and stored as typed", "CH100155212", "CH100155212", ""},
		{"CH mistyped UID is refused", "CH100155213", "", "legalparty.vat_id.checksum_failed"},
		{"CH eight digits is refused", "CH10015521", "", "legalparty.vat_id.national_invalid"},
		{"greek VAT prefix EL", "EL094259216", "EL094259216", ""},
		{"greek ISO prefix GR", "GR094259216", "GR094259216", ""},
		{"northern irish VAT prefix XI", "XI980780684", "XI980780684", ""},
		{"spanish CIF", "ESB64717838", "ESB64717838", ""},
		{"spanish DNI", "ES54362315K", "ES54362315K", ""},
		{"spanish NIE", "ESX5253868R", "ESX5253868R", ""},
		{"spanish letter in the digits", "ESB6A717838", "", "legalparty.vat_id.national_invalid"},
		{"spanish ten characters", "ESB647178380", "", "legalparty.vat_id.national_invalid"},
		{"irish new format", "IE6433435F", "IE6433435F", ""},
		{"irish two-letter ending A", "IE6433435OA", "IE6433435OA", ""},
		{"irish two-letter ending H", "IE3336483DH", "IE3336483DH", ""},
		{"irish old format", "IE8D79739I", "IE8D79739I", ""},
		{"irish digits only", "IE12345678", "", "legalparty.vat_id.national_invalid"},
		{"french tax key plus SIREN", "FR12345678901", "FR12345678901", ""},
		{"french tax key with a letter", "FR0L433754066", "FR0L433754066", ""},
		{"french ten digits is too short", "FR1234567890", "", "legalparty.vat_id.national_invalid"},
		{"cypriot VAT number", "CY10259033P", "CY10259033P", ""},
		{"cypriot without the letter", "CY10259033", "", "legalparty.vat_id.national_invalid"},
		{"generic digits-only form", "IT12345678901", "IT12345678901", ""},
		{"generic letter is refused", "IT1234567A901", "", "legalparty.vat_id.national_invalid"},
		{"no country prefix", "136695976", "", "legalparty.vat_id.prefix_invalid"},
		{"unassigned prefix", "ZZ123456789", "", "legalparty.vat_id.prefix_invalid"},
		{"two letters that are no prefix", "XY12345678", "", "legalparty.vat_id.prefix_invalid"},
		{"german wrong length", "DE1366959", "", "legalparty.vat_id.national_invalid"},
		{"too short", "DE12", "", "legalparty.vat_id.national_invalid"},
		{"empty", "  ", "", "legalparty.vat_id.required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseVATID(tt.in)
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("ParseVATID(%q) must accept: %v", tt.in, err)
				}

				if string(got) != tt.want {
					t.Fatalf("ParseVATID(%q) = %q, want %q", tt.in, got, tt.want)
				}

				return
			}

			if err == nil {
				t.Fatalf("ParseVATID(%q) must reject, got %q", tt.in, got)
			}

			if code := errorCode(t, err); code != tt.wantCode {
				t.Fatalf("error code: got %q, want %q", code, tt.wantCode)
			}
		})
	}
}

// The message is the caller's only clue: it names the prefix, the wanted
// shape or the failing checksum, and the value as typed.
func TestParseVATIDRejectionMessages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		code    string
		message string
	}{
		{
			"shape names the prefix, the wanted shape and the typed part",
			"ATX13585627",
			"legalparty.vat_id.national_invalid",
			"the national part of a VAT ID with prefix AT is U plus 8 digits, got X13585627",
		},
		{
			"an empty national part reads as nothing",
			"CHE",
			"legalparty.vat_id.national_invalid",
			"the national part of a VAT ID with prefix CHE is 9 digits, got nothing",
		},
		{
			"the generic row names its prefix",
			"IT1234567A901",
			"legalparty.vat_id.national_invalid",
			"the national part of a VAT ID with prefix IT is 8 to 12 digits, got 1234567A901",
		},
		{
			"a failed checksum names the identifier",
			"CH100155213",
			"legalparty.vat_id.checksum_failed",
			"Swiss UID 100155213 fails its checksum",
		},
		{
			"a prefix that is no country quotes the typed code",
			"136695976",
			"legalparty.vat_id.prefix_invalid",
			`invalid country code "13" (want an ISO 3166-1 alpha-2 code)`,
		},
		{
			"an unassigned prefix names the country rule without a nested machine tag",
			"ZZ123456789",
			"legalparty.vat_id.prefix_invalid",
			"a VAT ID starts with the prefix of its country: country code ZZ is not an officially assigned ISO 3166-1 alpha-2 code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseVATID(tt.in)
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
