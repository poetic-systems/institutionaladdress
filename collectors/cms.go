package collectors

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// cmsCollector fetches CMS Care Compare / Provider of Services facility registries
// and emits nursing_home, hospital, hospice, and long_term_hospital institutions.
// Source: the data.cms.gov provider-data catalog (federal public domain,
// 17 U.S.C. §105), written from CMS's public DKAN metastore + CSV distributions.
//
// Each dataset is resolved at runtime: the stable provider-data dataset id gives a
// metastore item whose current distribution downloadURL is fetched, so monthly
// releases are picked up automatically without code changes.
const cmsMetastoreBase = "https://data.cms.gov/provider-data/api/1/metastore/schemas/dataset/items/"

func init() { Register(cmsCollector{}) }

type cmsCollector struct{}

// ID returns the sources.yaml id this collector implements.
func (cmsCollector) ID() string { return "cms-care-compare-pos" }

// cmsDataset describes one CMS CSV distribution and how to read its columns.
type cmsDataset struct {
	metastoreID string   // provider-data dataset id (stable across releases)
	types       []string // our type codes emitted for every row
	nameCol     string   // CSV column: facility name
	addrCol     string   // CSV column: street address
	cityCol     string   // CSV column: city
	stateCol    string   // CSV column: state
	zipCol      string   // CSV column: ZIP
}

// cmsDatasets are the Care Compare / POS registries in scope. Each row is one
// federal dataset; the column mapping is per-dataset because CMS headers differ
// across registries. Dataset ids are stable across monthly releases (the current
// CSV is resolved at runtime via the metastore).
var cmsDatasets = []cmsDataset{
	{ // Nursing Homes — Provider Information
		metastoreID: "4pq5-n9py",
		types:       []string{"nursing_home"},
		nameCol:     "Provider Name",
		addrCol:     "Provider Address",
		cityCol:     "City/Town",
		stateCol:    "State",
		zipCol:      "ZIP Code",
	},
	{ // Hospital General Information (Hospital Compare)
		metastoreID: "xubh-q36u",
		types:       []string{"hospital"},
		nameCol:     "Facility Name",
		addrCol:     "Address",
		cityCol:     "City/Town",
		stateCol:    "State",
		zipCol:      "ZIP Code",
	},
	{ // Hospice — General Information
		metastoreID: "yc9t-dgbk",
		types:       []string{"hospice"},
		nameCol:     "Facility Name",
		addrCol:     "Address Line 1",
		cityCol:     "City/Town",
		stateCol:    "State",
		zipCol:      "ZIP Code",
	},
	{ // Long-Term Care Hospital — General Information
		metastoreID: "azum-44iv",
		types:       []string{"long_term_hospital"},
		nameCol:     "Provider Name",
		addrCol:     "Address Line 1",
		cityCol:     "City/Town",
		stateCol:    "State",
		zipCol:      "ZIP Code",
	},
}

type metastoreItem struct {
	Distribution []struct {
		DownloadURL string `json:"downloadURL"`
	} `json:"distribution"`
}

// Collect fetches each CMS dataset and emits its facilities.
func (cmsCollector) Collect(emit func(Institution) error) error {
	client := &http.Client{Timeout: 180 * time.Second}
	for _, ds := range cmsDatasets {
		if err := collectDataset(client, ds, emit); err != nil {
			return fmt.Errorf("cms %s: %w", ds.metastoreID, err)
		}
	}
	return nil
}

func collectDataset(client *http.Client, ds cmsDataset, emit func(Institution) error) error {
	// Resolve the current distribution downloadURL from the metastore item.
	resp, err := client.Get(cmsMetastoreBase + ds.metastoreID)
	if err != nil {
		return fmt.Errorf("metastore fetch: %w", err)
	}
	var item metastoreItem
	decodeErr := json.NewDecoder(resp.Body).Decode(&item)
	resp.Body.Close()
	if decodeErr != nil {
		return fmt.Errorf("metastore decode: %w", decodeErr)
	}
	if len(item.Distribution) == 0 || item.Distribution[0].DownloadURL == "" {
		return fmt.Errorf("no distribution downloadURL for dataset %s", ds.metastoreID)
	}

	cresp, err := client.Get(item.Distribution[0].DownloadURL)
	if err != nil {
		return fmt.Errorf("csv fetch: %w", err)
	}
	defer cresp.Body.Close()
	if cresp.StatusCode != http.StatusOK {
		return fmt.Errorf("csv status %d", cresp.StatusCode)
	}

	r := csv.NewReader(cresp.Body)
	r.FieldsPerRecord = -1 // tolerate variable column counts
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("csv header: %w", err)
	}
	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[strings.TrimSpace(h)] = i
	}
	for _, col := range []string{ds.nameCol, ds.addrCol, ds.cityCol, ds.stateCol, ds.zipCol} {
		if _, ok := idx[col]; !ok {
			return fmt.Errorf("csv missing expected column %q", col)
		}
	}

	get := func(rec []string, col string) string {
		if i := idx[col]; i >= 0 && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("csv read: %w", err)
		}
		addr := get(rec, ds.addrCol)
		zip := get(rec, ds.zipCol)
		if len(zip) > 5 {
			zip = zip[:5]
		}
		if addr == "" || zip == "" {
			continue
		}
		if err := emit(Institution{
			Name:  get(rec, ds.nameCol),
			Line:  addr,
			City:  get(rec, ds.cityCol),
			State: strings.ToUpper(get(rec, ds.stateCol)),
			Zip:   zip,
			Types: ds.types,
		}); err != nil {
			return err
		}
	}
	return nil
}
