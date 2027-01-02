package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strings"
	"time"
)

// Amount is an exact number of tokens, as the checker writes it.
type Amount struct{ value *big.Rat }

// UnmarshalText reads an amount such as "1234.5".
func (a *Amount) UnmarshalText(text []byte) error {
	value, ok := new(big.Rat).SetString(string(text))
	if !ok || strings.ContainsAny(string(text), "/eE") {
		return fmt.Errorf("%q is not an amount", text)
	}
	a.value = value
	return nil
}

// MarshalText writes the amount exactly, so that it can be read back.
func (a Amount) MarshalText() ([]byte, error) {
	places, _ := a.value.FloatPrec()
	return []byte(a.value.FloatString(places)), nil
}

// Zero says whether there is nothing.
func (a Amount) Zero() bool { return a.value.Sign() == 0 }

// Full writes the amount with two decimals, such as "1,234.50". It never rounds up.
func (a Amount) Full() string {
	whole, cents := cut(a.value, 2)
	return group(whole) + "." + cents
}

// Rate writes a price with four decimals, such as "1.0610". It never rounds up.
func (a Amount) Rate() string {
	whole, rest := cut(a.value, 4)
	return group(whole) + "." + rest
}

// Brief writes the amount in few digits, such as "37.2 million". It never rounds up.
func (a Amount) Brief() string {
	for _, unit := range []struct {
		size int64
		name string
	}{{1_000_000_000, "billion"}, {1_000_000, "million"}} {
		if size := new(big.Rat).SetInt64(unit.size); a.value.Cmp(size) >= 0 {
			whole, rest := cut(new(big.Rat).Quo(a.value, size), 2)
			whole = group(whole)
			if rest = strings.TrimRight(rest, "0"); rest != "" {
				whole += "." + rest
			}
			return whole + " " + unit.name
		}
	}
	whole, _ := cut(a.value, 0)
	if whole == "0" && !a.Zero() {
		return "under 1"
	}
	return group(whole)
}

// cut returns the digits before and after the decimal point, and drops the ones that do not fit.
func cut(r *big.Rat, decimals int) (whole, rest string) {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	n := new(big.Int).Mul(r.Num(), scale)
	n.Quo(n, r.Denom())
	digits := fmt.Sprintf("%0*s", decimals+1, n.String())
	return digits[:len(digits)-decimals], digits[len(digits)-decimals:]
}

