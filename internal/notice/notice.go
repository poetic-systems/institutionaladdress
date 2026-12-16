// Package notice generates the NOTICE file from the NDJSON that was actually
// built (docs/SPEC.md §9.1 — generated, never hand-maintained). It resolves each
// record's institution-source provenance against sources.yaml and carries the
// required credit / citation / license text. It lists only sources that
// contributed records — never every license-enabled source — so NOTICE never
// overclaims what is in institutions.bin.
package notice

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/poetic-systems/institutionaladdress/internal/fhir"
	"github.com/poetic-systems/institutionaladdress/internal/sources"
)

// Generate reads NDJSON from r, resolves contributing sources against f, and
// returns the NOTICE text. Records without our institution-source provenance are
// counted as consumer-supplied (§9.1): attribution and redistribution
// responsibility for them rests with the consumer, not this module.
func Generate(r io.Reader, f *sources.File) (string, error) {
	byID := f.ByID()
	contributing := map[string]bool{} // canonical source ids seen in provenance
	unknown := map[string]bool{}      // provenance ids absent from sources.yaml
	consumerRows, totalRows := 0, 0

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		totalRows++
		id, err := fhir.SourceID(line)
		if err != nil {
			return "", fmt.Errorf("notice: line %d: %w", totalRows, err)
		}
		if id == "" {
			consumerRows++
			continue
		}
		if _, ok := byID[id]; ok {
			contributing[id] = true
		} else {
			unknown[id] = true
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("institutionaladdress — NOTICE\n")
	b.WriteString("=============================\n\n")
	b.WriteString("This module (github.com/poetic-systems/institutionaladdress) is licensed\n")
	b.WriteString("under Apache-2.0 (see LICENSE). The code is original work. The data table\n")
	b.WriteString("(data/institutions.bin) contains only hashed street+ZIP5 keys and\n")
	b.WriteString("institution-type bits — no facility names or other identifying data. The\n")
	b.WriteString("sources that contributed to this build, and their attribution requirements,\n")
	b.WriteString("are recorded below.\n\n")
	b.WriteString("Data sources that contributed to this build:\n\n")

	licenseFiles := map[string]bool{}
	// Emit contributing canonical sources in sources.yaml file order for stability.
	for _, s := range f.Sources {
		if !contributing[s.ID] {
			continue
		}
		fmt.Fprintf(&b, "- %s (%s)\n", s.Name, s.ID)
		if s.Attribution.Required && s.Attribution.Credit != "" {
			fmt.Fprintf(&b, "  Credit:   %s\n", s.Attribution.Credit)
		}
		if s.Attribution.Citation != "" {
			fmt.Fprintf(&b, "  Citation: %s\n", s.Attribution.Citation)
		}
		if s.Attribution.LicenseTextRef != "" {
			fmt.Fprintf(&b, "  License:  %s\n", s.Attribution.LicenseTextRef)
			licenseFiles[s.Attribution.LicenseTextRef] = true
		}
		b.WriteString("\n")
	}

	// Contributing ids not present in the canonical registry (consumer-added sources).
	if len(unknown) > 0 {
		b.WriteString("Contributing sources not in the canonical registry (consumer-supplied):\n\n")
		for _, id := range sortedKeys(unknown) {
			fmt.Fprintf(&b, "- %s\n", id)
		}
		b.WriteString("\nAttribution and redistribution responsibility for these sources rests with\n")
		b.WriteString("the consumer that supplied them.\n\n")
	}

	if consumerRows > 0 {
		fmt.Fprintf(&b, "This build also includes %d consumer-supplied record(s) without\n", consumerRows)
		b.WriteString("poetic-systems provenance (e.g., a b.well-compatible or custom NDJSON input).\n")
		b.WriteString("Attribution and redistribution responsibility for that input rests with the\n")
		b.WriteString("consumer (§9.1); the module neither verifies nor warrants it.\n\n")
	}

	if len(licenseFiles) > 0 {
		b.WriteString("Bundled license texts:\n\n")
		for _, lf := range sortedKeys(licenseFiles) {
			fmt.Fprintf(&b, "- %s\n", lf)
		}
		b.WriteString("\n")
	}

	return b.String(), nil
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
