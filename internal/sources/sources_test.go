package sources

import "testing"

func TestLoadCanonical(t *testing.T) {
	f, err := Load("../../sources.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if f.SchemaVersion != 1 {
		t.Errorf("schema_version = %d, want 1", f.SchemaVersion)
	}
	if len(f.Sources) == 0 {
		t.Fatal("no sources loaded")
	}

	// Every default-enabled source must be Tier 1.
	for _, s := range f.DefaultEnabledSources() {
		if s.Tier != 1 {
			t.Errorf("enabled source %q has tier %d, want 1", s.ID, s.Tier)
		}
	}

	byID := f.ByID()

	// Tennessee is attribution-only Tier 1 but explicitly held out (deferred PR).
	tn, ok := byID["tennessee-facilities"]
	if !ok {
		t.Fatal("tennessee-facilities missing")
	}
	if tn.Enabled() {
		t.Error("TN must be disabled (deferred to separate PR, §12.1)")
	}

	// A few known Tier-1 sources must be enabled; Tier-2/3 must not.
	for _, id := range []string{"cms-care-compare-pos", "nces-ipeds", "bop-locations", "overture-maps-places", "utah-ugrc-facilities", "co-cdphe-health-facilities", "ny-facilities", "pa-facilities", "ca-cdss-community-care-licensing", "nj-facilities"} {
		if !byID[id].Enabled() {
			t.Errorf("expected %q enabled", id)
		}
	}
	for _, id := range []string{"tx-hhsc-facilities", "az-facilities", "in-facilities", "ppi-facility-lists", "hifld-prison-boundaries"} {
		if byID[id].Enabled() {
			t.Errorf("expected %q disabled", id)
		}
	}

	// Attribution-only sources must carry credit text.
	for _, s := range f.Sources {
		if s.LicenseStatus == StatusAttributionOnly && s.Attribution.Required && s.Attribution.Credit == "" {
			t.Errorf("attribution-only source %q has no credit text", s.ID)
		}
	}
}

func TestEnabledDerivation(t *testing.T) {
	tr, fa := true, false
	cases := []struct {
		status LicenseStatus
		def    *bool
		want   bool
	}{
		{StatusLicensed, nil, true},
		{StatusAttributionOnly, nil, true},
		{StatusPublicRecordUnconfirmed, nil, false},
		{StatusConditional, nil, false},
		{StatusExcluded, nil, false},
		{StatusAttributionOnly, &fa, false}, // explicit override wins
		{StatusExcluded, &tr, true},         // consumer opt-in
	}
	for _, c := range cases {
		s := Source{LicenseStatus: c.status, DefaultEnabled: c.def}
		if got := s.Enabled(); got != c.want {
			t.Errorf("status=%q default=%v: Enabled()=%v, want %v", c.status, c.def, got, c.want)
		}
	}
}

func TestApplyOverrides(t *testing.T) {
	tr := true
	f := &File{Sources: []Source{
		{ID: "tx-hhsc-facilities", LicenseStatus: StatusConditional, Tier: 3,
			Attribution: Attribution{Required: true, Credit: "credit per HHSC"}},
	}}

	// Consumer opts TX in (they have licensing) — allowed; attribution kept.
	if err := f.ApplyOverrides(&File{Sources: []Source{
		{ID: "tx-hhsc-facilities", DefaultEnabled: &tr},
	}}); err != nil {
		t.Fatal(err)
	}
	if !f.ByID()["tx-hhsc-facilities"].Enabled() {
		t.Error("override should enable TX")
	}
	if f.ByID()["tx-hhsc-facilities"].Attribution.Credit == "" {
		t.Error("override must not drop canonical credit")
	}

	// Override may never weaken attribution: a canonical required attribution is
	// sticky, so a weakening override is a no-op rather than an error.
	if err := f.ApplyOverrides(&File{Sources: []Source{
		{ID: "tx-hhsc-facilities", Attribution: Attribution{Required: false}},
	}}); err != nil {
		t.Fatal(err)
	}
	tx := f.ByID()["tx-hhsc-facilities"]
	if !tx.Attribution.Required {
		t.Error("canonical required attribution must be sticky (never weakened)")
	}
	if tx.Attribution.Credit == "" {
		t.Error("canonical credit must survive an override")
	}

	// Override may add a brand-new source.
	if err := f.ApplyOverrides(&File{Sources: []Source{
		{ID: "consumer-private-state", LicenseStatus: StatusLicensed, Tier: 1},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.ByID()["consumer-private-state"]; !ok {
		t.Error("override should add new source")
	}
}

func TestEnableAllInTier(t *testing.T) {
	f := &File{Sources: []Source{
		{ID: "a", Tier: 2, LicenseStatus: StatusPublicRecordUnconfirmed},
		{ID: "b", Tier: 2, LicenseStatus: StatusPublicRecordUnconfirmed},
		{ID: "c", Tier: 3, LicenseStatus: StatusExcluded},
	}}
	f.EnableAllInTier(2)
	if !f.ByID()["a"].Enabled() || !f.ByID()["b"].Enabled() {
		t.Error("tier 2 should be enabled after bulk toggle")
	}
	if f.ByID()["c"].Enabled() {
		t.Error("tier 3 must not be touched by tier-2 toggle")
	}
}