func group(digits string) string {
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

// Token is a token, as the checker found it.
type Token struct {
	Symbol   string `json:"symbol"` // any token can give itself any symbol
	Contract string `json:"contract"`
	// StellarAsset is "code:issuer" for a Stellar asset, "native" for Stellar's own coin, and empty for a token that
	// runs code of its own.
	StellarAsset string `json:"stellar_asset"`
}

// Is says which token this is, so that two tokens with one symbol cannot be taken for each other.
func (t Token) Is() string {
	if t.StellarAsset == "native" {
		return "Stellar's own coin"
	}
	if _, issuer, ok := strings.Cut(t.StellarAsset, ":"); ok && len(issuer) > 12 {
		return "issued on Stellar by " + issuer[:6] + "..." + issuer[len(issuer)-6:]
	}
	return "a token with its own code"
}

// ByHand is the part of the claim that the vault's operator can set.
type ByHand struct {
	Amount      Amount     `json:"amount"`
	LastSet     *Setting   `json:"last_set"`
	NotSetSince *time.Time `json:"not_set_since"`
}

// Setting is a time the operator set that number.
type Setting struct {
	At     time.Time `json:"at"`
	Change Amount    `json:"change"` // how far it moved, below zero when it went down
}

// Moved says which way the setting moved the number, and how far.
func (s Setting) Moved() string {
	size := Amount{new(big.Rat).Abs(s.Change.value)}.Full()
	switch s.Change.value.Sign() {
	case 1:
		return "up by " + size
	case -1:
		return "down by " + size
	}
	return "to the same number"
}

// check makes sure nothing was left out, and that the file does not give two different dates.
func (h ByHand) check() error {
	if h.LastSet != nil && h.NotSetSince != nil {
		return errors.New("the operator's number has two dates")
	}
	if h.NotSetSince != nil && h.NotSetSince.IsZero() {
		return errors.New("the date the operator's number was not set since is missing")
	}
	if h.LastSet != nil && (h.LastSet.At.IsZero() || h.LastSet.Change.value == nil) {
		return errors.New("the operator's last setting is not all there")
	}
	return nil
}

// Holding is an amount of another token that a linked wallet holds, or owes.
type Holding struct {
	Token  Token  `json:"token"`
	Amount Amount `json:"amount"`
	Price  *Price `json:"price"` // nil when no fresh price is published
}

// Price is a published price of one token, and what a holding comes to at it, in the vault's own asset.
type Price struct {
	USD   Amount    `json:"usd"`
	At    time.Time `json:"at"`
	Worth Amount    `json:"worth"`
}

// Report is what the checker found out about one vault.
type Report struct {
	Ledger      uint32    `json:"ledger"`
	Time        time.Time `json:"time"`
	Code        string    `json:"code"`
	CodeChanged bool      `json:"code_changed"` // the vault no longer runs the code its registry entry was written against
	Archived    bool      `json:"archived"`     // its storage rent ran out and the network put its contract away
	// Unlisted are tokens that arrived in a linked wallet lately and that the registry entry does not name. The pages
	// show nothing of them until someone has looked.
	Unlisted []struct {
		Token  string `json:"token"`
		Wallet string `json:"wallet"`
	} `json:"unlisted"`
	Asset      Token    `json:"asset"`
	Claimed    Amount   `json:"claimed"`
	InContract Amount   `json:"in_contract"`
	InWallets  Amount   `json:"in_wallets"`
	InOthers   Amount   `json:"in_others"`
	Borrowed   Amount   `json:"borrowed"`
	NotShown   Amount   `json:"not_shown"`
	Wallets    []string `json:"wallets"`
	Places     []struct {
		Contract string `json:"contract"`
		Amount   Amount `json:"amount"`
	} `json:"places"`
	// NotFollowed is what the vault says is with contracts whose books the check cannot read. It is part of NotShown,
	// and was never looked for.
	NotFollowed []Part    `json:"not_followed"`
	AlsoSeen    []Holding `json:"also_seen"`
	AlsoOwed    []Holding `json:"also_owed"`
	// OtherWorth is what the priced holdings come to, less priced debts. It is no part of what was seen.
	OtherWorth *Amount `json:"other_worth"`
	PriceError string  `json:"price_error"`
	Loans      *struct {
		Owing       int    `json:"pools_owing"`
		Owed        Amount `json:"owed"`
		PastEnd     int    `json:"pools_past_end"`
		PastEndOwed Amount `json:"past_end_owed"`
		Repaid      Amount `json:"repaid"`
	} `json:"loans"`
	ByHand *ByHand `json:"by_hand"`
	// Powers are what can be done to the money without asking depositors. It is empty when the vault runs code whose
	// powers the checker has not read.
	Powers      []Power `json:"powers"`
	PowersCover string  `json:"powers_cover"` // what Powers leaves out
	Stopped     bool    `json:"withdrawals_stopped"`
}

// Priced says whether any of the other tokens seen has a price.
func (r Report) Priced() bool {
	return slices.ContainsFunc(r.AlsoSeen, func(h Holding) bool { return h.Price != nil })
}

// Bound says which way the tokens with no price would move the share that is seen: tokens seen in the wallets would
// raise it, and tokens they borrowed would lower it. With both, or neither, it says nothing. Nothing is above all.
func (r Report) Bound() string {
	seen, owed := len(r.AlsoSeen) > 0, len(r.AlsoOwed) > 0
	switch {
	case seen && !owed && r.Seen() < 100:
		return "At least "
	case owed && !seen:
		return "At most "
	}
	return ""
}

// share is how much of the claim an amount is, from 0 to 100. It is cut to one decimal, so only all of it is 100.
func share(amount, claimed *big.Rat) float64 {
	if claimed.Sign() <= 0 {
		return 0
	}
	of := new(big.Rat).Quo(amount, claimed)
	n := new(big.Int).Mul(of.Num(), big.NewInt(1000))
	n.Quo(n, of.Denom())
	return min(max(float64(n.Int64())/10, 0), 100)
}

// Part is an amount a vault says is with one contract.
type Part struct {
	Contract string `json:"contract"`
	Amount   Amount `json:"amount"`
}

// Unchecked is NotFollowed without amounts under a cent, which a strategy's rounding leaves behind and which would be
// written as 0.00.
func (r Report) Unchecked() []Part {
	cent := big.NewRat(1, 100)
	return slices.DeleteFunc(slices.Clone(r.NotFollowed), func(p Part) bool { return p.Amount.value.Cmp(cent) < 0 })
}

// Seen is how much of the claim can be seen, from 0 to 100.
func (r Report) Seen() float64 {
	return share(new(big.Rat).Sub(r.Claimed.value, r.NotShown.value), r.Claimed.value)
}

// Result is one vault in the checker's file: a report, or the reason there is none.
type Result struct {
	ID     string  `json:"id"`
	Report *Report `json:"report"`
	Error  string  `json:"error"`
}

// readResults reads the checker's file. It refuses a file where nothing could be read, so a bad day at the server does
// not replace a good page with an empty one.
func readResults(r io.Reader) (map[string]Result, error) {
	var list []Result
	if err := json.NewDecoder(r).Decode(&list); err != nil {
		return nil, fmt.Errorf("reading the checker's file: %w", err)
	}
	results := map[string]Result{}
	good := 0
	for _, result := range list {
		if (result.Report == nil) == (result.Error == "") {
			return nil, fmt.Errorf("%s: want a report or an error, and only one of them", result.ID)
		}
		if result.Report != nil {
			if err := result.Report.complete(); err != nil {
				return nil, fmt.Errorf("%s: %w", result.ID, err)
			}
			good++
		}
		results[result.ID] = result
	}
	if good == 0 {
		return nil, errors.New("no vault could be read, so the page stays as it was")
	}
	return results, nil
}

// complete makes sure no amount was left out, because a missing amount must not look like zero.
func (r Report) complete() error {
	amounts := map[string]Amount{
		"claimed": r.Claimed, "in_contract": r.InContract, "in_wallets": r.InWallets, "in_others": r.InOthers, "borrowed": r.Borrowed,
		"not_shown": r.NotShown,
	}
	for _, place := range r.Places {
		amounts["place "+place.Contract] = place.Amount
	}
	for _, n := range r.NotFollowed {
		amounts["unchecked "+n.Contract] = n.Amount
	}
	for _, token := range r.AlsoSeen {
		amounts["token "+token.Token.Symbol] = token.Amount
	}
	for _, token := range r.AlsoOwed {
		amounts["borrowed token "+token.Token.Symbol] = token.Amount
	}
	for _, h := range slices.Concat(r.AlsoSeen, r.AlsoOwed) {
		if p := h.Price; p != nil {
			amounts["price of "+h.Token.Symbol], amounts["worth of "+h.Token.Symbol] = p.USD, p.Worth
			if p.At.IsZero() {
				return fmt.Errorf("the price of %s has no time", h.Token.Symbol)
			}
		}
	}
	if r.OtherWorth != nil {
		amounts["other_worth"] = *r.OtherWorth
	}
	if l := r.Loans; l != nil {
		amounts["owed"], amounts["past_end_owed"], amounts["repaid"] = l.Owed, l.PastEndOwed, l.Repaid
	}
	for _, p := range r.Powers {
		if err := p.check(); err != nil {
			return err
		}
	}
	if h := r.ByHand; h != nil {
		amounts["the operator's number"] = h.Amount
		if err := h.check(); err != nil {
			return err
		}
	}
	for name, amount := range amounts {
		if amount.value == nil {
			return fmt.Errorf("%s is missing", name)
		}
		if amount.value.Sign() < 0 {
			return fmt.Errorf("%s is below zero", name)
		}
	}
	if r.Ledger == 0 || r.Time.IsZero() {
		return errors.New("the ledger or the time is missing")
	}
	if r.Asset.Contract == "" { // with only a symbol, a look-alike token could not be told from the real one
		return errors.New("which token it is is missing")
	}
	if r.Code == "" { // with no code given, "not changed" would mean nothing
		return errors.New("the code the vault ran is missing")
	}
	return nil
}
