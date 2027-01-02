package main

import (
	"strings"
	"testing"
)

const (
	another    = "GBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	twoOfThree = `"powers":[{"can":"replace_code","by":{"address":"` + anAccount + `","signatures":2,"keys":3}}],`
)

func TestAChangeInWhoCanIsSaid(t *testing.T) {
	look := func(before, now string) string {
		err := needsLooking(saved(t, with(now)), saved(t, with(before)))
		if err == nil {
			return ""
		}
		return err.Error()
	}
	if got := look(onePower, onePower); got != "" {
		t.Errorf("nothing changed, and got %q", got)
	}
	// The first run after this was added compares with a file that says nothing about it.
	if got := look("", onePower); got != "" {
		t.Errorf("nothing to compare with, and got %q", got)
	}
	for name, now := range map[string]string{
		"more signatures": twoOfThree,
		"another account": strings.Replace(onePower, anAccount, another, 1),
		"nobody now":      `"powers":[{"can":"replace_code"}],`,
	} {
		if got := look(onePower, now); !strings.Contains(got, "not what it was") {
			t.Errorf("%s: got %q", name, got)
		}
	}
	// A newer checker can read more kinds of power than the last one did.
	more := strings.Replace(onePower, `}}],`, `}},{"can":"change_fee","by":{"address":"`+another+`","signatures":1,"keys":1}}],`, 1)
	if got := look(onePower, more); got != "" {
		t.Errorf("a kind not read before: got %q", got)
	}
	// A second account with a power that was listed is a change.
	second := strings.Replace(onePower, `}}],`, `}},{"can":"replace_code","by":{"address":"`+another+`","signatures":1,"keys":1}}],`, 1)
	if got := look(onePower, second); !strings.Contains(got, another) {
		t.Errorf("a second holder: got %q", got)
	}
	if got := look(onePower, `"powers":[{"can":"send_out"}],`); !strings.Contains(got, "no longer listed") {
		t.Errorf("a power that went: got %q", got)
	}
	if got := look(onePower, onePower+`"withdrawals_stopped":true,`); !strings.Contains(got, "a: withdrawals are now stopped") {
		t.Errorf("stopped: got %q", got)
	}
	approved := func(n string) string { return `"powers":[{"can":"stop_withdrawals","approved":"` + n + `"}],` }
	if got := look(approved("0"), approved("500")); got != "" {
		t.Errorf("an approved amount moves with use, and got %q", got)
	}
}
