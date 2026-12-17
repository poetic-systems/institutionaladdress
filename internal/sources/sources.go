// Package sources loads the canonical sources.yaml registry and applies license
// gating (docs/SPEC.md §3, §4). It is the single place where "is this source
// enabled for the build?" is decided, so Function 1's collectors and the NOTICE
// generator agree on what is in scope.
package sources

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// LicenseStatus is a source's licensing state (§3.2). It drives the default gate.
type LicenseStatus string

const (
	StatusLicensed                LicenseStatus = "licensed"                  // zero-condition / PD — ON
	StatusAttributionOnly         LicenseStatus = "attribution-only"          // credit required — ON
	StatusPublicRecordUnconfirmed LicenseStatus = "public-record-unconfirmed" // OFF until licensing confirmed
	StatusConditional             LicenseStatus = "conditional"               // OFF until written permission
	StatusExcluded                LicenseStatus = "excluded"                  // OFF; consumer assumes risk
)

// Jurisdiction scopes a source (§4.2).
type Jurisdiction string

const (
	JurisdictionFederal  Jurisdiction = "federal"
	JurisdictionState    Jurisdiction = "state"
	JurisdictionNational Jurisdiction = "national"
	JurisdictionVendor   Jurisdiction = "vendor"
)

// Kind is the shape of a source (§4.2).
type Kind string

const (
	KindRegistry Kind = "registry"
	KindBoundary Kind = "boundary"
	KindDataset  Kind = "dataset"
	KindPlaces   Kind = "places"
)

// OutreachStatus tracks where a licensing ask stands (§4.2, §8).
type OutreachStatus string

const (
	OutreachNotRequired      OutreachStatus = "not-required"
	OutreachQueued           OutreachStatus = "queued"
	OutreachContacted        OutreachStatus = "contacted"
	OutreachAwaitingResponse OutreachStatus = "awaiting-response"
	OutreachTermsReceived    OutreachStatus = "terms-received"
	OutreachAskDenied        OutreachStatus = "ask-denied"
	OutreachNoResponse       OutreachStatus = "no-response"
)

// Attribution is the credit a source requires (§4.2, §9).
type Attribution struct {
	Required       bool   `yaml:"required"`
	Credit         string `yaml:"credit"`
	Citation       string `yaml:"citation"`
	LicenseTextRef string `yaml:"license_text_ref"`
}

// Outreach is the licensing-tracker state for a source (§4.2, §8). Sensitive
// correspondence stays out of public issues (§8.1); this file is the tracker.
type Outreach struct {
	Status          OutreachStatus `yaml:"status"`
	Agency          string         `yaml:"agency"`
	Contact         string         `yaml:"contact"`
	LastContactDate string         `yaml:"last_contact_date"`
	Ask             string         `yaml:"ask"`
	TermsReceived   string         `yaml:"terms_received"`
	Notes           string         `yaml:"notes"`
}

// Source is one data source record (§4.2).
type Source struct {
	ID                      string        `yaml:"id"`
	Name                    string        `yaml:"name"`
	Jurisdiction            Jurisdiction  `yaml:"jurisdiction"`
	JurisdictionCode        string        `yaml:"jurisdiction_code"`
	Publisher               string        `yaml:"publisher"`
	URL                     string        `yaml:"url"` // canonical dataset/portal page grounding name + terms
	Kind                    Kind          `yaml:"kind"`
	InstitutionTypesCovered []string      `yaml:"institution_types_covered"`
	LicenseStatus           LicenseStatus `yaml:"license_status"`
	Tier                    int           `yaml:"tier"`
	DefaultEnabled          *bool         `yaml:"default_enabled"` // nil ⇒ derive from LicenseStatus
	Attribution             Attribution   `yaml:"attribution"`
	Outreach                Outreach      `yaml:"outreach"`
}

// File is a parsed sources.yaml document.
type File struct {
	SchemaVersion int      `yaml:"schema_version"`
	Sources       []Source `yaml:"sources"`
}

// Load reads and parses a sources.yaml file at path.
func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read sources: %w", err)
	}
	var f File
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse sources: %w", err)
	}
	if err := f.validate(); err != nil {
		return nil, err
	}
	return &f, nil
}

// validate checks structural invariants: unique ids and a known license_status.
func (f *File) validate() error {
	seen := map[string]bool{}
	for i, s := range f.Sources {
		if s.ID == "" {
			return fmt.Errorf("source #%d has empty id", i)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate source id %q", s.ID)
		}
		seen[s.ID] = true
		switch s.LicenseStatus {
		case StatusLicensed, StatusAttributionOnly, StatusPublicRecordUnconfirmed, StatusConditional, StatusExcluded:
		default:
			return fmt.Errorf("source %q has unknown license_status %q", s.ID, s.LicenseStatus)
		}
	}
	return nil
}

// Enabled reports whether the source is in scope for the build. An explicit
// default_enabled wins; otherwise it is derived from license_status: true for
// licensed and attribution-only, false otherwise (§3.2).
func (s Source) Enabled() bool {
	if s.DefaultEnabled != nil {
		return *s.DefaultEnabled
	}
	return s.LicenseStatus == StatusLicensed || s.LicenseStatus == StatusAttributionOnly
}

// DefaultEnabledSources returns the sources enabled for the default build, in file
// order.
func (f *File) DefaultEnabledSources() []Source {
	out := make([]Source, 0, len(f.Sources))
	for _, s := range f.Sources {
		if s.Enabled() {
			out = append(out, s)
		}
	}
	return out
}

// ByID returns the sources keyed by id.
func (f *File) ByID() map[string]Source {
	m := make(map[string]Source, len(f.Sources))
	for _, s := range f.Sources {
		m[s.ID] = s
	}
	return m
}

// EnableAllInTier turns on every source of the given tier (§4.4 bulk toggle). It
// mutates the file in place; callers use it after loading to opt a whole tier in.
func (f *File) EnableAllInTier(tier int) {
	for i := range f.Sources {
		if f.Sources[i].Tier == tier {
			t := true
			f.Sources[i].DefaultEnabled = &t
		}
	}
}

// ApplyOverrides merges an override document over the canonical file, per source,
// keyed by id (§4.4). An override may flip default_enabled or add new sources. It
// can never weaken attribution: a canonical `required` attribution is sticky and
// always survives; an override may strengthen it (set required) or add credit /
// citation / license text, but clearing a required attribution is a no-op.
// Overrides are local only and are not written back to the canonical file.
func (f *File) ApplyOverrides(ov *File) error {
	byID := f.ByID()
	for _, o := range ov.Sources {
		base, ok := byID[o.ID]
		if !ok {
			// New source not in the canonical file: add it.
			f.Sources = append(f.Sources, o)
			byID[o.ID] = o
			continue
		}
		// default_enabled: override wins where set.
		if o.DefaultEnabled != nil {
			base.DefaultEnabled = o.DefaultEnabled
		}
		// Attribution: canonical `required` is sticky (§4.4 — never weaken).
		if o.Attribution.Required && !base.Attribution.Required {
			base.Attribution.Required = true
		}
		if o.Attribution.Credit != "" {
			base.Attribution.Credit = o.Attribution.Credit
		}
		if o.Attribution.Citation != "" {
			base.Attribution.Citation = o.Attribution.Citation
		}
		if o.Attribution.LicenseTextRef != "" {
			base.Attribution.LicenseTextRef = o.Attribution.LicenseTextRef
		}
		// Replace in place.
		for i := range f.Sources {
			if f.Sources[i].ID == o.ID {
				f.Sources[i] = base
				break
			}
		}
	}
	return nil
}
