package main

import (
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/countheld/registry"
)

func amount(t *testing.T, s string) Amount {
	t.Helper()
	var a Amount
	if err := a.UnmarshalText([]byte(s)); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAmounts(t *testing.T) {
	for _, tt := range []struct{ in, full, brief string }{
		{"0", "0.00", "0"},
		{"0.0000001", "0.00", "under 1"},
		{"999.999", "999.99", "999"}, // never rounded up
		{"151546.3138456", "151,546.31", "151,546"},
		{"999999.99", "999,999.99", "999,999"},
		{"1000000", "1,000,000.00", "1 million"},
		{"37208278.589555", "37,208,278.58", "37.2 million"},
		{"93884806.5", "93,884,806.50", "93.88 million"},
		{"1999999999", "1,999,999,999.00", "1.99 billion"},
		{"123456789012345678.99", "123,456,789,012,345,678.99", "123,456,789.01 billion"},
	} {
		a := amount(t, tt.in)
		if a.Full() != tt.full {
			t.Errorf("%s: full is %q, want %q", tt.in, a.Full(), tt.full)
		}
		if brief := a.Brief(); brief != tt.brief {
			t.Errorf("%s: brief is %q, want %q", tt.in, brief, tt.brief)
		}
	}
	for _, bad := range []string{"", "abc", "1/2", "1e9", "1,000"} {
		if err := new(Amount).UnmarshalText([]byte(bad)); err == nil {
			t.Errorf("%q was taken for an amount", bad)
		}
	}
}

// file is a checker's file with one vault in it.
func file(claimed, contract, wallets, others, notShown string) string {
	return `[{"id":"a","report":{"ledger":5,"code":"c0de","time":"2026-12-26T14:00:00Z","asset":{"symbol":"USDC","contract":"CCONTRACTOFTHETOKEN","stellar_asset":"USDC:GISSUEROFTHETOKEN"},"claimed":"` + claimed +
		`","in_contract":"` + contract + `","in_wallets":"` + wallets + `","in_others":"` + others + `","borrowed":"0","not_shown":"` + notShown +
		`","wallets":[],"places":[],"also_seen":[],"also_owed":[]}}]`
}

func one(t *testing.T, raw string) *Report {
	t.Helper()
	results, err := readResults(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return results["a"].Report
}

func TestSeen(t *testing.T) {
	for name, tt := range map[string]struct {
		raw  string
		want float64
	}{
		"half":                        {file("100", "50", "0", "0", "50"), 50},
		"all":                         {file("100", "100", "0", "0", "0"), 100},
		"nearly all is not all":       {file("1000000", "999999", "0", "0", "1"), 99.9},
		"nothing":                     {file("100", "0", "0", "0", "100"), 0},
		"nothing claimed":             {file("0", "0", "0", "0", "0"), 0},
		"a wallet with more than all": {file("100", "0", "900", "0", "0"), 100},
	} {
		if got := one(t, tt.raw).Seen(); got != tt.want {
			t.Errorf("%s: got %v, want %v", name, got, tt.want)
		}
	}
}

func TestTapeNeverRunsOffThePage(t *testing.T) {
	for _, raw := range []string{file("100", "20", "30", "10", "40"), file("100", "20", "900", "50", "0"), file("0", "0", "5", "0", "0")} {
		page := vaultPage{Report: one(t, raw)}
		total := 0.0
		for _, piece := range page.Tape() {
			if piece.Width < 0 {
				t.Errorf("%s is %v wide", piece.Name, piece.Width)
			}
			total += piece.Width
		}
		if total > page.Report.Seen()+0.001 {
			t.Errorf("the pieces add up to %v, and only %v can be seen", total, page.Report.Seen())
		}
	}
}

func TestBadFilesAreRefused(t *testing.T) {
	good := file("100", "50", "0", "0", "50")
	if one(t, good) == nil {
		t.Fatal("the good file was refused")
	}
	for name, raw := range map[string]string{
		"not JSON":               "oops",
		"cut off":                good[:len(good)-5],
		"empty list":             "[]",
		"nothing could be read":  `[{"id":"a","error":"busy"}]`,
		"no report, no error":    `[{"id":"a"}]`,
		"report and error":       strings.Replace(good, `{"id":"a",`, `{"id":"a","error":"x",`, 1),
		"missing amount":         strings.Replace(good, `"not_shown":"50",`, "", 1),
		"no word on borrowing":   strings.Replace(good, `"borrowed":"0",`, "", 1),
		"borrowed, no amount":    strings.Replace(good, `"also_owed":[]`, `"also_owed":[{"token":{"symbol":"X"}}]`, 1),
		"below zero":             strings.Replace(good, `"not_shown":"50"`, `"not_shown":"-50"`, 1),
		"missing time":           strings.Replace(good, `"time":"2026-12-26T14:00:00Z",`, "", 1),
		"missing ledger":         strings.Replace(good, `"ledger":5,`, "", 1),
		"only a token's symbol":  strings.Replace(good, `"contract":"CCONTRACTOFTHETOKEN",`, "", 1),
		"other token, no amount": strings.Replace(good, `"also_seen":[]`, `"also_seen":[{"token":{"symbol":"X"}}]`, 1),
		"loans, no amount":       strings.Replace(good, `"also_seen":[]`, `"also_seen":[],"loans":{"pools_owing":1}`, 1),
		"operator's, no amount":  withByHand(good, `{}`),
		"operator's, below zero": withByHand(good, `{"amount":"-1"}`),
		"setting, no change":     withByHand(good, `{"amount":"1","last_set":{"at":"2026-12-28T16:33:28Z"}}`),
		"setting, no date":       withByHand(good, `{"amount":"1","last_set":{"change":"1"}}`),
		"two dates":              withByHand(good, `{"amount":"1","last_set":{"at":"2026-12-28T16:33:28Z","change":"1"},"not_set_since":"2026-12-22T00:00:00Z"}`),
		"an empty date":          withByHand(good, `{"amount":"1","not_set_since":"0001-01-01T00:00:00Z"}`),
	} {
		if _, err := readResults(strings.NewReader(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestJoin(t *testing.T) {
	results := map[string]Result{"a": {ID: "a", Error: "x"}, "b": {ID: "b", Error: "x"}}
	pages, err := join([]registry.Vault{{ID: "a", Name: "zebra"}, {ID: "b", Name: "Apple"}}, results)
	if err != nil || pages[0].Vault.Name != "Apple" {
		t.Errorf("got %v, %v", pages, err)
	}
	if _, err := join([]registry.Vault{{ID: "c"}}, results); err == nil {
		t.Error("a vault the checker's file does not have was accepted")
	}
}

func contents(t *testing.T, path ...string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestPages(t *testing.T) {
	raw := strings.Replace(file("37000000", "1000000", "2000000", "0", "34000000"), `"wallets":[],"places":[],"also_seen":[]`,
		`"wallets":["GDJ7WZYSJOD635OOC2VXJUGCZBQAGSGFYG4Q6FL3A62JVPBE2NVISXAJ"],"places":[],
		"also_seen":[{"token":{"symbol":"<b>ABC</b>"},"amount":"5"}],
		"loans":{"pools_owing":3,"owed":"7","pools_past_end":2,"past_end_owed":"6","repaid":"1"}`, 1)
	contract := "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"
	pages := []vaultPage{
		{Vault: registry.Vault{ID: "a", Name: "Vault A", Manager: "Maker", Contract: contract, Total: "It adds things up.",
			Evidence: []registry.Evidence{{Shows: "Proof", Link: "https://example.com/proof"}}}, Report: one(t, raw)},
		{Vault: registry.Vault{ID: "b", Name: "Vault B", Contract: contract}},
	}
	dir := t.TempDir()
	if err := build(dir, pages, nil); err != nil {
		t.Fatal(err)
	}
	for page, wants := range map[string][]string{
		"index.html": {"Vault A", "37 million USDC", "At least 8.1%", "lent out", "Vault B", "Could not be read this time", "26 December 2026, 14:00 UTC"},
		"vault/a/index.html": {"At least 8.1%", "34,000,000.00", "Not shown, at most", "&lt;b&gt;ABC", "by 3 pools", "in 2 pools",
			"It adds things up.", "https://example.com/proof", "public/account/GDJ7WZ", "issued on Stellar by GISSUE...ETOKEN", "public/contract/CCONTRACTOFTHETOKEN", "public/contract/CCL3WI", "does not mean the money is gone"},
		"vault/b/index.html": {"could not be read this time", "says nothing about the vault"},
	} {
		got := contents(t, dir, page)
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%s does not have %q", page, want)
			}
		}
		if strings.Contains(got, "ZgotmplZ") {
			t.Errorf("%s has a value that was blocked", page)
		}
	}
	if strings.Contains(contents(t, dir, "vault/b/index.html"), "0.00") {
		t.Error("a vault that could not be read shows a zero")
	}
	contents(t, dir, "style.css")
	contents(t, dir, "icon.svg")
}

func TestPagesShowWhatWasBorrowed(t *testing.T) {
	owed := `"also_owed":[{"token":{"symbol":"XYZ"},"amount":"9"}]`
	seen := `"also_seen":[{"token":{"symbol":"ABC"},"amount":"5"}]`
	plain := file("100", "50", "0", "0", "70")
	for name, tt := range map[string]struct {
		raw            string
		index, onVault []string
	}{
		"the vault's own asset": {strings.Replace(plain, `"borrowed":"0"`, `"borrowed":"20"`, 1),
			[]string{"<b>30%</b>"}, []string{"Borrowed by those wallets, taken off</th><td>20.00", "Not shown</th><td>70.00"}},
		"another token": {strings.Replace(plain, `"also_owed":[]`, owed, 1),
			[]string{"At most 30%", "have borrowed other tokens"}, []string{"Not shown, at least", "XYZ", "9.00"}},
		"borrowed and seen": {strings.Replace(strings.Replace(plain, `"also_owed":[]`, owed, 1), `"also_seen":[]`, seen, 1),
			[]string{"<b>30%</b>"}, []string{"Not shown</th>", "XYZ", "ABC"}},
	} {
		dir := t.TempDir()
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, tt.raw)}
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		for path, wants := range map[string][]string{"index.html": tt.index, "vault/a/index.html": tt.onVault} {
			got := contents(t, dir, path)
			for _, want := range wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s: %s does not have %q", name, path, want)
				}
			}
		}
	}
}

func withByHand(raw, byHand string) string {
	return strings.Replace(raw, `"also_owed":[]`, `"also_owed":[],"by_hand":`+byHand, 1)
}

func TestPagesShowWhatTheOperatorCanSet(t *testing.T) {
	good := file("100", "50", "0", "0", "50")
	set := func(change string) string {
		return `{"amount":"40","last_set":{"at":"2026-12-28T16:33:28Z","change":"` + change + `"}}`
	}
	const sentence = "the vault's operator can set is <b>40.00 USDC</b>. "
	for name, tt := range map[string]struct{ byHand, want string }{
		"raised":  {set("2.5"), sentence + "The operator last set it on 28 December 2026, up by 2.50."},
		"lowered": {set("-2.5"), sentence + "The operator last set it on 28 December 2026, down by 2.50."},
		"kept":    {set("0"), sentence + "The operator last set it on 28 December 2026, to the same number."},
		"not set": {`{"amount":"40","not_set_since":"2026-12-22T12:13:28Z"}`, sentence + "The operator has not set it since 22 December 2026."},
		"unknown": {`{"amount":"40"}`, sentence + "We cannot say when it was last set"},
		"no one":  {"null", ""},
	} {
		dir := t.TempDir()
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, withByHand(good, tt.byHand))}
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		got := contents(t, dir, "vault/a/index.html")
		if tt.want == "" && strings.Contains(got, "operator can set") {
			t.Errorf("%s: the page speaks of an operator's number", name)
		}
		if !strings.Contains(got, tt.want) {
			t.Errorf("%s: the page does not have %q", name, tt.want)
		}
	}
}

