// Package institutionaladdress answers one question: is this street address a
// known institution (nursing home, shelter, correctional facility, …), and what
// kind? It supplies a privacy-preserving hashed lookup table so patient-matching
// consumers can discount or drop address evidence at shared institutional
// addresses.
//
// The embedded table holds only 64-bit hashes of normalized street+ZIP5 keys and
// a 16-bit institution-type bitset. It carries no facility names. See
// docs/SPEC.md for the full specification, source licensing, and .bin format.
package institutionaladdress

import (
	_ "embed"
	"encoding/binary"
	"slices"
	"sort"

	"github.com/poetic-systems/institutionaladdress/internal/usatkey"
)

// Match is the result of a Lookup. It is deliberately extensible: fields may be
// added later (sources, data-collected date, beds, confidence, …) without
// breaking the Lookup signature. Construct and read it by field name.
type Match struct {
	Types Type // rich institution-type bitset (§5.4)
	// room for future fields
}

// entrySize is the fixed size of one record in institutions.bin: an 8-byte
// big-endian key followed by a 2-byte big-endian type bitset (§6.1). There is no
// policy byte.
const entrySize = 10

//go:embed data/institutions.bin
var embedded []byte

// Lookup reports whether the given address is a known institutional address and,
// if so, which institution types apply. It returns type only — no policy labels
// (§1.4); any policy decision is the consumer's, derived from Match.Types. The
// bool is false when the address is not in the table or cannot be normalized.
func Lookup(street, city, state, zip5 string) (Match, bool) {
	k, ok := usatkey.Key(street, city, state, zip5)
	if !ok {
		return Match{}, false
	}
	return lookup(embedded, k)
}

// lookup binary-searches a serialized table for key k.
func lookup(tab []byte, k uint64) (Match, bool) {
	n := len(tab) / entrySize
	i := sort.Search(n, func(i int) bool {
		return binary.BigEndian.Uint64(tab[i*entrySize:]) >= k
	})
	if i == n || binary.BigEndian.Uint64(tab[i*entrySize:]) != k {
		return Match{}, false
	}
	return Match{Types: Type(binary.BigEndian.Uint16(tab[i*entrySize+8:]))}, true
}

// Builder accumulates hashed keys for the table generator (Function 2). It is
// license-blind: it hashes whatever addresses it is given and performs no
// source filtering — all licensing gating lives in Function 1 (§2.2).
type Builder struct {
	m map[uint64]Type
}

// NewBuilder returns an empty Builder.
func NewBuilder() *Builder { return &Builder{m: map[uint64]Type{}} }

// Add records an address with the given type bits, OR-ing into any existing
// entry for the same key. It reports false when the address cannot be normalized
// or carries no type bits (such resources are skipped, §6.1).
func (b *Builder) Add(line, city, state, zip string, t Type) bool {
	if t == 0 {
		return false
	}
	k, ok := usatkey.Key(line, city, state, zip)
	if !ok {
		return false
	}
	b.m[k] |= t
	return true
}

// Len returns the number of distinct keys accumulated.
func (b *Builder) Len() int { return len(b.m) }

// Bytes serializes the table sorted ascending by key (§6.1): each record is the
// 8-byte big-endian key followed by the 2-byte big-endian type bitset.
func (b *Builder) Bytes() []byte {
	keys := make([]uint64, 0, len(b.m))
	for k := range b.m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]byte, 0, len(keys)*entrySize)
	for _, k := range keys {
		out = binary.BigEndian.AppendUint64(out, k)
		out = binary.BigEndian.AppendUint16(out, uint16(b.m[k]))
	}
	return out
}
