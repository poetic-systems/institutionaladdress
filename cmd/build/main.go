// Command build is Function 2: it reads NDJSON Organization resources and writes
// institutions.bin. It is license-blind — it hashes whatever it is given and does
// no source filtering (docs/SPEC.md §2.2). All licensing gating lives in Function 1.
//
//	go run ./cmd/build -in institutions.ndjson -out data/institutions.bin [-mode ours|bwell]
//
// Input may be plain NDJSON or gzip-compressed (.gz); the format is sniffed.
package main

import (
	"bufio"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/poetic-systems/institutionaladdress"
	"github.com/poetic-systems/institutionaladdress/internal/fhir"
)

func main() {
	in := flag.String("in", "", "input NDJSON (plain or gzip)")
	out := flag.String("out", "data/institutions.bin", "output table")
	mode := flag.String("mode", string(fhir.ModeOurs), "NDJSON dialect: ours | bwell")
	flag.Parse()

	if *in == "" {
		log.Fatal("build: -in is required")
	}

	r, err := openInput(*in)
	if err != nil {
		log.Fatalf("build: %v", err)
	}

	b := institutionaladdress.NewBuilder()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)

	rows, skipped := 0, 0
	m := fhir.Mode(*mode)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		rows++
		rec, err := fhir.Parse(line, m)
		if err != nil {
			log.Fatalf("build: line %d: %v", rows, err)
		}
		if !b.Add(rec.Line, rec.City, rec.State, rec.Zip, rec.Types) {
			skipped++ // no type bits or un-normalizable address (§6.1)
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatalf("build: %v", err)
	}

	data := b.Bytes()
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		log.Fatalf("build: %v", err)
	}
	fmt.Printf("mode=%s rows=%d skipped=%d keys=%d bytes=%d\n", m, rows, skipped, b.Len(), len(data))
}

// openInput opens path and returns a reader positioned at the start of the
// content, wrapping it in a gzip reader when the content is gzip (sniffed by
// magic bytes), so callers need not care about compression. The sniffing reader
// is preserved (not discarded) so no leading bytes are lost.
func openInput(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReader(f)
	magic, _ := br.Peek(2)
	if len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("gzip: %w", err)
		}
		return &gzipReadCloser{zr: zr, f: f}, nil
	}
	return &plainReadCloser{br: br, f: f}, nil
}

type gzipReadCloser struct {
	zr *gzip.Reader
	f  *os.File
}

func (g *gzipReadCloser) Read(p []byte) (int, error) { return g.zr.Read(p) }
func (g *gzipReadCloser) Close() error               { return g.f.Close() }

type plainReadCloser struct {
	br *bufio.Reader
	f  *os.File
}

func (p *plainReadCloser) Read(b []byte) (int, error) { return p.br.Read(b) }
func (p *plainReadCloser) Close() error               { return p.f.Close() }
