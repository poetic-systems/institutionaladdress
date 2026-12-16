// Package usatkey holds the normative key construction for institutions.bin
// (docs/SPEC.md §6.3): Project US@ matching normalization followed by an FNV-1a
// 64 hash of STREET|ZIP5. It is the single source of truth shared by the Lookup
// library and the table generator, so probe keys and build keys can never drift.
package usatkey

import (
	"hash/fnv"
	"strings"
	"sync"

	usat "github.com/PortobelloAuth/go-projectusat"
)

var (
	once sync.Once
	norm *usat.USAt
	err  error
)

// normalizer builds the shared Project US@ matching-normalization pipeline once.
func normalizer() (*usat.USAt, error) {
	once.Do(func() { norm, err = usat.New(usat.WithMatchingNormalization()) })
	return norm, err
}

// zip5 truncates a ZIP or ZIP+4 to its first five digits (§6.3).
func zip5(zip string) string {
	if len(zip) > 5 {
		return zip[:5]
	}
	return zip
}

// Street returns the normalized first line (STREET) for an address, per §6.3
// steps 1–3: it forms "<street>, <city>, <ST> <zip5>", runs matching
// normalization, and takes the first output line. It reports false when the
// address cannot be normalized.
func Street(line, city, state, zip string) (string, bool) {
	u, err := normalizer()
	if err != nil {
		return "", false
	}
	out, err := u.Normalize(line + ", " + city + ", " + state + " " + zip5(zip))
	if err != nil {
		return "", false
	}
	street, _, _ := strings.Cut(out, "\n")
	return street, true
}

// Key returns the FNV-1a 64 hash of STREET|ZIP5 (§6.3 steps 3–5), using offset
// basis 0xcbf29ce484222325 and prime 0x100000001b3. ZIP+4 inputs are truncated
// to five digits before normalization. It reports false when the address cannot
// be normalized.
func Key(line, city, state, zip string) (uint64, bool) {
	street, ok := Street(line, city, state, zip)
	if !ok {
		return 0, false
	}
	h := fnv.New64a()
	h.Write([]byte(street + "|" + zip5(zip)))
	return h.Sum64(), true
}