func TestWhichTokenItIs(t *testing.T) {
	for want, asset := range map[string]string{
		"Stellar&#39;s own coin":               "native",
		"issued on Stellar by GISSUE...ETOKEN": "USDC:GISSUEROFTHETOKEN",
		"a token with its own code":            "",
	} {
		if got := template.HTMLEscapeString(Token{StellarAsset: asset}.Is()); got != want {
			t.Errorf("%q: got %q, want %q", asset, got, want)
		}
	}
}

func TestPagesAtTheEnds(t *testing.T) {
	seen := `"also_seen":[{"token":{"symbol":"ABC"},"amount":"5"}]`
	for name, tt := range map[string]struct {
		raw       string
		want, not []string
	}{
		"holds nothing": {file("0", "0", "0", "0", "0"), []string{"Says it has <b>0 USDC"}, []string{"can be seen</p>", "can be seen</b>", "0%</b>"}},
		"all is seen":   {strings.Replace(file("100", "100", "0", "0", "0"), `"also_seen":[]`, seen, 1), []string{"<b>100%</b>"}, []string{"At least"}},
	} {
		dir := t.TempDir()
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, tt.raw)}
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		index, vault := contents(t, dir, "index.html"), contents(t, dir, "vault/a/index.html")
		for _, want := range tt.want {
			if !strings.Contains(index, want) {
				t.Errorf("%s: the list does not have %q", name, want)
			}
		}
		for _, not := range tt.not {
			if strings.Contains(index, not) || strings.Contains(vault, not) {
				t.Errorf("%s: the pages have %q", name, not)
			}
		}
		if name == "holds nothing" && !strings.Contains(vault, "says it holds nothing") {
			t.Errorf("the vault's page does not say it holds nothing")
		}
	}
}

