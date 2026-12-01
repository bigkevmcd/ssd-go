package ledger

import (
	"math"
	"testing"
)

func TestUpdateAndBalance(t *testing.T) {
	const acct = "ledger-basic"
	if got := Balance(acct); got != 0 {
		t.Fatalf("unknown account balance = %v, want 0", got)
	}
	if bal, err := Update(acct, 50); err != nil || bal != 50 {
		t.Fatalf("Update = (%v, %v), want (50, nil)", bal, err)
	}
	if bal, err := Update(acct, -20); err != nil || bal != 30 {
		t.Fatalf("Update = (%v, %v), want (30, nil)", bal, err)
	}
	if got := Balance(acct); got != 30 {
		t.Fatalf("Balance = %v, want 30", got)
	}
}

func TestUpdateInsufficientFunds(t *testing.T) {
	const acct = "ledger-insufficient"
	_, _ = Update(acct, 10)
	bal, err := Update(acct, -10.01)
	if err == nil {
		t.Fatal("expected insufficient funds error")
	}
	if bal != 10 || Balance(acct) != 10 {
		t.Fatalf("balance changed on failed update: returned %v, stored %v", bal, Balance(acct))
	}
}

func TestUpdateRejectsNaNAndInf(t *testing.T) {
	const acct = "ledger-nan"
	_, _ = Update(acct, 10)
	for _, delta := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := Update(acct, delta); err == nil {
			t.Errorf("Update(%v): expected error", delta)
		}
		if got := Balance(acct); got != 10 {
			t.Fatalf("balance corrupted after Update(%v): %v", delta, got)
		}
	}
}
