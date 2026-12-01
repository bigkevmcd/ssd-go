package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/bigkevmcd/ssd/internal/ledger"
	"github.com/bigkevmcd/ssd/pkg/ssd"
)

// TxInput represents the input for a transaction, including the authentication token, account ID, and amount.
type TxInput struct {
	Token     string
	AccountID string
	Amount    float64
}

// validateAmount rejects non-positive, NaN and infinite amounts.
func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return errors.New("amount must be a positive, finite number")
	}
	return nil
}

// handleDeposit processes a deposit transaction for the given account.
func handleDeposit(ctx context.Context, in TxInput) (string, error) {
	if err := validateAmount(in.Amount); err != nil {
		return "", err
	}
	bal, err := ledger.Update(in.AccountID, in.Amount)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Deposited %.2f. New balance: %.2f", in.Amount, bal), nil
}

// handleWithdraw processes a withdrawal transaction for the given account.
func handleWithdraw(ctx context.Context, in TxInput) (string, error) {
	if err := validateAmount(in.Amount); err != nil {
		return "", err
	}
	bal, err := ledger.Update(in.AccountID, -in.Amount)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Withdrew %.2f. New balance: %.2f", in.Amount, bal), nil
}

// handleBalance retrieves the current balance for the given account.
func handleBalance(ctx context.Context, in TxInput) (string, error) {
	return fmt.Sprintf("Current balance: %.2f", ledger.Balance(in.AccountID)), nil
}

func authMiddleware(next ssd.Action[TxInput, string]) ssd.Action[TxInput, string] {
	return func(ctx context.Context, in TxInput) (string, error) {
		if in.Token != "valid-"+in.AccountID {
			return "", errors.New("unauthorized")
		}
		return next(ctx, in)
	}
}

func auditMiddleware(next ssd.Action[TxInput, string]) ssd.Action[TxInput, string] {
	return func(ctx context.Context, in TxInput) (string, error) {
		res, err := next(ctx, in)
		log.Printf("[AUDIT] acct=%s amount=%.2f err=%v", in.AccountID, in.Amount, err)
		return res, err
	}
}

// newRouter builds the dispatcher with its middleware and routes.
func newRouter() *ssd.VisualDispatcher[string, TxInput, string] {
	router := ssd.NewVisualDispatcher[string, TxInput, string]("BankAPI", 7)
	router.Use(auditMiddleware, authMiddleware)
	router.RegisterWithMeta("deposit", handleDeposit, "ledger.Update")
	router.RegisterWithMeta("withdraw", handleWithdraw, "ledger.Update")
	router.RegisterWithMeta("balance", handleBalance, "ledger.Balance")
	return router
}

// txHandler adapts HTTP query parameters into a dispatched transaction.
func txHandler(router *ssd.VisualDispatcher[string, TxInput, string]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var amt float64
		if raw := r.URL.Query().Get("amount"); raw != "" {
			var err error
			amt, err = strconv.ParseFloat(raw, 64)
			if err != nil {
				http.Error(w, "invalid amount", http.StatusBadRequest)
				return
			}
		}
		res, err := router.Dispatch(r.Context(), r.URL.Query().Get("type"), TxInput{
			Token:     r.URL.Query().Get("token"),
			AccountID: r.URL.Query().Get("acct"),
			Amount:    amt,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, res)
	}
}

func main() {
	router := newRouter()
	mux := http.NewServeMux()
	mux.Handle("/debug/ssd", router.HTTPHandler())
	mux.HandleFunc("/tx", txHandler(router))
	log.Println("Demo running -> http://localhost:8080/debug/ssd")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
