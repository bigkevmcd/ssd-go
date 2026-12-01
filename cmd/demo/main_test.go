package main

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestValidateAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{"positive", 10, false},
		{"small positive", 0.01, false},
		{"zero", 0, true},
		{"negative", -5, true},
		{"NaN", math.NaN(), true},
		{"positive infinity", math.Inf(1), true},
		{"negative infinity", math.Inf(-1), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateAmount(tt.amount); (err != nil) != tt.wantErr {
				t.Fatalf("validateAmount(%v) error = %v, wantErr %v", tt.amount, err, tt.wantErr)
			}
		})
	}
}

func TestHandlersRejectInvalidAmounts(t *testing.T) {
	handlers := map[string]func(context.Context, TxInput) (string, error){
		"deposit":  handleDeposit,
		"withdraw": handleWithdraw,
	}
	for name, h := range handlers {
		for _, amt := range []float64{-50, 0, math.NaN(), math.Inf(1)} {
			if _, err := h(context.Background(), TxInput{AccountID: "handler-" + name, Amount: amt}); err == nil {
				t.Errorf("%s with amount %v: expected error", name, amt)
			}
		}
	}
}

func TestNegativeDepositDoesNotWithdraw(t *testing.T) {
	const acct = "neg-deposit"
	ctx := context.Background()
	if _, err := handleDeposit(ctx, TxInput{AccountID: acct, Amount: 100}); err != nil {
		t.Fatal(err)
	}
	_, _ = handleDeposit(ctx, TxInput{AccountID: acct, Amount: -60})
	got, _ := handleBalance(ctx, TxInput{AccountID: acct})
	if want := "Current balance: 100.00"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNegativeWithdrawDoesNotDeposit(t *testing.T) {
	const acct = "neg-withdraw"
	ctx := context.Background()
	_, _ = handleWithdraw(ctx, TxInput{AccountID: acct, Amount: -60})
	got, _ := handleBalance(ctx, TxInput{AccountID: acct})
	if want := "Current balance: 0.00"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestTxHandler(t *testing.T) {
	handler := txHandler(newRouter())

	do := func(params map[string]string) *httptest.ResponseRecorder {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/tx?"+q.Encode(), nil))
		return rec
	}

	t.Run("deposit succeeds", func(t *testing.T) {
		rec := do(map[string]string{"type": "deposit", "acct": "tx-ok", "token": "valid-tx-ok", "amount": "25"})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "New balance: 25.00") {
			t.Fatalf("unexpected body %q", rec.Body.String())
		}
	})

	t.Run("balance without amount", func(t *testing.T) {
		rec := do(map[string]string{"type": "balance", "acct": "tx-bal", "token": "valid-tx-bal"})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("unparseable amount", func(t *testing.T) {
		rec := do(map[string]string{"type": "deposit", "acct": "tx-bad", "token": "valid-tx-bad", "amount": "abc"})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid amount") {
			t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
		}
	})

	for _, amt := range []string{"-50", "NaN", "Inf", "0"} {
		t.Run("rejects amount "+amt, func(t *testing.T) {
			rec := do(map[string]string{"type": "deposit", "acct": "tx-rej", "token": "valid-tx-rej", "amount": amt})
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}

	t.Run("unauthorized", func(t *testing.T) {
		rec := do(map[string]string{"type": "deposit", "acct": "tx-auth", "token": "nope", "amount": "5"})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "unauthorized") {
			t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		rec := do(map[string]string{"type": "bogus", "acct": "tx-unk", "token": "valid-tx-unk"})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})
}
