package wallet

import (
	"errors"
)

type Balance struct {
	Address string
	Amount  float64
}

var balances = make(map[string]float64)

// ListBalances retrieves the balance for a given wallet address.
func ListBalances(address string) (Balance, error) {
	amount, exists := balances[address]
	if !exists {
		return Balance{}, errors.New("wallet address not found")
	}
	return Balance{Address: address, Amount: amount}, nil
}

// AddBalance is a helper function to add balance for testing purposes.
func AddBalance(address string, amount float64) {
	balances[address] = amount
}