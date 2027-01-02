package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// powerNames are what can be done to the money in a vault, in the page's words.
var powerNames = map[string]string{
	"stop_withdrawals":        "Stop withdrawals",
	"send_out":                "Send the money out",
	"set_total":               "Set the total it reports",
	"replace_code":            "Replace the code",
	"move_between_strategies": "Move money between strategies",
	"choose_total_setter":     "Choose who sets the total",
	"choose_pools":            "Choose which pools count",
	"change_fee":              "Change the fee on earnings",
}

// Power is one thing that can be done to a vault's money without asking depositors, and who can do it.
type Power struct {
	Can      string  `json:"can"`
	By       *Signer `json:"by"` // nil when nobody can
	Note     string  `json:"note"`
	Source   string  `json:"source"`
	Approved *Amount `json:"approved"`
}

// Name is the power in the page's words.
func (p Power) Name() string { return powerNames[p.Can] }

// Signer is whose signature the network asks for.
type Signer struct {
	Address    string `json:"address"`
	Signatures int    `json:"signatures"`
	Keys       int    `json:"keys"`
	Through    string `json:"through"` // a contract the signature goes through
}

// Count writes how many signatures it takes.
func (s Signer) Count() string {
	switch {
	case strings.HasPrefix(s.Address, "C"):
		return "A contract, and who runs it is not shown"
	case s.Signatures == 0:
		return "No set of its keys is enough"
	case s.Keys == 1:
		return "1 signature, the account's only key"
	case s.Signatures == 1:
		return fmt.Sprintf("1 signature, from any of %d keys", s.Keys)
	}
	return fmt.Sprintf("%d signatures, of %d keys", s.Signatures, s.Keys)
}

// check refuses a power that cannot be shown as it is.
func (p Power) check() error {
	if p.Name() == "" {
		return fmt.Errorf("%q is not a power this page knows", p.Can)
	}
	if s := p.By; s != nil && (len(s.Address) != 56 || s.Signatures < 0 || s.Signatures > s.Keys) {
		return fmt.Errorf("%s: who can is not all there", p.Can)
	}
	if s := p.By; s != nil && s.Through != "" && len(s.Through) != 56 {
		return fmt.Errorf("%s: the contract it goes through is not an address", p.Can)
	}
	if a := p.Approved; a != nil && (a.value == nil || a.value.Sign() < 0) {
		return errors.New("what was approved is not an amount")
	}
	return nil
}

// Replaceable says whether someone can replace the vault's code, and with it everything else on the list.
func (r Report) Replaceable() bool {
	return slices.ContainsFunc(r.Powers, func(p Power) bool { return p.Can == "replace_code" && p.By != nil })
}
