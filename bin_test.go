package institutionaladdress

import (
	"encoding/binary"
	"testing"
)

// TestEmbeddedBinWellFormed verifies the committed data/institutions.bin is a valid
// table: a whole number of records, sorted ascending by key (§6.1). It does not
// depend on which sources were collected, so it stays green across data refreshes.
func TestEmbeddedBinWellFormed(t *testing.T) {
	if len(embedded)%entrySize != 0 {
		t.Fatalf("bin size %d is not a multiple of entry size %d", len(embedded), entrySize)
	}
	n := len(embedded) / entrySize
	for i := 1; i < n; i++ {
		prev := binary.BigEndian.Uint64(embedded[(i-1)*entrySize:])
		cur := binary.BigEndian.Uint64(embedded[i*entrySize:])
		if cur < prev {
			t.Fatalf("records not sorted ascending at index %d: %d then %d", i, prev, cur)
		}
	}
}
