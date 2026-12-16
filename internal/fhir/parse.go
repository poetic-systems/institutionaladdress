// Package fhir parses the NDJSON Organization resources that Function 1 emits —
// and, via the compatibility adapter, b.well's — into the reduced records
// Function 2 hashes. It also owns the poetic-systems FHIR namespace URLs
// (docs/SPEC.md §5.2), which Function 1's collectors emit against.
package fhir

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/poetic-systems/institutionaladdress"
)

// Namespace URLs for our FHIR extensions and code systems (docs/SPEC.md §5.2).
// Function 1 emits these; b.well's ...icanbwell.com/fhir/ URLs are never used.
const (
	ExtensionInstitutionType  = "https://poetic.systems/fhir/StructureDefinition/institution-type"
	CodeSystemInstitutionType = "https://poetic.systems/fhir/CodeSystem/institution-type"
	ExtensionSource           = "https://poetic.systems/fhir/StructureDefinition/institution-source"
	ExtensionAttribution      = "https://poetic.systems/fhir/StructureDefinition/institution-attribution"
)

// Mode selects the NDJSON dialect Function 2 reads.
type Mode string

const (
	ModeOurs  Mode = "ours"  // poetic-systems namespace (§5.1) — the default
	ModeBWell Mode = "bwell" // b.well-compatibility adapter (§5.5) — optional input
)

// Record is one NDJSON line reduced to what the builder needs. Facility names are
// deliberately not carried: Function 2 hashes addresses and types only, so no
// identifying data survives into institutions.bin.
type Record struct {
	Line  string // street (address lines joined)
	City  string
	State string
	Zip   string // postalCode as supplied; may be ZIP+4 (truncated at key time)
	Types institutionaladdress.Type
}

// organization is the subset of FHIR R4 Organization that Function 2 reads. It
// captures both our extension-based type encoding and b.well's type[].coding
// encoding so one struct serves both modes.
type organization struct {
	ResourceType string `json:"resourceType"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Address      []struct {
		Line       []string `json:"line"`
		City       string   `json:"city"`
		State      string   `json:"state"`
		PostalCode string   `json:"postalCode"`
	} `json:"address"`
	Extension []struct {
		URL         string `json:"url"`
		ValueCoding *struct {
			System string `json:"system"`
			Code   string `json:"code"`
		} `json:"valueCoding"`
		ValueString string `json:"valueString"`
		ValueCode   string `json:"valueCode"`
	} `json:"extension"`
	Type []struct {
		Coding []struct {
			System string `json:"system"`
			Code   string `json:"code"`
		} `json:"coding"`
	} `json:"type"`
}

// Parse decodes one NDJSON line and resolves its institution-type bits per mode.
// In ModeOurs, unknown type codes are ignored (§5.3); a resource with no
// recognized codes yields Types == 0 and is skipped by the builder. In ModeBWell,
// b.well codes map per §5.5 and unknown codes become TypeOther; b.well's
// match_policy is intentionally discarded (§1.4, §5.5).
func Parse(data []byte, mode Mode) (Record, error) {
	var o organization
	if err := json.Unmarshal(data, &o); err != nil {
		return Record{}, fmt.Errorf("parse organization: %w", err)
	}
	if len(o.Address) == 0 || len(o.Address[0].Line) == 0 {
		return Record{}, fmt.Errorf("organization has no address line")
	}
	a := o.Address[0]
	rec := Record{
		Line:  strings.Join(a.Line, " "),
		City:  a.City,
		State: a.State,
		Zip:   a.PostalCode,
	}
	switch mode {
	case ModeOurs:
		for _, e := range o.Extension {
			if e.URL == ExtensionInstitutionType && e.ValueCoding != nil {
				rec.Types |= institutionaladdress.ParseType(e.ValueCoding.Code)
			}
		}
	case ModeBWell:
		for _, ty := range o.Type {
			for _, c := range ty.Coding {
				if strings.HasSuffix(c.System, "/institution-type") {
					rec.Types |= bwellParseType(c.Code)
				}
			}
		}
		// match_policy / block_household_rules / review are discarded on purpose.
	default:
		return Record{}, fmt.Errorf("unknown mode %q", mode)
	}
	return rec, nil
}

// SourceID extracts the institution-source extension value (our namespace, §5.2)
// from one NDJSON line. It returns "" when the resource carries no such extension
// (e.g., consumer-supplied or b.well input); NOTICE treats that as unresolvable
// provenance and places attribution responsibility on the consumer (§9.1).
func SourceID(data []byte) (string, error) {
	var o organization
	if err := json.Unmarshal(data, &o); err != nil {
		return "", fmt.Errorf("parse organization: %w", err)
	}
	for _, e := range o.Extension {
		if e.URL == ExtensionSource {
			return e.ValueString, nil
		}
	}
	return "", nil
}
