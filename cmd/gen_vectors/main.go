// Command gen_vectors writes testdata/normalization-vectors.json: sample
// "line, city, ST zip5" inputs mapped to their expected normalized STREET
// (first line) and expected 64-bit key. Cross-language ports of the .bin format
// validate against these vectors before shipping (docs/SPEC.md §6.4).
//
// Run from the repository root:
//
//	go run ./cmd/gen_vectors -out testdata/normalization-vectors.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/poetic-systems/institutionaladdress/internal/usatkey"
)

// samples exercise the normalization paths that matter for key stability:
// street-suffix abbreviations, directional prefixes, secondary-unit designators,
// and ZIP+4 truncation.
var samples = []struct{ line, city, state, zip string }{
	{"123 Main St", "Springdale", "UT", "84767"},
	{"123 Main Street", "Springdale", "UT", "84767"},
	{"456 Oak Avenue", "Denver", "CO", "80202"},
	{"789 Elm St", "New York", "NY", "10001"},
	{"1600 Pennsylvania Ave NW", "Washington", "DC", "20500"},
	{"222 Second St NE Ste 300", "Bismarck", "ND", "58501"},
	{"100 Prison Rd", "Lewisburg", "PA", "17837"},
	{"3500 Western Ave", "Seattle", "WA", "98122"},
	{"8 Rice Landing Rd", "San Luis Obispo", "CA", "93401"},
	{"123 Main St", "Springdale", "UT", "84767-1234"},
}

type vector struct {
	Input  string `json:"input"` // combined "<line>, <city>, <ST> <zip>" per §6.3 step 1
	Line   string `json:"line"`
	City   string `json:"city"`
	State  string `json:"state"`
	Zip    string `json:"zip"` // as supplied; may be ZIP+4
	Street string `json:"street"`
	Zip5   string `json:"zip5"`
	Key    string `json:"key"` // decimal string; uint64 exceeds JSON's safe integer range
}

func main() {
	out := flag.String("out", "testdata/normalization-vectors.json", "output file")
	flag.Parse()

	doc := struct {
		Comment   string   `json:"comment"`
		Generator string   `json:"generator"`
		Algorithm string   `json:"algorithm"`
		Vectors   []vector `json:"vectors"`
	}{
		Comment: "Normalization test vectors for institutions.bin key construction (docs/SPEC.md §6.3-§6.4). " +
			"Ports must reproduce STREET and key exactly before shipping.",
		Generator: "github.com/PortobelloAuth/go-projectusat v0.1.0-alpha.4 WithMatchingNormalization",
		Algorithm: "key = FNV-1a 64 (offset 0xcbf29ce484222325, prime 0x100000001b3) of STREET|ZIP5, decimal string",
	}

	for _, s := range samples {
		street, ok := usatkey.Street(s.line, s.city, s.state, s.zip)
		if !ok {
			log.Fatalf("cannot normalize %q", s.line)
		}
		k, ok := usatkey.Key(s.line, s.city, s.state, s.zip)
		if !ok {
			log.Fatalf("cannot key %q", s.line)
		}
		zip5 := s.zip
		if len(zip5) > 5 {
			zip5 = zip5[:5]
		}
		doc.Vectors = append(doc.Vectors, vector{
			Input:  fmt.Sprintf("%s, %s, %s %s", s.line, s.city, s.state, s.zip),
			Line:   s.line,
			City:   s.city,
			State:  s.state,
			Zip:    s.zip,
			Street: street,
			Zip5:   zip5,
			Key:    strconv.FormatUint(k, 10),
		})
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d vectors to %s\n", len(doc.Vectors), *out)
}
