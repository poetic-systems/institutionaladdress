package institutionaladdress

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/poetic-systems/institutionaladdress/internal/usatkey"
)

// TestBuilderRoundTrip verifies Builder → Bytes → lookup preserves keys and type
// bits across a mixed set of institutional addresses.
func TestBuilderRoundTrip(t *testing.T) {
	addrs := []struct {
		line, city, state, zip string
		typ                    Type
	}{
		{"123 Main St", "Springdale", "UT", "84767", TypeNursingHome},
		{"456 Oak Ave", "Denver", "CO", "80202", TypeShelter | TypeHalfwayHouse},
		{"100 Prison Rd", "Lewisburg", "PA", "17837", TypeCorrectional},
		{"1600 Pennsylvania Ave NW", "Washington", "DC", "20500", TypeHospital | TypeOther},
	}
	b := NewBuilder()
	for _, a := range addrs {
		if !b.Add(a.line, a.city, a.state, a.zip, a.typ) {
			t.Fatalf("Add(%q) failed", a.line)
		}
	}
	data := b.Bytes()
	if got, want := len(data), len(addrs)*entrySize; got != want {
		t.Fatalf("table size = %d bytes, want %d", got, want)
	}
	for _, a := range addrs {
		k, ok := usatkey.Key(a.line, a.city, a.state, a.zip)
		if !ok {
			t.Fatalf("Key(%q) failed", a.line)
		}
		m, found := lookup(data, k)
		if !found {
			t.Fatalf("lookup missed %q", a.line)
		}
		if m.Types != a.typ {
			t.Errorf("lookup %q types = %v, want %v", a.line, m.Types, a.typ)
		}
	}
}

// TestBuilderSkipsEmptyTypes verifies a resource with no type bits is not added.
func TestBuilderSkipsEmptyTypes(t *testing.T) {
	b := NewBuilder()
	if b.Add("123 Main St", "Springdale", "UT", "84767", 0) {
		t.Fatal("Add with zero types should report false")
	}
	if b.Len() != 0 {
		t.Fatalf("Len = %d, want 0", b.Len())
	}
}

// TestBuilderORsDuplicateKeys verifies two records at the same normalized address
// merge into one key with OR-ed type bits.
func TestBuilderORsDuplicateKeys(t *testing.T) {
	b := NewBuilder()
	b.Add("123 Main St", "Springdale", "UT", "84767", TypeNursingHome)
	b.Add("123 Main Street", "Springdale", "UT", "84767", TypeAssistedLiving) // same address after normalization
	if b.Len() != 1 {
		t.Fatalf("Len = %d, want 1 (same normalized address)", b.Len())
	}
	k, _ := usatkey.Key("123 Main St", "Springdale", "UT", "84767")
	m, found := lookup(b.Bytes(), k)
	if !found {
		t.Fatal("lookup missed merged key")
	}
	if want := TypeNursingHome | TypeAssistedLiving; m.Types != want {
		t.Errorf("merged types = %v, want %v", m.Types, want)
	}
}

// TestNormalizationVectors verifies the committed test vectors match what this
// implementation computes (§6.4). Cross-language ports must pass the same file.
func TestNormalizationVectors(t *testing.T) {
	b, err := os.ReadFile("testdata/normalization-vectors.json")
	if err != nil {
		t.Skipf("vectors not generated: %v", err)
	}
	var doc struct {
		Vectors []struct {
			Input  string `json:"input"`
			Line   string `json:"line"`
			City   string `json:"city"`
			State  string `json:"state"`
			Zip    string `json:"zip"`
			Street string `json:"street"`
			Key    string `json:"key"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	if len(doc.Vectors) == 0 {
		t.Fatal("no vectors in file")
	}
	for _, v := range doc.Vectors {
		street, ok := usatkey.Street(v.Line, v.City, v.State, v.Zip)
		if !ok {
			t.Errorf("Street(%q) failed", v.Input)
			continue
		}
		if street != v.Street {
			t.Errorf("Street(%q) = %q, want %q", v.Input, street, v.Street)
		}
		k, ok := usatkey.Key(v.Line, v.City, v.State, v.Zip)
		if !ok {
			t.Errorf("Key(%q) failed", v.Input)
			continue
		}
		if got := strconv.FormatUint(k, 10); got != v.Key {
			t.Errorf("Key(%q) = %s, want %s", v.Input, got, v.Key)
		}
	}
}

// TestTypeMapping verifies ParseType and Type.Code round-trip the canonical codes.
func TestTypeMapping(t *testing.T) {
	codes := map[string]Type{
		"assisted_living":         TypeAssistedLiving,
		"nursing_home":            TypeNursingHome,
		"hospital":                TypeHospital,
		"psychiatric_hospital":    TypePsychiatricHospital,
		"long_term_hospital":      TypeLongTermHospital,
		"correctional":            TypeCorrectional,
		"federal_correctional":    TypeFederalCorrectional,
		"shelter":                 TypeShelter,
		"halfway_house":           TypeHalfwayHouse,
		"senior_living":           TypeSeniorLiving,
		"hospice":                 TypeHospice,
		"higher_education_campus": TypeHigherEducation,
		"other":                   TypeOther,
	}
	for code, bit := range codes {
		if got := ParseType(code); got != bit {
			t.Errorf("ParseType(%q) = %v, want %v", code, got, bit)
		}
		if got := bit.Code(); got != code {
			t.Errorf("Type(%v).Code() = %q, want %q", bit, got, code)
		}
	}
	if got := ParseType("not_a_type"); got != 0 {
		t.Errorf("ParseType(unknown) = %v, want 0", got)
	}
}

// TestLookupMiss verifies an address absent from the (empty) embedded table misses.
func TestLookupMiss(t *testing.T) {
	if _, found := Lookup("999 Nowhere Blvd", "Faketown", "XX", "00000"); found {
		t.Fatal("Lookup hit on empty table")
	}
}
