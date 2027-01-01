package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// needsLooking is an error that names the vaults a person should look at: those that could not be read, those that
// no longer run the code their registry entry was written against, and those where who can change the money is not
// what the file published last time said. It is nil when there are none. before may be empty.
func needsLooking(data, before string) error {
	raw, err := os.ReadFile(data)
	if err != nil {
		return err
	}
	results, err := readResults(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	last := map[string]control{}
	if before != "" {
		old, err := os.ReadFile(before)
		if err != nil {
			return err
		}
		if last, err = earlier(old); err != nil {
			return err
		}
	}
	var found []string
	for _, id := range slices.Sorted(maps.Keys(results)) {
		switch result := results[id]; {
		case result.Report == nil:
			found = append(found, fmt.Sprintf("%s could not be read: %s", id, result.Error))
		default:
			if result.Report.CodeChanged {
				found = append(found, id+": its code changed since its registry entry was written")
			}
			found = append(found, changes(id, last[id], control{result.Report.Powers, result.Report.Stopped})...)
			if result.Report.PriceError != "" {
				found = append(found, id+": "+result.Report.PriceError)
			}
			for _, a := range result.Report.Unlisted {
				found = append(found, fmt.Sprintf("%s: token %s arrived at %s and its registry entry does not name it", id, a.Token, a.Wallet))
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	return fmt.Errorf("someone needs to look:\n%s", strings.Join(found, "\n"))
}
