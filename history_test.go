package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/countheld/registry"
)

// readOn is a page for vault "a" as read on a day of December 2026, with that much not shown of 100.
func readOn(t *testing.T, day, notShown string) vaultPage {
	raw := strings.Replace(file("100", "0", "0", "0", notShown), "2026-12-26", "2026-12-"+day, 1)
	return vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, raw)}
}

func saved(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestHistoryKeepsOneReadingADay(t *testing.T) {
	history := History{}
	history.add([]vaultPage{readOn(t, "27", "50")})
	history.add([]vaultPage{readOn(t, "28", "40")})
	history.add([]vaultPage{readOn(t, "28", "30.0000001")}) // later the same day
	// A vault that could not be read gets no day, and does not stop the ones after it.
	history.add([]vaultPage{{Vault: registry.Vault{ID: "b"}}, readOn(t, "26", "60")})

	raw, err := json.Marshal(history)
	if err != nil {
		t.Fatal(err)
	}
	back, err := readHistory(saved(t, string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, day := range back["a"] {
		notShown, _ := day.NotShown.MarshalText()
		got = append(got, day.Date+" "+string(notShown)+" "+strconv.FormatFloat(day.Seen(), 'f', -1, 64))
	}
	want := "2026-12-26 60 40, 2026-12-27 50 50, 2026-12-28 30.0000001 69.9"
	if strings.Join(got, ", ") != want {
		t.Errorf("got %s, want %s", strings.Join(got, ", "), want)
	}
}

func TestHistoryWithGapsIsRefused(t *testing.T) {
	day := func(date, claimed, notShown string) string {
		return `{"date":"` + date + `","claimed":"` + claimed + `","not_shown":"` + notShown + `"}`
	}
	for name, content := range map[string]string{
		"not JSON":        "<html>not found</html>",
		"empty":           "",
		"not a day":       `{"a":[` + day("yesterday", "1", "0") + `]}`,
		"the same twice":  `{"a":[` + day("2026-12-27", "1", "0") + "," + day("2026-12-27", "1", "0") + `]}`,
		"out of order":    `{"a":[` + day("2026-12-28", "1", "0") + "," + day("2026-12-27", "1", "0") + `]}`,
		"an amount left":  `{"a":[{"date":"2026-12-27","claimed":"1"}]}`,
		"below zero":      `{"a":[` + day("2026-12-27", "1", "-1") + `]}`,
		"not a number":    `{"a":[` + day("2026-12-27", "lots", "0") + `]}`,
		"wrong container": `[]`,
	} {
		if _, err := readHistory(saved(t, content)); err == nil {
			t.Errorf("%s: was taken", name)
		}
	}
	if _, err := readHistory(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("a file that is not there was taken")
	}
	if history, err := readHistory(""); err != nil || len(history) != 0 {
		t.Errorf("with no file: %v, %v", history, err)
	}
}

func TestThePageListsTheDays(t *testing.T) {
	page := readOn(t, "28", "25")
	history := History{}
	show := func(pages []vaultPage) string {
		t.Helper()
		dir := t.TempDir()
		if err := build(dir, pages, history); err != nil {
			t.Fatal(err)
		}
		return contents(t, dir, "vault/a/index.html")
	}

	history.add([]vaultPage{page})
	if strings.Contains(show([]vaultPage{page}), "Day by day") {
		t.Error("one day is listed as a history")
	}

	history.add([]vaultPage{readOn(t, "27", "40")})
	got := show([]vaultPage{page})
	newer, older := strings.Index(got, "28 Dec 2026</th><td>100.00</td><td>75%"), strings.Index(got, "27 Dec 2026</th><td>100.00</td><td>60%")
	if newer < 0 || older < newer {
		t.Error("the days are not listed, newest first")
	}

	// A vault that could not be read today still has its earlier days.
	page.Report = nil
	if !strings.Contains(show([]vaultPage{page}), "Day by day") {
		t.Error("the days are gone when the vault cannot be read")
	}

	for day := 1; day <= 40; day++ {
		old := history["a"][0]
		old.Date = "2026-10-" + strconv.Itoa(100 + day)[1:]
		history["a"] = append([]Day{old}, history["a"]...)
	}
	days := vaultPage{Days: history["a"]}.Recent()
	if len(days) != shownDays || days[0].Date != "2026-12-28" {
		t.Errorf("listed %d days starting %s", len(days), days[0].Date)
	}
}

func TestEachRunAddsToTheHistory(t *testing.T) {
	vaults, err := registry.All()
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(t.TempDir(), "latest.json")
	if err := os.WriteFile(data, []byte(fileFor(vaults)), 0o644); err != nil {
		t.Fatal(err)
	}
	previous := saved(t, `{"`+vaults[0].ID+`":[{"date":"2026-12-25","claimed":"5","not_shown":"5"}]}`)
	out := t.TempDir()
	if err := run(data, previous, "", out); err != nil {
		t.Fatal(err)
	}
	history, err := readHistory(filepath.Join(out, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != len(vaults) || len(history[vaults[0].ID]) != 2 {
		t.Errorf("history: %d vaults, %d days for the first", len(history), len(history[vaults[0].ID]))
	}

	bad := t.TempDir()
	if err := run(data, saved(t, "nonsense"), "", bad); err == nil {
		t.Error("a bad history did not stop the run")
	}
	if _, err := os.Stat(filepath.Join(bad, "history.json")); err == nil {
		t.Error("a bad history was replaced")
	}
}
