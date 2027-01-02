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

// A vault that could not be read says nothing about who can change it. What was last read is kept until it can be
// read again, so that a change made meanwhile is still said.
func TestAChangeDuringAnOutageIsStillSaid(t *testing.T) {
	unread := []byte(`[{"id":"a","error":"the server did not answer"}]`)
	published := []byte(with(onePower))
	for run := range 2 {
		var err error
		if published, err = keepControl(unread, published); err != nil {
			t.Fatalf("outage, run %d: %v", run, err)
		}
		if !strings.Contains(string(published), "the server did not answer") {
			t.Fatalf("outage, run %d: the reason is gone: %s", run, published)
		}
	}
	err := needsLooking(saved(t, with(twoOfThree)), saved(t, string(published)))
	if err == nil || !strings.Contains(err.Error(), "not what it was") {
		t.Errorf("a change during an outage: got %v", err)
	}
	if err := needsLooking(saved(t, with(onePower)), saved(t, string(published))); err != nil {
		t.Errorf("nothing changed during an outage, and got %v", err)
	}

	// When everything was read, the file is published exactly as the checker wrote it.
	raw := []byte(with(onePower))
	if got, err := keepControl(raw, published); err != nil || string(got) != string(raw) {
		t.Errorf("all read: %v, %s", err, got)
	}
	if _, err := keepControl(raw, []byte("nonsense")); err == nil {
		t.Error("a file from last time that cannot be read was taken as saying nothing")
	}
}
