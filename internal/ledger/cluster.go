// Package ledger provides a simple in-memory ledger for managing account balances.
// Purely used for demonstration and testing purposes.
package ledger

import (
	"errors"
	"math"
	"sync"
)

var (
	mu       sync.RWMutex
	balances = map[string]float64{"A1": 100.0}
)

// Update modifies the balance of the specified account by the given delta.
//
// It returns the updated balance and an error if the operation would result in a negative balance.
func Update(accountID string, delta float64) (float64, error) {
	if math.IsNaN(delta) || math.IsInf(delta, 0) {
		return 0, errors.New("invalid amount")
	}
	mu.Lock()
	defer mu.Unlock()
	if balances[accountID]+delta < 0 {
		return balances[accountID], errors.New("insufficient funds")
	}
	balances[accountID] += delta
	return balances[accountID], nil
}

// Balance retrieves the current balance of the specified account.
//
// It returns 0 if the account does not exist.
func Balance(accountID string) float64 {
	mu.RLock()
	defer mu.RUnlock()

	return balances[accountID]
}
