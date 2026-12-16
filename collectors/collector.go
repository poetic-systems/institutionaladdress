// Package collectors holds clean-room Go collectors, one per data source. Each
// fetches a public source and emits Institution records; Function 1 (cmd/collect)
// applies license gating from sources.yaml and serializes them to FHIR
// Organization NDJSON in the poetic-systems namespace.
//
// Provenance rule (§2.3): collectors are written from each source's public
// docs/APIs. They are informed by which sources and endpoints exist, but no code
// or data is copied from any other implementation.
package collectors

import "slices"

// Institution is one facility a collector found, reduced to what Function 1 needs
// to emit a FHIR Organization resource (§5.1). Types are canonical institution-
// type codes (§5.4); the emitter drops unrecognized codes (§5.3).
type Institution struct {
	Name  string // carried for human readability; Function 2 ignores it
	Line  string // street address line(s), joined
	City  string
	State string   // two-letter state code
	Zip   string   // ZIP or ZIP+4 (truncated at key time)
	Types []string // canonical type codes, e.g. ["nursing_home", "assisted_living"]
}

// Collector fetches one source — the one whose sources.yaml id matches ID() — and
// calls emit for each institution found. It returns a non-nil error only on
// failure to fetch or parse the source; per-record problems should be skipped, not
// fatal.
type Collector interface {
	ID() string
	Collect(emit func(Institution) error) error
}

var registry = map[string]Collector{}

// Register adds a collector to the registry, keyed by ID(). Collectors call this
// from init().
func Register(c Collector) {
	if _, dup := registry[c.ID()]; dup {
		panic("collectors: duplicate registration for " + c.ID())
	}
	registry[c.ID()] = c
}

// Get returns the collector registered for a source id, if one is implemented.
func Get(id string) (Collector, bool) {
	c, ok := registry[id]
	return c, ok
}

// IDs returns the ids of all registered collectors, sorted for determinism.
func IDs() []string {
	out := make([]string, 0, len(registry))
	for id := range registry {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}
