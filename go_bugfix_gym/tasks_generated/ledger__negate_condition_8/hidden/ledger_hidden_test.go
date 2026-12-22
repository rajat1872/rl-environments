package ledger

import (
	"errors"
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func funded(balances map[string]int64) *Ledger {
	ledger := New()
	for account, cents := range balances {
		ledger.Open(account)
		if cents > 0 {
			ledger.Deposit(account, cents)
		}
	}
	return ledger
}

func balanceOf(ledger *Ledger, account string) int64 {
	balance, _ := ledger.Balance(account)
	return balance
}

func TestHiddenDepositZeroRejected(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 0})
	if err := ledger.Deposit("a", 0); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("Deposit(0) err = %v, want ErrInvalidAmount", err)
	}
}

func TestHiddenNegativeWithdrawRejected(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 100})
	if err := ledger.Withdraw("a", -50); !errors.Is(err, ErrInvalidAmount) || balanceOf(ledger, "a") != 100 {
		t.Fatalf("Withdraw(-50) err = %v, balance %d", err, balanceOf(ledger, "a"))
	}
}

func TestHiddenWithdrawExactBalanceAllowed(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 100})
	if err := ledger.Withdraw("a", 100); err != nil || balanceOf(ledger, "a") != 0 {
		t.Fatalf("Withdraw(all) err = %v, balance %d", err, balanceOf(ledger, "a"))
	}
}

func TestHiddenOverdraftRejectedAndUnchanged(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 100})
	if err := ledger.Withdraw("a", 101); !errors.Is(err, ErrInsufficientFunds) || balanceOf(ledger, "a") != 100 {
		t.Fatalf("Withdraw(101) err = %v, balance %d", err, balanceOf(ledger, "a"))
	}
}

func TestHiddenUnknownAccountDeposit(t *testing.T) {
	defer failOnPanic(t)
	if err := New().Deposit("ghost", 5); !errors.Is(err, ErrUnknownAccount) {
		t.Fatalf("Deposit to an unknown account err = %v", err)
	}
}

func TestHiddenBalanceUnknownErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := New().Balance("ghost"); !errors.Is(err, ErrUnknownAccount) {
		t.Fatalf("Balance(ghost) err = %v", err)
	}
}

func TestHiddenTransferMovesMoney(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 100, "b": 5})
	if err := ledger.Transfer("a", "b", 30); err != nil || balanceOf(ledger, "a") != 70 || balanceOf(ledger, "b") != 35 {
		t.Fatalf("Transfer err = %v, a=%d b=%d", err, balanceOf(ledger, "a"), balanceOf(ledger, "b"))
	}
}

func TestHiddenTransferInsufficientChangesNothing(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 10, "b": 0})
	err := ledger.Transfer("a", "b", 11)
	if !errors.Is(err, ErrInsufficientFunds) || balanceOf(ledger, "a") != 10 || balanceOf(ledger, "b") != 0 {
		t.Fatalf("Transfer err = %v, a=%d b=%d", err, balanceOf(ledger, "a"), balanceOf(ledger, "b"))
	}
}

func TestHiddenTransferToUnknownChangesNothing(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 50})
	err := ledger.Transfer("a", "ghost", 20)
	if !errors.Is(err, ErrUnknownAccount) || balanceOf(ledger, "a") != 50 {
		t.Fatalf("Transfer err = %v, a=%d", err, balanceOf(ledger, "a"))
	}
}

func TestHiddenTransferToSelfRejected(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 50})
	if err := ledger.Transfer("a", "a", 10); !errors.Is(err, ErrSameAccount) {
		t.Fatalf("self transfer err = %v", err)
	}
}

func TestHiddenTransferKeepsTotal(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 70, "b": 30})
	ledger.Transfer("a", "b", 25)
	ledger.Transfer("b", "a", 5)
	if got := ledger.Total(); got != 100 {
		t.Fatalf("Total() = %d, want 100", got)
	}
}

func TestHiddenHistoryInOrderWithSigns(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 0, "b": 0})
	ledger.Deposit("a", 40)
	ledger.Transfer("a", "b", 15)
	want := []Entry{{"a", 40}, {"a", -15}}
	if got := ledger.History("a"); !reflect.DeepEqual(got, want) {
		t.Fatalf("History(a) = %v, want %v", got, want)
	}
}

func TestHiddenOpenTwiceKeepsBalance(t *testing.T) {
	defer failOnPanic(t)
	ledger := funded(map[string]int64{"a": 25})
	ledger.Open("a")
	if got := balanceOf(ledger, "a"); got != 25 {
		t.Fatalf("Balance after re-Open = %d, want 25", got)
	}
}