func TestPagesSayWhenTheCodeChanged(t *testing.T) {
	for _, changed := range []bool{false, true} {
		report := one(t, file("100", "50", "0", "0", "50"))
		report.CodeChanged = changed
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: report}
		dir := t.TempDir()
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"index.html", "vault/a/index.html"} {
			if got := contents(t, dir, name); strings.Contains(got, "code has changed") != changed {
				t.Errorf("%s: changed %v, and the page says otherwise", name, changed)
			}
		}
	}
	if _, err := readResults(strings.NewReader(strings.Replace(file("1", "1", "0", "0", "0"), `"code":"c0de",`, "", 1))); err == nil {
		t.Error("a report with no code was taken")
	}
}

func TestPagesSayWhoCanChangeAVault(t *testing.T) {
	powers := `"powers":[{"can":"stop_withdrawals","by":{"address":"` + anAccount + `","signatures":2,"keys":3},"approved":"0"},
		{"can":"send_out","note":"Nothing sends it.","source":"https://example.com/roles"},
		{"can":"change_fee","note":"No fee setting."},
		{"can":"replace_code","by":{"address":"` + anAccount + `","signatures":1,"keys":1,"through":"` + aContract + `"}}],
		"powers_cover":"This is about one contract.","withdrawals_stopped":true,`
	for name, tt := range map[string]struct {
		raw            string
		onList, onPage []string
	}{
		"read": {with(powers), []string{"Withdrawals are stopped"}, []string{"Withdrawals are stopped", "Stop withdrawals", "2 signatures, of 3 keys",
			"Approved to pay out now: 0.00 USDC", "Send the money out",
			"<td>Nobody<br><small>Going by what is published, not read from the chain</small></td>", "<td>Nobody</td>", "https://example.com/roles", "Replace the code",
			"public/account/" + anAccount, "through <a href", "public/contract/" + aContract, "This is about one contract.", "change everything else"}},
		"code not read": {file("100", "50", "0", "0", "50"), nil, []string{"powers we have not read"}},
	} {
		dir := t.TempDir()
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, tt.raw)}
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		for path, wants := range map[string][]string{"index.html": tt.onList, "vault/a/index.html": tt.onPage} {
			got := contents(t, dir, path)
			for _, want := range wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s: %s does not have %q", name, path, want)
				}
			}
		}
	}
}

