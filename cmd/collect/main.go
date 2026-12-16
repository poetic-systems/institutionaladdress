// Command collect is Function 1: it runs the clean-room collectors for every
// license-enabled source (per sources.yaml) and writes FHIR Organization NDJSON in
// the poetic-systems namespace. All license gating lives here (§2.1); Function 2
// (cmd/build) is license-blind.
//
//	go run ./cmd/collect -sources sources.yaml -out institutions.ndjson [-override overrides.yaml]
//
// Sources whose collector is not yet implemented are skipped with a warning, so the
// command degrades gracefully as collectors land phase by phase (§10).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/poetic-systems/institutionaladdress"
	"github.com/poetic-systems/institutionaladdress/collectors"
	"github.com/poetic-systems/institutionaladdress/internal/fhir"
	"github.com/poetic-systems/institutionaladdress/internal/sources"
)

func main() {
	sourcesPath := flag.String("sources", "sources.yaml", "canonical sources registry")
	overridePath := flag.String("override", "", "optional local override document (§4.4)")
	out := flag.String("out", "institutions.ndjson", "output NDJSON (one Organization per line)")
	flag.Parse()

	f, err := sources.Load(*sourcesPath)
	if err != nil {
		log.Fatalf("collect: %v", err)
	}
	if *overridePath != "" {
		ov, err := sources.Load(*overridePath)
		if err != nil {
			log.Fatalf("collect: override: %v", err)
		}
		if err := f.ApplyOverrides(ov); err != nil {
			log.Fatalf("collect: override: %v", err)
		}
	}

	outFile, err := os.Create(*out)
	if err != nil {
		log.Fatalf("collect: %v", err)
	}
	defer outFile.Close()
	enc := json.NewEncoder(outFile)

	enabled := f.DefaultEnabledSources()
	total, ran := 0, 0
	for _, src := range enabled {
		c, ok := collectors.Get(src.ID)
		if !ok {
			fmt.Fprintf(os.Stderr, "collect: warning: no collector implemented for %q — skipping\n", src.ID)
			continue
		}
		ran++
		n := 0
		err := c.Collect(func(inst collectors.Institution) error {
			// Keep only recognized type codes; warn on unknown ones to surface
			// collector bugs early (§5.3 drops them at build time anyway).
			recognized := make([]string, 0, len(inst.Types))
			for _, code := range inst.Types {
				if institutionaladdress.ParseType(code) != 0 {
					recognized = append(recognized, code)
				} else {
					fmt.Fprintf(os.Stderr, "collect: warning: %s emitted unknown type code %q\n", src.ID, code)
				}
			}
			if len(recognized) == 0 {
				return nil // no recognized types → skip (§5.3)
			}
			org := fhir.NewOrganization(
				src.ID+"-"+strconv.Itoa(n),
				inst.Name, inst.Line, inst.City, inst.State, inst.Zip,
				recognized, src.ID, src.Attribution.Credit,
			)
			if err := enc.Encode(org); err != nil {
				return err
			}
			n++
			return nil
		})
		if err != nil {
			log.Fatalf("collect: %s: %v", src.ID, err)
		}
		fmt.Printf("collect: %-34s → %d institutions\n", src.ID, n)
		total += n
	}
	fmt.Printf("collect: done — %d institutions from %d collector(s), %d source(s) enabled → %s\n",
		total, ran, len(enabled), *out)
}
