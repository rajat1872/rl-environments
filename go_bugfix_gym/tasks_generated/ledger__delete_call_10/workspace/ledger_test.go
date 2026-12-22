package ledger

import "testing"

func TestDepositRaisesBalance(t *testing.T) {
	ledger := New()
	ledger.Open("alice")
	ledger.Deposit("alice", 500)
	if balance, _ := ledger.Balance("alice"); balance != 500 {
		t.Fatalf("Balance = %d, want 500", balance)
	}
}

func TestWithdrawLowersBalance(t *testing.T) {
	ledger := New()
	ledger.Open("alice")
	ledger.Deposit("alice", 500)
	ledger.Withdraw("alice", 200)
	if balance, _ := ledger.Balance("alice"); balance != 300 {
		t.Fatalf("Balance = %d, want 300", balance)
	}
}