// Money in a lending pool is counted as seen, so the page has to say that it is lent on and may not be there to take.
func TestPagesSayPoolMoneyIsLentOn(t *testing.T) {
	inPool := strings.Replace(file("100", "0", "0", "100", "0"), `"places":[]`, `"places":[{"contract":"`+aContract+`","amount":"100"}]`, 1)
	for raw, lent := range map[string]bool{inPool: true, file("100", "100", "0", "0", "0"): false} {
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, raw)}
		dir := t.TempDir()
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"index.html", "vault/a/index.html"} {
			got := contents(t, dir, name)
			if name == "index.html" {
				got, _, _ = strings.Cut(got, `id="how"`) // what is said about every vault is not about this one
			}
			if strings.Contains(got, "lent on to borrowers") != lent {
				t.Errorf("%s: money in a pool %v, and the page says otherwise", name, lent)
			}
		}
	}
}

// TestLinksInsideTheSite follows every link that stays on the site.
func TestLinksInsideTheSite(t *testing.T) {
	dir := t.TempDir()
	page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, file("1", "1", "0", "0", "0"))}
	if err := build(dir, []vaultPage{page}, nil); err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	for _, from := range []string{"index.html", "guide/index.html", "vault/a/index.html"} {
		for _, m := range link.FindAllStringSubmatch(contents(t, dir, from), -1) {
			to, _, _ := strings.Cut(m[1], "#")
			if strings.HasPrefix(to, "https://") || to == "data.json" || strings.HasSuffix(to, "/data.json") {
				continue
			}
			target := filepath.Join(dir, filepath.Dir(from), to)
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s links to %q, which is not there", from, m[1])
			}
		}
	}
}

