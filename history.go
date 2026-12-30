package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"
	"time"
)

// Day is what one vault showed on one day.
type Day struct {
	Date     string `json:"date"` // in UTC, such as 2026-12-30
	Claimed  Amount `json:"claimed"`
	NotShown Amount `json:"not_shown"`
	Bound    string `json:"bound,omitempty"` // "At least " or "At most ", as the page said it that day
}

// Seen is how much of that day's claim could be seen, from 0 to 100.
func (d Day) Seen() float64 {
	return share(new(big.Rat).Sub(d.Claimed.value, d.NotShown.value), d.Claimed.value)
}

// Label is the day as the page writes it, such as 30 Dec 2026.
func (d Day) Label() string {
	date, err := time.Parse(time.DateOnly, d.Date)
	if err != nil {
		return d.Date
	}
	return date.Format("2 Jan 2006")
}

// History is every day that each vault was read, oldest first, by the vault's id. The site has no database: each run
// takes the file it published last time, adds today, and publishes it again.
type History map[string][]Day

// readHistory reads the file published last time. With no path there is no history yet. A file that cannot be read, or
// that has gaps, is an error, so that a bad run does not replace the days already published.
func readHistory(path string) (History, error) {
	history := History{}
	if path == "" {
		return history, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &history); err != nil {
		return nil, fmt.Errorf("reading the history: %w", err)
	}
	for id, days := range history {
		for i, day := range days {
			if _, err := time.Parse(time.DateOnly, day.Date); err != nil {
				return nil, fmt.Errorf("history of %s: %q is not a day", id, day.Date)
			}
			if i > 0 && days[i-1].Date >= day.Date {
				return nil, fmt.Errorf("history of %s: %s is out of order", id, day.Date)
			}
			for _, amount := range []Amount{day.Claimed, day.NotShown} {
				if amount.value == nil || amount.value.Sign() < 0 {
					return nil, fmt.Errorf("history of %s: an amount on %s is missing or below zero", id, day.Date)
				}
			}
		}
	}
	return history, nil
}

// add puts what was just read into the history. A later reading on the same day takes the earlier one's place. A vault
// that could not be read gets no day, and keeps the ones it has.
func (h History) add(pages []vaultPage) {
	for _, page := range pages {
		r := page.Report
		if r == nil {
			continue
		}
		day := Day{Date: r.Time.UTC().Format(time.DateOnly), Claimed: r.Claimed, NotShown: r.NotShown, Bound: r.Bound()}
		days := h[page.Vault.ID]
		at, found := slices.BinarySearchFunc(days, day.Date, func(d Day, date string) int { return strings.Compare(d.Date, date) })
		if found {
			days[at] = day
		} else {
			h[page.Vault.ID] = slices.Insert(days, at, day)
		}
	}
}
