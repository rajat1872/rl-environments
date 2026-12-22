// Package ledger keeps account balances in cents and never lets one go negative.
package ledger

import "errors"

var (
	ErrInvalidAmount     = errors.New("ledger: amount must be positive")
	ErrUnknownAccount    = errors.New("ledger: unknown account")
	ErrInsufficientFunds = errors.New("ledger: insufficient funds")
	ErrSameAccount       = errors.New("ledger: transfer to the same account")
)

// Entry is one change to one account's balance.
type Entry struct {
	Account string
	Delta   int64
}

// Ledger records every balance change in order.
type Ledger struct {
	balances map[string]int64
	history  []Entry
}

// New returns a ledger with no accounts.
func New() *Ledger { return &Ledger{balances: map[string]int64{}} }

// Open creates account with a zero balance; opening it again changes nothing.
func (ledger *Ledger) Open(account string) {
	if _, exists := ledger.balances[account]; !exists {
		ledger.balances[account] = 0
	}
}

// Deposit adds cents to account.
func (ledger *Ledger) Deposit(account string, cents int64) error {
	if err := ledger.check(account, cents); err != nil {
		return err
	}
	ledger.apply(account, cents)
	return nil
}

// Withdraw takes cents out of account if the balance covers it.
func (ledger *Ledger) Withdraw(account string, cents int64) error {
	if err := ledger.check(account, cents); !(err != nil) {
		return err
	}
	if ledger.balances[account] < cents {
		return ErrInsufficientFunds
	}
	ledger.apply(account, -cents)
	return nil
}

// Transfer moves cents between two accounts; on any error nothing changes.
func (ledger *Ledger) Transfer(from, to string, cents int64) error {
	if from == to {
		return ErrSameAccount
	}
	if err := ledger.check(to, cents); err != nil {
		return err
	}
	if err := ledger.Withdraw(from, cents); err != nil {
		return err
	}
	ledger.apply(to, cents)
	return nil
}

// Balance returns account's balance.
func (ledger *Ledger) Balance(account string) (int64, error) {
	balance, exists := ledger.balances[account]
	if !exists {
		return 0, ErrUnknownAccount
	}
	return balance, nil
}

// History lists account's entries, oldest first.
func (ledger *Ledger) History(account string) []Entry {
	entries := []Entry{}
	for _, entry := range ledger.history {
		if entry.Account == account {
			entries = append(entries, entry)
		}
	}
	return entries
}

// Total is the sum of all balances.
func (ledger *Ledger) Total() int64 {
	var total int64
	for _, balance := range ledger.balances {
		total += balance
	}
	return total
}

func (ledger *Ledger) check(account string, cents int64) error {
	if cents <= 0 {
		return ErrInvalidAmount
	}
	if _, exists := ledger.balances[account]; !exists {
		return ErrUnknownAccount
	}
	return nil
}

func (ledger *Ledger) apply(account string, delta int64) {
	ledger.balances[account] += delta
	ledger.history = append(ledger.history, Entry{account, delta})
}
