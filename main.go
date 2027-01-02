// Command site turns the checker's results into web pages.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/countheld/registry"
)

func main() {
	data := flag.String("data", "latest.json", "file made by the checker with -json")
	previous := flag.String("history", "", "history.json as published last time, if there is one")
	before := flag.String("before", "", "data.json as published last time, to tell whether who can change a vault is the same")
	out := flag.String("out", "public", "folder to write the site to")
	check := flag.Bool("check", false, "write no site; fail if a vault needs someone to look at it")
	flag.Parse()
	job := func() error { return run(*data, *previous, *before, *out) }
	if *check {
		job = func() error { return needsLooking(*data, *before) }
	}
	if err := job(); err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

func run(data, previous, before, out string) error {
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
	history, err := readHistory(previous)
	if err != nil {
		return err
	}
	history.add(pages)
	if err := build(out, pages, history); err != nil {
		return err
	}
	days, err := json.Marshal(history)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "history.json"), days, 0o644); err != nil {
		return err
	}
	// The same numbers for other programs, as the checker wrote them, with who could last change a vault not read now.
	if before != "" {
		old, err := os.ReadFile(before)
		if err != nil {
			return err
		}
		if raw, err = keepControl(raw, old); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(out, "data.json"), raw, 0o644)
}
