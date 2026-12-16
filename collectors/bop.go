package collectors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// bopCollector fetches Federal Bureau of Prisons facility locations and emits
// federal_correctional institutions. Source: bop.gov public locations API (federal
// public domain, 17 U.S.C. §105). Clean-room: written from BOP's public JSON
// response shape.
const bopLocationsURL = "https://www.bop.gov/PublicInfo/execute/locations?output=json&todo=query"

func init() { Register(bopCollector{}) }

type bopCollector struct{}

// ID returns the sources.yaml id this collector implements.
func (bopCollector) ID() string { return "bop-locations" }

type bopLocation struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	NameTitle    string `json:"nameTitle"`
	NameDisplay  string `json:"nameDisplay"`
	Type         string `json:"type"`
	Address      string `json:"address"`
	City         string `json:"city"`
	State        string `json:"state"`
	ZipCode      string `json:"zipCode"`
	LocationType string `json:"locationtype"`
}

type bopResponse struct {
	Locations []bopLocation `json:"Locations"`
}

// Collect fetches BOP locations and emits each detention facility. Only
// locationtype "inst" entries are actual correctional/detention institutions;
// RRM (reentry) offices, regional offices, the central office, and training
// centers are excluded — they are administrative, not shared residential
// addresses. Records without a usable street address or ZIP are skipped.
func (bopCollector) Collect(emit func(Institution) error) error {
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Get(bopLocationsURL)
	if err != nil {
		return fmt.Errorf("bop: fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bop: unexpected status %d", resp.StatusCode)
	}
	var br bopResponse
	if err := json.NewDecoder(resp.Body).Decode(&br); err != nil {
		return fmt.Errorf("bop: decode: %w", err)
	}
	for _, l := range br.Locations {
		if l.LocationType != "inst" {
			continue
		}
		addr := strings.TrimSpace(l.Address)
		zip := strings.TrimSpace(l.ZipCode)
		if addr == "" || zip == "" {
			continue
		}
		name := l.NameTitle
		if name == "" {
			name = l.NameDisplay
		}
		if err := emit(Institution{
			Name:  name,
			Line:  addr,
			City:  strings.TrimSpace(l.City),
			State: strings.ToUpper(strings.TrimSpace(l.State)),
			Zip:   zip,
			Types: []string{"federal_correctional"},
		}); err != nil {
			return err
		}
	}
	return nil
}
