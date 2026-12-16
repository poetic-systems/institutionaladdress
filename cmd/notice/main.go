// Command notice generates NOTICE from the NDJSON that was actually built
// (docs/SPEC.md §9.1 — generated, never hand-maintained). It resolves each
// record's institution-source provenance against sources.yaml and lists only the
// sources that contributed, so NOTICE never overclaims what is in
// institutions.bin. Re-run it whenever the built NDJSON or sources.yaml changes.
//
//	go run ./cmd/notice -in institutions.ndjson -sources sources.yaml -out NOTICE
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/poetic-systems/institutionaladdress/internal/notice"
	"github.com/poetic-systems/institutionaladdress/internal/sources"
)

func main() {
	in := flag.String("in", "institutions.ndjson", "the NDJSON that was built")
	sourcesPath := flag.String("sources", "sources.yaml", "canonical sources registry")
	out := flag.String("out", "NOTICE", "output NOTICE file")
	flag.Parse()

	f, err := sources.Load(*sourcesPath)
	if err != nil {
		log.Fatalf("notice: %v", err)
	}
	r, err := os.Open(*in)
	if err != nil {
		log.Fatalf("notice: %v", err)
	}
	defer r.Close()

	text, err := notice.Generate(r, f)
	if err != nil {
		log.Fatalf("notice: %v", err)
	}
	if err := os.WriteFile(*out, []byte(text), 0o644); err != nil {
		log.Fatalf("notice: %v", err)
	}
	fmt.Printf("notice: wrote %s\n", *out)
}
