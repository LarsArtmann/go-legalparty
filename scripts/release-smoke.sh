#!/usr/bin/env bash
# release-smoke.sh — prove a released tag resolves through the public module
# proxy and carries its headline behavior.
#
# Runs a throwaway program against the tag exactly as a consumer would get
# it: public proxy, no private-module bypass, no dependency on this checkout.
# The assertions name each release's headline behavior; add a line when a
# release ships one.
#
# Usage: scripts/release-smoke.sh vX.Y.Z
# Exit:  0 every assertion holds; 1 any assertion failed; 2 usage or setup.

set -uo pipefail

tag="${1:-}"
if [ -z "$tag" ]; then
	echo "usage: scripts/release-smoke.sh vX.Y.Z" >&2
	exit 2
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/go-legalparty-smoke.XXXXXX")"
cleanup() {
	if command -v trash >/dev/null 2>&1; then
		trash "$work"
	else
		echo "smoke project left in $work" >&2
	fi
}
trap cleanup EXIT

cat >"$work/go.mod" <<EOF
module legalpartysmoke

go 1.27

require github.com/larsartmann/go-legalparty ${tag}
EOF

cat >"$work/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"

	"github.com/larsartmann/go-legalparty"
)

type assertion struct {
	what string
	held bool
}

func main() {
	che, errCHE := legalparty.ParseVATID("CHE-107.787.577 IVA")
	at, errAT := legalparty.ParseVATID("AT13585627")
	_, errPL := legalparty.ParseVATID("PL1234567890")
	de, errDE := legalparty.ParseVATID("DE136695976")
	nip, errNIP := legalparty.ParseNIP("PL 526-000-01-52")
	lei, errLEI := legalparty.ParseLEI("984500663D3E060B3G67")
	_, errTax := legalparty.ParseTaxNumber("DE", "DE136695976")

	checks := []assertion{
		{"v0.1.0 NIP checksum accepts the MoF example", errNIP == nil && nip == "5260000152"},
		{"v0.1.0 DE VAT ID accepts the BMF example", errDE == nil && de == "DE136695976"},
		{"v0.1.0 LEI accepts a live GLEIF record", errLEI == nil && lei == "984500663D3E060B3G67"},
		{"v0.4.0 Swiss UID check passes and the VAT suffix is stripped", errCHE == nil && che == "CHE107787577"},
		{"v0.4.0 bare AT gets its U on store", errAT == nil && at == "ATU13585627"},
		{"v0.4.0 PL1234567890 fails its checksum", errPL != nil},
		{"v0.1.0 a VAT ID is refused as a tax number", errTax != nil},
	}

	failed := 0
	for _, check := range checks {
		if check.held {
			fmt.Printf("ok    %s\n", check.what)
		} else {
			fmt.Printf("FAIL  %s\n", check.what)
			failed++
		}
	}

	os.Exit(min(failed, 1))
}
EOF

cd "$work" || exit 2
if ! GOPRIVATE= GONOSUMDB= GONOSUMPROXY= GOFLAGS=-mod=mod go mod tidy; then
	echo "FAIL  ${tag} does not resolve through the public proxy yet (crawl lag: retry in a few minutes)" >&2
	exit 1
fi
echo "resolved ${tag} via $(GOPRIVATE= GOFLAGS=-mod=mod go list -m -f '{{.Version}} {{.Dir}}' github.com/larsartmann/go-legalparty | cut -d' ' -f1) from the proxy cache"
GOPRIVATE= go run .
