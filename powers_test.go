package main

import (
	"strings"
	"testing"
)

const (
	anAccount = "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF"
	aContract = "CAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAD2KM"
	onePower  = `"powers":[{"can":"replace_code","by":{"address":"` + anAccount + `","signatures":1,"keys":1}}],`
)

// with is a checker's file for one vault, with more said about it.
func with(more string) string {
	return strings.Replace(file("100", "50", "0", "0", "50"), `"code":"c0de",`, `"code":"c0de",`+more, 1)
}

func TestPowersThatCannotBeShownAreRefused(t *testing.T) {
	if got := one(t, with(onePower)); len(got.Powers) != 1 || !got.Replaceable() {
		t.Fatalf("got %+v", got.Powers)
	}
	for name, more := range map[string]string{
		"a power with no name":      strings.Replace(onePower, "replace_code", "something_new", 1),
		"no address":                strings.Replace(onePower, anAccount, "", 1),
		"more signatures than keys": strings.Replace(onePower, `"signatures":1`, `"signatures":2`, 1),
		"through half an address":   strings.Replace(onePower, `"keys":1`, `"keys":1,"through":"CABC"`, 1),
		"approved below zero":       `"powers":[{"can":"stop_withdrawals","approved":"-1"}],`,
	} {
		if _, err := readResults(strings.NewReader(with(more))); err == nil {
			t.Errorf("%s: was accepted", name)
		}
	}
}

// The guide explains each power by the name the vault pages give it, so one added or renamed has to be explained.
func TestTheGuideExplainsEveryPower(t *testing.T) {
	dir := t.TempDir()
	if err := build(dir, nil, nil); err != nil {
		t.Fatal(err)
	}
	guide := contents(t, dir, "guide/index.html")
	for _, name := range powerNames {
		if !strings.Contains(guide, "<dt>"+name+"</dt>") {
			t.Errorf("the guide does not explain %q", name)
		}
	}
}

func TestHowManySignaturesInWords(t *testing.T) {
	for want, s := range map[string]Signer{
		"1 signature, the account's only key":      {Address: anAccount, Signatures: 1, Keys: 1},
		"1 signature, from any of 3 keys":          {Address: anAccount, Signatures: 1, Keys: 3},
		"2 signatures, of 4 keys":                  {Address: anAccount, Signatures: 2, Keys: 4},
		"No set of its keys is enough":             {Address: anAccount},
		"A contract, and who runs it is not shown": {Address: aContract},
	} {
		if got := s.Count(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
