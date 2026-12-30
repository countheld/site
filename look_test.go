package main

import (
	"strings"
	"testing"
)

func TestWhichVaultsNeedSomeoneToLook(t *testing.T) {
	fine := strings.Trim(strings.Replace(file("100", "50", "0", "0", "50"), `"id":"a"`, `"id":"fine"`, 1), "\n")
	fine = strings.TrimSuffix(strings.TrimPrefix(fine, "["), "]")
	changed := strings.Replace(strings.Replace(fine, `"id":"fine"`, `"id":"changed"`, 1), `"code":"c0de",`, `"code":"c0de","code_changed":true,`, 1)
	unread := `{"id":"unread","error":"the server did not answer"}`

	if err := needsLooking(saved(t, "["+fine+"]")); err != nil {
		t.Errorf("nothing is wrong, and got %v", err)
	}
	err := needsLooking(saved(t, "["+strings.Join([]string{unread, fine, changed}, ",")+"]"))
	want := "someone needs to look:\nchanged: its code changed since its registry entry was written\nunread could not be read: the server did not answer"
	if err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
	if err := needsLooking(saved(t, "nonsense")); err == nil {
		t.Error("a file that cannot be read was taken as fine")
	}
}
