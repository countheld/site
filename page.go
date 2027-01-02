package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/countheld/registry"
)

//go:embed templates static
var files embed.FS

// vaultPage is one vault: what the registry says about it and what the checker found.
type vaultPage struct {
	Vault  registry.Vault
	Report *Report // nil when the vault could not be read
	Days   []Day   // every day it was read, oldest first
}

// shownDays is how many days a vault's page lists. The file of all days has the rest.
const shownDays = 30

// Recent is the latest days, newest first. One day alone shows no change, so it gives none.
func (v vaultPage) Recent() []Day {
	if len(v.Days) < 2 {
		return nil
	}
	days := slices.Clone(v.Days[max(0, len(v.Days)-shownDays):])
	slices.Reverse(days)
	return days
}

// Piece is one stretch of a vault's tape.
type Piece struct {
	Name, Class string
	Amount      Amount
	Width       float64
}

// Tape is where the seen money is, in the order it is drawn.
func (v vaultPage) Tape() []Piece {
	r := v.Report
	left := r.Seen() // a linked wallet can hold more than the claim, and the tape must not run off the page
	pieces := []Piece{
		{Name: "In the vault's own contract", Class: "own", Amount: r.InContract},
		{Name: "In wallets the contract names", Class: "wallet", Amount: r.InWallets},
		{Name: "In other contracts, by their own books", Class: "other", Amount: r.InOthers},
	}
	for i, piece := range pieces {
		pieces[i].Width = min(share(piece.Amount.value, r.Claimed.value), left)
		left -= pieces[i].Width
	}
	return pieces
}

// join puts the registry and the checker's results together, in order of name. Every vault gets the same treatment, so
// the order says nothing about them.
func join(vaults []registry.Vault, results map[string]Result) ([]vaultPage, error) {
	var pages []vaultPage
	for _, v := range vaults {
		result, ok := results[v.ID]
		if !ok {
			return nil, fmt.Errorf("the checker's file says nothing about %s", v.ID)
		}
		pages = append(pages, vaultPage{Vault: v, Report: result.Report})
	}
	slices.SortFunc(pages, func(a, b vaultPage) int {
		return strings.Compare(strings.ToLower(a.Vault.Name), strings.ToLower(b.Vault.Name))
	})
	return pages, nil
}

// lastRead is when the newest of the reports was made.
func lastRead(pages []vaultPage) time.Time {
	var last time.Time
	for _, page := range pages {
		if page.Report != nil && page.Report.Time.After(last) {
			last = page.Report.Time
		}
	}
	return last
}

// priceSource is where the price contract the checker asks can be looked at.
const priceSource = "https://stellar.expert/explorer/public/contract/CBMGLKUQZVSAIL5CPDDAWSUY7MAKXISHMOZEVLMBUWBMFGHRJSR4WYRF"

var helpers = template.FuncMap{
	"priceSource": func() string { return priceSource },
	// percent writes the share that is seen, of a report or of a day in the history.
	"percent": func(r interface{ Seen() float64 }) string { return strconv.FormatFloat(r.Seen(), 'f', -1, 64) + "%" },
	"date":    func(t time.Time) string { return t.UTC().Format("2 January 2006, 15:04 UTC") },
	"day":     func(t time.Time) string { return t.UTC().Format("2 January 2006") },
	// written is a day from the list, such as 2026-12-31, as the page writes days.
	"written": func(date string) (string, error) {
		day, err := time.Parse(time.DateOnly, date)
		return day.Format("2 January 2006"), err
	},
	"short": func(address string) string { return address[:6] + "..." + address[len(address)-6:] },
	// explorer is a page where anyone can look an address up.
	"explorer": func(address string) string {
		if strings.HasPrefix(address, "G") {
			return "https://stellar.expert/explorer/public/account/" + address
		}
		return "https://stellar.expert/explorer/public/contract/" + address
	},
}

// build writes the whole site into dir.
func build(dir string, pages []vaultPage, history History) error {
	if err := write(dir, "index.html", "index.html", map[string]any{"Root": "", "Vaults": pages, "Read": lastRead(pages)}); err != nil {
		return err
	}
	if err := write(dir, "guide/index.html", "guide.html", map[string]any{"Root": "../", "Read": lastRead(pages)}); err != nil {
		return err
	}
	// A vault's shares are a token at the vault's own address.
	listed := map[string]*registry.Vault{}
	for _, page := range pages {
		listed[page.Vault.Contract] = &page.Vault
	}
	for _, page := range pages {
		page.Days = history[page.Vault.ID]
		data := map[string]any{"Root": "../../", "Page": page, "Listed": listed, "Read": lastRead(pages)}
		if err := write(dir, "vault/"+page.Vault.ID+"/index.html", "vault.html", data); err != nil {
			return err
		}
	}
	static, err := fs.Sub(files, "static")
	if err != nil {
		return err
	}
	return fs.WalkDir(static, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(static, name)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), content, 0o644)
	})
}

func write(dir, name, page string, data any) error {
	t, err := template.New("frame.html").Funcs(helpers).ParseFS(files, "templates/frame.html", "templates/"+page)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := t.Execute(out, data); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
