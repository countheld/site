// Command site turns the checker's results into web pages.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/countheld/registry"
)

func main() {
	data := flag.String("data", "latest.json", "file made by the checker with -json")
	out := flag.String("out", "public", "folder to write the site to")
	flag.Parse()
	if err := run(*data, *out); err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

func run(data, out string) error {
	raw, err := os.ReadFile(data)
	if err != nil {
		return err
	}
	results, err := readResults(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	vaults, err := registry.All()
	if err != nil {
		return err
	}
	pages, err := join(vaults, results)
	if err != nil {
		return err
	}
	if err := build(out, pages); err != nil {
		return err
	}
	// The same numbers for other programs, exactly as the checker wrote them.
	return os.WriteFile(filepath.Join(out, "data.json"), raw, 0o644)
}
