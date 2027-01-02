package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// control is what a reading says about who can change a vault. The rest of a reading changes from day to day.
type control struct {
	Powers  []Power `json:"powers"`
	Stopped bool    `json:"withdrawals_stopped"`
}

// holders writes each power and who has it, one to a line. An amount approved moves with use, and is left out.
func (c control) holders() []string {
	var lines []string
	for _, p := range c.Powers {
		line := p.Can + ": nobody"
		if s := p.By; s != nil {
			line = fmt.Sprintf("%s: %s, %d of %d keys", p.Can, s.Address, s.Signatures, s.Keys)
			if s.Through != "" {
				line += ", through " + s.Through
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// earlier reads who could change each vault from the file published last time. It asks no more of that file than
// this, so that an older one can still be compared.
func earlier(raw []byte) (map[string]control, error) {
	var list []struct {
		ID     string   `json:"id"`
		Report *control `json:"report"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("reading the file published last time: %w", err)
	}
	found := map[string]control{}
	for _, result := range list {
		if result.Report != nil {
			found[result.ID] = *result.Report
		}
	}
	return found, nil
}

// listed says whether the lines speak of the same kind of power as line does.
func listed(lines []string, line string) bool {
	kind, _, _ := strings.Cut(line, ":")
	return slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, kind+":") })
}

// changes says how who can change a vault differs from the last reading. Where either reading does not say, there is
// nothing to compare. A kind of power the last reading did not list is one the checker has since learned to read, and
// is not a change.
func changes(id string, before, now control) []string {
	if len(before.Powers) == 0 || len(now.Powers) == 0 {
		return nil
	}
	var found []string
	if before.Stopped != now.Stopped {
		state := "withdrawals are no longer stopped"
		if now.Stopped {
			state = "withdrawals are now stopped"
		}
		found = append(found, id+": "+state)
	}
	was, is := before.holders(), now.holders()
	for _, line := range is {
		if listed(was, line) && !slices.Contains(was, line) {
			found = append(found, id+": who can change it is not what it was. Now "+line)
		}
	}
	for _, line := range was {
		if !listed(is, line) {
			found = append(found, id+": no longer listed, "+line)
		}
	}
	return found
}
