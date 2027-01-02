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

// lastControl is the field of a published result that holds who could change a vault when that was last read.
const lastControl = "last_control"

// earlier reads who could change each vault from the file published last time. It asks no more of that file than
// this, so that an older one can still be compared.
func earlier(raw []byte) (map[string]control, error) {
	var list []struct {
		ID     string   `json:"id"`
		Report *control `json:"report"`
		Last   *control `json:"last_control"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("reading the file published last time: %w", err)
	}
	found := map[string]control{}
	for _, result := range list {
		switch {
		case result.Report != nil && len(result.Report.Powers) > 0:
			found[result.ID] = *result.Report
		case result.Last != nil:
			found[result.ID] = *result.Last
		}
	}
	return found, nil
}

// keepControl returns the checker's file as it is to be published. A vault that was not read this time, or whose
// powers were not, keeps who could change it when that was last read. Without this, a change made during an outage
// would never be compared with anything, and so never be said. The file is returned as it was when there is nothing
// to keep.
func keepControl(raw, before []byte) ([]byte, error) {
	last, err := earlier(before)
	if err != nil {
		return nil, err
	}
	var list []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("reading the checker's file: %w", err)
	}
	kept := false
	for _, result := range list {
		var id string
		if err := json.Unmarshal(result["id"], &id); err != nil {
			return nil, fmt.Errorf("reading the checker's file: a vault's id: %w", err)
		}
		var now control
		if report, ok := result["report"]; ok {
			if err := json.Unmarshal(report, &now); err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
		}
		was, ok := last[id]
		if !ok || len(now.Powers) > 0 {
			continue
		}
		if result[lastControl], err = json.Marshal(was); err != nil {
			return nil, err
		}
		kept = true
	}
	if !kept {
		return raw, nil
	}
	return json.MarshalIndent(list, "", "  ")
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
