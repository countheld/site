package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// needsLooking is an error that names the vaults a person should look at: those that could not be read, and those that
// no longer run the code their registry entry was written against. It is nil when there are none.
func needsLooking(data string) error {
	raw, err := os.ReadFile(data)
	if err != nil {
		return err
	}
	results, err := readResults(bytes.NewReader(raw))
	if err != nil {
		return err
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