// TestNothingComesFromOtherSites keeps visitors from being tracked.
func TestNothingComesFromOtherSites(t *testing.T) {
	for _, name := range []string{"templates/frame.html", "templates/index.html", "templates/vault.html", "templates/guide.html", "static/style.css"} {
		raw, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"<script", "@import", "url(", "src=", "<iframe"} {
			if strings.Contains(string(raw), bad) {
				t.Errorf("%s has %s", name, bad)
			}
		}
	}
}

func TestWordsThatAccuse(t *testing.T) {
	accusing := regexp.MustCompile(`(?i)\b(fraud|fake|scam|missing|stolen|suspicious|ponzi)\b`)
	for _, name := range []string{"templates/frame.html", "templates/index.html", "templates/vault.html", "templates/guide.html"} {
		raw, _ := files.ReadFile(name)
		if word := accusing.Find(raw); word != nil {
			t.Errorf("%s says %q", name, word)
		}
	}
}

// fileFor is a checker's file with every one of the vaults in it, each half seen.
func fileFor(vaults []registry.Vault) string {
	parts := []string{}
	for _, v := range vaults {
		one := strings.TrimSuffix(strings.TrimPrefix(file("100", "50", "0", "0", "50"), "["), "]")
		parts = append(parts, strings.Replace(one, `"id":"a"`, `"id":"`+v.ID+`"`, 1))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestRun(t *testing.T) {
	vaults, err := registry.All()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	data, out := filepath.Join(dir, "in.json"), filepath.Join(dir, "out")
	raw := fileFor(vaults)
	if err := os.WriteFile(data, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(data, "", "", out); err != nil {
		t.Fatal(err)
	}
	if contents(t, out, "data.json") != raw {
		t.Error("data.json is not what the checker wrote")
	}
	if err := run(filepath.Join(dir, "nope.json"), "", "", out); err == nil {
		t.Error("no error for a file that is not there")
	}
}

// A wallet can hold shares of a vault that is on the list itself. Their worth depends on that vault, so the page says
// which one they are of.
func TestSharesOfAListedVaultAreNamed(t *testing.T) {
	seen := `"also_seen":[{"token":{"symbol":"shA","contract":"CVAULTA"},"amount":"5"},{"token":{"symbol":"ABC","contract":"CANOTHER"},"amount":"6"}]`
	raw := strings.Replace(file("100", "0", "0", "0", "100"), `"also_seen":[]`, seen, 1)
	dir := t.TempDir()
	pages := []vaultPage{
		{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULTA"}},
		{Vault: registry.Vault{ID: "b", Name: "Vault B", Contract: "CVAULTB"}, Report: one(t, raw)},
	}
	if err := build(dir, pages, nil); err != nil {
		t.Fatal(err)
	}
	got := contents(t, dir, "vault/b/index.html")
	if want := `shares of <a href="../a/">Vault A</a>, a vault on this list`; !strings.Contains(got, want) {
		t.Errorf("the page does not say %q", want)
	}
	if strings.Count(got, "a vault on this list") != 1 {
		t.Error("a token that is no vault was called one")
	}
}

func TestPagesSayWhenTheContractIsArchived(t *testing.T) {
	for _, archived := range []bool{false, true} {
		report := one(t, file("100", "100", "0", "0", "0"))
		report.Archived = archived
		dir := t.TempDir()
		if err := build(dir, []vaultPage{{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULT"}, Report: report}}, nil); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"index.html", "vault/a/index.html"} {
			if got := contents(t, dir, name); strings.Contains(got, "archived") != archived {
				t.Errorf("%s with archived %v says otherwise", name, archived)
			}
		}
	}
}

// Any token can call itself anything, so a name alone does not say which token was seen.
func TestEveryOtherTokenLinksToItsContract(t *testing.T) {
	seen := `"also_seen":[{"token":{"symbol":"SAME","contract":"CFIRSTONE"},"amount":"5"},{"token":{"symbol":"SAME","contract":"CSECONDONE"},"amount":"6"}]`
	owed := `"also_owed":[{"token":{"symbol":"DEBT","contract":"CBORROWED"},"amount":"7"}]`
	raw := strings.Replace(file("100", "0", "0", "0", "100"), `"also_seen":[]`, seen, 1)
	raw = strings.Replace(raw, `"also_owed":[]`, owed, 1)
	dir := t.TempDir()
	if err := build(dir, []vaultPage{{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULT"}, Report: one(t, raw)}}, nil); err != nil {
		t.Fatal(err)
	}
	got := contents(t, dir, "vault/a/index.html")
	for _, contract := range []string{"CFIRSTONE", "CSECONDONE", "CBORROWED"} {
		if want := `href="https://stellar.expert/explorer/public/contract/` + contract + `"`; !strings.Contains(got, want) {
			t.Errorf("no link to %s", contract)
		}
	}
}

// Where the wallets sent money is dated, linked line by line, and said to be outside the count.
func TestWhereTheWalletsSentMoneyIsShownWithItsDay(t *testing.T) {
	sent := &registry.SentOn{Read: "2026-12-31", Lines: []registry.Evidence{{Shows: "5 USDC went to another account", Link: "https://example.com/first"}}}
	dir := t.TempDir()
	if err := build(dir, []vaultPage{
		{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULT", SentOn: sent}, Report: one(t, file("100", "0", "0", "0", "100"))},
		{Vault: registry.Vault{ID: "b", Name: "Vault B", Contract: "COTHER"}, Report: one(t, file("100", "0", "0", "0", "100"))},
	}, nil); err != nil {
		t.Fatal(err)
	}
	got := contents(t, dir, "vault/a/index.html")
	for _, want := range []string{"31 December 2026", `<a href="https://example.com/first">5 USDC went to another account</a>`, "not part of the count", "Tokens that came to the wallet are not counted either"} {
		if !strings.Contains(got, want) {
			t.Errorf("the page does not have %q", want)
		}
	}
	if strings.Contains(contents(t, dir, "vault/b/index.html"), "not part of the count") {
		t.Error("a vault with no note has one")
	}
}

// A percentage that leaves tokens out says so beside the number, not only further down.
func TestThePercentageSaysWhenOtherTokensAreLeftOut(t *testing.T) {
	held := `"also_seen":[{"token":{"symbol":"FUND","contract":"CFUND"},"amount":"5"}]`
	with := func(raw string) string { return strings.Replace(raw, `"also_seen":[]`, held, 1) }
	for name, c := range map[string]struct {
		report string
		want   bool
	}{
		"some not shown, and tokens": {with(file("100", "10", "0", "0", "90")), true},
		"some not shown, no tokens":  {file("100", "10", "0", "0", "90"), false},
		"all shown, and tokens":      {with(file("100", "100", "0", "0", "0")), false},
	} {
		dir := t.TempDir()
		if err := build(dir, []vaultPage{{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULT"}, Report: one(t, c.report)}}, nil); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(contents(t, dir, "vault/a/index.html"), "This figure leaves out"); got != c.want {
			t.Errorf("%s: says it %v, want %v", name, got, c.want)
		}
	}
}

// A published price is shown beside the number with its source and day, and never added into what was seen.
func TestAPublishedPriceIsShownBesideTheNumberAndNotInIt(t *testing.T) {
	held := `"other_worth":"40","also_seen":[{"token":{"symbol":"FUND","contract":"CFUND"},"amount":"35","price":{"usd":"1.14285714","at":"2026-12-26T12:00:00Z","worth":"40"}},{"token":{"symbol":"ODD","contract":"CODD"},"amount":"7"}]`
	raw := strings.Replace(file("100", "10", "0", "0", "90"), `"also_seen":[]`, held, 1)
	dir := t.TempDir()
	if err := build(dir, []vaultPage{{Vault: registry.Vault{ID: "a", Name: "Vault A", Contract: "CVAULT"}, Report: one(t, raw)}}, nil); err != nil {
		t.Fatal(err)
	}
	page := contents(t, dir, "vault/a/index.html")
	for _, want := range []string{"come to about <b>40 USDC</b>", "<b>At least 10%</b>", "90.00", "40.00 USDC at $1.1428, 26 December 2026", "no price", priceSource} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if _, err := readResults(strings.NewReader(strings.Replace(raw, `,"worth":"40"`, "", 1))); err == nil {
		t.Error("a price with its worth left out was accepted")
	}
}

// The pages cannot work out their own age, so each says at the top when it was read and when to call that old.
func TestPagesSayAtTheTopHowOldTheyAre(t *testing.T) {
	pages := []vaultPage{{Vault: registry.Vault{ID: "a", Name: "Vault A", Manager: "Maker",
		Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, file("100", "50", "0", "0", "50"))}}
	dir := t.TempDir()
	if err := build(dir, pages, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "vault/a/index.html"} {
		top, _, _ := strings.Cut(contents(t, dir, name), "</section>")
		for _, want := range []string{"Read 26 December 2026, 14:00 UTC", "more than two days ago", "out of date"} {
			if !strings.Contains(top, want) {
				t.Errorf("the top of %s does not have %q", name, want)
			}
		}
	}
}

// Money the check never looked for is told apart from money it looked for and did not see.
func TestPagesSayWhatWasNeverLookedFor(t *testing.T) {
	good := file("100", "50", "0", "0", "50")
	with := func(list string) string {
		return strings.Replace(good, `"also_owed":[]`, `"also_owed":[],"not_followed":`+list, 1)
	}
	const sentence = "so it is neither confirmed nor ruled out: <b>40.00 USDC</b> with "
	for name, tt := range map[string]struct {
		raw  string
		want bool
	}{
		"a strategy not followed":           {with(`[{"contract":"CSTRATEGY","amount":"40"}]`), true},
		"two of them":                       {with(`[{"contract":"CSTRATEGY","amount":"40"},{"contract":"CANOTHER","amount":"1"}]`), true},
		"under a cent":                      {with(`[{"contract":"CSTRATEGY","amount":"0.0000007"}]`), false},
		"none":                              {with("[]"), false},
		"a file that says nothing about it": {good, false},
	} {
		dir := t.TempDir()
		page := vaultPage{Vault: registry.Vault{ID: "a", Name: "A", Contract: "CCL3WITWFFXIHV2I52ECV5DPIEOFSTU3PBPR53ILPLF2IP5KHECXRUTY"}, Report: one(t, tt.raw)}
		if err := build(dir, []vaultPage{page}, nil); err != nil {
			t.Fatal(err)
		}
		if got := contents(t, dir, "vault/a/index.html"); strings.Contains(got, sentence) != tt.want {
			t.Errorf("%s: said %v, want %v", name, !tt.want, tt.want)
		}
	}
	// An amount left out must not look like zero.
	if _, err := readResults(strings.NewReader(with(`[{"contract":"CSTRATEGY"}]`))); err == nil {
		t.Error("an unchecked amount with no number was taken")
	}
}
